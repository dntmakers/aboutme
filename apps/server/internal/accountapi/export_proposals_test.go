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
						Projects []json.RawMessage `json:"projects"`
					} `json:"changes"`
				} `json:"proposals"`
			} `json:"resumes"`
		} `json:"data"`
	}
	body := response.Body.String()
	if err := json.Unmarshal([]byte(body), &got); err != nil {
		t.Fatal(err)
	}
	if got.Data.ExportVersion != 4 || len(got.Data.Resumes) != 2 {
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
	if strings.Contains(body, "object-sentinel") {
		t.Fatal("export holds the stored photo digest")
	}
}
