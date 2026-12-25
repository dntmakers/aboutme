package app

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"danny.vn/aboutme/apps/server/internal/config"
)

func TestCapabilitiesRegistrarReflectsConfig(t *testing.T) {
	t.Parallel()
	for _, tc := range []struct {
		name              string
		login             config.ProviderLogin
		registerOff       bool
		passkeyEnrollment bool
		totpEnrollment    bool
		signInToView      bool
		changeReview      bool
		want              string
	}{
		{"password only", config.ProviderLogin{}, false, false, false, false, false, `{"data":{"providerLogin":false,"providers":[],"agentAccess":false,"passwordRegistration":true,"passkeyEnrollment":false,"totpEnrollment":false,"signInToView":false,"changeReview":false,"githubEvidence":false,"tracks":true,"nativeApp":null}}` + "\n"},
		{"google only", config.ProviderLogin{Google: true}, false, false, false, false, false, `{"data":{"providerLogin":true,"providers":["google"],"agentAccess":false,"passwordRegistration":true,"passkeyEnrollment":false,"totpEnrollment":false,"signInToView":false,"changeReview":false,"githubEvidence":false,"tracks":true,"nativeApp":null}}` + "\n"},
		{"every provider", config.ProviderLogin{Google: true, GitHub: true, LinkedIn: true}, false, false, false, false, false,
			`{"data":{"providerLogin":true,"providers":["google","github","linkedin"],"agentAccess":false,"passwordRegistration":true,"passkeyEnrollment":false,"totpEnrollment":false,"signInToView":false,"changeReview":false,"githubEvidence":false,"tracks":true,"nativeApp":null}}` + "\n"},
		{"google sign-up only", config.ProviderLogin{Google: true}, true, false, false, false, false, `{"data":{"providerLogin":true,"providers":["google"],"agentAccess":false,"passwordRegistration":false,"passkeyEnrollment":false,"totpEnrollment":false,"signInToView":false,"changeReview":false,"githubEvidence":false,"tracks":true,"nativeApp":null}}` + "\n"},
		{"passkey enrollment open", config.ProviderLogin{}, false, true, false, false, false, `{"data":{"providerLogin":false,"providers":[],"agentAccess":false,"passwordRegistration":true,"passkeyEnrollment":true,"totpEnrollment":false,"signInToView":false,"changeReview":false,"githubEvidence":false,"tracks":true,"nativeApp":null}}` + "\n"},
		{"totp enrollment open", config.ProviderLogin{}, false, false, true, false, false, `{"data":{"providerLogin":false,"providers":[],"agentAccess":false,"passwordRegistration":true,"passkeyEnrollment":false,"totpEnrollment":true,"signInToView":false,"changeReview":false,"githubEvidence":false,"tracks":true,"nativeApp":null}}` + "\n"},
		{"sign in to view open", config.ProviderLogin{}, false, false, false, true, false, `{"data":{"providerLogin":false,"providers":[],"agentAccess":false,"passwordRegistration":true,"passkeyEnrollment":false,"totpEnrollment":false,"signInToView":true,"changeReview":false,"githubEvidence":false,"tracks":true,"nativeApp":null}}` + "\n"},
		{"change review open", config.ProviderLogin{}, false, false, false, false, true, `{"data":{"providerLogin":false,"providers":[],"agentAccess":false,"passwordRegistration":true,"passkeyEnrollment":false,"totpEnrollment":false,"signInToView":false,"changeReview":true,"githubEvidence":false,"tracks":true,"nativeApp":null}}` + "\n"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			cfg := config.Config{ProviderLogin: tc.login, PasswordRegistrationDisabled: tc.registerOff, PasskeyEnrollment: tc.passkeyEnrollment, TOTPEnrollment: tc.totpEnrollment, SignInToViewEnabled: tc.signInToView, ChangeReviewEnabled: tc.changeReview}
			cfg.AgentAccess.Enabled = false
			mux := http.NewServeMux()
			capabilitiesRegistrar(cfg)(mux)
			rec := httptest.NewRecorder()
			mux.ServeHTTP(rec, httptest.NewRequestWithContext(t.Context(), http.MethodGet, "/api/v1/capabilities", nil))
			if rec.Code != http.StatusOK {
				t.Fatalf("status = %d, want 200", rec.Code)
			}
			if got := rec.Body.String(); got != tc.want {
				t.Fatalf("body = %q, want %q", got, tc.want)
			}
		})
	}
}

func TestCapabilitiesRegistrarReportsGitHubEvidenceOnlyWithItsCredentials(t *testing.T) {
	t.Parallel()
	for _, tc := range []struct {
		name     string
		evidence config.GitHubEvidenceConfig
		signIn   config.ProviderLogin
		want     string
	}{
		{"off", config.GitHubEvidenceConfig{}, config.ProviderLogin{GitHub: true}, `"providers":["github"]`},
		{"on", config.GitHubEvidenceConfig{ClientID: "id", ClientSecret: "secret"}, config.ProviderLogin{}, `"providers":[]`},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			mux := http.NewServeMux()
			capabilitiesRegistrar(config.Config{ProviderLogin: tc.signIn, GitHubEvidence: tc.evidence})(mux)
			rec := httptest.NewRecorder()
			mux.ServeHTTP(rec, httptest.NewRequestWithContext(t.Context(), http.MethodGet, "/api/v1/capabilities", nil))
			body := rec.Body.String()
			wantEvidence := `"githubEvidence":` + map[bool]string{true: "true", false: "false"}[tc.evidence.Enabled()]
			if rec.Code != http.StatusOK || !strings.Contains(body, wantEvidence) || !strings.Contains(body, tc.want) {
				t.Fatalf("status=%d body=%s, want %s and %s", rec.Code, body, wantEvidence, tc.want)
			}
		})
	}
}

func TestCapabilitiesRegistrarReportsTheNativeAppOnlyWhenOn(t *testing.T) {
	t.Parallel()
	for _, tc := range []struct {
		name   string
		native config.NativeAppConfig
		want   string
	}{
		{"off", config.NativeAppConfig{IOSAppID: "ABCDE12345.vn.aboutme.app", MinimumBuildIOS: 7, MinimumBuildAndroid: 9}, `"nativeApp":null`},
		{"on", config.NativeAppConfig{Enabled: true, MinimumBuildIOS: 7, MinimumBuildAndroid: 9}, `"nativeApp":{"minimumBuild":{"ios":7,"android":9}}`},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			mux := http.NewServeMux()
			capabilitiesRegistrar(config.Config{NativeApp: tc.native})(mux)
			rec := httptest.NewRecorder()
			mux.ServeHTTP(rec, httptest.NewRequestWithContext(t.Context(), http.MethodGet, "/api/v1/capabilities", nil))
			if rec.Code != http.StatusOK || !strings.Contains(rec.Body.String(), tc.want) {
				t.Fatalf("status=%d body=%s, want %s", rec.Code, rec.Body, tc.want)
			}
		})
	}
}
