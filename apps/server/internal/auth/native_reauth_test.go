package auth_test

import (
	"net/http"
	"testing"
	"time"

	"danny.vn/aboutme/apps/server/internal/auth"
	"danny.vn/aboutme/apps/server/internal/store"
)

func nativeReauth(token string, body any) nativeCall {
	call := nativePost(auth.NativeReauthPath, body)
	if token != "" {
		call.header = nativeBearer(token)
	}
	return call
}

func (e *nativeEnv) sessionRow(t *testing.T, pair nativePair) store.Session {
	t.Helper()
	row, err := e.q.GetSessionByID(t.Context(), pair.SessionID)
	if err != nil {
		t.Fatal(err)
	}
	return row
}

func TestNativeReauth_CopiesTheBrowserProofs(t *testing.T) {
	e := newNativeEnv(t)
	account := e.newAccount(t)
	pair := e.signInApp(t, account)
	e.clk.Advance(20 * time.Minute)
	pair = e.mustRefresh(t, pair.RefreshToken)
	stale := nativeCall{method: http.MethodDelete, path: auth.SessionsPath, header: nativeBearer(pair.AccessToken)}
	requireNativeError(t, e.do(t, stale), http.StatusForbidden, "reauth_required")

	fresh := e.signIn(t, account.userID)
	proof := e.clk.Now().Add(-time.Minute)
	setFactorProofForTest(t, fresh.sess.ID, &proof)
	flow := newNativeFlow(t, "reauth")
	code := e.approve(t, fresh, flow)
	rec := e.do(t, nativeReauth(pair.AccessToken, flow.attempt(code)))
	if rec.Code != http.StatusNoContent || rec.Body.Len() != 0 || len(rec.Header().Values("Set-Cookie")) != 0 {
		t.Fatalf("reauth = %d %q", rec.Code, rec.Body)
	}
	row := e.sessionRow(t, pair)
	if !row.ReauthenticatedAt.Equal(fresh.sess.ReauthenticatedAt) || row.SecondFactorVerifiedAt == nil || !row.SecondFactorVerifiedAt.Equal(proof) {
		t.Fatalf("proofs = %v %v, want the browser session's", row.ReauthenticatedAt, row.SecondFactorVerifiedAt)
	}
	e.requireAccess(t, pair.AccessToken)
	if n := e.count(t, `SELECT count(*) FROM sessions WHERE user_id = $1 AND client = 'native'`, account.userID); n != 1 {
		t.Fatalf("native sessions = %d, want no new one", n)
	}

	requireNativeError(t, e.do(t, nativeReauth(pair.AccessToken, flow.attempt(code))), http.StatusBadRequest, "native_code_invalid")
	e.requireAccess(t, pair.AccessToken)
}

func TestNativeReauth_RefusesACodeThatIsNotForThisSession(t *testing.T) {
	e := newNativeEnv(t)
	account, other := e.newAccount(t), e.newAccount(t)
	pair := e.signInApp(t, account)
	e.clk.Advance(5 * time.Minute)
	before := e.sessionRow(t, pair)
	for name, prepare := range map[string]func() map[string]string{
		"another account": func() map[string]string {
			flow := newNativeFlow(t, "reauth")
			return flow.attempt(e.approve(t, other, flow))
		},
		"sign-in purpose": func() map[string]string {
			flow := newNativeFlow(t, "sign_in")
			return flow.attempt(e.approve(t, account, flow))
		},
		"wrong verifier": func() map[string]string {
			flow := newNativeFlow(t, "reauth")
			body := flow.attempt(e.approve(t, account, flow))
			body["codeVerifier"] = nativeRandomText(t)
			return body
		},
		"unknown code": func() map[string]string {
			return newNativeFlow(t, "reauth").attempt("amnc_" + nativeRandomText(t))
		},
	} {
		t.Run(name, func(t *testing.T) {
			requireNativeError(t, e.do(t, nativeReauth(pair.AccessToken, prepare())), http.StatusBadRequest, "native_code_invalid")
			after := e.sessionRow(t, pair)
			if !after.ReauthenticatedAt.Equal(before.ReauthenticatedAt) || after.SecondFactorVerifiedAt != nil {
				t.Fatal("a refused code changed the session's proofs")
			}
		})
	}
}

func TestNativeReauth_NeedsALiveNativeToken(t *testing.T) {
	e := newNativeEnv(t)
	account := e.newAccount(t)
	pair := e.signInApp(t, account)
	flow := newNativeFlow(t, "reauth")
	body := flow.attempt(e.approve(t, account, flow))
	cookie := nativeReauth("", body)
	cookie.cookie, cookie.csrf, cookie.origin = account.cookie, csrfTokenFor(account.sess), testPublicOrigin
	both := nativeReauth(pair.AccessToken, body)
	both.cookie = account.cookie
	for name, call := range map[string]nativeCall{
		"nothing": nativeReauth("", body), "cookie": cookie, "both": both, "refresh token": nativeReauth(pair.RefreshToken, body),
	} {
		t.Run(name, func(t *testing.T) {
			requireNativeError(t, e.do(t, call), http.StatusUnauthorized, "session_required")
		})
	}
	if rec := e.do(t, nativeReauth(pair.AccessToken, body)); rec.Code != http.StatusNoContent {
		t.Fatalf("the refused calls spent the code: %d (%s)", rec.Code, rec.Body)
	}
}
