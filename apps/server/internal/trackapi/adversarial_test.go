package trackapi

import (
	"net/http"
	"strings"
	"testing"

	"github.com/google/uuid"
)

func TestTracks_AnotherAccountsEntryAndProjectAnswerAsMissing(t *testing.T) {
	h := newHarness(t)
	entry := h.create(t, entryBody)
	other := h.newAccount(t)
	path := tracksPath + "/" + entry.ID.String()
	missing := tracksPath + "/" + uuid.NewString()
	for _, target := range []string{path, missing} {
		for _, test := range []struct{ method, body, key, match string }{
			{http.MethodGet, "", "", ""},
			{http.MethodPut, entryBody, uuid.NewString(), `"r1"`},
			{http.MethodDelete, "", uuid.NewString(), `"r1"`},
		} {
			assertCode(t, h.serve(h.httpRequest(t, other, test.method, target, test.body, test.key, test.match)), 404, "track_entry_not_found")
		}
	}
	listed := h.serve(h.httpRequest(t, other, http.MethodGet, tracksPath, "", "", ""))
	if listed.Code != 200 || strings.Contains(listed.Body.String(), entry.ID.String()) || !strings.Contains(listed.Body.String(), `"total":0`) {
		t.Fatalf("other account list = %s", listed.Body)
	}
	foreign := h.project(t, other.user.ID, "foreign")
	for _, projectID := range []uuid.UUID{foreign.ID, uuid.New()} {
		assertCode(t, h.request(t, http.MethodPost, tracksPath, withProject(entryBody, projectID), uuid.NewString(), ""), 404, "project_not_found")
		assertCode(t, h.request(t, http.MethodPut, path, withProject(entryBody, projectID), uuid.NewString(), `"r1"`), 404, "project_not_found")
	}
	if got := entryOf(t, h.request(t, http.MethodGet, path, "", "", "")); got.Revision != 1 || got.ProjectID != nil {
		t.Fatalf("entry changed: %+v", got)
	}
}

func TestTracks_SessionCSRFAndOrigin(t *testing.T) {
	h := newHarness(t)
	entry := h.create(t, entryBody)
	path := tracksPath + "/" + entry.ID.String()
	writes := []struct{ method, path, body, match string }{
		{http.MethodPost, tracksPath, entryBody, ""},
		{http.MethodPut, path, entryBody, `"r1"`},
		{http.MethodDelete, path, "", `"r1"`},
	}
	for _, target := range []string{tracksPath, path} {
		assertCode(t, h.serve(h.httpRequest(t, account{}, http.MethodGet, target, "", "", "")), 401, "session_required")
	}
	for _, write := range writes {
		assertCode(t, h.serve(h.httpRequest(t, account{}, write.method, write.path, write.body, uuid.NewString(), write.match)), 401, "session_required")
		noToken := h.httpRequest(t, h.account, write.method, write.path, write.body, uuid.NewString(), write.match)
		noToken.Header.Del("X-CSRF-Token")
		assertCode(t, h.serve(noToken), 403, "csrf_rejected")
		foreign := h.httpRequest(t, h.account, write.method, write.path, write.body, uuid.NewString(), write.match)
		foreign.Header.Set("Origin", "https://evil.example.test")
		assertCode(t, h.serve(foreign), 403, "csrf_rejected")
	}
}
