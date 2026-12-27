package store_test

import (
	"context"
	"encoding/json"
	"strings"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"danny.vn/aboutme/apps/server/internal/store"
	"danny.vn/aboutme/apps/server/internal/testutil"
)

type planNode struct {
	NodeType string     `json:"Node Type"`
	Relation string     `json:"Relation Name"`
	Index    string     `json:"Index Name"`
	Rows     float64    `json:"Actual Rows"`
	Loops    float64    `json:"Actual Loops"`
	Removed  float64    `json:"Rows Removed by Filter"`
	Plans    []planNode `json:"Plans"`
}

func (n planNode) walk(visit func(planNode)) {
	visit(n)
	for _, child := range n.Plans {
		child.walk(visit)
	}
}

func newPlanConn(t *testing.T) *pgx.Conn {
	t.Helper()
	dsn, _ := testutil.NewMigratedTestDatabase(t)
	conn, err := pgx.Connect(t.Context(), dsn)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		if closeErr := conn.Close(context.Background()); closeErr != nil {
			t.Error(closeErr)
		}
	})
	return conn
}

func seedNativeVolume(t *testing.T, conn *pgx.Conn, now time.Time, revoked, unrevoked int) {
	t.Helper()
	for _, step := range []struct {
		sql  string
		args []any
	}{
		{`INSERT INTO users (id, email, name) SELECT gen_random_uuid(), 'plan-' || n || '@example.test', 'Plan' FROM generate_series(1, 500) AS n`, nil},
		{`INSERT INTO sessions (user_id, client, csrf_secret, created_at, last_seen_at, reauthenticated_at, absolute_expires_at, revoked_at)
			SELECT account.id, 'native', sha256(uuid_send(gen_random_uuid())), at, at, at, at + interval '90 days',
				CASE WHEN n <= $2::int THEN at + interval '1 hour' END
			FROM generate_series(1, $2::int + $3::int) AS n
			JOIN (SELECT id, row_number() OVER () AS k FROM users) AS account ON account.k = 1 + n % 500
			CROSS JOIN LATERAL (SELECT $1::timestamptz - interval '2 hours' - n % 2000 * interval '1 hour' AS at) AS signed_in`, []any{now, revoked, unrevoked}},
		{`INSERT INTO native_session_tokens (session_id, generation, access_digest, refresh_digest, created_at, access_expires_at)
			SELECT id, 1, sha256(uuid_send(gen_random_uuid())), sha256(uuid_send(gen_random_uuid())), created_at, created_at + interval '15 minutes'
			FROM sessions WHERE revoked_at IS NULL OR absolute_expires_at > $1::timestamptz + interval '80 days'`, []any{now}},
		{`VACUUM ANALYZE`, nil},
	} {
		if _, err := conn.Exec(t.Context(), step.sql, step.args...); err != nil {
			t.Fatal(err)
		}
	}
}

func explainAnalyzed(t *testing.T, conn *pgx.Conn, mode, before, query string, args ...any) planNode {
	t.Helper()
	tx, err := conn.Begin(t.Context())
	if err != nil {
		t.Fatal(err)
	}
	defer func() {
		if rollbackErr := tx.Rollback(context.WithoutCancel(t.Context())); rollbackErr != nil {
			t.Error(rollbackErr)
		}
	}()
	if _, err = tx.Exec(t.Context(), `SET LOCAL plan_cache_mode = `+mode); err != nil {
		t.Fatal(err)
	}
	if _, err = tx.Exec(t.Context(), before); err != nil {
		t.Fatal(err)
	}
	var raw []byte
	if err = tx.QueryRow(t.Context(), "EXPLAIN (ANALYZE, TIMING OFF, FORMAT JSON)\n"+query, args...).Scan(&raw); err != nil {
		t.Fatalf("EXPLAIN: %v", err)
	}
	var plans []struct {
		Plan planNode `json:"Plan"`
	}
	if err = json.Unmarshal(raw, &plans); err != nil {
		t.Fatal(err)
	}
	return plans[0].Plan
}

func TestNativeSessionSweeps_ReadOnlyTheSessionsTheyEnd(t *testing.T) {
	t.Parallel()
	conn := newPlanConn(t)
	now := time.Now().UTC().Truncate(time.Microsecond)
	const revoked, unrevoked = 10_000, 1_000
	seedNativeVolume(t, conn, now, revoked, unrevoked)
	const endAll = `UPDATE sessions SET revoked_at = now() WHERE client = 'native' AND revoked_at IS NULL`
	for name, tc := range map[string]struct {
		before   string
		query    string
		args     []any
		sessions float64
	}{
		"end a page":                 {"", store.RevokeNativeSessionsPageSQL, []any{now, int32(100)}, 200},
		"end again":                  {endAll, store.RevokeNativeSessionsPageSQL, []any{now, int32(100)}, 0},
		"any left":                   {"", store.HasUnrevokedNativeSessionSQL, []any{now}, 1},
		"none left":                  {endAll, store.HasUnrevokedNativeSessionSQL, []any{now}, 0},
		"pairs of the first batch":   {"", store.DeleteEndedNativeSessionTokensPageSQL, []any{now, time.Time{}, uuid.Nil, int32(100), int32(5000)}, 101},
		"pairs after the last batch": {"", store.DeleteEndedNativeSessionTokensPageSQL, []any{now, now.Add(100 * 24 * time.Hour), uuid.Nil, int32(100), int32(5000)}, 0},
	} {
		for _, mode := range []string{"force_custom_plan", "force_generic_plan"} {
			t.Run(name+"/"+mode, func(t *testing.T) {
				read := 0.0
				explainAnalyzed(t, conn, mode, tc.before, tc.query, tc.args...).walk(func(node planNode) {
					if node.Relation != "sessions" && !strings.HasPrefix(node.Index, "sessions_") || node.NodeType == "ModifyTable" {
						return
					}
					if node.NodeType == "Seq Scan" && node.Loops > 0 {
						t.Errorf("the plan scans the whole sessions table")
					}
					read += node.Loops * (node.Rows + node.Removed)
				})
				if read > tc.sessions {
					t.Errorf("read %.0f session rows, want at most %.0f", read, tc.sessions)
				}
			})
		}
	}
}
