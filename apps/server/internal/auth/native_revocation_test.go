package auth_test

import (
	"net/http"
	"testing"

	"danny.vn/aboutme/apps/server/internal/auth"
)

type nativeRevocationFixture struct {
	account nativeAccount
	pair    nativePair
	flow    nativeFlow
	code    string
}

func (e *nativeEnv) newRevocationFixture(t *testing.T, account nativeAccount) nativeRevocationFixture {
	t.Helper()
	pair := e.signInApp(t, account)
	e.requireAccess(t, pair.AccessToken)
	flow := newNativeFlow(t, "sign_in")
	return nativeRevocationFixture{account: account, pair: pair, flow: flow, code: e.approve(t, account, flow)}
}

func (e *nativeEnv) requireEverythingEnded(t *testing.T, f nativeRevocationFixture) {
	t.Helper()
	e.requireSessionEnded(t, f.pair)
	requireNativeError(t, e.do(t, nativePost(auth.NativeTokenPath, f.flow.attempt(f.code))), http.StatusBadRequest, "native_code_invalid")
	if n := e.count(t, `SELECT count(*) FROM sessions WHERE user_id = $1 AND client = 'native' AND revoked_at IS NULL`, f.account.userID); n != 0 {
		t.Fatalf("live native sessions = %d, want 0", n)
	}
}

func TestNativeRevocation_LogOutEverywhere(t *testing.T) {
	e := newNativeEnv(t)
	for name, caller := range map[string]func(nativeRevocationFixture) nativeCall{
		"from the browser": func(f nativeRevocationFixture) nativeCall {
			return nativeCall{cookie: f.account.cookie, csrf: csrfTokenFor(f.account.sess), origin: testPublicOrigin}
		},
		"from the app": func(f nativeRevocationFixture) nativeCall {
			return nativeCall{header: nativeBearer(f.pair.AccessToken)}
		},
	} {
		t.Run(name, func(t *testing.T) {
			f := e.newRevocationFixture(t, e.newAccount(t))
			call := caller(f)
			call.method, call.path = http.MethodDelete, auth.SessionsPath
			if rec := e.do(t, call); rec.Code != http.StatusNoContent {
				t.Fatalf("log out everywhere = %d (%s)", rec.Code, rec.Body)
			}
			e.requireEverythingEnded(t, f)
		})
	}
}

func TestNativeRevocation_OneDeviceFromTheBrowser(t *testing.T) {
	e := newNativeEnv(t)
	account := e.newAccount(t)
	ended, kept := e.signInApp(t, account), e.signInApp(t, account)
	rec := e.do(t, nativeCall{
		method: http.MethodDelete, path: auth.SessionsPath + "/" + ended.SessionID.String(),
		cookie: account.cookie, csrf: csrfTokenFor(account.sess), origin: testPublicOrigin,
	})
	if rec.Code != http.StatusNoContent {
		t.Fatalf("DELETE a native session = %d (%s)", rec.Code, rec.Body)
	}
	e.requireSessionEnded(t, ended)
	e.requireAccess(t, kept.AccessToken)
}

func TestNativeRevocation_AnotherAccountsSessionIsOutOfReach(t *testing.T) {
	e := newNativeEnv(t)
	victim, caller := e.signInApp(t, e.newAccount(t)), e.signInApp(t, e.newAccount(t))
	rec := e.do(t, nativeCall{
		method: http.MethodDelete, path: auth.SessionsPath + "/" + victim.SessionID.String(), header: nativeBearer(caller.AccessToken),
	})
	if rec.Code != http.StatusNotFound {
		t.Fatalf("DELETE another account's session = %d, want 404", rec.Code)
	}
	e.requireAccess(t, victim.AccessToken)
}

func TestNativeRevocation_PasswordReset(t *testing.T) {
	passwords := newPasswordEnv(t)
	e := newNativeEnvWith(t, passwords.pool, passwords.clk, nil)
	account := e.newAccount(t)
	passwords.setPassword(t, account.userID, testPassword)
	f := e.newRevocationFixture(t, account)
	token := passwords.createResetToken(t, f.account.userID)
	if err := passwords.svc.ResetForTest(t.Context(), token.Raw, "a fresh password 123", "203.0.113.90"); err != nil {
		t.Fatalf("reset: %v", err)
	}
	e.requireEverythingEnded(t, f)
}

func TestNativeRevocation_PasswordChange(t *testing.T) {
	passwords := newPasswordEnv(t)
	e := newNativeEnvWith(t, passwords.pool, passwords.clk, nil)
	account := e.newAccount(t)
	passwords.setPassword(t, account.userID, testPassword)
	f := e.newRevocationFixture(t, account)
	if _, err := passwords.svc.ChangeForTest(t.Context(), account.sess, "another brand new password", "203.0.113.91"); err != nil {
		t.Fatalf("change: %v", err)
	}
	e.requireEverythingEnded(t, f)
}

func TestNativeRevocation_FactorChange(t *testing.T) {
	e := newNativeEnv(t)
	f := e.newRevocationFixture(t, e.newAccount(t))
	proof := e.clk.Now()
	if _, err := advanceEpochAndReplace(t.Context(), e.pool, e.q, e.sessions, f.account.userID, f.account.sess.ID, &proof, proof); err != nil {
		t.Fatalf("replace after a factor change: %v", err)
	}
	e.requireEverythingEnded(t, f)
}

func TestNativeRevocation_AccountRowDeletionLeavesNoCredential(t *testing.T) {
	e := newNativeEnv(t)
	f := e.newRevocationFixture(t, e.newAccount(t))
	e.exec(t, `DELETE FROM users WHERE id = $1`, f.account.userID)
	e.requireEverythingEnded(t, f)
	if n := e.count(t, `SELECT (SELECT count(*) FROM native_session_tokens WHERE session_id = $1)
		+ (SELECT count(*) FROM native_authorization_codes WHERE user_id = $2)`, f.pair.SessionID, f.account.userID); n != 0 {
		t.Fatalf("%d native rows outlived the account", n)
	}
}

func TestNativeRevocation_BrowserSignOutCancelsItsPendingCode(t *testing.T) {
	e := newNativeEnv(t)
	f := e.newRevocationFixture(t, e.newAccount(t))
	rec := e.do(t, nativeCall{
		method: http.MethodPost, path: auth.LogoutPath, cookie: f.account.cookie, csrf: csrfTokenFor(f.account.sess), origin: testPublicOrigin,
	})
	if rec.Code != http.StatusNoContent {
		t.Fatalf("browser sign out = %d", rec.Code)
	}
	requireNativeError(t, e.do(t, nativePost(auth.NativeTokenPath, f.flow.attempt(f.code))), http.StatusBadRequest, "native_code_invalid")
	e.requireAccess(t, f.pair.AccessToken)
}

func TestNativeRevocation_ReuseAndReplayTellTheSessionEndListener(t *testing.T) {
	e := newNativeEnv(t)
	endings := &endedAccounts{}
	e.sessions.SetEndListener(endings)
	reused := e.newAccount(t)
	first := e.signInApp(t, reused)
	e.requireAccess(t, e.mustRefresh(t, first.RefreshToken).AccessToken)
	e.requireRefusedRefresh(t, first.RefreshToken)
	endings.requireExactly(t, reused.userID)

	replayed := e.newAccount(t)
	flow := newNativeFlow(t, "sign_in")
	attempt := nativePost(auth.NativeTokenPath, flow.attempt(e.approve(t, replayed, flow)))
	decodeNative[nativePair](t, e.do(t, attempt), http.StatusOK)
	requireNativeError(t, e.do(t, attempt), http.StatusBadRequest, "native_code_invalid")
	endings.requireExactly(t, reused.userID, replayed.userID)
}
