package skillevidenceapi

import (
	"context"
	"net/http"
	"testing"

	"github.com/google/uuid"
)

func TestRead_UsesOneSnapshot(t *testing.T) {
	h := newHarness(t)
	h.seedResume(t, h.user.ID, "Go")
	project := h.seedProject(t, h.user.ID, "Go")
	h.seedConfirmedEvidence(t, h.user.ID, project)
	deletes := 0
	h.svc.readHook = func() {
		deletes++
		if deletes > 1 {
			return
		}
		if _, err := h.pool.Exec(context.Background(), "DELETE FROM projects WHERE id = $1", project); err != nil {
			t.Error(err)
		}
	}

	read := h.send(t, http.MethodGet, Path, "", h.token)
	if read.Code != http.StatusOK || deletes != 1 {
		t.Fatalf("read = %d %s after %d deletes", read.Code, read.Body.String(), deletes)
	}
	view := decodeView(t, read.Body.Bytes())
	if len(view.Projects) != 1 || view.Projects[0].ID != project || view.Projects[0].ConfirmedEvidence != 1 || view.ProjectCount != 1 {
		t.Fatalf("view = %+v, want the library as it was when the read began", view)
	}
	listed := map[uuid.UUID]bool{view.Projects[0].ID: true}
	for _, skill := range view.Skills {
		for _, match := range skill.Matches {
			if !listed[match.ProjectID] {
				t.Fatalf("match %+v names no listed project", match)
			}
		}
	}
	after := decodeView(t, h.send(t, http.MethodGet, Path, "", h.token).Body.Bytes())
	if after.ProjectCount != 0 || len(after.Skills[0].Matches) != 0 {
		t.Fatalf("view after the delete = %+v", after)
	}
}
