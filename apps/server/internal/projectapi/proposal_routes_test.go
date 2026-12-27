package projectapi

import (
	"net/http"
	"net/http/httptest"
	"os"
	"slices"
	"strconv"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/google/uuid"
	"gopkg.in/yaml.v3"

	"danny.vn/aboutme/apps/server/internal/proposal"
	"danny.vn/aboutme/apps/server/internal/resume"
	"danny.vn/aboutme/apps/server/internal/resume/docmigrate"
	"danny.vn/aboutme/apps/server/internal/resumeapi"
	"danny.vn/aboutme/apps/server/internal/store"
)

func newHarnessLinksOff(t *testing.T, h *harness) LinkedResumes {
	t.Helper()
	projector := docmigrate.NewIdentityProjector()
	return resumeapi.New(resume.NewStore(h.pool, projector), resume.NewIdempotencyStore(h.pool), projector, nil, resumeapi.Options{
		PublicOrigin: origin, Coordinator: h.coordinator, RecoveryPool: h.pool,
	})
}

func TestProjectProposalRoutesEqualOpenAPI(t *testing.T) {
	raw, err := os.ReadFile("../../../../docs/api/openapi.yaml")
	if err != nil {
		t.Fatal(err)
	}
	var contract struct {
		Paths map[string]map[string]any `yaml:"paths"`
	}
	if err = yaml.Unmarshal(raw, &contract); err != nil {
		t.Fatal(err)
	}
	var want, got []string
	for path, methods := range contract.Paths {
		for method := range methods {
			if strings.HasPrefix(path, "/projects/{id}/proposals") && method != "parameters" {
				want = append(want, strings.ToUpper(method)+" /api/v1"+path)
			}
		}
	}
	for _, route := range (&Service{}).proposalRoutes() {
		got = append(got, route.method+" "+route.path)
	}
	slices.Sort(want)
	slices.Sort(got)
	if len(want) == 0 || !slices.Equal(got, want) {
		t.Fatalf("routes = %v, want %v", got, want)
	}
}

func TestProjectProposalRoutesRefuseAgents(t *testing.T) {
	service := &Service{changeReview: true}
	for _, route := range service.proposalRoutes() {
		r := httptest.NewRequestWithContext(t.Context(), route.method, strings.NewReplacer("{id}", uuid.NewString(), "{proposalId}", uuid.NewString()).Replace(route.path), nil)
		r.Header.Set("Authorization", "Bearer token")
		w := httptest.NewRecorder()
		service.proposalHandler(route).ServeHTTP(w, r)
		assertCode(t, w, http.StatusNotFound, "project_not_found")
	}
}

func TestProjectProposal_ListShowsBothSides(t *testing.T) {
	h := newReviewHarness(t)
	draft := seedLinkedResume(t, h.harness, h.project, "")
	h.propose(t, namedBody("renamed", "Proposed"))
	list := h.list(t)
	item := list.Proposals[0]
	if list.Revision != "1" || !strings.Contains(string(list.Current), `"slug":"example"`) || !slices.Equal(list.PublishedResumeIDs, []uuid.UUID{h.resume.ID}) ||
		slices.Contains(list.PublishedResumeIDs, draft.ID) || item.Kind != "update" || item.Status != "pending" || item.Sequence != 1 ||
		item.Assistant.Name != "Project agent" || !item.Assistant.Connected || !strings.Contains(string(item.Proposed), `"slug":"renamed"`) {
		t.Fatalf("list = %+v", list)
	}
	owner := h.request(t, http.MethodGet, projectsPath, "", "", "").Body.String()
	single := h.request(t, http.MethodGet, h.path(), "", "", "").Body.String()
	if !strings.Contains(owner, `"pendingProposalCount":1`) || strings.Contains(single, "pendingProposalCount") {
		t.Fatalf("owner list = %s\nsingle = %s", owner, single)
	}
	h.set(t, `UPDATE oauth_grants SET revoked_at = now() WHERE id = $1`, h.agent.GrantID())
	h.set(t, `UPDATE projects SET revision = revision + 1 WHERE id = $1`, h.project)
	if item = h.list(t).Proposals[0]; item.Assistant.Connected || item.Status != "stale" {
		t.Fatalf("after revocation and an owner edit = %+v", item)
	}
	h.set(t, `UPDATE project_proposals SET result = '[]' WHERE id = $1`, item.ID)
	h.set(t, `UPDATE projects SET revision = 1 WHERE id = $1`, h.project)
	if item = h.list(t).Proposals[0]; item.Status != "stale" || string(item.Proposed) != "null" {
		t.Fatalf("an unreadable proposal = %+v", item)
	}
	assertCode(t, h.acceptOnly(t), http.StatusConflict, "proposal_stale")
}

func (h *reviewHarness) row(t *testing.T, id uuid.UUID) store.Resume {
	t.Helper()
	return storedRow(t, h.harness, id)
}

func TestProjectProposal_AcceptEqualsTheOwnersSave(t *testing.T) {
	for _, tc := range []struct{ name, body string }{
		{"edit", namedBody("example", "Edited")},
		{"rename", namedBody("renamed", "Edited")},
		{"deletion", ""},
	} {
		t.Run(tc.name, func(t *testing.T) {
			owned, accepted := newReviewHarness(t), newReviewHarness(t)
			drafts := [2]uuid.UUID{}
			for i, h := range []*reviewHarness{owned, accepted} {
				drafts[i] = seedLinkedResume(t, h.harness, h.project, "").ID
				reauthenticate(t, h.harness)
			}
			accepted.propose(t, tc.body)
			_, ownedRevoked := holdPublicLease(t, owned.harness, owned.resume)
			_, acceptedRevoked := holdPublicLease(t, accepted.harness, accepted.resume)
			id, _ := accepted.only(t)

			var direct *httptest.ResponseRecorder
			if tc.body == "" {
				direct = deleteProject(t, owned.harness, owned.project.String(), uuid.NewString(), `"r1"`)
			} else {
				direct = putProject(t, owned.harness, owned.project.String(), tc.body, 1)
			}
			through := accepted.acceptOnly(t)
			if direct.Code != http.StatusOK || through.Code != http.StatusOK {
				t.Fatalf("owner %d %s, accept %d %s", direct.Code, direct.Body, through.Code, through.Body)
			}
			if tc.body == "" && string(dataField(t, through.Body.Bytes(), "project")) != "null" {
				t.Fatalf("accepted deletion = %s", through.Body)
			}
			if direct.Header().Get("ETag") != through.Header().Get("ETag") || ownedRevoked.Load() != acceptedRevoked.Load() {
				t.Fatalf("owner ETag %s drained %t, accept ETag %s drained %t", direct.Header().Get("ETag"), ownedRevoked.Load(), through.Header().Get("ETag"), acceptedRevoked.Load())
			}
			ownedLive, acceptedLive := owned.row(t, owned.resume.ID), accepted.row(t, accepted.resume.ID)
			normal := func(h *reviewHarness, row store.Resume) string {
				content := strings.ReplaceAll(string(row.Content), h.project.String(), "PROJECT")
				for _, entry := range h.resume.Doc.Content["projects"].ProjectEntries {
					content = strings.ReplaceAll(content, entry.ID, "ENTRY")
				}
				return strconv.FormatInt(row.Revision, 10) + content
			}
			if normal(owned, ownedLive) != normal(accepted, acceptedLive) || owned.row(t, drafts[0]).Revision != accepted.row(t, drafts[1]).Revision {
				t.Fatalf("live resume after the owner's save = %s\nafter accept = %s", normal(owned, ownedLive), normal(accepted, acceptedLive))
			}
			requireFenceAt(t, accepted.harness, accepted.resume.ID, acceptedLive.Revision)
			holds := func(h *reviewHarness) (out string) {
				if err := h.pool.QueryRow(t.Context(), `SELECT coalesce(string_agg(slug, ',' ORDER BY slug), '') FROM project_slug_holds WHERE user_id = $1`, h.user.ID).Scan(&out); err != nil {
					t.Fatal(err)
				}
				return out
			}
			if holds(owned) != holds(accepted) {
				t.Fatalf("holds = %q, want %q", holds(accepted), holds(owned))
			}
			accepted.wantState(t, id, proposal.StateAccepted)
		})
	}
}

func TestProjectProposal_AcceptAsksForRecentSignIn(t *testing.T) {
	for _, body := range []string{namedBody("renamed", "X"), ""} {
		h := newReviewHarness(t)
		h.set(t, `UPDATE sessions SET reauthenticated_at = now() - interval '1 hour' WHERE id = $1`, h.session.ID)
		h.propose(t, body)
		id, _ := h.only(t)
		before := h.stored(t)
		assertCode(t, h.acceptOnly(t), http.StatusForbidden, "reauth_required")
		h.wantState(t, id, "pending")
		if h.stored(t) != before {
			t.Fatal("a refused accept changed a stored value")
		}
	}
	h := newReviewHarness(t)
	h.set(t, `UPDATE sessions SET reauthenticated_at = now() - interval '1 hour' WHERE id = $1`, h.session.ID)
	h.propose(t, namedBody("example", "Text only"))
	if got := h.acceptOnly(t); got.Code != http.StatusOK {
		t.Fatalf("a text edit = %d %s", got.Code, got.Body)
	}
}

func TestProjectProposal_AcceptTakesOnlyWhatTheOwnerSaw(t *testing.T) {
	h := newReviewHarness(t)
	h.propose(t, namedBody("example", "First"))
	id, sequence := h.only(t)
	h.propose(t, namedBody("example", "Second"))
	assertCode(t, h.decide(t, verbAccept, id, sequence, "1", uuid.NewString()), http.StatusConflict, "proposal_changed")
	assertCode(t, h.decide(t, verbReject, id, sequence, "", uuid.NewString()), http.StatusConflict, "proposal_changed")
	assertCode(t, h.decide(t, verbAccept, uuid.New(), sequence, "1", uuid.NewString()), http.StatusNotFound, "project_not_found")
	if edited := putProject(t, h.harness, h.project.String(), namedBody("example", "Owner"), 1); edited.Code != http.StatusOK {
		t.Fatalf("owner edit = %d %s", edited.Code, edited.Body)
	}
	assertCode(t, h.decide(t, verbAccept, id, sequence+1, "1", uuid.NewString()), http.StatusPreconditionFailed, "revision_mismatch")
	assertCode(t, h.decide(t, verbAccept, id, sequence+1, "2", uuid.NewString()), http.StatusConflict, "proposal_stale")
	h.wantState(t, id, "pending")

	h.propose(t, namedBody("example", "Third"))
	id, sequence = h.only(t)
	key := uuid.NewString()
	first := h.decide(t, verbAccept, id, sequence, "2", key)
	if again := h.decide(t, verbAccept, id, sequence, "2", key); first.Code != http.StatusOK || again.Code != first.Code || again.Body.String() != first.Body.String() {
		t.Fatalf("accept = %d %s, replay = %d %s", first.Code, first.Body, again.Code, again.Body)
	}
	assertCode(t, h.decide(t, verbAccept, id, sequence+1, "2", key), http.StatusConflict, "idempotency_key_reuse")
	assertCode(t, h.decide(t, verbAccept, id, sequence, "3", uuid.NewString()), http.StatusConflict, "proposal_changed")
}

func TestProjectProposal_ExpiredCannotBeDecided(t *testing.T) {
	h := newReviewHarness(t)
	h.propose(t, namedBody("example", "Old"))
	id, sequence := h.only(t)
	h.set(t, `UPDATE project_proposals SET created_at = created_at - interval '15 days', expires_at = now() - interval '1 hour' WHERE id = $1`, id)
	for _, verb := range []string{verbAccept, verbReject} {
		assertCode(t, h.decide(t, verb, id, sequence, "1", uuid.NewString()), http.StatusConflict, "proposal_changed")
	}
	if left := h.list(t).Proposals; len(left) != 0 {
		t.Fatalf("an expired proposal is listed: %+v", left)
	}
	h.propose(t, namedBody("example", "New"))
	h.wantState(t, id, proposal.StateExpired)
}

func TestProjectProposal_RejectClosesWithoutSaving(t *testing.T) {
	h := newReviewHarness(t)
	h.propose(t, namedBody("example", "First"))
	id, sequence := h.only(t)
	before := h.stored(t)
	withMatch := h.request(t, http.MethodPost, h.path()+"/proposals/"+id.String()+"/reject", `{"sequence":1}`, uuid.NewString(), `"r1"`)
	assertCode(t, withMatch, http.StatusBadRequest, "precondition_not_supported")
	if got := h.decide(t, verbReject, id, sequence, "", uuid.NewString()); got.Code != http.StatusNoContent || got.Body.Len() != 0 || h.stored(t) != before {
		t.Fatalf("reject = %d %s", got.Code, got.Body)
	}
	h.wantState(t, id, proposal.StateRejected)

	h.propose(t, namedBody("example", "Second"))
	id, sequence = h.only(t)
	h.set(t, `UPDATE projects SET revision = revision + 1 WHERE id = $1`, h.project)
	if got := h.decide(t, verbReject, id, sequence, "", uuid.NewString()); got.Code != http.StatusNoContent {
		t.Fatalf("dismiss = %d %s", got.Code, got.Body)
	}
	h.wantState(t, id, proposal.StateDismissed)
}

func TestProjectProposal_DeletionDismissesTheOthers(t *testing.T) {
	for _, byOwner := range []bool{true, false} {
		h := newReviewHarness(t)
		reauthenticate(t, h.harness)
		h.propose(t, namedBody("example", "Another assistant's"))
		other, _ := h.only(t)
		first := h.agent
		h.agent = agentPrincipal(t, h.harness)
		h.propose(t, "")
		var deletion uuid.UUID
		var sequence int64
		for _, item := range h.list(t).Proposals {
			if item.Kind == "delete" {
				deletion, sequence = item.ID, item.Sequence
			}
		}
		if byOwner {
			if got := deleteProject(t, h.harness, h.project.String(), uuid.NewString(), `"r1"`); got.Code != http.StatusOK {
				t.Fatalf("owner deletion = %d %s", got.Code, got.Body)
			}
			h.wantState(t, deletion, proposal.StateDismissed)
		} else {
			if got := h.decide(t, verbAccept, deletion, sequence, "1", uuid.NewString()); got.Code != http.StatusOK {
				t.Fatalf("accept = %d %s", got.Code, got.Body)
			}
			h.wantState(t, deletion, proposal.StateAccepted)
			h.wantOutcome(t, h.agent, "accepted")
			h.set(t, `UPDATE project_proposals SET created_at = created_at - interval '6 days 23 hours', closed_at = closed_at - interval '6 days 23 hours' WHERE id = $1`, deletion)
			h.wantOutcome(t, h.agent, "accepted")
			h.set(t, `UPDATE project_proposals SET created_at = created_at - interval '2 hours', closed_at = closed_at - interval '2 hours' WHERE id = $1`, deletion)
			h.wantOutcome(t, h.agent, "")
		}
		h.wantState(t, other, proposal.StateDismissed)
		h.wantOutcome(t, first, "dismissed")
	}
}

func (h *reviewHarness) wantOutcome(t *testing.T, agent resumeapi.AgentPrincipal, want string) {
	t.Helper()
	resumes, ok := h.links.LinkedResumes.(*resumeapi.Service)
	if !ok {
		t.Fatal("the harness has no resume service")
	}
	response := resumes.ExecuteAgent(t.Context(), agent, resumeapi.AgentCall{Operation: resumeapi.AgentListProposals})
	body := string(response.Body)
	if response.Status != http.StatusOK || strings.Contains(body, "Another assistant's") ||
		want == "" && body != `{"data":{"proposals":[]}}` ||
		want != "" && (!strings.Contains(body, `"state":"`+want+`"`) || !strings.Contains(body, `"project_id":"`+h.project.String()+`"`)) {
		t.Fatalf("list_proposals = %d %s, want %q", response.Status, body, want)
	}
}

func TestProjectProposal_AccountsStayApart(t *testing.T) {
	h, other := newReviewHarness(t), newReviewHarness(t)
	h.propose(t, namedBody("example", "Private"))
	id, sequence := h.only(t)
	own := other.project
	for _, project := range []uuid.UUID{h.project, own} {
		other.project = project
		for _, verb := range []string{verbAccept, verbReject} {
			assertCode(t, other.decide(t, verb, id, sequence, "1", uuid.NewString()), http.StatusNotFound, "project_not_found")
		}
	}
	assertCode(t, other.request(t, http.MethodGet, h.path()+"/proposals", "", "", ""), http.StatusNotFound, "project_not_found")
	foreign := other.svc.ExecuteAgent(t.Context(), other.agent, AgentCall{
		Operation: AgentDeleteProject, ProjectID: h.project.String(), Revision: "1", IdempotencyKey: uuid.NewString(),
	})
	if foreign.Status != http.StatusNotFound {
		t.Fatalf("deleting another account's project = %d %s", foreign.Status, foreign.Body)
	}
	h.wantState(t, id, "pending")
}

func TestProjectProposal_AcceptRacesTheOtherWriters(t *testing.T) {
	for name, writer := range map[string]func(*testing.T, *reviewHarness, uuid.UUID){
		"a tool call": func(t *testing.T, h *reviewHarness, _ uuid.UUID) {
			h.svc.ExecuteAgent(t.Context(), h.agent, AgentCall{
				Operation: AgentUpdateProject, ProjectID: h.project.String(), Revision: "1", IdempotencyKey: uuid.NewString(), Payload: []byte(namedBody("example", "Unseen")),
			})
		},
		"the owner's save": func(t *testing.T, h *reviewHarness, _ uuid.UUID) {
			putProject(t, h.harness, h.project.String(), namedBody("example", "Owner"), 1)
		},
		"the sweep": func(t *testing.T, h *reviewHarness, _ uuid.UUID) {
			if _, err := h.q.ExpireProjectProposalsPage(t.Context(), store.ExpireProjectProposalsPageParams{Now: time.Now().Add(15 * 24 * time.Hour), PageLimit: 1000}); err != nil {
				t.Error(err)
			}
		},
	} {
		t.Run(name, func(t *testing.T) {
			for range 5 {
				h := newReviewHarness(t)
				h.propose(t, namedBody("example", "Seen"))
				id, sequence := h.only(t)
				var accepted *httptest.ResponseRecorder
				var wait sync.WaitGroup
				wait.Go(func() { accepted = h.decide(t, verbAccept, id, sequence, "1", uuid.NewString()) })
				wait.Go(func() { writer(t, h, id) })
				wait.Wait()
				stored := h.request(t, http.MethodGet, h.path(), "", "", "").Body.String()
				if strings.Contains(stored, "Unseen") || strings.Contains(stored, `"Seen"`) != (accepted.Code == http.StatusOK) {
					t.Fatalf("accept = %d %s, stored %s", accepted.Code, accepted.Body, stored)
				}
				if accepted.Code != http.StatusOK && accepted.Code != http.StatusConflict && accepted.Code != http.StatusPreconditionFailed {
					t.Fatalf("a losing accept = %d %s", accepted.Code, accepted.Body)
				}
			}
		})
	}
}

func TestProjectProposal_EvidenceWriteMakesItStale(t *testing.T) {
	h := newReviewHarness(t)
	h.propose(t, namedBody("example", "Before the evidence"))
	id, sequence := h.only(t)
	h.svc.evidence = enabledEvidence{}
	evidence := uuid.New()
	h.set(t, `INSERT INTO project_evidence (id, project_id, position, kind, repository_id, item_id, url, repository_name, title, item_date, checked_at, checked_binding, rule_met)
		VALUES ($1, $2, 0, 'repository', 7, 7, 'https://github.com/ada/atlas', 'ada/atlas', 'atlas', now(), now(), 1, true)`, evidence, h.project)
	removed := h.request(t, http.MethodDelete, h.path()+"/evidence/"+evidence.String(), "", uuid.NewString(), `"r1"`)
	if removed.Code != http.StatusOK {
		t.Fatalf("evidence write = %d %s", removed.Code, removed.Body)
	}
	assertCode(t, h.decide(t, verbAccept, id, sequence, h.revision(t), uuid.NewString()), http.StatusConflict, "proposal_stale")
}
