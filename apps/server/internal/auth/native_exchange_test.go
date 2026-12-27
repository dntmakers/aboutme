package auth_test

import (
	"net/http"
	"net/http/httptest"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/google/uuid"

	"danny.vn/aboutme/apps/server/internal/auth"
	"danny.vn/aboutme/apps/server/internal/store"
)

func (e *nativeEnv) exchange(t *testing.T, body any) *httptest.ResponseRecorder {
	t.Helper()
	return e.do(t, nativePost(auth.NativeTokenPath, body))
}

func TestNativeExchange_StartsAnOwnerSession(t *testing.T) {
	e := newNativeEnv(t)
	account := e.newAccount(t)
	proof := e.clk.Now().Add(-5 * time.Minute)
	setFactorProofForTest(t, account.sess.ID, &proof)
	flow := newNativeFlow(t, "sign_in")
	code := e.approve(t, account, flow)
	rec := e.exchange(t, flow.attempt(code))
	pair := decodeNative[nativePair](t, rec, http.StatusOK)

	now := e.clk.Now()
	if !strings.HasPrefix(pair.AccessToken, "amna_") || !strings.HasPrefix(pair.RefreshToken, "amnr_") ||
		pair.UserID != account.userID || !pair.AccessExpiresAt.Equal(now.Add(15*time.Minute)) ||
		!pair.SessionExpiresAt.Equal(now.Add(90*24*time.Hour)) {
		t.Fatalf("tokens = %+v", pair)
	}
	if len(rec.Header().Values("Set-Cookie")) != 0 {
		t.Fatalf("exchange set a cookie: %v", rec.Header().Values("Set-Cookie"))
	}
	row, err := e.q.GetSessionByID(t.Context(), pair.SessionID)
	if err != nil {
		t.Fatal(err)
	}
	if row.Client != "native" || row.TokenHash != nil || row.UA == nil || *row.UA != nativeTestUserAgent ||
		!row.ReauthenticatedAt.Equal(account.sess.ReauthenticatedAt) ||
		row.SecondFactorVerifiedAt == nil || !row.SecondFactorVerifiedAt.Equal(proof) {
		t.Fatalf("native session row = %+v, want no cookie token and the approving session's proofs", row)
	}
	e.requireAccess(t, pair.AccessToken)
}

func TestNativeExchange_IgnoresAndSetsNoCookie(t *testing.T) {
	e := newNativeEnv(t)
	owner, other := e.newAccount(t), e.newAccount(t)
	flow := newNativeFlow(t, "sign_in")
	call := nativePost(auth.NativeTokenPath, flow.attempt(e.approve(t, owner, flow)))
	call.cookie = other.cookie
	pair := decodeNative[nativePair](t, e.do(t, call), http.StatusOK)
	if pair.UserID != owner.userID {
		t.Fatal("the exchange used the cookie's account")
	}
}

func TestNativeExchange_EveryWrongBindingFailsAndSpendsTheCode(t *testing.T) {
	e := newNativeEnv(t)
	for name, mutate := range map[string]func(map[string]string){
		"client":   func(b map[string]string) { b["clientId"] = "vn.aboutme.app.dev" },
		"redirect": func(b map[string]string) { b["redirectUri"] = nativeTestDevRedirect },
		"verifier": func(b map[string]string) { b["codeVerifier"] = nativeRandomText(t) },
	} {
		t.Run(name, func(t *testing.T) {
			account := e.newAccount(t)
			flow := newNativeFlow(t, "sign_in")
			code := e.approve(t, account, flow)
			body := flow.attempt(code)
			mutate(body)
			requireNativeError(t, e.exchange(t, body), http.StatusBadRequest, "native_code_invalid")
			requireNativeError(t, e.exchange(t, flow.attempt(code)), http.StatusBadRequest, "native_code_invalid")
			if n := e.count(t, `SELECT count(*) FROM sessions WHERE user_id = $1 AND client = 'native'`, account.userID); n != 0 {
				t.Fatalf("a failed exchange issued %d sessions", n)
			}
		})
	}
	t.Run("purpose", func(t *testing.T) {
		account := e.newAccount(t)
		flow := newNativeFlow(t, "reauth")
		requireNativeError(t, e.exchange(t, flow.attempt(e.approve(t, account, flow))), http.StatusBadRequest, "native_code_invalid")
	})
}

func TestNativeExchange_UnknownAndMalformedCodesLookTheSame(t *testing.T) {
	e := newNativeEnv(t)
	flow := newNativeFlow(t, "sign_in")
	var first string
	for name, code := range map[string]string{
		"unknown": "amnc_" + nativeRandomText(t), "short": "amnc_x", "access token": "amna_" + nativeRandomText(t), "assistant code": nativeRandomText(t),
	} {
		rec := e.exchange(t, flow.attempt(code))
		requireNativeError(t, rec, http.StatusBadRequest, "native_code_invalid")
		if first == "" {
			first = rec.Body.String()
		}
		if rec.Body.String() != first {
			t.Errorf("%s: body %q differs from %q", name, rec.Body, first)
		}
	}
}

func TestNativeExchange_CodeExpiresAfterSixtySeconds(t *testing.T) {
	e := newNativeEnv(t)
	account := e.newAccount(t)
	flow := newNativeFlow(t, "sign_in")
	code := e.approve(t, account, flow)
	e.clk.Advance(60*time.Second - time.Microsecond)
	decodeNative[nativePair](t, e.exchange(t, flow.attempt(code)), http.StatusOK)

	flow = newNativeFlow(t, "sign_in")
	code = e.approve(t, account, flow)
	e.clk.Advance(60 * time.Second)
	requireNativeError(t, e.exchange(t, flow.attempt(code)), http.StatusBadRequest, "native_code_invalid")
}

func TestNativeExchange_SecondUseEndsTheIssuedSession(t *testing.T) {
	e := newNativeEnv(t)
	account := e.newAccount(t)
	flow := newNativeFlow(t, "sign_in")
	code := e.approve(t, account, flow)
	pair := decodeNative[nativePair](t, e.exchange(t, flow.attempt(code)), http.StatusOK)
	e.requireAccess(t, pair.AccessToken)
	replay := flow.attempt(code)
	replay["codeVerifier"] = nativeRandomText(t)
	requireNativeError(t, e.exchange(t, replay), http.StatusBadRequest, "native_code_invalid")
	e.requireSessionEnded(t, pair)
	if rowRevokedAt(t, account.sess.ID) != nil {
		t.Fatal("the replay ended the browser session")
	}
}

func TestNativeExchange_ReplayAfterTheSessionEndedEndsNothing(t *testing.T) {
	for name, end := range map[string]func(*testing.T, *nativeEnv, nativePair){
		"revoked": func(t *testing.T, e *nativeEnv, pair nativePair) {
			e.exec(t, `UPDATE sessions SET revoked_at = $2 WHERE id = $1`, pair.SessionID, e.clk.Now())
		},
		"idle": func(_ *testing.T, e *nativeEnv, _ nativePair) { e.clk.Advance(31 * 24 * time.Hour) },
		"past its end": func(t *testing.T, e *nativeEnv, pair nativePair) {
			e.exec(t, `UPDATE sessions SET absolute_expires_at = $2 WHERE id = $1`, pair.SessionID, e.clk.Now())
		},
		"epoch change": func(t *testing.T, e *nativeEnv, pair nativePair) {
			e.exec(t, `UPDATE users SET auth_epoch = auth_epoch + 1 WHERE id = $1`, pair.UserID)
		},
	} {
		t.Run(name, func(t *testing.T) {
			e := newNativeEnv(t)
			endings := &endedAccounts{}
			e.sessions.SetEndListener(endings)
			flow := newNativeFlow(t, "sign_in")
			attempt := flow.attempt(e.approve(t, e.newAccount(t), flow))
			pair := decodeNative[nativePair](t, e.exchange(t, attempt), http.StatusOK)
			end(t, e, pair)
			before := rowRevokedAt(t, pair.SessionID)
			attempt["codeVerifier"] = nativeRandomText(t)
			requireNativeError(t, e.exchange(t, attempt), http.StatusBadRequest, "native_code_invalid")
			endings.requireExactly(t)
			if after := rowRevokedAt(t, pair.SessionID); (before == nil) != (after == nil) || before != nil && !before.Equal(*after) {
				t.Fatalf("revoked_at = %v after the replay, want %v", after, before)
			}
		})
	}
}

func TestNativeExchange_SignInPastTheLimitDoesNotCountASessionEndedElsewhere(t *testing.T) {
	e := newNativeEnv(t)
	account := e.newAccount(t)
	oldest := e.signInApp(t, account)
	for range 9 {
		e.clk.Advance(time.Minute)
		e.signInApp(t, account)
	}
	endings := &endedAccounts{}
	e.sessions.SetEndListener(endings)
	flow := newNativeFlow(t, "sign_in")
	attempt := flow.attempt(e.approve(t, account, flow))
	tx, holder := e.holdPair(t, oldest, func(q *store.Queries, _ store.NativeSessionToken) error {
		now := e.clk.Now()
		return q.RevokeSession(t.Context(), store.RevokeSessionParams{ID: oldest.SessionID, RevokedAt: &now})
	})
	rec := e.finishAfter(t, tx, holder, func() *httptest.ResponseRecorder { return e.exchange(t, attempt) })
	decodeNative[nativePair](t, rec, http.StatusOK)
	endings.requireExactly(t)
}

func TestNativeExchange_ConcurrentUseIssuesOneSession(t *testing.T) {
	e := newNativeEnv(t)
	account := e.newAccount(t)
	flow := newNativeFlow(t, "sign_in")
	code := e.approve(t, account, flow)
	results := make(chan int, 2)
	for range 2 {
		go func() { results <- e.exchange(t, flow.attempt(code)).Code }()
	}
	first, second := <-results, <-results
	if first+second != http.StatusOK+http.StatusBadRequest {
		t.Fatalf("concurrent exchanges = %d and %d, want one 200 and one 400", first, second)
	}
	if n := e.count(t, `SELECT count(*) FROM sessions WHERE user_id = $1 AND client = 'native'`, account.userID); n != 1 {
		t.Fatalf("native sessions = %d, want 1", n)
	}
	if n := e.count(t, `SELECT count(*) FROM sessions WHERE user_id = $1 AND client = 'native' AND revoked_at IS NULL`, account.userID); n != 0 {
		t.Fatalf("live native sessions after a replay = %d, want 0", n)
	}
}

func TestNativeExchange_FailsWhenTheApprovingSessionEndedFirst(t *testing.T) {
	e := newNativeEnv(t)
	for name, end := range map[string]func(nativeAccount){
		"revoked": func(a nativeAccount) {
			rec := e.do(t, nativeCall{method: http.MethodPost, path: auth.LogoutPath, cookie: a.cookie, csrf: csrfTokenFor(a.sess), origin: testPublicOrigin})
			if rec.Code != http.StatusNoContent {
				t.Fatalf("logout = %d", rec.Code)
			}
		},
		"epoch change": func(a nativeAccount) {
			e.exec(t, `UPDATE users SET auth_epoch = auth_epoch + 1 WHERE id = $1`, a.userID)
		},
	} {
		t.Run(name, func(t *testing.T) {
			account := e.newAccount(t)
			flow := newNativeFlow(t, "sign_in")
			code := e.approve(t, account, flow)
			end(account)
			requireNativeError(t, e.exchange(t, flow.attempt(code)), http.StatusBadRequest, "native_code_invalid")
			if n := e.count(t, `SELECT count(*) FROM sessions WHERE user_id = $1 AND client = 'native'`, account.userID); n != 0 {
				t.Fatalf("native sessions = %d, want 0", n)
			}
		})
	}
}

func TestNativeExchange_EleventhSessionEndsTheLeastRecentOne(t *testing.T) {
	e := newNativeEnv(t)
	account := e.newAccount(t)
	pairs := make([]nativePair, 0, 11)
	for range 10 {
		pairs = append(pairs, e.signInApp(t, account))
		e.clk.Advance(time.Minute)
	}
	e.requireAccess(t, pairs[0].AccessToken)
	pairs = append(pairs, e.signInApp(t, account))
	e.requireSessionEnded(t, pairs[1])
	e.requireAccess(t, pairs[0].AccessToken)
	e.requireAccess(t, pairs[10].AccessToken)
	if n := e.count(t, `SELECT count(*) FROM sessions WHERE user_id = $1 AND client = 'native' AND revoked_at IS NULL`, account.userID); n != 10 {
		t.Fatalf("live native sessions = %d, want 10", n)
	}
	if rowRevokedAt(t, account.sess.ID) != nil {
		t.Fatal("the limit ended the browser session")
	}
}

func TestNativeAccess_RecordsTheLastUseToTheMinute(t *testing.T) {
	e := newNativeEnv(t)
	pair := e.signInApp(t, e.newAccount(t))
	issued := e.clk.Now()
	for _, step := range []struct {
		advance time.Duration
		want    time.Time
	}{
		{time.Minute - time.Microsecond, issued},
		{time.Microsecond, issued.Add(time.Minute)},
		{30 * time.Second, issued.Add(time.Minute)},
	} {
		e.clk.Advance(step.advance)
		e.requireAccess(t, pair.AccessToken)
		if got := e.sessionRow(t, pair).LastSeenAt; !got.Equal(step.want) {
			t.Fatalf("last_seen_at = %v after %v, want %v", got, e.clk.Now().Sub(issued), step.want)
		}
	}
}

func TestNativeUnauthenticatedOperations_RefuseMalformedBodies(t *testing.T) {
	e := newNativeEnv(t)
	flow := newNativeFlow(t, "sign_in")
	code := "amnc_" + nativeRandomText(t)
	for path, valid := range map[string]map[string]string{
		auth.NativeTokenPath:   flow.attempt(code),
		auth.NativeRefreshPath: refreshBody("amnr_" + nativeRandomText(t)),
	} {
		text := jsonBody(t, valid)
		for name, body := range map[string]string{
			"empty object": "{}", "not JSON": "x", "unknown field": strings.TrimSuffix(text, "}") + `,"scope":"all"}`,
			"duplicate": strings.TrimSuffix(text, "}") + `,"clientId":"vn.aboutme.app"}`, "trailing value": text + "[]",
			"empty value": strings.Replace(text, auth.NativeClientID, "", 1), "null": strings.Replace(text, `"`+auth.NativeClientID+`"`, "null", 1),
		} {
			t.Run(path+" "+name, func(t *testing.T) {
				requireNativeError(t, e.do(t, nativePost(path, body)), http.StatusBadRequest, "native_request_invalid")
			})
		}
		requireNativeError(t, e.do(t, nativePost(path+"?x=1", valid)), http.StatusBadRequest, "native_request_invalid")
		requireNativeError(t, e.do(t, nativePost(path, strings.Repeat(" ", 4097))), http.StatusRequestEntityTooLarge, "body_too_large")
		form := nativePost(path, text)
		form.header = http.Header{"Content-Type": {"application/x-www-form-urlencoded"}}
		requireNativeError(t, e.do(t, form), http.StatusUnsupportedMediaType, "media_type_unsupported")
		if rec := e.do(t, nativeCall{method: http.MethodGet, path: path}); rec.Code != http.StatusMethodNotAllowed {
			t.Errorf("GET %s = %d, want 405", path, rec.Code)
		}
	}
	wrongClient := refreshBody("amnr_" + nativeRandomText(t))
	wrongClient["clientId"] = uuid.NewString()
	requireNativeError(t, e.do(t, nativePost(auth.NativeRefreshPath, wrongClient)), http.StatusBadRequest, "native_request_invalid")
}

func TestNativeUnauthenticatedOperations_ShareOneAddressLimit(t *testing.T) {
	e := newNativeEnv(t)
	calls := []nativeCall{
		nativePost(auth.NativeTokenPath, "{}"), nativePost(auth.NativeRefreshPath, "{}"), nativePost(auth.NativeReauthPath, "{}"),
	}
	for attempt := range 120 {
		if rec := e.do(t, calls[attempt%len(calls)]); rec.Code == http.StatusTooManyRequests {
			t.Fatalf("request %d was limited", attempt+1)
		}
	}
	for _, call := range calls {
		rec := e.do(t, call)
		requireNativeError(t, rec, http.StatusTooManyRequests, "rate_limited")
		if wait, err := strconv.Atoi(rec.Header().Get("Retry-After")); err != nil || wait < 1 || wait > 60 {
			t.Errorf("%s Retry-After = %q", call.path, rec.Header().Get("Retry-After"))
		}
	}
}
