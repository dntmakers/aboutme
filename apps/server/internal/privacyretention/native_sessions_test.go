package privacyretention

import (
	"bytes"
	"context"
	"errors"
	"log/slog"
	"strings"
	"testing"
	"time"

	"github.com/google/uuid"

	"danny.vn/aboutme/apps/server/internal/store"
	"danny.vn/aboutme/apps/server/internal/testutil"
)

func countPairs(ctx context.Context, t *testing.T, pool *store.Pool, sessionID uuid.UUID) int {
	t.Helper()
	var count int
	if err := pool.QueryRow(ctx, `SELECT count(*) FROM native_session_tokens WHERE session_id = $1`, sessionID).Scan(&count); err != nil {
		t.Fatal(err)
	}
	return count
}

func TestRetainDeletesTheTokenPairsOfEndedNativeSessions(t *testing.T) {
	ctx, pool := newRetentionPool(t)
	worker := newSessionWorker(t, pool)
	userID := createRetentionUser(ctx, t, store.New(pool))
	t.Cleanup(func() { cleanupUsers(ctx, t, pool, userID) })
	signedIn := retentionNow.Add(-10 * 24 * time.Hour)
	live := testutil.InsertNativeSession(ctx, t, pool, userID, signedIn, 3)
	revoked := testutil.InsertNativeSession(ctx, t, pool, userID, signedIn, 3)
	expired := testutil.InsertNativeSession(ctx, t, pool, userID, retentionNow.Add(-91*24*time.Hour), 3)
	due := testutil.InsertNativeSession(ctx, t, pool, userID, retentionNow.Add(-98*24*time.Hour), 3)
	if _, err := pool.Exec(ctx, `UPDATE sessions SET revoked_at = $2 WHERE id = $1`, revoked, retentionNow.Add(-time.Minute)); err != nil {
		t.Fatal(err)
	}

	result := retainWithin(ctx, t, worker)
	if result.NativeSessionTokensDeleted != 9 || result.ExpiredSessionsDeleted != 1 {
		t.Errorf("deleted %d pairs and %d sessions, want 9 and 1", result.NativeSessionTokensDeleted, result.ExpiredSessionsDeleted)
	}
	for id, want := range map[uuid.UUID]int{live: 3, revoked: 0, expired: 0, due: 0} {
		if got := countPairs(ctx, t, pool, id); got != want {
			t.Errorf("session %s keeps %d pairs, want %d", id, got, want)
		}
		assertRowExists(ctx, t, pool, "sessions", id, id != due)
	}
}

func TestDeleteExpiredSessionsPageLeavesASessionThatHoldsPairs(t *testing.T) {
	ctx, pool := newRetentionPool(t)
	q := store.New(pool)
	userID := createRetentionUser(ctx, t, q)
	t.Cleanup(func() { cleanupUsers(ctx, t, pool, userID) })
	held := testutil.InsertNativeSession(ctx, t, pool, userID, retentionNow.Add(-120*24*time.Hour), 2)
	due := insertSessionChain(ctx, t, pool, userID, sessionCutoff, 1)[0]
	if got := deleteSessionsPage(ctx, t, q, 1); got != 1 {
		t.Fatalf("the page deleted %d sessions, want the one without pairs", got)
	}
	assertRowExists(ctx, t, pool, "sessions", held, true)
	assertRowExists(ctx, t, pool, "sessions", due, false)
	params := store.DeleteEndedNativeSessionTokensPageParams{Now: retentionNow, LimitRows: 1}
	for page := range 2 {
		if deleted, err := q.DeleteEndedNativeSessionTokensPage(ctx, params); err != nil || deleted != 1 {
			t.Fatalf("pair page %d = %d, %v", page, deleted, err)
		}
	}
	if got := deleteSessionsPage(ctx, t, q, 1); got != 1 {
		t.Fatalf("the page without pairs deleted %d sessions, want 1", got)
	}
}

func TestRetainSweepsTenFullNativeSessions(t *testing.T) {
	ctx, pool := newRetentionPool(t)
	worker := newSessionWorker(t, pool)
	userID := createRetentionUser(ctx, t, store.New(pool))
	t.Cleanup(func() { cleanupUsers(ctx, t, pool, userID) })
	const sessions, pairs = 10, 10_000
	for range sessions {
		testutil.InsertNativeSession(ctx, t, pool, userID, retentionNow.Add(-100*24*time.Hour), pairs)
	}
	result := retainWithin(ctx, t, worker)
	if result.NativeSessionTokensDeleted != sessions*pairs || result.ExpiredSessionsDeleted != sessions {
		t.Fatalf("deleted %d pairs and %d sessions, want %d and %d", result.NativeSessionTokensDeleted, result.ExpiredSessionsDeleted, sessions*pairs, sessions)
	}
	t.Logf("swept %d sessions of %d pairs in %d ms", sessions, pairs, result.DurationMilliseconds)
}

func TestRetainContinuesPastAFailedStep(t *testing.T) {
	ctx, pool := newRetentionPool(t)
	slug := insertSlugTombstone(ctx, t, pool, "failed-step", retentionNow.Add(-slugReservation))
	t.Cleanup(func() {
		cleanupExec(ctx, t, pool, "slug tombstones", `DELETE FROM slug_tombstones WHERE slug = $1`, slug)
	})
	impatient := impatientPool(ctx, t)
	var logs bytes.Buffer
	worker, err := New(Config{Pool: impatient, Logger: slog.New(slog.NewTextHandler(&logs, nil)), Now: func() time.Time { return retentionNow }})
	if err != nil {
		t.Fatal(err)
	}
	holder, err := pool.Begin(ctx)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { rollbackTestTx(ctx, t, holder) })
	if _, err = holder.Exec(ctx, `LOCK TABLE lifecycle_audit_events IN ACCESS EXCLUSIVE MODE`); err != nil {
		t.Fatal(err)
	}

	result, err := worker.Retain(ctx)
	if !errors.Is(err, ErrSweepFailed) || result.Failures != 2 || result.Successes != 0 {
		t.Fatalf("Retain = %+v, %v, want the audit and backlog steps to fail", result, err)
	}
	for _, step := range []string{"step=lifecycle_audit", "step=backlog"} {
		if !strings.Contains(logs.String(), step) {
			t.Errorf("logs lack %q: %s", step, logs.String())
		}
	}
	var left int
	if err = pool.QueryRow(ctx, `SELECT count(*) FROM slug_tombstones WHERE slug = $1`, slug).Scan(&left); err != nil || left != 0 {
		t.Fatalf("a step after the failure left %d tombstones, %v", left, err)
	}
}

func impatientPool(ctx context.Context, t *testing.T) *store.Pool {
	t.Helper()
	dsn := testutil.RequireMigratedTestDatabaseURL(t)
	separator := "?"
	if strings.Contains(dsn, "?") {
		separator = "&"
	}
	pool, err := store.NewPool(ctx, dsn+separator+"statement_timeout=500ms")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { pool.Close(ctx) })
	return pool
}
