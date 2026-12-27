package resumeapi

import (
	"context"
	"regexp"
	"strings"
	"sync"
	"testing"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"danny.vn/aboutme/apps/server/internal/store"
)

var (
	publicStateLock = regexp.MustCompile(`(?s)update public_state\b|from public_state\b.*for (no key )?update`)
	resumeRowLock   = regexp.MustCompile(`(?s)(update|delete from) resumes\b|from resumes\b.*for (no key )?update`)
	otherRowLock    = regexp.MustCompile(`for (no key )?update of [a-z_]+`)
	ownRowLock      = regexp.MustCompile(`for (no key )?update of (r|resumes)\b`)
)

type lockedRows struct {
	public bool
	resume string
}

type lockOrder struct {
	mu         sync.Mutex
	open       map[uint32]lockedRows
	violations []string
}

func (o *lockOrder) observe(connection uint32, statement string) {
	sql := strings.ToLower(strings.TrimSpace(statement))
	o.mu.Lock()
	defer o.mu.Unlock()
	if strings.HasPrefix(sql, "begin") {
		o.open[connection] = lockedRows{}
		return
	}
	held, inside := o.open[connection]
	switch {
	case !inside:
	case strings.HasPrefix(sql, "commit"), sql == "rollback":
		delete(o.open, connection)
	case publicStateLock.MatchString(sql):
		if held.resume != "" && !held.public {
			o.violations = append(o.violations, held.resume+" came before "+firstSQLLine(sql))
		}
		held.public = true
		o.open[connection] = held
	case held.resume == "" && resumeRowLock.MatchString(sql) && (!otherRowLock.MatchString(sql) || ownRowLock.MatchString(sql)):
		held.resume = firstSQLLine(sql)
		o.open[connection] = held
	}
}

func firstSQLLine(sql string) string {
	line, _, _ := strings.Cut(sql, "\n")
	return line
}

func (o *lockOrder) TraceQueryStart(ctx context.Context, conn *pgx.Conn, data pgx.TraceQueryStartData) context.Context {
	o.observe(conn.PgConn().PID(), data.SQL)
	return ctx
}

func (o *lockOrder) TraceQueryEnd(context.Context, *pgx.Conn, pgx.TraceQueryEndData) {}

func newLockOrderPool(ctx context.Context, t *testing.T, dsn string) *store.Pool {
	t.Helper()
	plain, err := store.NewPool(ctx, dsn)
	if err != nil {
		t.Fatalf("open test database: %v", err)
	}
	cfg := plain.Config()
	plain.Close(ctx)
	order := &lockOrder{open: map[uint32]lockedRows{}}
	cfg.ConnConfig.Tracer = order
	traced, err := pgxpool.NewWithConfig(ctx, cfg)
	if err != nil {
		t.Fatalf("open traced test database: %v", err)
	}
	pool := &store.Pool{Pool: traced}
	t.Cleanup(func() {
		pool.Close(context.WithoutCancel(ctx))
		order.mu.Lock()
		defer order.mu.Unlock()
		for _, violation := range order.violations {
			t.Errorf("a transaction locked a resumes row before public_state: %s", violation)
		}
	})
	return pool
}

func TestLockOrder_NamesAResumeLockBeforePublicState(t *testing.T) {
	t.Parallel()
	const (
		resumeLock = "-- name: LockResumeWithReviews :one\nSELECT id FROM resumes WHERE id = $1 FOR UPDATE;"
		publicLock = "-- name: LockPublicState :one\nSELECT singleton\nFROM public_state\nFOR UPDATE;"
		proposals  = "-- name: GetResumeProposalForUpdate :one\nSELECT p.* FROM resume_proposals AS p JOIN resumes AS r ON r.id = p.resume_id FOR UPDATE OF p;"
	)
	for name, tc := range map[string]struct {
		statements []string
		violations int
	}{
		"documented order":     {[]string{"begin", publicLock, resumeLock, "UPDATE public_state SET discovery_generation = 2", "commit"}, 0},
		"reversed":             {[]string{"begin", resumeLock, publicLock, "commit"}, 1},
		"a write before":       {[]string{"begin", "UPDATE resumes SET title = 'x'", "UPDATE public_state SET discovery_generation = 2", "commit"}, 1},
		"another table's lock": {[]string{"begin", proposals, publicLock, "commit"}, 0},
		"two transactions":     {[]string{"begin", resumeLock, "commit", "begin", publicLock, "commit"}, 0},
	} {
		t.Run(name, func(t *testing.T) {
			order := &lockOrder{open: map[uint32]lockedRows{}}
			for _, statement := range tc.statements {
				order.observe(1, statement)
			}
			if len(order.violations) != tc.violations {
				t.Fatalf("violations = %v, want %d", order.violations, tc.violations)
			}
		})
	}
}
