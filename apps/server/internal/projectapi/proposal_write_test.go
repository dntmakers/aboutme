package projectapi

import (
	"encoding/json"
	"net/http"
	"strings"
	"testing"
	"time"

	"github.com/google/uuid"

	"danny.vn/aboutme/apps/server/internal/proposal"
	"danny.vn/aboutme/apps/server/internal/resumeapi"
)

func TestProjectProposal_ProposingChangesNothingPublic(t *testing.T) {
	h := newReviewHarness(t)
	before := h.stored(t)
	_, revoked := holdPublicLease(t, h.harness, h.resume)
	h.propose(t, namedBody("renamed", "Proposed"))
	h.propose(t, "")
	if h.links.saves != 0 || revoked.Load() || h.stored(t) != before {
		t.Fatalf("proposing ran %d saves, drained %t or changed a stored value", h.links.saves, revoked.Load())
	}
	requireFenceAt(t, h.harness, h.resume.ID, h.resume.Revision)
}

func dataField(t *testing.T, body []byte, name string) json.RawMessage {
	t.Helper()
	var envelope struct {
		Data map[string]json.RawMessage `json:"data"`
	}
	if err := json.Unmarshal(body, &envelope); err != nil {
		t.Fatalf("decode %s: %v", body, err)
	}
	return envelope.Data[name]
}

func TestProjectProposal_PathFollowsReviewUnderTheWrite(t *testing.T) {
	setReview := func(h *reviewHarness, t *testing.T, on bool) {
		h.set(t, `UPDATE resumes SET review_enabled = $2 WHERE id = $1`, h.resume.ID, on)
	}
	setLive := func(h *reviewHarness, t *testing.T, on bool) {
		h.set(t, `UPDATE resumes SET live = $2 WHERE id = $1`, h.resume.ID, on)
	}
	for _, tc := range []struct {
		name    string
		start   func(*reviewHarness, *testing.T)
		move    func(*reviewHarness, *testing.T, int)
		outcome string
	}{
		{"turned on", func(h *reviewHarness, t *testing.T) { setReview(h, t, false) },
			func(h *reviewHarness, t *testing.T, _ int) { setReview(h, t, true) }, "proposed"},
		{"turned off", func(*reviewHarness, *testing.T) {},
			func(h *reviewHarness, t *testing.T, _ int) { setReview(h, t, false) }, "saved"},
		{"published", func(h *reviewHarness, t *testing.T) { setLive(h, t, false) },
			func(h *reviewHarness, t *testing.T, _ int) { setLive(h, t, true) }, "proposed"},
		{"unpublished", func(*reviewHarness, *testing.T) {},
			func(h *reviewHarness, t *testing.T, _ int) { setLive(h, t, false) }, "saved"},
		{"keeps moving", func(*reviewHarness, *testing.T) {},
			func(h *reviewHarness, t *testing.T, n int) { setReview(h, t, n%2 == 0) }, "busy"},
	} {
		for _, body := range []string{namedBody("example", "Raced"), ""} {
			t.Run(tc.name, func(t *testing.T) {
				h := newReviewHarness(t)
				tc.start(h, t)
				before, moves := h.stored(t), 0
				h.links.afterPreflight = func() { moves++; tc.move(h, t, moves) }
				response := h.agentEdit(t, body)
				proposals := 0
				if err := h.pool.QueryRow(t.Context(), `SELECT count(*) FROM project_proposals WHERE user_id = $1`, h.user.ID).Scan(&proposals); err != nil {
					t.Fatal(err)
				}
				proposed := string(dataField(t, response.Body, "outcome")) == `"proposed"`
				switch tc.outcome {
				case "proposed":
					if response.Status != http.StatusOK || !proposed || proposals != 1 {
						t.Fatalf("edit = %d %s with %d proposals", response.Status, response.Body, proposals)
					}
				case "saved":
					if response.Status != http.StatusOK || proposed || proposals != 0 || h.stored(t) == before {
						t.Fatalf("edit = %d %s with %d proposals", response.Status, response.Body, proposals)
					}
				default:
					if response.Status != http.StatusServiceUnavailable || !strings.Contains(string(response.Body), "public_state_busy") || moves != reviewAttempts || proposals != 0 {
						t.Fatalf("edit = %d %s after %d reads with %d proposals", response.Status, response.Body, moves, proposals)
					}
				}
			})
		}
	}
}

func TestProjectProposal_PendingLinkAcceptedUnderTheWrite(t *testing.T) {
	h := newReviewHarness(t)
	other := uuid.MustParse(createOther(t, h.harness))
	linked := strings.Replace(string(mustJSON(t, h.resume.Doc.Content)), h.project.String(), other.String(), 1)
	h.project = other
	h.links.afterPreflight = func() {
		h.set(t, `UPDATE resumes SET content = $2::jsonb WHERE id = $1`, h.resume.ID, linked)
	}
	h.propose(t, namedBody("other", "Raced"))
	if h.revision(t) != "1" {
		t.Fatalf("project revision = %s", h.revision(t))
	}
}

func mustJSON(t *testing.T, value any) []byte {
	t.Helper()
	raw, err := json.Marshal(value)
	if err != nil {
		t.Fatal(err)
	}
	return raw
}

func TestProjectProposal_OnePerGrantAndProject(t *testing.T) {
	h := newReviewHarness(t)
	clock := time.Now().UTC().Truncate(time.Microsecond)
	h.svc.now = func() time.Time { return clock }
	h.propose(t, namedBody("example", "First"))
	first := h.list(t).Proposals[0]
	clock = clock.Add(time.Minute)
	h.propose(t, namedBody("example", "First"))
	if again := h.list(t).Proposals[0]; again.Sequence != first.Sequence || !again.UpdatedAt.Equal(first.UpdatedAt) {
		t.Fatalf("an identical write moved the proposal: %+v", again)
	}
	h.propose(t, namedBody("example", "Second"))
	h.propose(t, "")
	deletion := h.list(t).Proposals
	if len(deletion) != 1 || deletion[0].ID != first.ID || deletion[0].Sequence != first.Sequence+2 || deletion[0].Kind != "delete" ||
		string(deletion[0].Proposed) != "null" || !deletion[0].CreatedAt.Equal(first.CreatedAt) || !deletion[0].ExpiresAt.Equal(first.ExpiresAt) ||
		!deletion[0].UpdatedAt.Equal(clock) {
		t.Fatalf("after a deletion = %+v", deletion)
	}
	h.propose(t, namedBody("example", "Third"))
	if update := h.list(t).Proposals; len(update) != 1 || update[0].Kind != "update" || !strings.Contains(string(update[0].Proposed), "Third") {
		t.Fatalf("after an update = %+v", update)
	}
	h.propose(t, projectBody)
	if left := h.list(t).Proposals; len(left) != 0 {
		t.Fatalf("an edit back to the stored values left %+v", left)
	}
}

func TestProjectProposal_EveryAssistantHoldsItsOwn(t *testing.T) {
	h := newReviewHarness(t)
	first := h.agent
	h.propose(t, namedBody("example", "First"))
	h.agent = agentPrincipal(t, h.harness)
	h.propose(t, namedBody("example", "Second"))
	if list := h.list(t); len(list.Proposals) != 2 {
		t.Fatalf("proposals = %+v", list.Proposals)
	}
	read := func(agent resumeapi.AgentPrincipal) string {
		response := h.svc.ExecuteAgent(t.Context(), agent, AgentCall{Operation: AgentGetProject, ProjectID: h.project.String()})
		if response.Status != http.StatusOK || !strings.Contains(string(response.Body), `"review":{"effective":true}`) {
			t.Fatalf("get_project = %d %s", response.Status, response.Body)
		}
		return string(response.Body)
	}
	if body := read(first); !strings.Contains(body, "First") || strings.Contains(body, "Second") {
		t.Fatalf("the first assistant reads %s", body)
	}
	if body := read(h.agent); !strings.Contains(body, "Second") || strings.Contains(body, "First") {
		t.Fatalf("the second assistant reads %s", body)
	}
	h.set(t, `UPDATE projects SET revision = revision + 1 WHERE id = $1`, h.project)
	if body := read(h.agent); strings.Contains(body, `"view"`) {
		t.Fatalf("a stale proposal still gives a view: %s", body)
	}
	listed := h.svc.ExecuteAgent(t.Context(), h.agent, AgentCall{Operation: AgentListProjects})
	if listed.Status != http.StatusOK || strings.Contains(string(listed.Body), "pendingProposalCount") || strings.Contains(string(listed.Body), "Second") {
		t.Fatalf("list_projects = %d %s", listed.Status, listed.Body)
	}
}

func TestProjectProposal_LimitsAndValidation(t *testing.T) {
	h := newReviewHarness(t)
	h.set(t, `INSERT INTO resume_proposals (resume_id, client_name, byte_size, created_at, updated_at, expires_at)
		VALUES ($1, 'Other', $2, now(), now(), now() + interval '1 day')`, h.resume.ID, proposal.MaxAccountBytes-10)
	limited := h.agentEdit(t, namedBody("example", "Too much"))
	if limited.Status != http.StatusConflict || !strings.Contains(string(limited.Body), `"proposal_limit"`) {
		t.Fatalf("over the account limit = %d %s", limited.Status, limited.Body)
	}
	h.propose(t, "")
	h.set(t, `DELETE FROM resume_proposals WHERE resume_id = $1`, h.resume.ID)
	createOther(t, h.harness)
	claims := 0
	h.svc.allowSlug = func(uuid.UUID, time.Time) bool { claims++; return claims == 1 }
	for _, tc := range []struct {
		name, body, code string
		status           int
	}{
		{"invalid document", `{"slug":"example","defaultLanguage":"en","text":{"en":{"name":" "}}}`, "document_invalid", http.StatusUnprocessableEntity},
		{"taken slug", namedBody("other", "X"), "project_slug_taken", http.StatusConflict},
		{"slug limiter", namedBody("fresh", "X"), "rate_limited", http.StatusTooManyRequests},
	} {
		if got := h.agentEdit(t, tc.body); got.Status != tc.status || !strings.Contains(string(got.Body), tc.code) {
			t.Errorf("%s = %d %s", tc.name, got.Status, got.Body)
		}
	}
	if left := h.list(t).Proposals; len(left) != 1 || left[0].Kind != "delete" {
		t.Fatalf("a refused edit changed the proposal: %+v", left)
	}
}

func TestProjectProposal_FlagOffBehavesAsBefore(t *testing.T) {
	h := newReviewHarness(t)
	h.propose(t, namedBody("example", "Hidden"))
	id, _ := h.only(t)
	h.links.LinkedResumes = newHarnessLinksOff(t, h.harness)
	h.svc.changeReview = false
	assertCode(t, h.request(t, http.MethodGet, h.path()+"/proposals", "", "", ""), http.StatusNotFound, "project_not_found")
	for _, verb := range []string{verbAccept, verbReject} {
		assertCode(t, h.decide(t, verb, id, 1, "1", uuid.NewString()), http.StatusNotFound, "project_not_found")
	}
	if listed := h.request(t, http.MethodGet, projectsPath, "", "", "").Body.String(); !strings.Contains(listed, `"pendingProposalCount":0`) {
		t.Fatalf("owner list = %s", listed)
	}
	for _, call := range []AgentCall{{Operation: AgentGetProject, ProjectID: h.project.String()}, {Operation: AgentListProjects}} {
		if body := string(h.svc.ExecuteAgent(t.Context(), h.agent, call).Body); strings.Contains(body, `"review"`) || strings.Contains(body, "Hidden") {
			t.Fatalf("%s = %s", call.Operation, body)
		}
	}
	saved := h.agentEdit(t, namedBody("example", "Saved"))
	if saved.Status != http.StatusOK || strings.Contains(string(saved.Body), "outcome") || h.revision(t) != "2" {
		t.Fatalf("update with the flag off = %d %s", saved.Status, saved.Body)
	}
}
