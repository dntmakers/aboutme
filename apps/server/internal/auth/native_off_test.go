package auth_test

import (
	"context"
	"errors"
	"net/http"
	"testing"
	"time"

	"github.com/jackc/pgx/v5"

	"danny.vn/aboutme/apps/server/internal/config"
	"danny.vn/aboutme/apps/server/internal/store"
	"danny.vn/aboutme/apps/server/internal/testutil"
)

func newIsolatedNativeEnv(t *testing.T) *nativeEnv {
	t.Helper()
	dsn, _ := testutil.NewMigratedTestDatabase(t)
	pool, err := store.NewPool(t.Context(), dsn)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { pool.Close(context.Background()) })
	return newNativeEnvWith(t, pool, testutil.NewClock(time.Now().UTC().Truncate(time.Microsecond)), nil)
}

func TestEndNativeSessions_SignsEveryAppOutForGood(t *testing.T) {
	e := newIsolatedNativeEnv(t)
	account := e.newAccount(t)
	first, second, other := e.signInApp(t, account), e.signInApp(t, account), e.signInApp(t, e.newAccount(t))

	off := newNativeEnvWith(t, e.pool, e.clk, func(cfg *config.NativeAppConfig) { cfg.Enabled = false })
	ended, err := off.sessions.EndNativeSessions(t.Context())
	if err != nil || ended != 3 {
		t.Fatalf("EndNativeSessions() = %d, %v, want 3", ended, err)
	}
	if again, repeatErr := off.sessions.EndNativeSessions(t.Context()); repeatErr != nil || again != 0 {
		t.Fatalf("a second run ended %d sessions, %v", again, repeatErr)
	}

	for _, pair := range []nativePair{first, second, other} {
		e.requireNoAccess(t, pair.AccessToken)
		requireNativeError(t, e.refresh(t, pair.RefreshToken), http.StatusUnauthorized, "native_session_ended")
	}
	if browser, readErr := e.q.GetSessionByID(t.Context(), account.sess.ID); readErr != nil || browser.RevokedAt != nil {
		t.Fatalf("turning native access off touched a browser session: %+v, %v", browser.RevokedAt, readErr)
	}
}

func TestEndNativeSessions_WaitsForAHeldSession(t *testing.T) {
	e := newIsolatedNativeEnv(t)
	pair := e.signInApp(t, e.newAccount(t))
	tx, err := e.pool.Begin(t.Context())
	if err != nil {
		t.Fatal(err)
	}
	defer func() {
		if rollbackErr := tx.Rollback(context.WithoutCancel(t.Context())); rollbackErr != nil && !errors.Is(rollbackErr, pgx.ErrTxClosed) {
			t.Error(rollbackErr)
		}
	}()
	if _, err = e.q.WithTx(tx).GetSessionByIDForUpdate(t.Context(), pair.SessionID); err != nil {
		t.Fatal(err)
	}
	done := make(chan error, 1)
	go func() {
		_, endErr := e.sessions.EndNativeSessions(t.Context())
		done <- endErr
	}()
	select {
	case err = <-done:
		t.Fatalf("EndNativeSessions() returned %v while a session was held", err)
	case <-time.After(300 * time.Millisecond):
	}
	if err = tx.Commit(t.Context()); err != nil {
		t.Fatal(err)
	}
	if err = <-done; err != nil {
		t.Fatal(err)
	}
	e.requireSessionEnded(t, pair)
}
