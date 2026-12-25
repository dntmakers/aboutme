package auth_test

import (
	"maps"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"testing"
	"time"

	"danny.vn/aboutme/apps/server/internal/auth"
	"danny.vn/aboutme/apps/server/internal/config"
)

type nativeAuthorizationBody struct {
	Platform       string `json:"platform"`
	Purpose        string `json:"purpose"`
	ReauthRequired bool   `json:"reauthRequired"`
}

func (a nativeAccount) readAuthorization(query url.Values) nativeCall {
	return nativeCall{method: http.MethodGet, path: auth.NativeAuthorizationPath + "?" + query.Encode(), cookie: a.cookie}
}

func TestNativeAuthorization_ReportsTheRequestAndRecentProof(t *testing.T) {
	e := newNativeEnv(t)
	account := e.newAccount(t)
	flow := newNativeFlow(t, "reauth")
	flow.platform = "android"

	got := decodeNative[nativeAuthorizationBody](t, e.do(t, account.readAuthorization(flow.query())), http.StatusOK)
	if got != (nativeAuthorizationBody{Platform: "android", Purpose: "reauth"}) {
		t.Fatalf("authorization = %+v", got)
	}

	enrollForTest(t, e.q, account.userID)
	if got = decodeNative[nativeAuthorizationBody](t, e.do(t, account.readAuthorization(flow.query())), http.StatusOK); !got.ReauthRequired {
		t.Fatal("reauthRequired = false for an enrolled account without a factor proof")
	}
	proof := e.clk.Now()
	setFactorProofForTest(t, account.sess.ID, &proof)
	if got = decodeNative[nativeAuthorizationBody](t, e.do(t, account.readAuthorization(flow.query())), http.StatusOK); got.ReauthRequired {
		t.Fatal("reauthRequired = true with both proofs recent")
	}
	e.clk.Advance(16 * time.Minute)
	if got = decodeNative[nativeAuthorizationBody](t, e.do(t, account.readAuthorization(flow.query())), http.StatusOK); !got.ReauthRequired {
		t.Fatal("reauthRequired = false after the window")
	}
}

func TestNativeAuthorization_NeedsACookieSession(t *testing.T) {
	e := newNativeEnv(t)
	account := e.newAccount(t)
	pair := e.signInApp(t, account)
	call := nativeCall{method: http.MethodGet, path: auth.NativeAuthorizationPath + "?" + newNativeFlow(t, "sign_in").query().Encode()}
	requireNativeError(t, e.do(t, call), http.StatusUnauthorized, "session_required")
	call.header = nativeBearer(pair.AccessToken)
	requireNativeError(t, e.do(t, call), http.StatusUnauthorized, "session_required")
}

func TestNativeAuthorization_RefusesEveryInvalidParameterWithoutARedirect(t *testing.T) {
	e := newNativeEnv(t)
	account := e.newAccount(t)
	flow := newNativeFlow(t, "sign_in")
	invalid := map[string][]string{
		"client_id":             {"", "vn.aboutme.app.dev", "VN.ABOUTME.APP"},
		"redirect_uri":          {"", "https://attacker.example/oauth/native/callback", nativeTestRedirect + "/", nativeTestRedirect + "?x=1", "vn.aboutme.app:/oauth/native/callback", nativeTestDevRedirect},
		"response_type":         {"", "token", "CODE"},
		"code_challenge":        {"", strings.Repeat("A", 42), strings.Repeat("A", 44), strings.Repeat("A", 42) + "+"},
		"code_challenge_method": {"", "plain", "s256"},
		"state":                 {"", "short", strings.Repeat("A", 42) + "="},
		"platform":              {"", "web", "iOS"},
		"purpose":               {"", "link", "signin"},
	}
	refused := func(name string, query url.Values) {
		t.Helper()
		rec := e.do(t, account.readAuthorization(query))
		if rec.Header().Get("Location") != "" {
			t.Errorf("%s: redirected to %q", name, rec.Header().Get("Location"))
		}
		requireNativeError(t, rec, http.StatusBadRequest, "native_request_invalid")
	}
	for name, values := range invalid {
		for _, value := range values {
			query := flow.query()
			query.Set(name, value)
			refused(name+"="+value, query)
		}
		query := flow.query()
		query.Del(name)
		refused("missing "+name, query)
		query = flow.query()
		query.Add(name, query.Get(name))
		refused("repeated "+name, query)
	}
	query := flow.query()
	query.Set("lang", "vi")
	refused("unknown parameter", query)

	fields := map[string]string{
		"client_id": "clientId", "redirect_uri": "redirectUri", "response_type": "responseType", "code_challenge": "codeChallenge",
		"code_challenge_method": "codeChallengeMethod", "state": "state", "platform": "platform", "purpose": "purpose",
	}
	for name, field := range fields {
		body := flow.decision("approve")
		body[field] = invalid[name][len(invalid[name])-1]
		requireNativeError(t, e.do(t, account.decide(body)), http.StatusBadRequest, "native_request_invalid")
	}
	if n := e.count(t, `SELECT count(*) FROM native_authorization_codes WHERE user_id = $1`, account.userID); n != 0 {
		t.Fatalf("invalid requests stored %d codes", n)
	}
}

func TestNativeDecision_RefusesMalformedBodies(t *testing.T) {
	e := newNativeEnv(t)
	account := e.newAccount(t)
	valid := newNativeFlow(t, "sign_in").decision("approve")
	unknown := maps.Clone(valid)
	unknown["lang"] = "vi"
	badDecision := maps.Clone(valid)
	badDecision["decision"] = "yes"
	missing := maps.Clone(valid)
	delete(missing, "decision")
	for name, body := range map[string]any{
		"empty": "{}", "array": "[]", "not JSON": "decision=approve", "unknown field": unknown, "decision": badDecision, "missing field": missing,
		"duplicate field": strings.TrimSuffix(jsonBody(t, valid), "}") + `,"decision":"deny"}`,
		"number":          strings.Replace(jsonBody(t, valid), `"approve"`, "1", 1),
		"trailing value":  jsonBody(t, valid) + "{}",
	} {
		t.Run(name, func(t *testing.T) {
			requireNativeError(t, e.do(t, account.decide(body)), http.StatusBadRequest, "native_request_invalid")
		})
	}
	withQuery := account.decide(valid)
	withQuery.path += "?decision=approve"
	requireNativeError(t, e.do(t, withQuery), http.StatusBadRequest, "native_request_invalid")
	requireNativeError(t, e.do(t, account.decide(strings.Repeat(" ", 4097))), http.StatusRequestEntityTooLarge, "body_too_large")
	wrongType := account.decide(valid)
	wrongType.header = http.Header{"Content-Type": {"text/plain"}}
	requireNativeError(t, e.do(t, wrongType), http.StatusUnsupportedMediaType, "media_type_unsupported")
}

func TestNativeDecision_NeedsTheCookieCSRFTokenAndExactOrigin(t *testing.T) {
	e := newNativeEnv(t)
	account, other := e.newAccount(t), e.newAccount(t)
	pair := e.signInApp(t, account)
	stored := e.count(t, `SELECT count(*) FROM native_authorization_codes WHERE user_id = $1`, account.userID)
	flow := newNativeFlow(t, "sign_in")
	for name, tc := range map[string]struct {
		mutate func(*nativeCall)
		status int
		code   string
	}{
		"no cookie":                       {func(c *nativeCall) { c.cookie = "" }, http.StatusUnauthorized, "session_required"},
		"no CSRF token":                   {func(c *nativeCall) { c.csrf = "" }, http.StatusForbidden, "csrf_rejected"},
		"wrong CSRF":                      {func(c *nativeCall) { c.csrf = nativeRandomText(t) }, http.StatusForbidden, "csrf_rejected"},
		"another account signed in since": {func(c *nativeCall) { c.cookie = other.cookie }, http.StatusForbidden, "csrf_rejected"},
		"no origin":                       {func(c *nativeCall) { c.origin = "" }, http.StatusForbidden, "csrf_rejected"},
		"foreign origin":                  {func(c *nativeCall) { c.origin = "https://attacker.example" }, http.StatusForbidden, "csrf_rejected"},
		"invented bearer":                 {func(c *nativeCall) { c.csrf, c.header = "", nativeBearer("x") }, http.StatusForbidden, "csrf_rejected"},
		"native token with the cookie": {func(c *nativeCall) {
			c.csrf, c.header = "", nativeBearer(pair.AccessToken)
		}, http.StatusForbidden, "csrf_rejected"},
		"native token alone": {func(c *nativeCall) {
			c.cookie, c.header = "", nativeBearer(pair.AccessToken)
		}, http.StatusUnauthorized, "session_required"},
	} {
		t.Run(name, func(t *testing.T) {
			call := account.decide(flow.decision("approve"))
			tc.mutate(&call)
			requireNativeError(t, e.do(t, call), tc.status, tc.code)
		})
	}
	if n := e.count(t, `SELECT count(*) FROM native_authorization_codes WHERE user_id = $1`, account.userID); n != stored {
		t.Fatalf("refused approvals stored %d codes", n-stored)
	}
	if n := e.count(t, `SELECT count(*) FROM native_authorization_codes WHERE user_id = $1`, other.userID); n != 0 {
		t.Fatalf("an approval for one account stored %d codes for another", n)
	}
}

func TestNativeDecision_ApprovalNeedsRecentProofButCancelDoesNot(t *testing.T) {
	e := newNativeEnv(t)
	account := e.newAccount(t)
	flow := newNativeFlow(t, "sign_in")
	e.clk.Advance(15*time.Minute + time.Second)
	requireNativeError(t, e.do(t, account.decide(flow.decision("approve"))), http.StatusForbidden, "reauth_required")

	result := decodeNative[struct {
		RedirectTo string `json:"redirectTo"`
	}](t, e.do(t, account.decide(flow.decision("deny"))), http.StatusOK)
	target, err := url.Parse(result.RedirectTo)
	if err != nil {
		t.Fatal(err)
	}
	query := target.Query()
	target.RawQuery = ""
	if target.String() != nativeTestRedirect || len(query) != 3 || query.Get("error") != "access_denied" ||
		query.Get("state") != flow.state || query.Get("iss") != testPublicOrigin {
		t.Fatalf("cancel redirectTo = %q", result.RedirectTo)
	}
	if n := e.count(t, `SELECT count(*) FROM native_authorization_codes WHERE user_id = $1`, account.userID); n != 0 {
		t.Fatalf("stored %d codes, want none", n)
	}

	enrolled := e.newAccount(t)
	enrollForTest(t, e.q, enrolled.userID)
	requireNativeError(t, e.do(t, enrolled.decide(flow.decision("approve"))), http.StatusForbidden, "reauth_required")
}

func TestNativeDecision_ApprovalRedirectsOnlyToTheClaimedLink(t *testing.T) {
	e := newNativeEnv(t)
	account := e.newAccount(t)
	flow := newNativeFlow(t, "sign_in")
	rec := e.do(t, account.decide(flow.decision("approve")))
	result := decodeNative[struct {
		RedirectTo string `json:"redirectTo"`
	}](t, rec, http.StatusOK)
	target, err := url.Parse(result.RedirectTo)
	if err != nil {
		t.Fatal(err)
	}
	query := target.Query()
	target.RawQuery = ""
	if target.String() != nativeTestRedirect || len(query) != 3 || !strings.HasPrefix(query.Get("code"), "amnc_") {
		t.Fatalf("redirectTo = %q", result.RedirectTo)
	}
	if rec.Header().Get("Location") != "" {
		t.Fatal("the approval itself redirected")
	}
}

func TestNativeAuthorization_UnsetPlatformIsNotFound(t *testing.T) {
	pool := newTestPool(t)
	base := newNativeEnv(t)
	for _, tc := range []struct {
		platform string
		mutate   func(*config.NativeAppConfig)
	}{
		{"ios", func(c *config.NativeAppConfig) { c.IOSAppID = "" }},
		{"android", func(c *config.NativeAppConfig) { c.AndroidCertSHA256 = nil }},
	} {
		e := newNativeEnvWith(t, pool, base.clk, tc.mutate)
		account := e.newAccount(t)
		flow := newNativeFlow(t, "sign_in")
		flow.platform = tc.platform
		requireNativeError(t, e.do(t, account.readAuthorization(flow.query())), http.StatusNotFound, "not_found")
		requireNativeError(t, e.do(t, account.decide(flow.decision("approve"))), http.StatusNotFound, "not_found")
	}
}

func TestNativeAuthorization_DevelopmentRedirectWorksOnlyWhenConfigured(t *testing.T) {
	pool := newTestPool(t)
	base := newNativeEnv(t)
	e := newNativeEnvWith(t, pool, base.clk, func(c *config.NativeAppConfig) { c.DevelopmentRedirect = true })
	account := e.newAccount(t)
	flow := newNativeFlow(t, "sign_in")
	flow.redirect = nativeTestDevRedirect
	code := e.approve(t, account, flow)
	pair := decodeNative[nativePair](t, e.do(t, nativePost(auth.NativeTokenPath, flow.attempt(code))), http.StatusOK)
	e.requireAccess(t, pair.AccessToken)

	requireNativeError(t, base.do(t, account.decide(flow.decision("approve"))), http.StatusBadRequest, "native_request_invalid")
}

func TestNativeDecision_SharesThePrivilegedSignInLimit(t *testing.T) {
	e := newNativeEnv(t)
	account := e.newAccount(t)
	flow := newNativeFlow(t, "sign_in")
	for attempt := 1; attempt <= 30; attempt++ {
		if rec := e.do(t, account.decide(flow.decision("deny"))); rec.Code != http.StatusOK {
			t.Fatalf("decision %d = %d (%s)", attempt, rec.Code, rec.Body)
		}
	}
	rec := e.do(t, account.decide(flow.decision("approve")))
	requireNativeError(t, rec, http.StatusTooManyRequests, "rate_limited")
	if wait, err := strconv.Atoi(rec.Header().Get("Retry-After")); err != nil || wait < 1 || wait > 60 {
		t.Fatalf("Retry-After = %q", rec.Header().Get("Retry-After"))
	}
}

func TestNativeDecision_ApprovalReapsLongExpiredCodes(t *testing.T) {
	e := newNativeEnv(t)
	account := e.newAccount(t)
	old := e.approve(t, account, newNativeFlow(t, "sign_in"))
	recent := e.approve(t, account, newNativeFlow(t, "sign_in"))
	past := e.clk.Now().Add(-25 * time.Hour)
	e.exec(t, `UPDATE native_authorization_codes SET created_at = $2, expires_at = $2::timestamptz + interval '60 seconds' WHERE code_digest = $1`,
		sessionTokenHash(old), past)
	e.approve(t, account, newNativeFlow(t, "sign_in"))
	for code, want := range map[string]int{old: 0, recent: 1} {
		if n := e.count(t, `SELECT count(*) FROM native_authorization_codes WHERE code_digest = $1`, sessionTokenHash(code)); n != want {
			t.Errorf("rows for a code = %d, want %d", n, want)
		}
	}
}
