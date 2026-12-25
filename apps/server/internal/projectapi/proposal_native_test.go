package projectapi

import (
	"net/http"
	"net/http/httptest"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/google/uuid"

	"danny.vn/aboutme/apps/server/internal/auth"
	"danny.vn/aboutme/apps/server/internal/testutil"
)

func TestProjectProposalRoutes_TellAnAppFromAnAssistant(t *testing.T) {
	sessions := auth.NewSessionManager(nil)
	sessions.SetNativeAccess(true)
	service := &Service{changeReview: true, sessions: sessions}
	for _, route := range service.proposalRoutes() {
		for token, want := range map[string]int{"amat_token": http.StatusNotFound, "amrt_token": http.StatusNotFound, "invalid": http.StatusInternalServerError} {
			path := strings.NewReplacer("{id}", uuid.NewString(), "{proposalId}", uuid.NewString()).Replace(route.path)
			r := httptest.NewRequestWithContext(t.Context(), route.method, path, nil)
			r.Header.Set("Authorization", "Bearer "+token)
			w := httptest.NewRecorder()
			service.proposalHandler(route).ServeHTTP(w, r)
			if w.Code != want {
				t.Errorf("%s with %s = %d, want %d", route.operation, token, w.Code, want)
			}
		}
	}
}

func TestProjectProposal_AppAcceptAsksForRecentSignIn(t *testing.T) {
	for name, tc := range map[string]struct {
		body string
		code int
	}{
		"rename":    {namedBody("renamed", "X"), http.StatusForbidden},
		"deletion":  {"", http.StatusForbidden},
		"text edit": {namedBody("example", "Text only"), http.StatusOK},
	} {
		t.Run(name, func(t *testing.T) {
			h := newReviewHarness(t)
			h.svc.sessions.SetNativeAccess(true)
			app := testutil.IssueNativeSession(t, h.q, h.user.ID, time.Now())
			h.set(t, `UPDATE sessions SET reauthenticated_at = now() - interval '1 hour' WHERE id = $1`, app.ID)
			h.propose(t, tc.body)
			id, sequence := h.only(t)
			accept := func() *httptest.ResponseRecorder {
				r := httptest.NewRequestWithContext(t.Context(), http.MethodPost, h.path()+"/proposals/"+id.String()+"/accept",
					strings.NewReader(`{"sequence":`+strconv.FormatInt(sequence, 10)+`}`))
				r.RemoteAddr = "127.0.0.1:3000"
				r.Header.Set("Authorization", "Bearer "+app.AccessToken)
				r.Header.Set("Content-Type", "application/json")
				r.Header.Set("Idempotency-Key", uuid.NewString())
				r.Header.Set("If-Match", `"r`+h.revision(t)+`"`)
				w := httptest.NewRecorder()
				h.mux.ServeHTTP(w, r)
				return w
			}
			before, got := h.stored(t), accept()
			if tc.code == http.StatusOK {
				if got.Code != http.StatusOK {
					t.Fatalf("accept = %d %s", got.Code, got.Body)
				}
				return
			}
			assertCode(t, got, tc.code, "reauth_required")
			h.wantState(t, id, "pending")
			if h.stored(t) != before {
				t.Fatal("a refused accept changed a stored value")
			}
			h.set(t, `UPDATE sessions SET reauthenticated_at = now() WHERE id = $1`, app.ID)
			if got = accept(); got.Code != http.StatusOK {
				t.Fatalf("accept after a recent sign-in = %d %s", got.Code, got.Body)
			}
		})
	}
}
