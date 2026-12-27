package app

import (
	"bufio"
	"context"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"encoding/json"
	"errors"
	"io"
	"maps"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"
	"time"

	"github.com/google/uuid"

	"danny.vn/aboutme/apps/server/internal/auth"
	"danny.vn/aboutme/apps/server/internal/oauthsrv"
	"danny.vn/aboutme/apps/server/internal/realtime"
	"danny.vn/aboutme/apps/server/internal/store"
	"danny.vn/aboutme/apps/server/internal/testutil"
)

func errorCode(t *testing.T, rec *httptest.ResponseRecorder) string {
	t.Helper()
	var body struct {
		Error json.RawMessage `json:"error"`
	}
	if json.Unmarshal(rec.Body.Bytes(), &body) != nil {
		return ""
	}
	var detail struct {
		Code string `json:"code"`
	}
	if json.Unmarshal(body.Error, &detail) != nil {
		return string(body.Error)
	}
	return detail.Code
}

func refusedCookieStatus(operation contractOperation) int {
	switch operation.ID {
	case "postAuthGoogleStart", "postAuthLinkedInStart":
		return http.StatusNotFound
	default:
		return http.StatusUnauthorized
	}
}

func TestNativeToken_OpensExactlyTheContractsNativeOperations(t *testing.T) {
	n := newNativeRouter(t)
	for _, operation := range contractOperations(t) {
		t.Run(operation.ID, func(t *testing.T) {
			_, session := n.newNativeSession(t)
			target := operation.url()
			anonymous := n.do(t, operation.Method, target, "", nil)
			native := n.do(t, operation.Method, target, "", bearerHeader(session.AccessToken))
			if operation.accepts("nativeBearer") {
				if anonymous.Code != http.StatusUnauthorized {
					t.Fatalf("without a session = %d, want 401", anonymous.Code)
				}
				if native.Code == http.StatusUnauthorized || native.Code == http.StatusForbidden && errorCode(t, native) == "csrf_rejected" {
					t.Fatalf("with a native token = %d (%s), want it admitted", native.Code, native.Body)
				}
				if len(native.Header().Values("Set-Cookie")) != 0 || native.Header().Get("Clear-Site-Data") != "" {
					t.Fatalf("native response headers = %v, want no cookie and no Clear-Site-Data", native.Header())
				}
				return
			}
			if native.Code != anonymous.Code || errorCode(t, native) != errorCode(t, anonymous) {
				t.Fatalf("with a native token = %d %q, without a session = %d %q", native.Code, errorCode(t, native), anonymous.Code, errorCode(t, anonymous))
			}
			if want := refusedCookieStatus(operation); operation.accepts("sessionCookie") && native.Code != want {
				t.Fatalf("cookie operation with a native token = %d, want %d", native.Code, want)
			}
		})
	}
}

func TestNativeToken_ACookieOnlyOperationStillNeedsCSRF(t *testing.T) {
	n := newNativeRouter(t)
	for _, operation := range contractOperations(t) {
		if !operation.accepts("csrfToken") || refusedCookieStatus(operation) == http.StatusNotFound {
			continue
		}
		t.Run(operation.ID, func(t *testing.T) {
			userID, session := n.newNativeSession(t)
			header := n.cookieHeader(t, userID)
			header.Del(auth.CSRFHeaderName)
			maps.Copy(header, bearerHeader(session.AccessToken))
			rec := n.do(t, operation.Method, operation.url(), "", header)
			want, code := http.StatusForbidden, "csrf_rejected"
			if operation.accepts("nativeBearer") {
				want, code = http.StatusUnauthorized, "session_required"
			}
			if rec.Code != want || errorCode(t, rec) != code {
				t.Fatalf("cookie with a native token and no CSRF token = %d %q, want %d %q", rec.Code, errorCode(t, rec), want, code)
			}
		})
	}
}

func nativeText(t *testing.T) string {
	t.Helper()
	raw := make([]byte, 32)
	if _, err := rand.Read(raw); err != nil {
		t.Fatal(err)
	}
	return base64.RawURLEncoding.EncodeToString(raw)
}

func dataOf(t *testing.T, rec *httptest.ResponseRecorder, status int, target any) {
	t.Helper()
	if rec.Code != status {
		t.Fatalf("status = %d (%s), want %d", rec.Code, rec.Body, status)
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &struct {
		Data any `json:"data"`
	}{target}); err != nil {
		t.Fatal(err)
	}
}

func jsonText(t *testing.T, value any) string {
	t.Helper()
	encoded, err := json.Marshal(value)
	if err != nil {
		t.Fatal(err)
	}
	return string(encoded)
}

func (n *nativeRouter) approveNative(t *testing.T, browser http.Header, purpose string) map[string]string {
	t.Helper()
	verifier := nativeText(t)
	challenge := sha256.Sum256([]byte(verifier))
	redirect := nativeRouterOrigin + auth.NativeCallbackPath
	var approved struct {
		RedirectTo string `json:"redirectTo"`
	}
	dataOf(t, n.do(t, http.MethodPost, auth.NativeAuthorizationPath, jsonText(t, map[string]string{
		"clientId": auth.NativeClientID, "redirectUri": redirect, "responseType": "code",
		"codeChallenge": base64.RawURLEncoding.EncodeToString(challenge[:]), "codeChallengeMethod": "S256",
		"state": nativeText(t), "platform": "ios", "purpose": purpose, "decision": "approve",
	}), browser), http.StatusOK, &approved)
	callback, err := url.Parse(approved.RedirectTo)
	if err != nil {
		t.Fatal(err)
	}
	return map[string]string{
		"clientId": auth.NativeClientID, "code": callback.Query().Get("code"), "codeVerifier": verifier, "redirectUri": redirect,
	}
}

func TestNativeOperations_EveryNameHasARouteInBearerMode(t *testing.T) {
	n := newNativeRouter(t)
	contract := map[string]contractOperation{}
	for _, operation := range contractOperations(t) {
		contract[operation.ID] = operation
	}
	for _, name := range testutil.NativeOperations(t) {
		t.Run(name, func(t *testing.T) {
			operation, present := contract[name]
			if !present {
				t.Fatal("the native operation list names it, docs/api/openapi.yaml does not")
			}
			rec := n.do(t, operation.Method, operation.url(), "", bearerHeader("invalid"))
			if rec.Code != http.StatusUnauthorized || rec.Header().Get("WWW-Authenticate") != "Bearer" {
				t.Fatalf("%s %s with an invalid token = %d, WWW-Authenticate %q, want 401 and Bearer: its route does not select bearer mode",
					operation.Method, operation.Path, rec.Code, rec.Header().Get("WWW-Authenticate"))
			}
		})
	}
}

func TestNativeSession_AccountDeletionNeedsRecentProofs(t *testing.T) {
	n := newNativeRouter(t)
	remove := func(t *testing.T, session testutil.NativeSession) *httptest.ResponseRecorder {
		t.Helper()
		return n.do(t, http.MethodDelete, auth.MePath, "", bearerHeader(session.AccessToken))
	}
	requireRefused := func(t *testing.T, session testutil.NativeSession) {
		t.Helper()
		if rec := remove(t, session); rec.Code != http.StatusForbidden || errorCode(t, rec) != "reauth_required" {
			t.Fatalf("DELETE /me = %d %q, want 403 reauth_required", rec.Code, errorCode(t, rec))
		}
		if rec := n.do(t, http.MethodGet, auth.MePath, "", bearerHeader(session.AccessToken)); rec.Code != http.StatusOK {
			t.Fatalf("GET /me after the refusal = %d, want the account and session kept", rec.Code)
		}
	}
	exec := func(t *testing.T, query string, args ...any) {
		t.Helper()
		if _, err := n.pool.Exec(t.Context(), query, args...); err != nil {
			t.Fatal(err)
		}
	}
	for name, tc := range map[string]struct {
		enrolled bool
		age      string
	}{
		"old sign-in":                               {age: "20 minutes"},
		"recent sign-in without a factor proof":     {enrolled: true, age: "0 minutes"},
		"old sign-in without a recent factor proof": {enrolled: true, age: "20 minutes"},
	} {
		t.Run(name, func(t *testing.T) {
			userID, session := n.newNativeSession(t)
			exec(t, `UPDATE sessions SET reauthenticated_at = now() - $2::text::interval WHERE id = $1`, session.ID, tc.age)
			browser := n.cookieHeader(t, userID)
			if tc.enrolled {
				if _, err := n.q.CreateSecondFactorPolicy(t.Context(), store.CreateSecondFactorPolicyParams{
					UserID: userID, WebauthnUserHandle: []byte(nativeText(t))[:32], EnabledAt: time.Now(),
				}); err != nil {
					t.Fatal(err)
				}
				exec(t, `UPDATE sessions SET second_factor_verified_at = now() WHERE user_id = $1 AND client = 'browser'`, userID)
			}
			requireRefused(t, session)

			proof := jsonText(t, n.approveNative(t, browser, "reauth"))
			if rec := n.do(t, http.MethodPost, auth.NativeReauthPath, proof, bearerHeader(session.AccessToken)); rec.Code != http.StatusNoContent {
				t.Fatalf("reauth = %d (%s)", rec.Code, rec.Body)
			}
			if rec := remove(t, session); rec.Code != http.StatusNoContent {
				t.Fatalf("DELETE /me after reauth = %d (%s), want 204", rec.Code, rec.Body)
			}
			var accounts int
			if err := n.pool.QueryRow(t.Context(), `SELECT count(*) FROM users WHERE id = $1`, userID).Scan(&accounts); err != nil || accounts != 0 {
				t.Fatalf("accounts after deletion = %d (%v), want 0", accounts, err)
			}
		})
	}
}

func TestNativeSession_SignsInAndManagesAResume(t *testing.T) {
	n := newNativeRouter(t)
	attempt := n.approveNative(t, n.cookieHeader(t, n.newUser(t)), "sign_in")
	var tokens struct {
		AccessToken string `json:"accessToken"`
	}
	dataOf(t, n.do(t, http.MethodPost, auth.NativeTokenPath, jsonText(t, attempt), nil), http.StatusOK, &tokens)

	write := func() http.Header {
		header := bearerHeader(tokens.AccessToken)
		header.Set("Idempotency-Key", uuid.NewString())
		header.Set("X-Resume-Schema-Version", "6")
		return header
	}
	created := n.do(t, http.MethodPost, "/api/v1/resumes", `{"title":"From the app","lng":"en"}`, write())
	var resume struct {
		ID uuid.UUID `json:"id"`
	}
	dataOf(t, created, http.StatusCreated, &resume)
	path := "/api/v1/resumes/" + resume.ID.String()

	stale := write()
	if rec := n.do(t, http.MethodPatch, path, `{"title":"No revision"}`, stale); rec.Code != http.StatusPreconditionRequired {
		t.Fatalf("edit without If-Match = %d, want 428", rec.Code)
	}
	edit := write()
	edit.Set("If-Match", created.Header().Get("ETag"))
	if rec := n.do(t, http.MethodPatch, path, `{"title":"Edited"}`, edit); rec.Code != http.StatusOK {
		t.Fatalf("edit = %d (%s)", rec.Code, rec.Body)
	}
	if rec := n.do(t, http.MethodGet, path, "", bearerHeader(tokens.AccessToken)); rec.Code != http.StatusOK || !strings.Contains(rec.Body.String(), "Edited") {
		t.Fatalf("read = %d (%s)", rec.Code, rec.Body)
	}
	_, stranger := n.newNativeSession(t)
	if rec := n.do(t, http.MethodGet, path, "", bearerHeader(stranger.AccessToken)); rec.Code != http.StatusNotFound {
		t.Fatalf("another account's read = %d, want 404", rec.Code)
	}
}

func (n *nativeRouter) openNativeStream(t *testing.T, token string) *bufio.Reader {
	t.Helper()
	server := httptest.NewServer(n.handler)
	t.Cleanup(server.Close)
	ctx, cancel := context.WithTimeout(t.Context(), 15*time.Second)
	t.Cleanup(cancel)
	request, err := http.NewRequestWithContext(ctx, http.MethodGet, server.URL+"/api/v1/events", nil)
	if err != nil {
		t.Fatal(err)
	}
	request.Header = bearerHeader(token)
	response, err := server.Client().Do(request)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		if closeErr := response.Body.Close(); closeErr != nil {
			t.Errorf("close stream: %v", closeErr)
		}
	})
	if response.StatusCode != http.StatusOK {
		t.Fatalf("stream = %d", response.StatusCode)
	}
	reader := bufio.NewReader(response.Body)
	for {
		line, readErr := reader.ReadString('\n')
		if readErr != nil {
			t.Fatal(readErr)
		}
		if line == "\n" {
			return reader
		}
	}
}

func TestNativeSession_EndingItClosesTheStreamAndEveryCredential(t *testing.T) {
	n := newNativeRouter(t)
	for name, path := range map[string]string{"account deletion": auth.MePath, "log out everywhere": auth.SessionsPath} {
		t.Run(name, func(t *testing.T) {
			userID, session := n.newNativeSession(t)
			reader := n.openNativeStream(t, session.AccessToken)
			if rec := n.do(t, http.MethodDelete, path, "", bearerHeader(session.AccessToken)); rec.Code != http.StatusNoContent {
				t.Fatalf("DELETE %s = %d (%s)", path, rec.Code, rec.Body)
			}
			n.hub.Publish(realtime.Change{AccountID: userID, ResumeID: uuid.New(), Revision: 2})
			if _, err := reader.ReadByte(); !errors.Is(err, io.EOF) {
				t.Fatalf("stream after the session ended: %v, want EOF", err)
			}
			if rec := n.do(t, http.MethodGet, auth.MePath, "", bearerHeader(session.AccessToken)); rec.Code != http.StatusUnauthorized {
				t.Fatalf("access token after the session ended = %d, want 401", rec.Code)
			}
			refresh := jsonText(t, map[string]string{"clientId": auth.NativeClientID, "refreshToken": session.RefreshToken})
			if rec := n.do(t, http.MethodPost, auth.NativeRefreshPath, refresh, nil); rec.Code != http.StatusUnauthorized || errorCode(t, rec) != "native_session_ended" {
				t.Fatalf("refresh after the session ended = %d %q", rec.Code, errorCode(t, rec))
			}
		})
	}
}

func TestNativeSession_AccountDeletionNeedsRecentProof(t *testing.T) {
	n := newNativeRouter(t)
	_, session := n.newNativeSession(t)
	if _, err := n.pool.Exec(t.Context(), `UPDATE sessions SET reauthenticated_at = now() - interval '1 hour' WHERE id = $1`, session.ID); err != nil {
		t.Fatal(err)
	}
	rec := n.do(t, http.MethodDelete, auth.MePath, "", bearerHeader(session.AccessToken))
	if rec.Code != http.StatusForbidden || errorCode(t, rec) != "reauth_required" {
		t.Fatalf("DELETE /me = %d %q, want 403 reauth_required", rec.Code, errorCode(t, rec))
	}
}

func (n *nativeRouter) newAssistantToken(t *testing.T, userID uuid.UUID) string {
	t.Helper()
	now := time.Now()
	client, err := n.q.CreateOAuthClient(t.Context(), store.CreateOAuthClientParams{
		ClientName: "Assistant", RedirectURIs: json.RawMessage(`["https://agent.example/callback"]`), CreatedAt: now,
	})
	if err != nil {
		t.Fatal(err)
	}
	grant, err := n.q.UpsertOAuthGrant(t.Context(), store.UpsertOAuthGrantParams{
		UserID: userID, ClientID: client.ID, Scopes: "resumes:read resumes:write", CreatedAt: now,
	})
	if err != nil {
		t.Fatal(err)
	}
	raw, digest, err := oauthsrv.NewToken(oauthsrv.TokenKindAccess, rand.Reader)
	if err != nil {
		t.Fatal(err)
	}
	if _, err = n.q.CreateOAuthToken(t.Context(), store.CreateOAuthTokenParams{
		TokenDigest: digest[:], Kind: string(oauthsrv.TokenKindAccess), FamilyID: uuid.New(), ClientID: client.ID,
		UserID: userID, GrantID: grant.ID, CreatedAt: now, ExpiresAt: now.Add(time.Hour), FamilyExpiresAt: now.Add(24 * time.Hour),
	}); err != nil {
		t.Fatal(err)
	}
	return raw
}

func TestAssistantToken_OpensNoNativeOperation(t *testing.T) {
	n := newNativeRouter(t)
	token := n.newAssistantToken(t, n.newUser(t))
	initialize := `{"jsonrpc":"2.0","id":1,"method":"ping"}`
	header := bearerHeader(token)
	header.Set("Accept", "application/json, text/event-stream")
	if rec := n.do(t, http.MethodPost, nativeRouterOrigin+"/mcp", initialize, header); rec.Code == http.StatusUnauthorized {
		t.Fatalf("the assistant token does not work at /mcp: %d (%s)", rec.Code, rec.Body)
	}
	hidden := 0
	for _, operation := range contractOperations(t) {
		if !operation.accepts("nativeBearer") {
			continue
		}
		want := http.StatusUnauthorized
		if strings.Contains(operation.Path, "/proposals") {
			want = http.StatusNotFound
			hidden++
		}
		if rec := n.do(t, operation.Method, operation.url(), "", bearerHeader(token)); rec.Code != want {
			t.Errorf("%s with an assistant token = %d, want %d", operation.ID, rec.Code, want)
		}
	}
	if hidden != 6 {
		t.Fatalf("%d proposal operations accept the app, want 6", hidden)
	}
}

func TestNativeToken_OpensNoAssistantRoute(t *testing.T) {
	n := newNativeRouter(t)
	userID, session := n.newNativeSession(t)
	client, err := n.q.CreateOAuthClient(t.Context(), store.CreateOAuthClientParams{
		ClientName: "Assistant", RedirectURIs: json.RawMessage(`["https://agent.example/callback"]`), CreatedAt: time.Now(),
	})
	if err != nil {
		t.Fatal(err)
	}
	header := bearerHeader(session.AccessToken)
	header.Set("Accept", "application/json, text/event-stream")
	if rec := n.do(t, http.MethodPost, nativeRouterOrigin+"/mcp", `{"jsonrpc":"2.0","id":1,"method":"ping"}`, header); rec.Code != http.StatusUnauthorized {
		t.Errorf("/mcp with a native token = %d, want 401", rec.Code)
	}
	form := bearerHeader(session.AccessToken)
	form.Set("Content-Type", "application/x-www-form-urlencoded")
	refresh := url.Values{"grant_type": {"refresh_token"}, "refresh_token": {session.RefreshToken}, "client_id": {client.ID.String()}}
	if rec := n.do(t, http.MethodPost, "/oauth/token", refresh.Encode(), form); rec.Code < http.StatusBadRequest || rec.Code >= http.StatusInternalServerError {
		t.Errorf("/oauth/token with a native refresh token = %d (%s), want it refused", rec.Code, rec.Body)
	}
	for _, token := range []string{session.AccessToken, session.RefreshToken} {
		revoke := url.Values{"token": {token}, "client_id": {client.ID.String()}}
		if rec := n.do(t, http.MethodPost, "/oauth/revoke", revoke.Encode(), form); rec.Code >= http.StatusInternalServerError {
			t.Errorf("/oauth/revoke with a native token = %d", rec.Code)
		}
	}
	if rec := n.do(t, http.MethodGet, auth.MePath, "", bearerHeader(session.AccessToken)); rec.Code != http.StatusOK {
		t.Fatalf("native session after /oauth/revoke = %d, want it untouched", rec.Code)
	}
	var grants int
	if err = n.pool.QueryRow(t.Context(), `SELECT count(*) FROM oauth_grants WHERE user_id = $1`, userID).Scan(&grants); err != nil || grants != 0 {
		t.Fatalf("grants = %d (%v), want none", grants, err)
	}
}

func TestNativeCredentials_AreNotInterchangeable(t *testing.T) {
	n := newNativeRouter(t)
	_, session := n.newNativeSession(t)
	for name, token := range map[string]string{
		"refresh token": session.RefreshToken, "session ID": session.ID.String(),
		"code": "amnc_" + strings.TrimPrefix(session.AccessToken, "amna_"),
	} {
		if rec := n.do(t, http.MethodGet, "/api/v1/resumes", "", bearerHeader(token)); rec.Code != http.StatusUnauthorized {
			t.Errorf("%s as a bearer token = %d, want 401", name, rec.Code)
		}
	}
	expired := testutil.IssueNativeSession(t, n.q, n.newUser(t), time.Now().Add(-testutil.NativeAccessLifetime))
	if rec := n.do(t, http.MethodGet, "/api/v1/resumes", "", bearerHeader(expired.AccessToken)); rec.Code != http.StatusUnauthorized {
		t.Errorf("expired access token = %d, want 401", rec.Code)
	}
}
