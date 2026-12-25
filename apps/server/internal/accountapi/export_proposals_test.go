package accountapi

import (
	"encoding/json"
	"net/http"
	"strings"
	"testing"
	"time"

	"github.com/google/uuid"
)

func (h *exportTestHarness) seedProposal(t *testing.T, resumeID uuid.UUID, name string, expiresAt time.Time) {
	t.Helper()
	proposalID := uuid.New()
	created := time.Date(2026, 9, 5, 0, 0, 0, 0, time.UTC)
	if _, err := h.pool.Exec(h.ctx, `INSERT INTO resume_proposals
		(id, resume_id, client_name, next_sequence, byte_size, created_at, updated_at, expires_at)
		VALUES ($1, $2, $3, 2, 1, $4, $4, $5)`, proposalID, resumeID, name, created, expiresAt); err != nil {
		t.Fatal(err)
	}
	if _, err := h.pool.Exec(h.ctx, `INSERT INTO resume_proposal_changes
		(proposal_id, sequence, part_keys, parts, projects, schema_version, created_at, updated_at)
		VALUES ($1, 1, '{personal:headline,photo:object}',
			'[{"key":"personal:headline","result":"Proposed headline"},{"key":"photo:object","base":{"digest":"object-sentinel"}}]'::jsonb,
			'[]'::jsonb, 2, $2, $2)`, proposalID, created); err != nil {
		t.Fatal(err)
	}
}

func TestExportCarriesPendingProposals(t *testing.T) {
	h := newExportTestHarness(t)
	row := h.insertResume(t, "Reviewed", false, nil)
	other := h.insertResume(t, "Untouched", false, nil)
	now := time.Date(2026, 9, 6, 0, 0, 0, 0, time.UTC)
	h.seedProposal(t, row.ID, "Assistant", now.Add(time.Hour))
	h.seedProposal(t, row.ID, "Expired assistant", now)
	if _, err := h.pool.Exec(h.ctx, `UPDATE resumes SET review_enabled = false WHERE id = $1`, other.ID); err != nil {
		t.Fatal(err)
	}
	response := h.request(t, http.MethodGet, ExportPath, nil)
	if response.Code != http.StatusOK {
		t.Fatalf("status=%d: %s", response.Code, response.Body.String())
	}
	var got struct {
		Data struct {
			ExportVersion int `json:"exportVersion"`
			Resumes       []struct {
				ID            uuid.UUID `json:"id"`
				ReviewEnabled bool      `json:"reviewEnabled"`
				Proposals     []struct {
					AssistantName string `json:"assistantName"`
					Changes       []struct {
						Sequence int64 `json:"sequence"`
						Parts    []struct {
							Key    string          `json:"key"`
							Base   json.RawMessage `json:"base"`
							Result json.RawMessage `json:"result"`
						} `json:"parts"`
						Projects []json.RawMessage            `json:"projects"`
						Claims   []map[string]json.RawMessage `json:"claims"`
					} `json:"changes"`
				} `json:"proposals"`
			} `json:"resumes"`
		} `json:"data"`
	}
	body := response.Body.String()
	if err := json.Unmarshal([]byte(body), &got); err != nil {
		t.Fatal(err)
	}
	if got.Data.ExportVersion != 6 || len(got.Data.Resumes) != 2 {
		t.Fatalf("version=%d, resumes=%d", got.Data.ExportVersion, len(got.Data.Resumes))
	}
	reviewed, untouched := got.Data.Resumes[0], got.Data.Resumes[1]
	if reviewed.ID != row.ID || !reviewed.ReviewEnabled || untouched.ReviewEnabled ||
		untouched.Proposals == nil || len(untouched.Proposals) != 0 {
		t.Fatalf("resumes = %+v", got.Data.Resumes)
	}
	if len(reviewed.Proposals) != 1 || reviewed.Proposals[0].AssistantName != "Assistant" || len(reviewed.Proposals[0].Changes) != 1 {
		t.Fatalf("proposals = %+v", reviewed.Proposals)
	}
	change := reviewed.Proposals[0].Changes[0]
	if change.Sequence != 1 || change.Projects == nil || len(change.Parts) != 2 || change.Parts[0].Base != nil ||
		string(change.Parts[0].Result) != `"Proposed headline"` || string(change.Parts[1].Base) != "true" || change.Parts[1].Result != nil {
		t.Fatalf("change = %+v", change)
	}
	if len(change.Claims) != 1 || string(change.Claims[0]["part"]) != `"personal:headline"` ||
		string(change.Claims[0]["source"]) != "null" || change.Claims[0]["key"] != nil {
		t.Fatalf("claims = %v", change.Claims)
	}
	if strings.Contains(body, "object-sentinel") {
		t.Fatal("export holds the stored photo digest")
	}
}

func TestExportKeepsAProposalItCannotRead(t *testing.T) {
	h := newExportTestHarness(t)
	row := h.insertResume(t, "Reviewed", false, nil)
	h.seedProposal(t, row.ID, "Assistant", time.Date(2026, 9, 6, 1, 0, 0, 0, time.UTC))
	if _, err := h.pool.Exec(h.ctx, `UPDATE resume_proposal_changes SET part_keys = '{customization:colors.gone,photo:gone}',
		parts = '[{"key":"customization:colors.gone","result":"red"},{"key":"photo:gone","base":{"digest":"object-sentinel"}}]'::jsonb
		WHERE proposal_id IN (SELECT id FROM resume_proposals WHERE resume_id = $1)`, row.ID); err != nil {
		t.Fatal(err)
	}
	response := h.request(t, http.MethodGet, ExportPath, nil)
	body := response.Body.String()
	if response.Code != http.StatusOK || !strings.Contains(body, `{"key":"customization:colors.gone","result":"red"}`) ||
		!strings.Contains(body, `{"key":"photo:gone"}`) || strings.Contains(body, "object-sentinel") {
		t.Fatalf("status=%d: %s", response.Code, body)
	}
}

func TestExportCarriesPendingProjectProposals(t *testing.T) {
	h := newExportTestHarness(t)
	var projectID, otherID uuid.UUID
	for _, item := range []struct {
		slug string
		id   *uuid.UUID
	}{{"atlas", &projectID}, {"beacon", &otherID}} {
		slug, id := item.slug, item.id
		if err := h.pool.QueryRow(h.ctx, `INSERT INTO projects (user_id, slug, document, created_at)
			VALUES ($1, $2, '{"defaultLanguage":"en","text":{"en":{"name":"Stored"}}}', CASE WHEN $2 = 'atlas' THEN now() - interval '1 day' ELSE now() END)
			RETURNING id`, h.user.ID, slug).Scan(id); err != nil {
			t.Fatal(err)
		}
	}
	created, now := time.Date(2026, 9, 5, 0, 0, 0, 0, time.UTC), time.Date(2026, 9, 6, 0, 0, 0, 0, time.UTC)
	const result = `{"slug":"atlas-two","document":{"defaultLanguage":"en","text":{"en":{"name":"Proposed"}}}}`
	seed := func(name, kind string, result any, age time.Duration, expiresAt time.Time, closedAt *time.Time) {
		state := "pending"
		if closedAt != nil {
			state = "rejected"
		}
		if _, err := h.pool.Exec(h.ctx, `INSERT INTO project_proposals
			(user_id, project_id, client_name, kind, state, sequence, base_revision, result, byte_size, created_at, updated_at, expires_at, closed_at)
			VALUES ($1, $2, $3, $4, $5, 3, 9, $6::text::jsonb, CASE WHEN $6::text IS NULL THEN 0 ELSE 1 END, $7, $7, $8, $9)`,
			h.user.ID, projectID, name, kind, state, result, created.Add(-age), expiresAt, closedAt); err != nil {
			t.Fatal(err)
		}
	}
	seed("Second", "delete", nil, 0, now.Add(time.Hour), nil)
	seed("First", "update", result, time.Hour, now.Add(time.Hour), nil)
	seed("Expired", "update", result, 0, now, nil)
	seed("Closed", "update", nil, 0, now.Add(time.Hour), &created)

	response := h.request(t, http.MethodGet, ExportPath, nil)
	if response.Code != http.StatusOK {
		t.Fatalf("status=%d: %s", response.Code, response.Body.String())
	}
	var got struct {
		Data struct {
			Projects []struct {
				Proposals []map[string]json.RawMessage `json:"proposals"`
			} `json:"projects"`
		} `json:"data"`
	}
	if err := json.Unmarshal(response.Body.Bytes(), &got); err != nil {
		t.Fatal(err)
	}
	if len(got.Data.Projects) != 2 || len(got.Data.Projects[0].Proposals) != 2 || got.Data.Projects[1].Proposals == nil || len(got.Data.Projects[1].Proposals) != 0 {
		t.Fatalf("projects = %+v", got.Data.Projects)
	}
	for i, want := range []map[string]string{
		{"assistantName": `"First"`, "kind": `"update"`, "sequence": "3", "baseRevision": `"9"`, "result": result},
		{"assistantName": `"Second"`, "kind": `"delete"`, "sequence": "3", "baseRevision": `"9"`, "result": "null"},
	} {
		item := got.Data.Projects[0].Proposals[i]
		for field, value := range want {
			if string(item[field]) != value {
				t.Errorf("proposal %d %s = %s, want %s", i, field, item[field], value)
			}
		}
		if len(item) != 10 || item["claims"] == nil || item["id"] == nil || item["createdAt"] == nil || item["updatedAt"] == nil || item["expiresAt"] == nil {
			t.Errorf("proposal %d fields = %v", i, item)
		}
	}
}
