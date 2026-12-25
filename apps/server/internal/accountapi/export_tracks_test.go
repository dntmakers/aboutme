package accountapi

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/google/uuid"

	"danny.vn/aboutme/apps/server/internal/store"
	"danny.vn/aboutme/apps/server/internal/track"
)

func seedTrackEntry(t *testing.T, q *store.Queries, owner uuid.UUID, date, title string) track.Entry {
	t.Helper()
	entry, err := track.NewStore().CreateTx(t.Context(), q, owner, track.Content{
		Date: date, Kind: "note", Title: title, Body: "a < b\nline two", Technologies: []string{"Go"},
		Links: []track.Link{{URL: "https://example.test/a?b=1&c=2", Label: "Notes"}},
	}, track.WriterOwner, time.Date(2026, 9, 6, 0, 0, 0, 0, time.UTC))
	if err != nil {
		t.Fatalf("seed track entry: %v", err)
	}
	return entry
}

func TestExport_HoldsEveryTrackEntryNewestFirst(t *testing.T) {
	h := newExportTestHarness(t)
	older := seedTrackEntry(t, h.q, h.user.ID, "2026-01-01", "Older")
	first := seedTrackEntry(t, h.q, h.user.ID, "2026-02-01", "First of the day")
	second := seedTrackEntry(t, h.q, h.user.ID, "2026-02-01", "Second of the day")

	response := h.request(t, http.MethodGet, ExportPath, nil)
	if response.Code != http.StatusOK {
		t.Fatalf("status=%d body=%s", response.Code, response.Body.String())
	}
	var bundle struct {
		Data struct {
			ExportVersion int           `json:"exportVersion"`
			Tracks        []track.Entry `json:"tracks"`
		} `json:"data"`
	}
	if err := json.Unmarshal(response.Body.Bytes(), &bundle); err != nil {
		t.Fatal(err)
	}
	if bundle.Data.ExportVersion != 6 || len(bundle.Data.Tracks) != 3 {
		t.Fatalf("bundle=%s", response.Body.String())
	}
	for i, want := range []track.Entry{second, first, older} {
		got := bundle.Data.Tracks[i]
		if got.ID != want.ID || got.Title != want.Title || got.Body != want.Body || got.Revision != 1 ||
			got.CreatedBy != track.WriterOwner || len(got.Links) != 1 || got.Links[0] != want.Links[0] {
			t.Fatalf("entry %d = %+v, want %+v", i, got, want)
		}
	}
}

func TestExport_EmptyTracksArray(t *testing.T) {
	h := newExportTestHarness(t)
	response := h.request(t, http.MethodGet, ExportPath, nil)
	var bundle struct {
		Data struct {
			Tracks []json.RawMessage `json:"tracks"`
		} `json:"data"`
	}
	if err := json.Unmarshal(response.Body.Bytes(), &bundle); err != nil {
		t.Fatal(err)
	}
	if response.Code != http.StatusOK || bundle.Data.Tracks == nil || len(bundle.Data.Tracks) != 0 {
		t.Fatalf("export=%s", response.Body.String())
	}
}

func TestDeleteAccountRemovesTrackEntries(t *testing.T) {
	env := newDeletionEnvironment(t)
	seedTrackEntry(t, env.queries, env.user.ID, "2026-01-01", "Gone with the account")
	recorder := httptest.NewRecorder()
	env.service.DeleteHandler().ServeHTTP(recorder, authenticatedDeleteRequest(env))
	if recorder.Code != http.StatusNoContent {
		t.Fatalf("DELETE /me = %d %s", recorder.Code, recorder.Body.String())
	}
	var rows int
	if err := env.service.pool.QueryRow(env.ctx, "SELECT count(*) FROM track_entries WHERE user_id = $1", env.user.ID).Scan(&rows); err != nil || rows != 0 {
		t.Fatalf("track entries after account deletion = %d, %v", rows, err)
	}
}
