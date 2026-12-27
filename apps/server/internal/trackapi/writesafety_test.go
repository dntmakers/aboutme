package trackapi

import (
	"encoding/json"
	"net/http"
	"testing"

	"github.com/google/uuid"

	"danny.vn/aboutme/apps/server/internal/track"
)

func TestTracks_Preconditions(t *testing.T) {
	h := newHarness(t)
	entry := h.create(t, entryBody)
	path := tracksPath + "/" + entry.ID.String()
	for _, method := range []string{http.MethodPut, http.MethodDelete} {
		body := ""
		if method == http.MethodPut {
			body = entryBody
		}
		assertCode(t, h.request(t, method, path, body, uuid.NewString(), ""), 428, "precondition_required")
		for _, match := range []string{"1", `"1"`, `"r01"`, `"r0"`, `W/"r1"`} {
			assertCode(t, h.request(t, method, path, body, uuid.NewString(), match), 400, "precondition_malformed")
		}
		stale := h.request(t, method, path, body, uuid.NewString(), `"r2"`)
		assertCode(t, stale, 412, "revision_mismatch")
		var details struct {
			Error struct {
				Details struct {
					Revision string      `json:"revision"`
					Entry    track.Entry `json:"entry"`
				} `json:"details"`
			} `json:"error"`
		}
		if err := json.Unmarshal(stale.Body.Bytes(), &details); err != nil || details.Error.Details.Revision != "1" || details.Error.Details.Entry.ID != entry.ID {
			t.Fatalf("details = %s (%v)", stale.Body, err)
		}
		assertCode(t, h.request(t, method, path, body, "", `"r1"`), 400, "idempotency_key_required")
		assertCode(t, h.request(t, method, path, body, "nope", `"r1"`), 400, "idempotency_key_invalid")
	}
	assertCode(t, h.request(t, http.MethodPost, tracksPath, entryBody, uuid.NewString(), `"r1"`), 400, "precondition_not_supported")
}

func TestTracks_ReplayAndKeyReuse(t *testing.T) {
	h := newHarness(t)
	key := uuid.NewString()
	first := h.request(t, http.MethodPost, tracksPath, entryBody, key, "")
	again := h.request(t, http.MethodPost, tracksPath, entryBody, key, "")
	if first.Code != 201 || again.Code != 201 || first.Body.String() != again.Body.String() || again.Header().Get("Location") != first.Header().Get("Location") {
		t.Fatalf("replay = %d %s, %d %s", first.Code, first.Body, again.Code, again.Body)
	}
	assertCode(t, h.request(t, http.MethodPost, tracksPath, `{"date":"2026-01-02","kind":"note","title":"Other"}`, key, ""), 409, "idempotency_key_reuse")
	entry := entryOf(t, first)
	path := tracksPath + "/" + entry.ID.String()
	deleteKey := uuid.NewString()
	for range 2 {
		if r := h.request(t, http.MethodDelete, path, "", deleteKey, `"r1"`); r.Code != 200 {
			t.Fatalf("delete = %d %s", r.Code, r.Body)
		}
	}
}
