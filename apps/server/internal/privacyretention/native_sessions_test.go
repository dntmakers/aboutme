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
	"github.com/jackc/pgx/v5"

	"danny.vn/aboutme/apps/server/internal/store"
	"danny.vn/aboutme/apps/server/internal/testutil"
)

func countPairs(ctx context.Context, t *testing.T, db interface {
	QueryRow(ctx context.Context, sql string, args ...any) pgx.Row
}, sessionID uuid.UUID,
) int {
	t.Helper()
	var count int
	if err := db.QueryRow(ctx, `SELECT count(*) FROM native_session_tokens WHERE session_id = $1`, sessionID).Scan(&count); err != nil {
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
	for page := range 2 {
		if deleted := deleteTokensPage(ctx, t, q, 1); deleted != 1 {
			t.Fatalf("pair page %d = %d", page, deleted)
		}
	}
	if got := deleteSessionsPage(ctx, t, q, 1); got != 1 {
		t.Fatalf("the page without pairs deleted %d sessions, want 1", got)
	}
}

func deleteTokensPage(ctx context.Context, t *testing.T, q *store.Queries, limit int32) int64 {
	t.Helper()
	deleted, _, err := deleteEndedNativeTokens(ctx, q, retentionNow, 0, nativeTokenLimits{pairs: limit, sessions: nativeSessionBatch, run: 1})
	if err != nil {
		t.Fatal(err)
	}
	return deleted
}

func TestDeleteEndedNativeSessionTokensPageDrainsTheSoonestExpiryFirst(t *testing.T) {
	ctx, pool := newRetentionPool(t)
	q := store.New(pool)
	userID := createRetentionUser(ctx, t, q)
	t.Cleanup(func() { cleanupUsers(ctx, t, pool, userID) })
	revoked := testutil.InsertNativeSession(ctx, t, pool, userID, retentionNow.Add(-24*time.Hour), 4)
	expired := testutil.InsertNativeSession(ctx, t, pool, userID, retentionNow.Add(-91*24*time.Hour), 2)
	overdue := testutil.InsertNativeSession(ctx, t, pool, userID, retentionNow.Add(-98*24*time.Hour), 2)
	if _, err := pool.Exec(ctx, `UPDATE sessions SET revoked_at = $2 WHERE id = ANY($1::uuid[])`, []uuid.UUID{revoked, overdue}, retentionNow.Add(-time.Hour)); err != nil {
		t.Fatal(err)
	}
	tx, err := pool.Begin(ctx)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { rollbackTestTx(ctx, t, tx) })
	if _, err = tx.Exec(ctx, `SET LOCAL enable_indexscan = off; SET LOCAL enable_bitmapscan = off`); err != nil {
		t.Fatal(err)
	}
	for page, want := range []map[uuid.UUID]int{
		{overdue: 0, expired: 1, revoked: 4},
		{overdue: 0, expired: 0, revoked: 2},
	} {
		if deleted := deleteTokensPage(ctx, t, q.WithTx(tx), 3); deleted != 3 {
			t.Fatalf("page %d deleted %d pairs, want 3", page, deleted)
		}
		for id, pairs := range want {
			if got := countPairs(ctx, t, tx, id); got != pairs {
				t.Errorf("after page %d session %s keeps %d pairs, want %d", page, id, got, pairs)
			}
		}
	}
}

func insertNativeCode(ctx context.Context, t *testing.T, pool *store.Pool, userID, approvedBy uuid.UUID, issued *uuid.UUID, expiresAt time.Time) []byte {
	t.Helper()
	var digest []byte
	if err := pool.QueryRow(ctx, `INSERT INTO native_authorization_codes
		(code_digest, user_id, approved_by, purpose, platform, code_challenge, redirect_uri, auth_epoch,
		 reauthenticated_at, created_at, expires_at, consumed_at, issued_session_id)
		VALUES (sha256(uuid_send(gen_random_uuid())), $1, $2, 'sign_in', 'ios', repeat('A', 43), 'https://aboutme.example/oauth/native/callback', 0,
		 $4::timestamptz - interval '60 seconds', $4::timestamptz - interval '60 seconds', $4,
		 CASE WHEN $3::uuid IS NOT NULL THEN $4::timestamptz END, $3)
		RETURNING code_digest`, userID, approvedBy, issued, expiresAt).Scan(&digest); err != nil {
		t.Fatalf("insert native code: %v", err)
	}
	return digest
}

func nativeCodeExists(ctx context.Context, t *testing.T, pool *store.Pool, digest []byte) bool {
	t.Helper()
	var exists bool
	if err := pool.QueryRow(ctx, `SELECT EXISTS (SELECT 1 FROM native_authorization_codes WHERE code_digest = $1)`, digest).Scan(&exists); err != nil {
		t.Fatal(err)
	}
	return exists
}

func TestRetainDeletesNativeCodesADayAfterTheyExpire(t *testing.T) {
	ctx, pool := newRetentionPool(t)
	worker := newSessionWorker(t, pool)
	userID := createRetentionUser(ctx, t, store.New(pool))
	t.Cleanup(func() { cleanupUsers(ctx, t, pool, userID) })
	browser := insertSessionChain(ctx, t, pool, userID, retentionNow.Add(24*time.Hour), 1)[0]
	native := testutil.InsertNativeSession(ctx, t, pool, userID, retentionNow.Add(-48*time.Hour), 1)
	unused := insertNativeCode(ctx, t, pool, userID, browser, nil, retentionNow.Add(-24*time.Hour-time.Microsecond))
	used := insertNativeCode(ctx, t, pool, userID, browser, &native, retentionNow.Add(-48*time.Hour))
	recent := insertNativeCode(ctx, t, pool, userID, browser, &native, retentionNow.Add(-24*time.Hour))

	if result := retainWithin(ctx, t, worker); result.NativeAuthorizationCodesDeleted != 2 {
		t.Errorf("deleted %d codes, want 2", result.NativeAuthorizationCodesDeleted)
	}
	for name, tc := range map[string]struct {
		digest []byte
		want   bool
	}{"unused": {unused, false}, "used": {used, false}, "recent": {recent, true}} {
		if got := nativeCodeExists(ctx, t, pool, tc.digest); got != tc.want {
			t.Errorf("%s code exists = %t, want %t", name, got, tc.want)
		}
	}
	assertRowExists(ctx, t, pool, "sessions", browser, true)
	assertRowExists(ctx, t, pool, "sessions", native, true)
}

func TestRetainSkipsSessionsWhoseNativeCodeIsHeld(t *testing.T) {
	ctx, pool := newRetentionPool(t)
	worker := newSessionWorker(t, pool)
	userID := createRetentionUser(ctx, t, store.New(pool))
	t.Cleanup(func() { cleanupUsers(ctx, t, pool, userID) })
	expiry := sessionCutoff.Add(-24 * time.Hour)
	signedIn := expiry.Add(-absoluteTimeout)
	approver := insertSessionChain(ctx, t, pool, userID, expiry, 1)[0]
	issued := testutil.InsertNativeSession(ctx, t, pool, userID, signedIn, 0)
	code := insertNativeCode(ctx, t, pool, userID, approver, &issued, signedIn)
	free := insertSessionChain(ctx, t, pool, userID, expiry, 1)[0]
	replay, err := pool.Begin(ctx)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { rollbackTestTx(ctx, t, replay) })
	if _, err = store.New(pool).WithTx(replay).GetNativeAuthorizationCodeForUpdate(ctx, code); err != nil {
		t.Fatal(err)
	}

	if result := retainWithin(ctx, t, worker); result.ExpiredSessionsDeleted != 1 {
		t.Errorf("deleted %d sessions, want the one without a held code", result.ExpiredSessionsDeleted)
	}
	for id, want := range map[uuid.UUID]bool{approver: true, issued: true, free: false} {
		assertRowExists(ctx, t, pool, "sessions", id, want)
	}
	if err = store.New(pool).WithTx(replay).RevokeSession(ctx, store.RevokeSessionParams{ID: issued, RevokedAt: &retentionNow}); err != nil {
		t.Fatalf("the code's holder cannot reach the session it issued: %v", err)
	}
	if err = replay.Commit(ctx); err != nil {
		t.Fatal(err)
	}
	if result := retainWithin(ctx, t, worker); result.ExpiredSessionsDeleted != 2 || nativeCodeExists(ctx, t, pool, code) {
		t.Errorf("the next run deleted %d sessions, want 2 and no code", result.ExpiredSessionsDeleted)
	}
}

func TestRetainDeletesExpiredSignInStateWithoutASession(t *testing.T) {
	ctx, pool := newRetentionPool(t)
	worker := newSessionWorker(t, pool)
	q := store.New(pool)
	userID, enrolling := createRetentionUser(ctx, t, q), createRetentionUser(ctx, t, q)
	t.Cleanup(func() { cleanupUsers(ctx, t, pool, userID, enrolling) })
	live := retentionNow.Add(24 * time.Hour)
	expired, kept := retentionNow.Add(-time.Hour), retentionNow.Add(-time.Minute)
	session, enrollingSession := insertSessionChain(ctx, t, pool, userID, live, 1)[0], insertSessionChain(ctx, t, pool, enrolling, live, 1)[0]
	oldLogin, newLogin := insertPendingLogin(ctx, t, pool, userID, expired), insertPendingLogin(ctx, t, pool, userID, kept)
	heldLogin := insertPendingLogin(ctx, t, pool, userID, expired)
	oldAssertion := insertCeremony(ctx, t, pool, userID, nil, &oldLogin, expired)
	heldAssertion := insertCeremony(ctx, t, pool, userID, nil, &heldLogin, expired)
	oldRegistration := insertCeremony(ctx, t, pool, userID, &session, nil, expired)
	newRegistration := insertCeremony(ctx, t, pool, userID, &session, nil, kept)
	oldEnrollment := insertTOTPEnrollment(ctx, t, pool, userID, session, expired)
	newEnrollment := insertTOTPEnrollment(ctx, t, pool, enrolling, enrollingSession, kept)
	lockRows(ctx, t, pool, lockedRow{"webauthn_ceremonies", heldAssertion})

	result := retainWithin(ctx, t, worker)
	if result.WebAuthnCeremoniesDeleted != 2 || result.PendingAuthenticationsDeleted != 1 || result.TOTPEnrollmentsDeleted != 1 {
		t.Errorf("deleted %d ceremonies, %d pending sign-ins and %d enrollments, want 2, 1 and 1",
			result.WebAuthnCeremoniesDeleted, result.PendingAuthenticationsDeleted, result.TOTPEnrollmentsDeleted)
	}
	for _, row := range []struct {
		table string
		id    uuid.UUID
		want  bool
	}{
		{"pending_authentications", oldLogin, false}, {"pending_authentications", newLogin, true}, {"pending_authentications", heldLogin, true},
		{"webauthn_ceremonies", oldAssertion, false}, {"webauthn_ceremonies", heldAssertion, true},
		{"webauthn_ceremonies", oldRegistration, false}, {"webauthn_ceremonies", newRegistration, true},
		{"totp_enrollments", oldEnrollment, false}, {"totp_enrollments", newEnrollment, true},
	} {
		assertRowExists(ctx, t, pool, row.table, row.id, row.want)
	}
}

func insertPendingLogin(ctx context.Context, t *testing.T, pool *store.Pool, userID uuid.UUID, createdAt time.Time) uuid.UUID {
	t.Helper()
	var id uuid.UUID
	if err := pool.QueryRow(ctx, `INSERT INTO pending_authentications
		(token_digest, csrf_secret, user_id, purpose, auth_epoch, primary_verified_at, return_path, created_at, expires_at)
		VALUES (sha256(uuid_send(gen_random_uuid())), sha256(uuid_send(gen_random_uuid())), $1, 'login', 0, $2, '/', $2, $2::timestamptz + interval '5 minutes')
		RETURNING id`, userID, createdAt).Scan(&id); err != nil {
		t.Fatalf("insert pending login: %v", err)
	}
	return id
}

func TestDeleteEndedNativeTokensPassesEverySessionOnce(t *testing.T) {
	signedIn := retentionNow.Add(-91 * 24 * time.Hour)
	for name, tc := range map[string]struct {
		limits nativeTokenLimits
		pairs  []int
		total  int64
		pages  int64
	}{
		"a page that ends inside a session": {nativeTokenLimits{pairs: 4, sessions: 2, run: 100}, []int{5, 5, 5}, 15, 4},
		"batches without a pair":            {nativeTokenLimits{pairs: 4, sessions: 2, run: 100}, []int{0, 0, 0, 0, 0, 3}, 3, 1},
		"exactly one page":                  {nativeTokenLimits{pairs: 4, sessions: 2, run: 100}, []int{2, 2}, 4, 1},
		"the run cap":                       {nativeTokenLimits{pairs: 4, sessions: 2, run: 8}, []int{5, 5, 5}, 8, 2},
	} {
		t.Run(name, func(t *testing.T) {
			ctx, pool := newRetentionPool(t)
			q := store.New(pool)
			userID := createRetentionUser(ctx, t, q)
			t.Cleanup(func() { cleanupUsers(ctx, t, pool, userID) })
			for i, pairs := range tc.pairs {
				testutil.InsertNativeSession(ctx, t, pool, userID, signedIn.Add(time.Duration(i/2)*time.Minute), pairs)
			}
			total, pages, err := deleteEndedNativeTokens(ctx, q, retentionNow, 0, tc.limits)
			if err != nil || total != tc.total || pages != tc.pages {
				t.Fatalf("deleted %d pairs in %d pages, %v, want %d in %d", total, pages, err, tc.total, tc.pages)
			}
		})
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
