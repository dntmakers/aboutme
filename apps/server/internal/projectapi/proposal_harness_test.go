package projectapi

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strconv"
	"testing"
	"time"

	"github.com/google/uuid"

	"danny.vn/aboutme/apps/server/internal/resume"
	"danny.vn/aboutme/apps/server/internal/resumeapi"
)

type watchedLinks struct {
	LinkedResumes
	afterPreflight func()
	saves          int
}

func (l *watchedLinks) ProjectUnderReview(ctx context.Context, owner, id uuid.UUID) (bool, error) {
	under, err := l.LinkedResumes.ProjectUnderReview(ctx, owner, id)
	if l.afterPreflight != nil {
		l.afterPreflight()
	}
	return under, err
}

func (l *watchedLinks) ReplaceProject(ctx context.Context, replacement resumeapi.ProjectReplacement) (resume.ExecuteResult, error) {
	l.saves++
	return l.LinkedResumes.ReplaceProject(ctx, replacement)
}

func (l *watchedLinks) RemoveProject(ctx context.Context, removal resumeapi.ProjectRemoval) (resume.ExecuteResult, error) {
	l.saves++
	return l.LinkedResumes.RemoveProject(ctx, removal)
}

type reviewHarness struct {
	*harness
	links   *watchedLinks
	agent   resumeapi.AgentPrincipal
	project uuid.UUID
	resume  resume.Resume
}

func newReviewHarness(t *testing.T) *reviewHarness {
	t.Helper()
	h := &reviewHarness{harness: newHarnessWith(t, true)}
	h.links = &watchedLinks{LinkedResumes: h.svc.links}
	h.svc.links = h.links
	h.agent = agentPrincipal(t, h.harness)
	h.project = uuid.MustParse(idOf(t, h.create(t)))
	h.resume = seedLinkedResume(t, h.harness, h.project, "review-"+uuid.NewString()[:8])
	return h
}

func (h *reviewHarness) path() string { return projectsPath + "/" + h.project.String() }

func namedBody(slug, name string) string {
	return `{"slug":"` + slug + `","defaultLanguage":"en","text":{"en":{"name":"` + name + `"}}}`
}

func (h *reviewHarness) revision(t *testing.T) string {
	t.Helper()
	var revision int64
	if err := h.pool.QueryRow(t.Context(), `SELECT revision FROM projects WHERE id = $1`, h.project).Scan(&revision); err != nil {
		t.Fatal(err)
	}
	return strconv.FormatInt(revision, 10)
}

func (h *reviewHarness) agentEdit(t *testing.T, body string) resumeapi.AgentResponse {
	t.Helper()
	call := AgentCall{Operation: AgentDeleteProject, ProjectID: h.project.String(), Revision: h.revision(t), IdempotencyKey: uuid.NewString()}
	if body != "" {
		call.Operation, call.Payload = AgentUpdateProject, []byte(body)
	}
	return h.svc.ExecuteAgent(t.Context(), h.agent, call)
}

func (h *reviewHarness) propose(t *testing.T, body string) {
	t.Helper()
	response := h.agentEdit(t, body)
	var envelope struct {
		Data struct {
			Outcome        string            `json:"outcome"`
			ChangedResumes []json.RawMessage `json:"changedResumes"`
		} `json:"data"`
	}
	if err := json.Unmarshal(response.Body, &envelope); err != nil || response.Status != http.StatusOK ||
		envelope.Data.Outcome != outcomeProposed || envelope.Data.ChangedResumes == nil || len(envelope.Data.ChangedResumes) != 0 {
		t.Fatalf("proposing edit = %d %s, %v", response.Status, response.Body, err)
	}
}

func (h *reviewHarness) list(t *testing.T) proposalListBody {
	t.Helper()
	response := h.request(t, http.MethodGet, h.path()+"/proposals", "", "", "")
	var envelope struct {
		Data proposalListBody `json:"data"`
	}
	if err := json.Unmarshal(response.Body.Bytes(), &envelope); err != nil || response.Code != http.StatusOK {
		t.Fatalf("list = %d %s, %v", response.Code, response.Body, err)
	}
	return envelope.Data
}

type proposalListBody struct {
	Revision           string          `json:"revision"`
	Current            json.RawMessage `json:"current"`
	PublishedResumeIDs []uuid.UUID     `json:"publishedResumeIds"`
	Proposals          []struct {
		ID        uuid.UUID `json:"id"`
		Assistant struct {
			Name      string `json:"name"`
			Connected bool   `json:"connected"`
		} `json:"assistant"`
		CreatedAt time.Time       `json:"createdAt"`
		UpdatedAt time.Time       `json:"updatedAt"`
		ExpiresAt time.Time       `json:"expiresAt"`
		Sequence  int64           `json:"sequence"`
		Kind      string          `json:"kind"`
		Status    string          `json:"status"`
		Proposed  json.RawMessage `json:"proposed"`
	} `json:"proposals"`
}

func (h *reviewHarness) decide(t *testing.T, verb string, id uuid.UUID, sequence int64, revision, key string) *httptest.ResponseRecorder {
	t.Helper()
	match := ""
	if verb == verbAccept {
		match = `"r` + revision + `"`
	}
	return h.request(t, http.MethodPost, h.path()+"/proposals/"+id.String()+"/"+verb, `{"sequence":`+strconv.FormatInt(sequence, 10)+`}`, key, match)
}

func (h *reviewHarness) only(t *testing.T) (id uuid.UUID, sequence int64) {
	t.Helper()
	list := h.list(t)
	if len(list.Proposals) != 1 {
		t.Fatalf("proposals = %+v, want one", list.Proposals)
	}
	return list.Proposals[0].ID, list.Proposals[0].Sequence
}

func (h *reviewHarness) acceptOnly(t *testing.T) *httptest.ResponseRecorder {
	t.Helper()
	id, sequence := h.only(t)
	return h.decide(t, verbAccept, id, sequence, h.revision(t), uuid.NewString())
}

func (h *reviewHarness) stored(t *testing.T) string {
	t.Helper()
	var rows string
	if err := h.pool.QueryRow(t.Context(), `SELECT string_agg(row_text, '|' ORDER BY row_text) FROM (
		SELECT 'project ' || p::text AS row_text FROM projects p WHERE p.user_id = $1
		UNION ALL SELECT 'resume ' || r::text FROM resumes r WHERE r.user_id = $1
		UNION ALL SELECT 'evidence ' || e::text FROM project_evidence e JOIN projects p ON p.id = e.project_id WHERE p.user_id = $1
		UNION ALL SELECT 'hold ' || s::text FROM project_slug_holds s WHERE s.user_id = $1
	) rows`, h.user.ID).Scan(&rows); err != nil {
		t.Fatal(err)
	}
	return rows
}

func (h *reviewHarness) wantState(t *testing.T, id uuid.UUID, want string) {
	t.Helper()
	var state string
	var cleared bool
	if err := h.pool.QueryRow(t.Context(), `SELECT state, result IS NULL AND claims IS NULL AND byte_size = 0 FROM project_proposals WHERE id = $1`, id).Scan(&state, &cleared); err != nil {
		t.Fatal(err)
	}
	if state != want || !cleared && want != "pending" {
		t.Fatalf("proposal is %s, cleared %t, want %s", state, cleared, want)
	}
}

func (h *reviewHarness) set(t *testing.T, query string, args ...any) {
	t.Helper()
	if _, err := h.pool.Exec(t.Context(), query, args...); err != nil {
		t.Fatal(err)
	}
}
