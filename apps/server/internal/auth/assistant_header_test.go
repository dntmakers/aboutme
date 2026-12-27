package auth_test

import (
	"crypto/rand"
	"net/http"
	"net/http/httptest"
	"testing"

	"danny.vn/aboutme/apps/server/internal/auth"
	"danny.vn/aboutme/apps/server/internal/oauthsrv"
)

func TestRefusesAuthorization_TellsAnAppFromAnAssistant(t *testing.T) {
	t.Parallel()
	assistant := map[oauthsrv.TokenKind]string{}
	for _, kind := range []oauthsrv.TokenKind{oauthsrv.TokenKindAccess, oauthsrv.TokenKindRefresh} {
		raw, _, err := oauthsrv.NewToken(kind, rand.Reader)
		if err != nil {
			t.Fatal(err)
		}
		assistant[kind] = raw
	}
	const app = "Bearer amna_AAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAA"
	for name, tc := range map[string]struct {
		values            []string
		whileOn, whileOff bool
	}{
		"no header":                     {nil, false, false},
		"app token":                     {[]string{app}, false, true},
		"unknown token":                 {[]string{"Bearer invalid"}, false, true},
		"another scheme":                {[]string{"Basic x"}, false, true},
		"empty header":                  {[]string{""}, false, true},
		"assistant access token":        {[]string{"Bearer " + assistant[oauthsrv.TokenKindAccess]}, true, true},
		"assistant refresh token":       {[]string{"Bearer " + assistant[oauthsrv.TokenKindRefresh]}, true, true},
		"assistant token, lower case":   {[]string{"bearer  " + assistant[oauthsrv.TokenKindAccess]}, true, true},
		"assistant token, no scheme":    {[]string{assistant[oauthsrv.TokenKindAccess]}, true, true},
		"assistant token after an app":  {[]string{app, "Bearer " + assistant[oauthsrv.TokenKindAccess]}, true, true},
		"assistant token in one header": {[]string{app + ", Bearer " + assistant[oauthsrv.TokenKindAccess]}, true, true},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			r := httptest.NewRequestWithContext(t.Context(), http.MethodGet, "/", nil)
			for _, value := range tc.values {
				r.Header.Add("Authorization", value)
			}
			for enabled, want := range map[bool]bool{true: tc.whileOn, false: tc.whileOff} {
				sessions := auth.NewSessionManager(nil)
				sessions.SetNativeAccess(enabled)
				if got := auth.RefusesAuthorization(sessions, r); got != want {
					t.Errorf("with native access %v: refused = %v, want %v", enabled, got, want)
				}
			}
			if got := auth.RefusesAuthorization(nil, r); got != tc.whileOff {
				t.Errorf("without a session manager: refused = %v, want %v", got, tc.whileOff)
			}
		})
	}
}
