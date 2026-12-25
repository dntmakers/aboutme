package trackapi

import (
	"net/http"
	"testing"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"danny.vn/aboutme/apps/server/internal/project"
)

func TestTracks_ProjectDeletionClearsTheLinkAndKeepsTheEntry(t *testing.T) {
	h := newHarness(t)
	linked := h.project(t, h.user.ID, "atlas")
	entry := h.create(t, withProject(entryBody, linked.ID))
	if entry.ProjectID == nil || *entry.ProjectID != linked.ID {
		t.Fatalf("entry = %+v", entry)
	}
	err := pgx.BeginFunc(t.Context(), h.pool, func(tx pgx.Tx) error {
		q := h.q.WithTx(tx)
		if _, lockErr := q.LockUserForResumeWrite(t.Context(), h.user.ID); lockErr != nil {
			return lockErr
		}
		return project.NewStore().DeleteTx(t.Context(), q, h.user.ID, linked.ID, linked.Revision, h.svc.now())
	})
	if err != nil {
		t.Fatal(err)
	}
	path := tracksPath + "/" + entry.ID.String()
	after := entryOf(t, h.request(t, http.MethodGet, path, "", "", ""))
	if after.ProjectID != nil || after.Revision != entry.Revision {
		t.Fatalf("after project deletion = %+v", after)
	}
	assertCode(t, h.request(t, http.MethodPut, path, withProject(entryBody, linked.ID), uuid.NewString(), `"r1"`), 404, "project_not_found")
}
