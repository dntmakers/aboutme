package auth_test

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
	userRowLock    = regexp.MustCompile(`(?s)from users\b.*for update|update users\b`)
	sessionRowLock = regexp.MustCompile(`(?s)from sessions\b.*for update|update sessions\b`)
	nativeRowLock  = regexp.MustCompile(`(?s)from native_(authorization_codes|session_tokens)\b.*for update|update native_(authorization_codes|session_tokens)\b`)
)

type heldRows struct {
	user    bool
	session bool
}

type nativeLockOrder struct {
	mu         sync.Mutex
	open       map[uint32]heldRows
	violations []string
}

func (o *nativeLockOrder) observe(connection uint32, statement string) {
	sql := strings.ToLower(strings.TrimSpace(statement))
	o.mu.Lock()
	defer o.mu.Unlock()
	if strings.HasPrefix(sql, "begin") {
		o.open[connection] = heldRows{}
		return
	}
	held, inside := o.open[connection]
	switch {
	case !inside:
		return
	case strings.HasPrefix(sql, "commit"), sql == "rollback":
		delete(o.open, connection)
		return
	case userRowLock.MatchString(sql):
		held.user = true
	case sessionRowLock.MatchString(sql):
		o.require(held.user, "a users row", sql)
		held.session = true
	case nativeRowLock.MatchString(sql):
		o.require(held.user && held.session, "its users and sessions rows", sql)
	}
	o.open[connection] = held
}

func (o *nativeLockOrder) require(held bool, first, sql string) {
	if !held {
		line, _, _ := strings.Cut(sql, "\n")
		o.violations = append(o.violations, line+" came before "+first)
	}
}

func (o *nativeLockOrder) TraceQueryStart(ctx context.Context, conn *pgx.Conn, data pgx.TraceQueryStartData) context.Context {
	o.observe(conn.PgConn().PID(), data.SQL)
	return ctx
}

func (o *nativeLockOrder) TraceQueryEnd(context.Context, *pgx.Conn, pgx.TraceQueryEndData) {}

func traceNativeLockOrder(t *testing.T, plain *store.Pool) *store.Pool {
	t.Helper()
	cfg := plain.Config()
	order := &nativeLockOrder{open: map[uint32]heldRows{}}
	cfg.ConnConfig.Tracer = order
	traced, err := pgxpool.NewWithConfig(t.Context(), cfg)
	if err != nil {
		t.Fatalf("open traced test database: %v", err)
	}
	pool := &store.Pool{Pool: traced}
	t.Cleanup(func() {
		pool.Close(context.Background())
		order.mu.Lock()
		defer order.mu.Unlock()
		for _, violation := range order.violations {
			t.Errorf("lock order: %s", violation)
		}
	})
	return pool
}

func TestNativeLockOrder_NamesALockOutOfOrder(t *testing.T) {
	const (
		user    = "-- name: GetUserForUpdate :one\nSELECT id FROM users WHERE id = $1 FOR UPDATE"
		session = "-- name: GetSessionByIDForUpdate :one\nSELECT id FROM sessions WHERE id = $1 FOR UPDATE"
		code    = "-- name: GetNativeAuthorizationCodeForUpdate :one\nSELECT user_id FROM native_authorization_codes WHERE code_digest = $1 FOR UPDATE"
		pair    = "-- name: SupersedeNativeSessionTokens :exec\nUPDATE native_session_tokens\nSET used_at = $1"
	)
	for name, tc := range map[string]struct {
		statements []string
		violations int
	}{
		"documented order":    {[]string{"begin", user, session, code, session, pair, "commit"}, 0},
		"session before user": {[]string{"begin", session, user, "commit"}, 1},
		"code before session": {[]string{"begin", user, code, session, "commit"}, 1},
		"pair before user":    {[]string{"begin", pair, "commit"}, 1},
		"two transactions":    {[]string{"begin", user, session, "commit", "begin", code, "rollback"}, 1},
		"one statement alone": {[]string{pair}, 0},
	} {
		t.Run(name, func(t *testing.T) {
			order := &nativeLockOrder{open: map[uint32]heldRows{}}
			for _, statement := range tc.statements {
				order.observe(1, statement)
			}
			if len(order.violations) != tc.violations {
				t.Fatalf("violations = %v, want %d", order.violations, tc.violations)
			}
		})
	}
}
