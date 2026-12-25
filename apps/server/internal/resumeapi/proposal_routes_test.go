package resumeapi

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/google/uuid"

	schema "danny.vn/aboutme/packages/schema/gen/go"

	"danny.vn/aboutme/apps/server/internal/auth"
	"danny.vn/aboutme/apps/server/internal/proposal"
)

func (h *proposalHarness) open() *proposalHarness {
	h.service.changeReviewEnabled = true
	return h
}

func proposalPath(resumeID uuid.UUID) string {
	return apiResumePath + "/" + resumeID.String() + "/proposals"
}

func (h *proposalHarness) listRoute(t *testing.T) proposalListJSON {
	t.Helper()
	response := h.request(t, http.MethodGet, proposalPath(h.resumeID), nil, true, false)
	if response.status != http.StatusOK {
		t.Fatalf("list = %d %s", response.status, response.body)
	}
	var envelope struct {
		Data proposalListJSON `json:"data"`
	}
	if err := json.Unmarshal(response.body, &envelope); err != nil {
		t.Fatalf("decode list: %v (%s)", err, response.body)
	}
	return envelope.Data
}

func decisionBody(t *testing.T, changes ...proposal.Change) string {
	t.Helper()
	items := make([]proposalDecisionItem, len(changes))
	for i, change := range changes {
		items[i] = proposalDecisionItem{ID: change.ID.String(), Sequence: change.Sequence}
	}
	return string(mustResumeTestJSON(t, proposalDecisionBody{Changes: items}))
}

func postDecision(t *testing.T, h *resumeAPITestHarness, resumeID, proposalID uuid.UUID, verb, body string,
	revision int64, key uuid.UUID, cookie *http.Cookie, token string,
) testHTTPResponse {
	t.Helper()
	req, err := http.NewRequestWithContext(h.ctx, http.MethodPost,
		h.server.URL+proposalPath(resumeID)+"/"+proposalID.String()+"/"+verb, strings.NewReader(body))
	if err != nil {
		t.Fatal(err)
	}
	req.AddCookie(cookie)
	req.Header.Set("Origin", resumeAPITestOrigin)
	req.Header.Set(auth.CSRFHeaderName, token)
	req.Header.Set("Idempotency-Key", key.String())
	req.Header.Set("Content-Type", "application/json")
	if verb == "accept" {
		req.Header.Set("If-Match", `"r`+strconv.FormatInt(revision, 10)+`"`)
	}
	response, err := h.client.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	return snapshotHTTPResponse(t, response)
}

func (h *proposalHarness) post(t *testing.T, proposalID uuid.UUID, verb, body string, revision int64, key uuid.UUID) testHTTPResponse {
	t.Helper()
	return postDecision(t, h.resumeAPITestHarness, h.resumeID, proposalID, verb, body, revision, key, h.cookie, h.csrfToken)
}

func TestProposalRoutesAnswer404WhileReviewIsOff(t *testing.T) {
	h := newProposalHarness(t)
	pending := h.propose(t, setHeadline("Analyst"))
	assertRouteError(t, h.request(t, http.MethodGet, proposalPath(h.resumeID), nil, true, false), http.StatusNotFound, "resume_not_found")
	for _, verb := range []string{"accept", "reject"} {
		got := h.post(t, pending.ID, verb, decisionBody(t, pending.Changes...), h.current(t).Revision, uuid.New())
		assertRouteError(t, got, http.StatusNotFound, "resume_not_found")
	}
	h.wantState(t, pending.ID, "pending", "pending")
	if count := h.listedCount(t); count != 0 {
		t.Fatalf("pendingChangeCount with the flag off = %d", count)
	}
	h.open()
	if list := h.listRoute(t); len(list.Proposals) != 1 || h.listedCount(t) != 1 {
		t.Fatalf("the hidden proposal did not return: %+v", list)
	}
}

func TestProposalRoutesRefuseAgents(t *testing.T) {
	t.Parallel()
	principal, err := NewAgentPrincipal(uuid.New(), uuid.New(), uuid.New(), [32]byte{1})
	if err != nil {
		t.Fatal(err)
	}
	for _, route := range proposalRoutes() {
		t.Run(route.Operation, func(t *testing.T) {
			r := httptest.NewRequestWithContext(t.Context(), route.Method, concreteRoutePath(route.Pattern), nil)
			r = r.WithContext(contextWithAgentPrincipal(r.Context(), principal))
			w := httptest.NewRecorder()
			route.Handler(&Service{changeReviewEnabled: true}, w, r)
			assertRouteError(t, testHTTPResponse{status: w.Code, body: w.Body.Bytes()}, http.StatusNotFound, "resume_not_found")
		})
	}
}

func TestProposalDecisionBodyIsBounded(t *testing.T) {
	t.Parallel()
	id := "01890f47-7e8a-7b2a-8d70-9a1f2c3d4e63"
	item := `{"id":"` + id + `","sequence":1}`
	many := func(n int) string {
		items := make([]string, n)
		for i := range items {
			items[i] = `{"id":"` + uuid.NewString() + `","sequence":1}`
		}
		return `{"changes":[` + strings.Join(items, ",") + `]}`
	}
	for _, tc := range []struct {
		name, body string
		ok         bool
	}{
		{"one", `{"changes":[` + item + `]}`, true},
		{"two hundred", many(200), true},
		{"none", `{"changes":[]}`, false},
		{"missing", `{}`, false},
		{"too many", many(201), false},
		{"repeated", `{"changes":[` + item + `,` + item + `]}`, false},
		{"zero sequence", `{"changes":[{"id":"` + id + `","sequence":0}]}`, false},
		{"upper case id", `{"changes":[{"id":"` + strings.ToUpper(id) + `","sequence":1}]}`, false},
		{"unknown member", `{"changes":[{"id":"` + id + `","sequence":1,"value":"x"}]}`, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			r := httptest.NewRequestWithContext(t.Context(), http.MethodPost, "/", strings.NewReader(tc.body))
			r.SetPathValue("id", uuid.NewString())
			r.SetPathValue("proposalId", uuid.NewString())
			r.Header.Set("Content-Type", "application/json")
			input, err := decodeProposalDecision(r)
			if (err == nil) != tc.ok {
				t.Fatalf("decode = %v, want ok %t", err, tc.ok)
			}
			if !tc.ok {
				return
			}
			if decision, held := input.Value.(proposalDecisionInput); !held || len(decision.Changes) == 0 {
				t.Fatalf("decoded %+v, want a decision", input.Value)
			}
		})
	}
}

func TestProposalListShowsCurrentAndProposedValues(t *testing.T) {
	h := newProposalHarness(t).open()
	h.propose(t, setHeadline("Analyst"))
	h.at(time.Now().Add(time.Second))
	pending := h.propose(t, setTitle("Renamed"))
	list := h.listRoute(t)
	if list.Revision != strconv.FormatInt(h.current(t).Revision, 10) || len(list.Proposals) != 1 {
		t.Fatalf("list = %+v", list)
	}
	got := list.Proposals[0]
	if got.ID != pending.ID || got.Assistant.Name != "Assistant" || !got.Assistant.Connected || len(got.Changes) != 2 ||
		got.Changes[0].ID != pending.Changes[0].ID || got.Changes[0].Status != "pending" || got.Changes[0].Sequence != 1 {
		t.Fatalf("proposal = %+v", got)
	}
	headline := got.Changes[0].Items[0]
	if headline.Key != "personal:headline" || string(headline.Current) != "null" || string(headline.Proposed) != `"Analyst"` {
		t.Fatalf("item = %+v", headline)
	}

	h.owner(t, func(doc *schema.Resume) { doc.PersonalDetails.Headline = stringPointer("Mine") })
	if _, err := h.pool.Exec(h.ctx, `UPDATE oauth_grants SET revoked_at = now() WHERE id = $1`, h.grant); err != nil {
		t.Fatal(err)
	}
	got = h.listRoute(t).Proposals[0]
	headline = got.Changes[0].Items[0]
	if got.Assistant.Connected || got.Changes[0].Status != "stale" || got.Changes[1].Status != "pending" ||
		headline.Status != "stale" || string(headline.Current) != `"Mine"` {
		t.Fatalf("after the owner edit = %+v", got)
	}
}

func TestProposalListPinsTheProjectContent(t *testing.T) {
	h := newProposalHarness(t).open()
	linked := createLinkProject(t, h.resumeAPITestHarness, h.userID, "proposal-pin", linkProjectDocument("Library"))
	h.owner(t, func(doc *schema.Resume) {
		*doc = withProjectSection(*doc, "project", linkedEntry(uuid.Nil, "One"))
	})
	h.propose(t, func(s *proposal.Snapshot) {
		s.Doc.Content["project"].ProjectEntries[0].ProjectID = stringPointer(linked.ID.String())
	})
	entryID := h.current(t).Doc.Content["project"].ProjectEntries[0].ID
	pins := h.listRoute(t).Proposals[0].Changes[0].Projects
	if len(pins) != 1 || pins[0].ID != linked.ID || pins[0].EntryID != entryID || pins[0].Slug != "proposal-pin" ||
		pins[0].Revision != linked.Revision || pins[0].Status != proposal.PinCurrent || pins[0].Text["en"].Name != "Library" {
		t.Fatalf("pins = %+v", pins)
	}
}

func TestProposalDecisionsThroughTheRoutes(t *testing.T) {
	h := newProposalHarness(t).open()
	h.propose(t, setHeadline("Analyst"))
	h.at(time.Now().Add(time.Second))
	pending := h.propose(t, setTitle("Renamed"))
	revision := h.current(t).Revision
	headline, title := pending.Changes[0], pending.Changes[1]

	assertRouteError(t, h.post(t, pending.ID, "accept", decisionBody(t, headline), revision+1, uuid.New()),
		http.StatusPreconditionFailed, "revision_mismatch")
	wrong := headline
	wrong.Sequence++
	assertRouteError(t, h.post(t, pending.ID, "accept", decisionBody(t, wrong), revision, uuid.New()),
		http.StatusConflict, "proposal_changed")

	key := uuid.New()
	first := h.post(t, pending.ID, "accept", decisionBody(t, headline), revision, key)
	if first.status != http.StatusOK || first.header.Get("ETag") == "" {
		t.Fatalf("accept = %d %s", first.status, first.body)
	}
	if replay := h.post(t, pending.ID, "accept", decisionBody(t, headline), revision, key); replay.status != first.status ||
		string(replay.body) != string(first.body) {
		t.Fatalf("replay = %d %s", replay.status, replay.body)
	}
	if list := h.listRoute(t); len(list.Proposals) != 1 || len(list.Proposals[0].Changes) != 1 {
		t.Fatalf("the other change is not decidable: %+v", list)
	}
	rejected := h.post(t, pending.ID, "reject", decisionBody(t, title), 0, uuid.New())
	if rejected.status != http.StatusNoContent || len(rejected.body) != 0 {
		t.Fatalf("reject = %d %s", rejected.status, rejected.body)
	}
	h.wantState(t, pending.ID, "decided", "accepted", "rejected")
}

func TestProposalAcceptRefusesAStaleChange(t *testing.T) {
	h := newProposalHarness(t).open()
	pending := h.propose(t, setHeadline("Analyst"))
	h.owner(t, func(doc *schema.Resume) { doc.PersonalDetails.Headline = stringPointer("Mine") })
	got := h.post(t, pending.ID, "accept", decisionBody(t, pending.Changes...), h.current(t).Revision, uuid.New())
	assertRouteError(t, got, http.StatusConflict, "proposal_stale")
	h.wantState(t, pending.ID, "pending", "pending")
}

func TestProposalRoutesIsolateAccounts(t *testing.T) {
	h := newProposalHarness(t).open()
	pending := h.propose(t, setHeadline("Analyst"))
	cookie, token := issueAdditionalTestSession(t, h.resumeAPITestHarness)
	list, err := http.NewRequestWithContext(h.ctx, http.MethodGet, h.server.URL+proposalPath(h.resumeID), nil)
	if err != nil {
		t.Fatal(err)
	}
	list.AddCookie(cookie)
	response, err := h.client.Do(list)
	if err != nil {
		t.Fatal(err)
	}
	assertRouteError(t, snapshotHTTPResponse(t, response), http.StatusNotFound, "resume_not_found")

	own := h.createResume(t)
	for _, verb := range []string{"accept", "reject"} {
		foreign := postDecision(t, h.resumeAPITestHarness, h.resumeID, pending.ID, verb, decisionBody(t, pending.Changes...), 1, uuid.New(), cookie, token)
		assertRouteError(t, foreign, http.StatusNotFound, "resume_not_found")
		otherResume := postDecision(t, h.resumeAPITestHarness, own.ID, pending.ID, verb, decisionBody(t, pending.Changes...), own.Revision, uuid.New(), h.cookie, h.csrfToken)
		assertRouteError(t, otherResume, http.StatusNotFound, "resume_not_found")
	}
	h.wantState(t, pending.ID, "pending", "pending")
}

func (h *proposalHarness) listedCount(t *testing.T) int64 {
	t.Helper()
	response := h.request(t, http.MethodGet, apiResumePath, nil, true, false)
	var envelope struct {
		Data []resumeListItemJSON `json:"data"`
	}
	if json.Unmarshal(response.body, &envelope) != nil {
		t.Fatalf("list = %d %s", response.status, response.body)
	}
	for _, item := range envelope.Data {
		if item.ID == h.resumeID {
			return item.PendingChangeCount
		}
	}
	t.Fatalf("resume missing from %s", response.body)
	return 0
}

func TestResumeListCountsPendingAndStaleChanges(t *testing.T) {
	h := newProposalHarness(t).open()
	h.propose(t, setHeadline("Analyst"))
	h.at(time.Now().Add(time.Second))
	h.propose(t, setTitle("Renamed"))
	if _, err := h.tryPropose(h.newGrant(t, "Other"), setTitle("Else")); err != nil {
		t.Fatal(err)
	}
	h.owner(t, func(doc *schema.Resume) { doc.PersonalDetails.Headline = stringPointer("Mine") })
	if count := h.listedCount(t); count != 3 {
		t.Fatalf("pendingChangeCount = %d, want 3", count)
	}
}
