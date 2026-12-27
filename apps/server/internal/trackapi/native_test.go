package trackapi

import (
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/google/uuid"

	"danny.vn/aboutme/apps/server/internal/auth"
	"danny.vn/aboutme/apps/server/internal/resume"
	"danny.vn/aboutme/apps/server/internal/testutil"
)

func TestTracks_EveryRouteSelectsBearerMode(t *testing.T) {
	t.Parallel()
	sessions := auth.NewSessionManager(nil)
	sessions.SetNativeAccess(true)
	pass := func(next http.Handler) http.Handler { return next }
	mux := http.NewServeMux()
	New(nil, resume.NewIdempotencyStore(nil), Options{Sessions: sessions, PublicOrigin: origin, ReadLimit: pass, WriteLimit: pass}).RegisterRoutes(mux)
	item := tracksPath + "/" + uuid.NewString()
	for _, route := range []struct{ method, path string }{
		{http.MethodGet, tracksPath},
		{http.MethodPost, tracksPath},
		{http.MethodGet, item},
		{http.MethodPut, item},
		{http.MethodDelete, item},
	} {
		r := httptest.NewRequestWithContext(t.Context(), route.method, route.path, nil)
		r.Header.Set("Authorization", "Bearer invalid")
		rec := httptest.NewRecorder()
		mux.ServeHTTP(rec, r)
		if rec.Code != http.StatusUnauthorized || rec.Header().Get("WWW-Authenticate") != "Bearer" {
			t.Errorf("%s %s = %d, WWW-Authenticate %q, want 401 and Bearer", route.method, route.path, rec.Code, rec.Header().Get("WWW-Authenticate"))
		}
	}
}

func (h *harness) nativeRequest(t *testing.T, token, method, path, body, key, match string) *http.Request {
	t.Helper()
	r := h.httpRequest(t, account{}, method, path, body, key, match)
	r.Header.Del("Origin")
	r.Header.Set("Authorization", "Bearer "+token)
	return r
}

func TestTracks_NativeSessionActsAsTheOwner(t *testing.T) {
	h := newHarness(t)
	h.svc.sessions.SetNativeAccess(true)
	token := testutil.IssueNativeSession(t, h.q, h.user.ID, time.Now()).AccessToken

	key := uuid.NewString()
	created := h.serve(h.nativeRequest(t, token, http.MethodPost, tracksPath, entryBody, key, ""))
	entry := entryOf(t, created)
	if created.Code != http.StatusCreated || entry.CreatedBy != "owner" || entry.UpdatedBy != "owner" {
		t.Fatalf("create = %d %s", created.Code, created.Body)
	}
	replayed := h.request(t, http.MethodPost, tracksPath, entryBody, key, "")
	if replayed.Code != http.StatusCreated || replayed.Body.String() != created.Body.String() {
		t.Fatalf("browser replay of the app's key = %d %s", replayed.Code, replayed.Body)
	}
	path := tracksPath + "/" + entry.ID.String()
	for _, step := range []struct{ method, path, body, key, match string }{
		{http.MethodGet, tracksPath, "", "", ""},
		{http.MethodGet, path, "", "", ""},
		{http.MethodPut, path, entryBody, uuid.NewString(), `"r1"`},
		{http.MethodDelete, path, "", uuid.NewString(), `"r2"`},
	} {
		if rec := h.serve(h.nativeRequest(t, token, step.method, step.path, step.body, step.key, step.match)); rec.Code != http.StatusOK {
			t.Fatalf("%s %s = %d %s", step.method, step.path, rec.Code, rec.Body)
		}
	}
}

func TestTracks_NativeTokenNeverSharesARequestWithACookie(t *testing.T) {
	h := newHarness(t)
	token := testutil.IssueNativeSession(t, h.q, h.user.ID, time.Now()).AccessToken

	for _, enabled := range []bool{true, false} {
		h.svc.sessions.SetNativeAccess(enabled)
		for name, target := range map[string]string{"list": tracksPath, "item": tracksPath + "/" + uuid.NewString()} {
			r := h.nativeRequest(t, token, http.MethodGet, target, "", "", "")
			if enabled {
				r.AddCookie(&http.Cookie{Name: "__Host-session", Value: h.token})
			}
			rec := h.serve(r)
			assertCode(t, rec, http.StatusUnauthorized, "session_required")
			if challenged := rec.Header().Get("WWW-Authenticate") == "Bearer"; challenged != enabled {
				t.Errorf("%s with native access %v: WWW-Authenticate = %q", name, enabled, rec.Header().Get("WWW-Authenticate"))
			}
		}
	}
}
