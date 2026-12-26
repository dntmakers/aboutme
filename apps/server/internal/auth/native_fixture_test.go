package auth_test

import (
	"bytes"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"encoding/json"
	"maps"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"
	"time"

	"github.com/google/uuid"

	"danny.vn/aboutme/apps/server/internal/api"
	"danny.vn/aboutme/apps/server/internal/auth"
	"danny.vn/aboutme/apps/server/internal/config"
	"danny.vn/aboutme/apps/server/internal/store"
	"danny.vn/aboutme/apps/server/internal/testutil"
)

const (
	nativeTestIOSAppID    = "ABCDE12345.vn.aboutme.app"
	nativeTestRedirect    = testPublicOrigin + "/oauth/native/callback"
	nativeTestDevRedirect = "vn.aboutme.app.dev:/oauth/native/callback"
	nativeTestUserAgent   = "aboutme/1 (iOS 18.0)"
)

var nativeTestCert = strings.Repeat("AB:", 31) + "AB"

type nativeEnv struct {
	handler  http.Handler
	pool     *store.Pool
	q        *store.Queries
	clk      *testutil.Clock
	sessions *auth.SessionManager
	logs     *bytes.Buffer
}

func newNativeEnv(t *testing.T) *nativeEnv {
	t.Helper()
	return newNativeEnvWith(t, newTestPool(t), testutil.NewClock(time.Now().UTC().Truncate(time.Microsecond)), nil)
}

func newNativeEnvWith(t *testing.T, pool *store.Pool, clk *testutil.Clock, mutate func(*config.NativeAppConfig)) *nativeEnv {
	t.Helper()
	native := config.NativeAppConfig{
		Enabled: true, IOSAppID: nativeTestIOSAppID, AndroidCertSHA256: []string{nativeTestCert},
		MinimumBuildIOS: 1, MinimumBuildAndroid: 1,
	}
	if mutate != nil {
		mutate(&native)
	}
	logger, logs := newCapturingLogger()
	served := traceNativeLockOrder(t, pool)
	svc, err := auth.NewService(logger, config.Config{PublicOrigin: testPublicOrigin, NativeApp: native}, served)
	if err != nil {
		t.Fatalf("NewService() error = %v", err)
	}
	sessions := auth.NewSessionManagerWithPoolForTest(served, clk.Now)
	sessions.SetNativeAccess(native.Enabled)
	auth.SetSessionManagerForTest(svc, sessions)
	return &nativeEnv{
		handler: api.New(logger, noopPinger{}, api.Options{}, nil, svc.RegisterRoutes),
		pool:    pool, q: store.New(pool), clk: clk, sessions: sessions, logs: logs,
	}
}

type nativeAccount struct {
	userID uuid.UUID
	cookie string
	sess   store.Session
}

func (e *nativeEnv) newAccount(t *testing.T) nativeAccount {
	t.Helper()
	return e.signIn(t, createTestUser(t, e.q))
}

func (e *nativeEnv) signIn(t *testing.T, userID uuid.UUID) nativeAccount {
	t.Helper()
	raw, sess, err := e.sessions.Issue(t.Context(), userID, "browser/1.0", "203.0.113.70")
	if err != nil {
		t.Fatalf("Issue() error = %v", err)
	}
	return nativeAccount{userID: userID, cookie: raw, sess: sess}
}

type nativeCall struct {
	method string
	path   string
	body   any
	cookie string
	csrf   string
	origin string
	header http.Header
}

func (e *nativeEnv) do(t *testing.T, call nativeCall) *httptest.ResponseRecorder {
	t.Helper()
	return serveNative(t, e.handler, call)
}

func serveNative(t *testing.T, handler http.Handler, call nativeCall) *httptest.ResponseRecorder {
	t.Helper()
	var body []byte
	switch value := call.body.(type) {
	case nil:
	case string:
		body = []byte(value)
	default:
		encoded, err := json.Marshal(value)
		if err != nil {
			t.Fatalf("marshal body: %v", err)
		}
		body = encoded
	}
	req := httptest.NewRequestWithContext(t.Context(), call.method, call.path, bytes.NewReader(body))
	if len(body) != 0 {
		req.Header.Set("Content-Type", "application/json")
	}
	req.Header.Set("User-Agent", nativeTestUserAgent)
	if call.origin != "" {
		req.Header.Set("Origin", call.origin)
	}
	if call.csrf != "" {
		req.Header.Set(auth.CSRFHeaderName, call.csrf)
	}
	if call.cookie != "" {
		req.AddCookie(sessionRequestCookie(call.cookie))
	}
	maps.Copy(req.Header, call.header)
	rec := httptest.NewRecorder()
	handler.ServeHTTP(rec, req)
	return rec
}

func nativeBearer(token string) http.Header {
	return http.Header{"Authorization": {"Bearer " + token}}
}

func requireNativeError(t *testing.T, rec *httptest.ResponseRecorder, status int, code string) {
	t.Helper()
	var body errorEnvelopeBody
	if err := json.Unmarshal(rec.Body.Bytes(), &body); err != nil {
		t.Fatalf("status = %d, body %q is not an error envelope: %v", rec.Code, rec.Body, err)
	}
	if rec.Code != status || body.Error.Code != code {
		t.Fatalf("response = %d %q, want %d %q", rec.Code, body.Error.Code, status, code)
	}
	if got := rec.Header().Get("Cache-Control"); got != api.CacheControlNoStore {
		t.Fatalf("Cache-Control = %q, want %q", got, api.CacheControlNoStore)
	}
}

func decodeNative[T any](t *testing.T, rec *httptest.ResponseRecorder, status int) T {
	t.Helper()
	var body struct {
		Data T `json:"data"`
	}
	if rec.Code != status {
		t.Fatalf("status = %d (%s), want %d", rec.Code, rec.Body, status)
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &body); err != nil {
		t.Fatalf("decode response: %v", err)
	}
	return body.Data
}

func nativeRandomText(t *testing.T) string {
	t.Helper()
	raw := make([]byte, 32)
	if _, err := rand.Read(raw); err != nil {
		t.Fatal(err)
	}
	return base64.RawURLEncoding.EncodeToString(raw)
}

type nativeFlow struct {
	verifier string
	state    string
	platform string
	purpose  string
	redirect string
}

func newNativeFlow(t *testing.T, purpose string) nativeFlow {
	t.Helper()
	return nativeFlow{
		verifier: nativeRandomText(t), state: nativeRandomText(t),
		platform: "ios", purpose: purpose, redirect: nativeTestRedirect,
	}
}

func (f nativeFlow) challenge() string {
	sum := sha256.Sum256([]byte(f.verifier))
	return base64.RawURLEncoding.EncodeToString(sum[:])
}

func (f nativeFlow) query() url.Values {
	return url.Values{
		"client_id": {auth.NativeClientID}, "redirect_uri": {f.redirect}, "response_type": {"code"},
		"code_challenge": {f.challenge()}, "code_challenge_method": {"S256"}, "state": {f.state},
		"platform": {f.platform}, "purpose": {f.purpose},
	}
}

func (f nativeFlow) decision(decision string) map[string]string {
	return map[string]string{
		"clientId": auth.NativeClientID, "redirectUri": f.redirect, "responseType": "code",
		"codeChallenge": f.challenge(), "codeChallengeMethod": "S256", "state": f.state,
		"platform": f.platform, "purpose": f.purpose, "decision": decision,
	}
}

func (f nativeFlow) attempt(code string) map[string]string {
	return map[string]string{
		"clientId": auth.NativeClientID, "code": code, "codeVerifier": f.verifier, "redirectUri": f.redirect,
	}
}

func (a nativeAccount) decide(body any) nativeCall {
	return nativeCall{
		method: http.MethodPost, path: auth.NativeAuthorizationPath, body: body,
		cookie: a.cookie, csrf: csrfTokenFor(a.sess), origin: testPublicOrigin,
	}
}

func (e *nativeEnv) approve(t *testing.T, account nativeAccount, flow nativeFlow) string {
	t.Helper()
	result := decodeNative[struct {
		RedirectTo string `json:"redirectTo"`
	}](t, e.do(t, account.decide(flow.decision("approve"))), http.StatusOK)
	if mustQueryParam(t, result.RedirectTo, "state") != flow.state || mustQueryParam(t, result.RedirectTo, "iss") != testPublicOrigin {
		t.Fatalf("redirectTo = %q, want the request's state and this issuer", result.RedirectTo)
	}
	return mustQueryParam(t, result.RedirectTo, "code")
}

type nativePair struct {
	AccessToken      string    `json:"accessToken"`
	AccessExpiresAt  time.Time `json:"accessExpiresAt"`
	RefreshToken     string    `json:"refreshToken"`
	SessionID        uuid.UUID `json:"sessionId"`
	UserID           uuid.UUID `json:"userId"`
	SessionExpiresAt time.Time `json:"sessionExpiresAt"`
}

func nativePost(path string, body any) nativeCall {
	return nativeCall{method: http.MethodPost, path: path, body: body}
}

func (e *nativeEnv) signInApp(t *testing.T, account nativeAccount) nativePair {
	t.Helper()
	flow := newNativeFlow(t, "sign_in")
	code := e.approve(t, account, flow)
	return decodeNative[nativePair](t, e.do(t, nativePost(auth.NativeTokenPath, flow.attempt(code))), http.StatusOK)
}

func refreshBody(token string) map[string]string {
	return map[string]string{"clientId": auth.NativeClientID, "refreshToken": token}
}

func (e *nativeEnv) refresh(t *testing.T, token string) *httptest.ResponseRecorder {
	t.Helper()
	return e.do(t, nativePost(auth.NativeRefreshPath, refreshBody(token)))
}

func (e *nativeEnv) mustRefresh(t *testing.T, token string) nativePair {
	t.Helper()
	return decodeNative[nativePair](t, e.refresh(t, token), http.StatusOK)
}

func (e *nativeEnv) me(t *testing.T, token string) *httptest.ResponseRecorder {
	t.Helper()
	return e.do(t, nativeCall{method: http.MethodGet, path: auth.MePath, header: nativeBearer(token)})
}

func (e *nativeEnv) requireAccess(t *testing.T, token string) {
	t.Helper()
	if rec := e.me(t, token); rec.Code != http.StatusOK {
		t.Fatalf("GET /me with a native token = %d (%s), want 200", rec.Code, rec.Body)
	}
}

func (e *nativeEnv) requireNoAccess(t *testing.T, token string) {
	t.Helper()
	requireNativeError(t, e.me(t, token), http.StatusUnauthorized, "session_required")
}

func (e *nativeEnv) requireSessionEnded(t *testing.T, pair nativePair) {
	t.Helper()
	e.requireNoAccess(t, pair.AccessToken)
	requireNativeError(t, e.refresh(t, pair.RefreshToken), http.StatusUnauthorized, "native_session_ended")
	row, err := e.q.GetSessionByID(t.Context(), pair.SessionID)
	if err == nil && auth.RequireLiveSession(row, e.clk.Now()) == nil {
		t.Fatal("the event stream's session check still passes, want the native session ended")
	}
}

func (e *nativeEnv) count(t *testing.T, query string, args ...any) int {
	t.Helper()
	var n int
	if err := e.pool.QueryRow(t.Context(), query, args...).Scan(&n); err != nil {
		t.Fatalf("count: %v", err)
	}
	return n
}

func (e *nativeEnv) exec(t *testing.T, query string, args ...any) {
	t.Helper()
	if _, err := e.pool.Exec(t.Context(), query, args...); err != nil {
		t.Fatalf("exec: %v", err)
	}
}
