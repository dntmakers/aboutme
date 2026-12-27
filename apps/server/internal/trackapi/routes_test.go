package trackapi

import (
	"encoding/json"
	"net/http"
	"reflect"
	"strings"
	"testing"

	"github.com/google/uuid"
)

func TestRoutes_SuccessShapes(t *testing.T) {
	h := newHarness(t)
	created := h.request(t, http.MethodPost, tracksPath, entryBody, uuid.NewString(), "")
	entry := entryOf(t, created)
	if created.Code != 201 || created.Header().Get("ETag") != `"r1"` || created.Header().Get("Location") != tracksPath+"/"+entry.ID.String() {
		t.Fatalf("create = %d %v", created.Code, created.Header())
	}
	if created.Header().Get("Cache-Control") != "no-store, no-transform" {
		t.Fatalf("Cache-Control = %q", created.Header().Get("Cache-Control"))
	}
	if entry.CreatedBy != "owner" || entry.UpdatedBy != "owner" || entry.Revision != 1 || entry.ProjectID != nil {
		t.Fatalf("entry = %+v", entry)
	}
	var raw struct {
		Data map[string]json.RawMessage `json:"data"`
	}
	if err := json.Unmarshal(created.Body.Bytes(), &raw); err != nil || len(raw.Data) != 13 || string(raw.Data["revision"]) != `"1"` || string(raw.Data["projectId"]) != "null" {
		t.Fatalf("entry resource = %s (%v)", created.Body, err)
	}

	path := tracksPath + "/" + entry.ID.String()
	read := h.request(t, http.MethodGet, path, "", "", "")
	if read.Code != 200 || read.Header().Get("ETag") != `"r1"` || entryOf(t, read).Title != "Indexes" {
		t.Fatalf("read = %d %s", read.Code, read.Body)
	}
	replaced := h.request(t, http.MethodPut, path, `{"date":"2026-01-03","kind":"note","title":"Short"}`, uuid.NewString(), `"r1"`)
	after := entryOf(t, replaced)
	if replaced.Code != 200 || replaced.Header().Get("ETag") != `"r2"` || after.Body != "" || len(after.Technologies) != 0 || len(after.Links) != 0 {
		t.Fatalf("replace = %d %s", replaced.Code, replaced.Body)
	}

	listed := h.request(t, http.MethodGet, tracksPath+"?kind=note", "", "", "")
	var list struct {
		Data listData `json:"data"`
	}
	if err := json.Unmarshal(listed.Body.Bytes(), &list); err != nil || listed.Code != 200 || len(list.Data.Entries) != 1 || list.Data.NextCursor != nil || list.Data.Total != 1 || list.Data.Technologies == nil {
		t.Fatalf("list = %d %s (%v)", listed.Code, listed.Body, err)
	}

	deleted := h.request(t, http.MethodDelete, path, "", uuid.NewString(), `"r2"`)
	var removal struct {
		Data map[string]any `json:"data"`
	}
	if err := json.Unmarshal(deleted.Body.Bytes(), &removal); err != nil || deleted.Code != 200 ||
		!reflect.DeepEqual(removal.Data, map[string]any{"id": entry.ID.String(), "deleted": true}) {
		t.Fatalf("delete = %d %s", deleted.Code, deleted.Body)
	}
	assertCode(t, h.request(t, http.MethodGet, path, "", "", ""), 404, "track_entry_not_found")
}

func TestRoutes_StrictInput(t *testing.T) {
	h := newHarness(t)
	for _, query := range []string{"?x=1", "?kind=a", "?limit=0", "?cursor=!", "?kind=note&kind=note"} {
		assertCode(t, h.request(t, http.MethodGet, tracksPath+query, "", "", ""), 400, "request_invalid")
	}
	entry := h.create(t, entryBody)
	path := tracksPath + "/" + entry.ID.String()
	assertCode(t, h.request(t, http.MethodGet, path+"?x=1", "", "", ""), 400, "request_invalid")
	assertCode(t, h.request(t, http.MethodGet, tracksPath+"/not-a-uuid", "", "", ""), 400, "request_invalid")
	assertCode(t, h.request(t, http.MethodGet, tracksPath, "{}", "", ""), 400, "request_invalid")
	assertCode(t, h.request(t, http.MethodPost, tracksPath, `{"Date":"2026-01-02"}`, uuid.NewString(), ""), 400, "request_invalid")
	assertCode(t, h.request(t, http.MethodPost, tracksPath, `{"date":"2026-01-02","kind":"note","title":" "}`, uuid.NewString(), ""), 422, "document_invalid")
	assertCode(t, h.request(t, http.MethodPost, tracksPath, strings.Repeat(" ", 65537), uuid.NewString(), ""), 413, "body_too_large")
	assertCode(t, h.request(t, http.MethodDelete, path, "{}", uuid.NewString(), `"r1"`), 400, "request_invalid")
	assertCode(t, h.request(t, http.MethodPost, tracksPath+"?x=1", entryBody, uuid.NewString(), ""), 400, "request_invalid")
}

func TestRoutes_Methods(t *testing.T) {
	h := newHarness(t)
	for _, test := range []struct{ method, path, allow string }{
		{http.MethodPatch, tracksPath, "GET, POST"},
		{http.MethodDelete, tracksPath, "GET, POST"},
		{http.MethodPost, tracksPath + "/" + uuid.NewString(), "DELETE, GET, PUT"},
	} {
		r := h.request(t, test.method, test.path, "", "", "")
		assertCode(t, r, 405, "method_not_allowed")
		if r.Header().Get("Allow") != test.allow {
			t.Errorf("%s %s Allow = %q", test.method, test.path, r.Header().Get("Allow"))
		}
	}
}
