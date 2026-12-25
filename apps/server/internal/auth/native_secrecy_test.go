package auth_test

import (
	"encoding/base64"
	"encoding/hex"
	"net/http"
	"strings"
	"testing"

	"danny.vn/aboutme/apps/server/internal/auth"
)

func TestNativeCredentials_NeverReachTheDatabaseLogsOrErrors(t *testing.T) {
	e := newNativeEnv(t)
	account := e.newAccount(t)
	flow := newNativeFlow(t, "sign_in")
	e.do(t, account.readAuthorization(flow.query()))
	code := e.approve(t, account, flow)
	first := decodeNative[nativePair](t, e.do(t, nativePost(auth.NativeTokenPath, flow.attempt(code))), http.StatusOK)
	second := e.mustRefresh(t, first.RefreshToken)
	e.requireAccess(t, second.AccessToken)
	pendingFlow := newNativeFlow(t, "sign_in")
	pending := e.approve(t, account, pendingFlow)

	secrets := map[string]string{
		"access token": first.AccessToken, "refresh token": first.RefreshToken, "next access token": second.AccessToken,
		"next refresh token": second.RefreshToken, "code": code, "pending code": pending,
		"verifier": flow.verifier, "pending verifier": pendingFlow.verifier,
	}
	places := map[string]string{}
	for table, query := range map[string]string{
		"sessions": `SELECT coalesce(string_agg(to_jsonb(s)::text, E'\n'), '') FROM sessions s WHERE user_id = $1`,
		"tokens": `SELECT coalesce(string_agg(to_jsonb(n)::text, E'\n'), '') FROM native_session_tokens n
			JOIN sessions s ON s.id = n.session_id WHERE s.user_id = $1`,
		"codes": `SELECT coalesce(string_agg(to_jsonb(c)::text, E'\n'), '') FROM native_authorization_codes c WHERE user_id = $1`,
	} {
		var dump string
		if err := e.pool.QueryRow(t.Context(), query, account.userID).Scan(&dump); err != nil {
			t.Fatalf("dump %s: %v", table, err)
		}
		if dump == "" {
			t.Fatalf("no %s rows to inspect", table)
		}
		places[table] = dump
	}
	replay := e.do(t, nativePost(auth.NativeTokenPath, flow.attempt(code)))
	places["exchange error"] = replay.Body.String()
	places["refresh error"] = e.refresh(t, second.RefreshToken).Body.String()
	places["bearer error"] = e.me(t, second.AccessToken).Body.String()
	callback := e.do(t, nativeCall{method: http.MethodGet, path: auth.NativeCallbackPath + "?code=" + pending + "&state=" + pendingFlow.state})
	places["callback page"] = callback.Body.String()
	places["logs"] = e.logs.String()

	for place, text := range places {
		for name, secret := range secrets {
			body := secret
			for _, prefix := range []string{"amna_", "amnr_", "amnc_"} {
				body = strings.TrimPrefix(body, prefix)
			}
			raw, err := base64.RawURLEncoding.DecodeString(body)
			if err != nil {
				t.Fatalf("%s is not base64url: %v", name, err)
			}
			if strings.Contains(text, body) || strings.Contains(strings.ToLower(text), hex.EncodeToString(raw)) ||
				strings.Contains(strings.ToLower(text), hex.EncodeToString([]byte(secret))) {
				t.Errorf("%s contains the %s", place, name)
			}
		}
	}
	if strings.Contains(places["logs"], flow.state) || strings.Contains(places["logs"], pendingFlow.state) {
		t.Error("logs contain a state value")
	}
}
