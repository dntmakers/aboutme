package mcpapi

import (
	"strings"
	"testing"

	"danny.vn/aboutme/apps/server/internal/projectapi"
	"danny.vn/aboutme/apps/server/internal/resumeapi"
)

func sourceCall(t *testing.T, changeReview bool, name, source string) string {
	t.Helper()
	proposed := strings.Replace(staticProposedBody, `"outcome":"proposed",`,
		`"outcome":"proposed","unsourced_claims":[{"field":"description","line":"Cut 9%","reasons":["number"],"numbers":["9%"],"source":null}],`, 1)
	handler, raw := newStaticMCPServer(t, staticAllScopes, ServerDependencies{
		Resumes:  cannedResumes{resumeapi.AgentUpsertEntry: proposed, resumeapi.AgentUpdatePersonalDetails: proposed},
		Projects: cannedProjects{projectapi.AgentUpdateProject: staticProposedProject}, ChangeReviewEnabled: changeReview,
	})
	arguments := strings.TrimSuffix(staticToolArguments()[name], "}") + `,"source":` + source + `}`
	return staticAnswer(t, handler, raw, "tools/call", `{"name":"`+name+`","arguments":`+arguments+`}`)
}

func TestSourceInput(t *testing.T) {
	t.Parallel()
	for _, name := range []string{"upsert_entry", "update_personal_details", "update_project"} {
		for _, source := range []string{`{"kind":"owner_statement"}`, `{"kind":"resume","note":"Old CV"}`} {
			if body := sourceCall(t, true, name, source); strings.Contains(body, `"isError":true`) {
				t.Errorf("%s with %s = %s", name, source, body)
			}
			if body := sourceCall(t, false, name, source); !strings.Contains(body, "validation_failed") {
				t.Errorf("%s with the flag off and %s = %s", name, source, body)
			}
		}
		for _, source := range []string{
			`{"kind":"job_post","note":"Acme role"}`, `{"note":"Old CV"}`, `{"kind":"resume"}`, `{"kind":"resume","note":7}`,
			`{"kind":"resume","note":"Old CV","text":"x"}`, `{"kind":"owner_statement","note":"refused-note"}`,
			`{"kind":"resume","note":"see https://refused-note.example"}`, `"owner_statement"`,
		} {
			body := sourceCall(t, true, name, source)
			if !strings.Contains(body, "validation_failed") || strings.Contains(body, "refused-note") {
				t.Errorf("%s with %s = %s", name, source, body)
			}
		}
	}
	if body := sourceCall(t, true, "upsert_entry", `{"kind":"owner_statement"}`); !strings.Contains(body, `"unsourced_claims":[{`) {
		t.Errorf("proposed write = %s", body)
	}
}
