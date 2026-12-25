package resumeapi

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"danny.vn/aboutme/apps/server/internal/auth"
)

func TestResumeProposalRoutes_TellAnAppFromAnAssistant(t *testing.T) {
	t.Parallel()
	for name, tc := range map[string]struct {
		native bool
		tokens map[string]int
	}{
		"native access on": {true, map[string]int{
			"amat_token": http.StatusNotFound, "amrt_token": http.StatusNotFound, "invalid": http.StatusUnauthorized,
		}},
		"native access off": {false, map[string]int{
			"amat_token": http.StatusNotFound, "amna_token": http.StatusNotFound, "invalid": http.StatusNotFound,
		}},
	} {
		sessions := auth.NewSessionManager(nil)
		sessions.SetNativeAccess(tc.native)
		mux := http.NewServeMux()
		New(nil, nil, nil, nil, Options{SessionManager: sessions, PublicOrigin: resumeAPITestOrigin, ChangeReviewEnabled: true}).RegisterRoutes(mux)
		for _, route := range proposalRoutes() {
			for token, want := range tc.tokens {
				r := httptest.NewRequestWithContext(t.Context(), route.Method, concreteRoutePath(route.Pattern), nil)
				r.RemoteAddr = "127.0.0.1:3000"
				r.Header.Set("Authorization", "Bearer "+token)
				w := httptest.NewRecorder()
				mux.ServeHTTP(w, r)
				if w.Code != want {
					t.Errorf("%s: %s with %s = %d, want %d", name, route.Operation, token, w.Code, want)
				}
			}
		}
	}
}
