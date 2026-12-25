package auth_test

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/jackc/pgx/v5"

	"danny.vn/aboutme/apps/server/internal/store"
)

func (e *nativeEnv) holdPair(t *testing.T, pair nativePair, change func(q *store.Queries, tokens store.NativeSessionToken) error) (tx pgx.Tx, holderPID int32) {
	t.Helper()
	tx, err := e.pool.Begin(t.Context())
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		if rollbackErr := tx.Rollback(context.Background()); rollbackErr != nil && !errors.Is(rollbackErr, pgx.ErrTxClosed) {
			t.Errorf("rollback holder: %v", rollbackErr)
		}
	})
	if err = tx.QueryRow(t.Context(), `SELECT pg_backend_pid()`).Scan(&holderPID); err != nil {
		t.Fatal(err)
	}
	q := e.q.WithTx(tx)
	tokens, err := q.GetNativeSessionTokensForUpdate(t.Context(), store.GetNativeSessionTokensForUpdateParams{
		RefreshDigest: sessionTokenHash(pair.RefreshToken), SessionID: pair.SessionID,
	})
	if err != nil {
		t.Fatal(err)
	}
	if err = change(q, tokens); err != nil {
		t.Fatal(err)
	}
	return tx, holderPID
}

func (e *nativeEnv) finishAfter(t *testing.T, tx pgx.Tx, holderPID int32, request func() *httptest.ResponseRecorder, whileBlocked ...func()) *httptest.ResponseRecorder {
	t.Helper()
	done := make(chan *httptest.ResponseRecorder, 1)
	go func() { done <- request() }()
	waitBlockedBy(t, holderPID)
	for _, step := range whileBlocked {
		step()
	}
	if err := tx.Commit(t.Context()); err != nil {
		t.Fatal(err)
	}
	select {
	case rec := <-done:
		return rec
	case <-time.After(raceWait):
		t.Fatal("the waiting request did not finish")
		return nil
	}
}

func TestNativeRace_AFirstUseThatCommitsFirstMakesTheRepeatReuse(t *testing.T) {
	e := newNativeEnv(t)
	first := e.signInApp(t, e.newAccount(t))
	successor := e.mustRefresh(t, first.RefreshToken)
	tx, holder := e.holdPair(t, successor, func(q *store.Queries, tokens store.NativeSessionToken) error {
		_, err := q.MarkNativeSessionTokensUsed(t.Context(), store.MarkNativeSessionTokensUsedParams{ID: tokens.ID, UsedAt: e.clk.Now()})
		return err
	})
	rec := e.finishAfter(t, tx, holder, func() *httptest.ResponseRecorder { return e.refresh(t, first.RefreshToken) })
	requireNativeError(t, rec, http.StatusUnauthorized, "native_session_ended")
	e.requireSessionEnded(t, successor)
}

func TestNativeRace_ARepeatThatCommitsFirstRefusesTheFirstUse(t *testing.T) {
	e := newNativeEnv(t)
	first := e.signInApp(t, e.newAccount(t))
	successor := e.mustRefresh(t, first.RefreshToken)
	tx, holder := e.holdPair(t, successor, func(q *store.Queries, tokens store.NativeSessionToken) error {
		return q.RetireNativeSessionTokens(t.Context(), store.RetireNativeSessionTokensParams{ID: tokens.ID, Now: e.clk.Now()})
	})
	rec := e.finishAfter(t, tx, holder, func() *httptest.ResponseRecorder { return e.me(t, successor.AccessToken) })
	requireNativeError(t, rec, http.StatusUnauthorized, "session_required")
	e.requireLiveNativeSession(t, first.SessionID)
}

func TestNativeRace_AReuseThatOutlivesItsSessionEndsNothing(t *testing.T) {
	e := newNativeEnv(t)
	endings := &endedAccounts{}
	e.sessions.SetEndListener(endings)
	first := e.signInApp(t, e.newAccount(t))
	successor := e.mustRefresh(t, first.RefreshToken)
	tx, holder := e.holdPair(t, successor, func(q *store.Queries, tokens store.NativeSessionToken) error {
		if _, err := q.MarkNativeSessionTokensUsed(t.Context(), store.MarkNativeSessionTokensUsedParams{ID: tokens.ID, UsedAt: e.clk.Now()}); err != nil {
			return err
		}
		return nil
	})
	rec := e.finishAfter(t, tx, holder, func() *httptest.ResponseRecorder { return e.refresh(t, first.RefreshToken) }, func() { e.clk.Advance(91 * 24 * time.Hour) })
	requireNativeError(t, rec, http.StatusUnauthorized, "native_session_ended")
	if rowRevokedAt(t, first.SessionID) != nil {
		t.Fatal("a refresh that waited past the session's end revoked it")
	}
	endings.requireExactly(t)
}
