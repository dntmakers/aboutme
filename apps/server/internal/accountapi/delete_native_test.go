package accountapi

import (
	"testing"
	"time"

	"danny.vn/aboutme/apps/server/internal/testutil"
)

func TestDeleteAccount_RemovesTenFullNativeSessions(t *testing.T) {
	env := newDeletionEnvironment(t)
	const sessions, pairs = 10, 10_000
	for range sessions {
		testutil.InsertNativeSession(env.ctx, t, env.service.pool, env.user.ID, time.Now().Add(-time.Hour), pairs)
	}
	started := time.Now()
	if err := env.service.deleteAccount(env.ctx, env.session); err != nil {
		t.Fatalf("deleteAccount: %v", err)
	}
	t.Logf("deleted an account with %d sessions of %d pairs in %d ms", sessions, pairs, time.Since(started).Milliseconds())
	var left int
	if err := env.service.pool.QueryRow(env.ctx, `SELECT count(*) FROM native_session_tokens AS pair
		JOIN sessions ON sessions.id = pair.session_id WHERE sessions.user_id = $1`, env.user.ID).Scan(&left); err != nil || left != 0 {
		t.Fatalf("%d pairs left, %v", left, err)
	}
}
