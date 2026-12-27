package mcpapi

import (
	"strconv"
	"testing"
)

func (w *reviewWorld) ownerSaves(t *testing.T, query string, args ...any) {
	t.Helper()
	w.exec(t, query, append([]any{w.resume.ID}, args...)...)
	w.exec(t, `UPDATE resumes SET revision = revision + 1 WHERE id = $1`, w.resume.ID)
	w.resume = w.storedResume(t)
}

func TestReviewProject_StaysUnderReviewWhileAPendingLinkIsStale(t *testing.T) {
	section := `jsonb_build_object('projects', content->'projects')`
	remove := `UPDATE resumes SET content = content - 'projects',
		customization = jsonb_set(customization, '{layout,sections,main}', (customization#>'{layout,sections,main}') - 'projects') WHERE id = $1`
	restore := `UPDATE resumes SET content = content || $2::jsonb, customization = $3::jsonb WHERE id = $1`
	for name, link := range map[string]func(*reviewWorld) toolStep{
		"new entry": func(w *reviewWorld) toolStep {
			return toolStep{"link_project", w.write(map[string]any{"project_id": w.beacon.ID.String()})}
		},
		"link on an entry": func(w *reviewWorld) toolStep {
			return toolStep{"link_project", w.write(map[string]any{"project_id": w.beacon.ID.String(), "entry_id": w.plainEntry})}
		},
	} {
		t.Run(name, func(t *testing.T) {
			w := newReviewWorld(t)
			w.call(t, link(w))
			var held, customization string
			if err := w.h.pool.QueryRow(t.Context(), `SELECT `+section+`::text, customization::text FROM resumes WHERE id = $1`, w.resume.ID).Scan(&held, &customization); err != nil {
				t.Fatal(err)
			}
			w.ownerSaves(t, remove)
			w.call(t, toolStep{"update_resume_metadata", w.write(map[string]any{"title": "Any proposing write"})})
			hostile := w.editProject(w.beacon.ID, "beacon", w.beacon.Revision)[0]
			w.requireProposed(t, hostile)
			if revision := w.count(t, `SELECT revision FROM projects WHERE id = $1`, w.beacon.ID); int64(revision) != w.beacon.Revision {
				t.Fatalf("the library project moved to revision %d", revision)
			}
			w.ownerSaves(t, restore, held, customization)
			w.requireProposed(t, w.editProject(w.beacon.ID, "beacon", w.beacon.Revision)[0])
			if pins := w.count(t, `SELECT count(*) FROM resume_proposal_changes c JOIN resume_proposals p ON p.id = c.proposal_id
				WHERE p.resume_id = $1 AND c.projects @> $2::jsonb`, w.resume.ID,
				`[{"id":"`+w.beacon.ID.String()+`","revision":"`+strconv.FormatInt(w.beacon.Revision, 10)+`"}]`); pins != 1 {
				t.Fatalf("%d pins of the project the assistant read, want 1", pins)
			}
		})
	}
}
