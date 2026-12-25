package resumeapi

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/google/uuid"

	schema "danny.vn/aboutme/packages/schema/gen/go"

	"danny.vn/aboutme/apps/server/internal/oauthsrv"
	"danny.vn/aboutme/apps/server/internal/proposal"
	"danny.vn/aboutme/apps/server/internal/resume"
	"danny.vn/aboutme/apps/server/internal/store"
)

type toolHarness struct {
	*proposalHarness
	agent AgentPrincipal
}

func newToolHarness(t *testing.T) *toolHarness {
	t.Helper()
	h := &toolHarness{proposalHarness: newProposalHarness(t)}
	h.service.changeReviewEnabled = true
	h.agent = h.newAgent(t)
	h.grant = h.agent.GrantID()
	h.set(t, `slug = 'tool-' || left(id::text, 8) || right(id::text, 8), live = true, review_enabled = true, revision = revision + 1`)
	return h
}

func (h *toolHarness) newAgent(t *testing.T) AgentPrincipal {
	t.Helper()
	agent := newAgentPrincipalForTest(t, h.resumeAPITestHarness)
	if _, err := h.pool.Exec(h.ctx, `UPDATE oauth_grants SET scopes = 'resumes:read resumes:write projects:read projects:write' WHERE id = $1`, agent.GrantID()); err != nil {
		t.Fatal(err)
	}
	return agent
}

func (h *toolHarness) moveTo(t *testing.T, now time.Time) {
	t.Helper()
	h.at(now)
	if _, err := h.pool.Exec(h.ctx, `UPDATE oauth_tokens SET created_at = $2::timestamptz, expires_at = $2::timestamptz + interval '1 hour',
		family_expires_at = $2::timestamptz + interval '1 day', last_used_at = NULL WHERE grant_id = $1`, h.agent.GrantID(), now); err != nil {
		t.Fatal(err)
	}
}

func (h *toolHarness) set(t *testing.T, assignments string) {
	t.Helper()
	if _, err := h.pool.Exec(h.ctx, `UPDATE resumes SET `+assignments+` WHERE id = $1`, h.resumeID); err != nil {
		t.Fatal(err)
	}
}

func (h *toolHarness) call(t *testing.T, operation AgentOperation, call AgentCall) AgentResponse {
	t.Helper()
	call.Operation, call.ResumeID = operation, h.resumeID.String()
	if call.Revision == "" {
		call.Revision = formatRevision(h.current(t).Revision)
	}
	if call.IdempotencyKey == "" {
		call.IdempotencyKey = uuid.NewString()
	}
	return h.service.ExecuteAgent(h.ctx, h.agent, call)
}

type proposedBody struct {
	Data struct {
		Outcome string                     `json:"outcome"`
		Resume  map[string]json.RawMessage `json:"resume"`
		View    struct {
			Title    string        `json:"title"`
			Lng      string        `json:"lng"`
			Document schema.Resume `json:"document"`
		} `json:"view"`
	} `json:"data"`
}

func (h *toolHarness) proposed(t *testing.T, operation AgentOperation, call AgentCall) proposedBody {
	t.Helper()
	before := h.current(t)
	response := h.call(t, operation, call)
	var body proposedBody
	if err := json.Unmarshal(response.Body, &body); err != nil {
		t.Fatal(err)
	}
	if response.Status != http.StatusOK || body.Data.Outcome != "proposed" || string(body.Data.Resume["revision"]) != `"`+formatRevision(before.Revision)+`"` {
		t.Fatalf("%s = %d %s", operation, response.Status, response.Body)
	}
	if after := h.current(t); after.Revision != before.Revision || after.Title != before.Title {
		t.Fatalf("%s saved revision %d title %q", operation, after.Revision, after.Title)
	}
	return body
}

func (h *toolHarness) refused(t *testing.T, operation AgentOperation, call AgentCall, status int, code string) {
	t.Helper()
	response := h.call(t, operation, call)
	if response.Status != status || errorCodeOf(t, response.Body) != code {
		t.Fatalf("%s = %d %s, want %d %s", operation, response.Status, response.Body, status, code)
	}
}

func rowsOf(t *testing.T, h *toolHarness) [3]int {
	t.Helper()
	return [3]int{
		h.count(t, `SELECT count(*) FROM resume_proposals WHERE resume_id = $1`, h.resumeID),
		h.count(t, `SELECT count(*) FROM resume_proposal_changes c JOIN resume_proposals p ON p.id = c.proposal_id WHERE p.resume_id = $1`, h.resumeID),
		h.count(t, `SELECT count(*) FROM idempotency_records WHERE user_id = $1`, h.userID),
	}
}

func TestToolsEditTheAssistantsOwnView(t *testing.T) {
	h := newToolHarness(t)
	h.proposed(t, AgentUpdateResumeMetadata, AgentCall{Payload: json.RawMessage(`{"title":"Renamed"}`)})
	entry := uuid.NewString()
	upsert := func(role string) AgentCall {
		return AgentCall{SectionKey: "work", Payload: json.RawMessage(`{"entry":{"id":"` + entry + `","jobTitle":"` + role + `"}}`)}
	}
	h.proposed(t, AgentUpsertEntry, upsert("Analyst"))
	body := h.proposed(t, AgentUpsertEntry, upsert("Lead"))
	work := body.Data.View.Document.Content["work"].WorkEntries
	if body.Data.View.Title != "Renamed" || len(work) != 2 || *work[1].JobTitle != "Lead" {
		t.Fatalf("view title %q with %d entries", body.Data.View.Title, len(work))
	}
	if rows := rowsOf(t, h); rows[0] != 1 || rows[1] != 2 {
		t.Fatalf("%d proposals with %d changes, want one with two", rows[0], rows[1])
	}
	body = h.proposed(t, AgentDeleteEntry, AgentCall{SectionKey: "work", EntryID: entry})
	if left := len(body.Data.View.Document.Content["work"].WorkEntries); left != 1 {
		t.Fatalf("%d entries after deleting the proposed one", left)
	}
	h.refused(t, AgentDeleteEntry, AgentCall{SectionKey: "work", EntryID: entry}, http.StatusNotFound, "resume_not_found")

	got := h.call(t, AgentGetResume, AgentCall{})
	var read struct {
		Data   map[string]json.RawMessage `json:"data"`
		Review struct {
			Effective bool `json:"effective"`
		} `json:"review"`
		View *struct {
			Title string `json:"title"`
		} `json:"view"`
	}
	if err := json.Unmarshal(got.Body, &read); err != nil {
		t.Fatal(err)
	}
	if string(read.Data["title"]) != `"Proposal resume"` || !read.Review.Effective || read.View == nil || read.View.Title != "Renamed" {
		t.Fatalf("get_resume = %s", got.Body)
	}
	h.proposed(t, AgentUpdateResumeMetadata, AgentCall{Payload: json.RawMessage(`{"title":"Proposal resume"}`)})
	if rows := rowsOf(t, h); rows[0] != 0 {
		t.Fatalf("a reverted proposal left %d rows", rows[0])
	}
	if got = h.call(t, AgentGetResume, AgentCall{}); strings.Contains(string(got.Body), `"view"`) {
		t.Fatalf("get_resume keeps a view without a proposal: %s", got.Body)
	}
}

func TestProposedAnswerReplaysAndConflictsLikeASave(t *testing.T) {
	h := newToolHarness(t)
	call := AgentCall{IdempotencyKey: uuid.NewString(), Payload: json.RawMessage(`{"title":"Renamed"}`)}
	first := h.call(t, AgentUpdateResumeMetadata, call)
	before := rowsOf(t, h)
	if again := h.call(t, AgentUpdateResumeMetadata, call); again.Status != http.StatusOK || string(again.Body) != string(first.Body) {
		t.Fatalf("replay = %d %s", again.Status, again.Body)
	}
	call.Payload = json.RawMessage(`{"title":"Other"}`)
	h.refused(t, AgentUpdateResumeMetadata, call, http.StatusConflict, "idempotency_key_reuse")
	h.refused(t, AgentUpdateResumeMetadata, AgentCall{Revision: "99", Payload: call.Payload}, http.StatusPreconditionFailed, "revision_mismatch")
	h.refused(t, AgentUpdateResumeMetadata, AgentCall{Payload: json.RawMessage(`{"title":"` + strings.Repeat("a", 161) + `"}`)},
		http.StatusUnprocessableEntity, "document_invalid")
	if after := rowsOf(t, h); after != before {
		t.Fatalf("rows = %v, want %v", after, before)
	}
}

func TestRefusedToolsWriteNothing(t *testing.T) {
	h := newToolHarness(t)
	before := rowsOf(t, h)
	resumes, slug := h.snapshotUserTable(t, "resumes"), *h.current(t).Slug
	h.refused(t, AgentUploadPhoto, AgentCall{File: []byte("not an image")}, http.StatusConflict, "owner_review_required")
	h.refused(t, AgentDeleteResume, AgentCall{}, http.StatusConflict, "owner_review_required")
	objects, _, err := h.service.blobs.ListPage(h.ctx, "resumes/"+h.resumeID.String()+"/", "", 10)
	if err != nil || len(objects) != 0 {
		t.Fatalf("upload left objects %v, %v", objects, err)
	}
	if tombstones := h.count(t, `SELECT count(*) FROM slug_tombstones WHERE slug = $1`, slug); tombstones != 0 {
		t.Fatalf("%d tombstones", tombstones)
	}
	if rowsOf(t, h) != before || h.snapshotUserTable(t, "resumes") != resumes {
		t.Fatal("a refused tool wrote a row")
	}
}

func TestProposalLimitsStopATool(t *testing.T) {
	addEntry := func(size int) AgentCall {
		return AgentCall{SectionKey: "work", Payload: json.RawMessage(
			`{"entry":{"id":"` + uuid.NewString() + `","description":"<p>` + strings.Repeat("a", size) + `</p>"}}`)}
	}
	for name, fill := range map[string]func(*testing.T, *toolHarness){
		"proposal bytes": func(t *testing.T, h *toolHarness) {
			h.propose(t, setHeadline(strings.Repeat("a", proposal.MaxProposalBytes-2000)))
			h.owner(t, func(doc *schema.Resume) { doc.PersonalDetails.Headline = stringPointer("The owner's") })
		},
		"account bytes": func(t *testing.T, h *toolHarness) {
			for range proposal.MaxAccountBytes / proposal.MaxProposalBytes {
				if _, err := h.tryPropose(h.newGrant(t, "Assistant"), setHeadline(strings.Repeat("a", proposal.MaxProposalBytes-200))); err != nil {
					t.Fatal(err)
				}
			}
		},
		"changes": func(t *testing.T, h *toolHarness) {
			h.owner(t, func(doc *schema.Resume) {
				work := make([]schema.WorkEntry, proposal.MaxPendingChanges/4)
				for i := range work {
					work[i].ID = uuid.NewString()
				}
				doc.Content["work"] = schema.NewWorkSection(nil, nil, work)
			})
			for i := range proposal.MaxPendingChanges {
				h.propose(t, func(s *proposal.Snapshot) {
					entry := &s.Doc.Content["work"].WorkEntries[i/4]
					*[]**string{&entry.JobTitle, &entry.Employer, &entry.City, &entry.Country}[i%4] = stringPointer("Changed")
				})
			}
			if rows := rowsOf(t, h); rows[1] != proposal.MaxPendingChanges {
				t.Fatalf("%d changes, want %d", rows[1], proposal.MaxPendingChanges)
			}
		},
	} {
		t.Run(name, func(t *testing.T) {
			h := newToolHarness(t)
			fill(t, h)
			before := rowsOf(t, h)
			h.refused(t, AgentUpsertEntry, addEntry(10_000), http.StatusConflict, "proposal_limit")
			if after := rowsOf(t, h); after != before {
				t.Fatalf("rows = %v, want %v", after, before)
			}
		})
	}
}

type earlierRead struct {
	*resume.Store
	row resume.Resume
}

func (r earlierRead) Get(context.Context, uuid.UUID, uuid.UUID) (resume.Resume, error) {
	return r.row, nil
}

func TestReviewChangingBetweenReadAndWriteSavesNothing(t *testing.T) {
	for name, race := range map[string]struct {
		read func(*resume.Resume)
		now  string
	}{
		"turned off":  {func(row *resume.Resume) { row.ReviewEnabled = true }, `review_enabled = false`},
		"turned on":   {func(row *resume.Resume) { row.ReviewEnabled = false }, `review_enabled = true`},
		"unpublished": {func(row *resume.Resume) { row.Live = true }, `live = false`},
		"published":   {func(row *resume.Resume) { row.Live = false }, `live = true`},
	} {
		t.Run(name, func(t *testing.T) {
			h := newToolHarness(t)
			row := h.current(t)
			race.read(&row)
			h.set(t, race.now)
			h.service.resumes = earlierRead{Store: h.resumes, row: row}
			before, resumes := rowsOf(t, h), h.snapshotUserTable(t, "resumes")
			h.refused(t, AgentUpdateResumeMetadata, AgentCall{Payload: json.RawMessage(`{"title":"Raced"}`)}, http.StatusServiceUnavailable, "public_state_busy")
			if rowsOf(t, h) != before || h.snapshotUserTable(t, "resumes") != resumes {
				t.Fatal("a race wrote a row")
			}
		})
	}
}

func TestWriteWithoutATransitionCannotSaveUnderReview(t *testing.T) {
	for name, tc := range map[string]struct {
		revision int64
		status   int
		code     string
	}{
		"current revision": {0, http.StatusServiceUnavailable, "public_state_busy"},
		"another revision": {1, http.StatusPreconditionFailed, "revision_mismatch"},
	} {
		t.Run(name, func(t *testing.T) {
			h := newToolHarness(t)
			row := h.current(t)
			row.ReviewEnabled = false
			h.service.resumes = earlierRead{Store: h.resumes, row: row}
			ran := false
			spec := mutationSpec{
				RegisteredOperation: "example", RequireMatch: true, Review: reviewProposes, AgentRequired: []oauthsrv.Scope{oauthsrv.ScopeResumesWrite},
				Decode:           func(*http.Request) (boundedInput, error) { return boundedInput{}, nil },
				CanonicalTargets: func(boundedInput) ([]string, error) { return []string{"resume_id", h.resumeID.String()}, nil },
				Run: mutationOperationFunc(func(context.Context, *store.Queries, mutationContext, preparedInput) (mutationRunResult, error) {
					ran = true
					return mutationRunResult{Response: resume.StoredResponse{Status: http.StatusNoContent}}, nil
				}),
			}
			w := httptest.NewRecorder()
			h.service.executeMutation(w, reviewPathRequest(t, h.agent, formatRevision(row.Revision+tc.revision)), spec)
			if ran {
				t.Fatal("the operation ran under review")
			}
			assertRouteError(t, testHTTPResponse{status: w.Code, header: w.Header(), body: w.Body.Bytes()}, tc.status, tc.code)
		})
	}
}

func TestLinkAndRefreshPinTheProjectTheAssistantRead(t *testing.T) {
	h := newToolHarness(t)
	atlas := createLinkProject(t, h.resumeAPITestHarness, h.userID, "pin-atlas", linkProjectDocument("Atlas"))
	beacon := createLinkProject(t, h.resumeAPITestHarness, h.userID, "pin-beacon", linkProjectDocument("Beacon"))
	linked := linkedEntry(atlas.ID, "Atlas, my words")
	h.owner(t, func(doc *schema.Resume) { *doc = withProjectSection(*doc, "projects", linked) })
	h.proposed(t, AgentRefreshProjectEntry, AgentCall{EntryID: linked.ID})
	h.proposed(t, AgentLinkProject, AgentCall{Payload: json.RawMessage(`{"projectId":"` + beacon.ID.String() + `"}`)})
	pending, err := proposal.GrantProposal(h.ctx, h.queries, h.userID, h.grant, h.resumeID, h.service.clock())
	if err != nil || pending == nil || len(pending.Changes) != 2 {
		t.Fatalf("proposal = %+v, %v", pending, err)
	}
	pins := map[uuid.UUID]int64{}
	for _, change := range pending.Changes {
		for _, pin := range change.Projects {
			pins[pin.ID] = pin.Revision
		}
	}
	if len(pins) != 2 || pins[atlas.ID] != atlas.Revision || pins[beacon.ID] != beacon.Revision {
		t.Fatalf("pins = %v", pins)
	}
	h.refused(t, AgentLinkProject, AgentCall{Payload: json.RawMessage(`{"projectId":"` + beacon.ID.String() + `"}`)},
		http.StatusConflict, "project_already_linked")
}

func TestProposedPhotoRemovalKeepsTheObject(t *testing.T) {
	h := newToolHarness(t)
	key := "resumes/" + h.resumeID.String() + "/photo-0123456789abcdef0123456789abcdef.jpg"
	h.set(t, `personal_details = jsonb_set(personal_details, '{photo}', '{"key":"`+key+`"}')`)
	h.proposed(t, AgentDeletePhoto, AgentCall{})
	if jobs := h.count(t, `SELECT count(*) FROM media_deletion_jobs WHERE resume_id = $1`, h.resumeID); jobs != 0 {
		t.Fatalf("a proposed deletion enqueued %d jobs", jobs)
	}
	h.refused(t, AgentUpdatePhotoCrop, AgentCall{Payload: json.RawMessage(`{"crop":{"x":0.1,"y":0.1,"width":0.5,"height":0.5}}`)},
		http.StatusNotFound, "media_not_found")
}

func (h *toolHarness) proposals(t *testing.T) AgentProposals {
	t.Helper()
	response := h.call(t, AgentListProposals, AgentCall{})
	var body struct {
		Data AgentProposals `json:"data"`
	}
	if err := json.Unmarshal(response.Body, &body); err != nil || response.Status != http.StatusOK {
		t.Fatalf("list_proposals = %d %s, %v", response.Status, response.Body, err)
	}
	outside := body.Data
	outside.Proposals = slices.Clone(outside.Proposals)
	for i, listed := range outside.Proposals {
		changes := slices.Clone(listed.Changes)
		for j, change := range changes {
			if change.Claims != nil && change.State != "pending" && change.State != "stale" {
				t.Fatalf("a %s change keeps claims: %s", change.State, response.Body)
			}
			changes[j].Claims = nil
		}
		outside.Proposals[i].Changes = changes
	}
	for place, text := range map[string]string{"outside claims": string(mustResumeTestJSON(t, outside)), "": string(response.Body)} {
		private := []string{"The owner's", "digest", "photo-", "reviewEnabled", "client", `"key"`, `"part"`}
		if place != "" {
			private = append(private, "Private headline", "Private title")
		}
		for _, value := range private {
			if strings.Contains(text, value) {
				t.Fatalf("list_proposals shows %q %s: %s", value, place, response.Body)
			}
		}
	}
	return body.Data
}

func (h *toolHarness) wantOutcomes(t *testing.T, state string, changes ...string) AgentProposal {
	t.Helper()
	listed := h.proposals(t).Proposals
	if len(listed) != 1 || listed[0].State != state || listed[0].Kind != "resume" || listed[0].ResumeID != h.resumeID.String() || len(listed[0].Changes) != len(changes) {
		t.Fatalf("proposals = %+v, want one %s", listed, state)
	}
	for i, change := range listed[0].Changes {
		if change.State != changes[i] || len(change.Parts) == 0 || (change.DecidedAt == nil) != (change.State == "pending" || change.State == "stale") {
			t.Fatalf("change %d = %+v, want %s", i, change, changes[i])
		}
	}
	return listed[0]
}

func TestListProposalsFollowsEachOutcome(t *testing.T) {
	h := newToolHarness(t)
	start := time.Now().UTC()
	step := func(minutes int) { h.moveTo(t, start.Add(time.Duration(minutes)*time.Minute)) }
	if listed := h.proposals(t).Proposals; listed == nil || len(listed) != 0 {
		t.Fatalf("proposals = %#v, want an empty list", listed)
	}
	h.proposed(t, AgentUpdateResumeMetadata, AgentCall{Payload: json.RawMessage(`{"title":"Private title"}`)})
	step(1)
	h.proposed(t, AgentUpdatePersonalDetails, AgentCall{Payload: json.RawMessage(`{"headline":"Private headline"}`)})
	step(2)
	h.proposed(t, AgentUpdateCustomization, AgentCall{Payload: json.RawMessage(`{"deltas":[{"op":"set","path":"pageFormat","value":"letter"}]}`)})
	h.wantOutcomes(t, "pending", "pending", "pending", "pending")

	h.owner(t, func(doc *schema.Resume) { doc.PersonalDetails.Headline = stringPointer("The owner's") })
	h.wantOutcomes(t, "pending", "pending", "stale", "pending")
	pending, err := proposal.GrantProposal(h.ctx, h.queries, h.userID, h.grant, h.resumeID, h.service.clock())
	if err != nil || pending == nil {
		t.Fatal(err)
	}
	if got := h.accept(t, *pending, pending.Changes[0]); got.status != http.StatusOK {
		t.Fatalf("accept = %d %s", got.status, got.body)
	}
	if got := h.reject(t, *pending, pending.Changes[1]); got.status != http.StatusNoContent {
		t.Fatalf("reject = %d %s", got.status, got.body)
	}
	h.wantOutcomes(t, "pending", "accepted", "dismissed", "pending")
	h.moveTo(t, start.Add(proposal.PendingLifetime+time.Hour))
	h.wantOutcomes(t, "expired", "expired")
	h.moveTo(t, start.Add(proposal.PendingLifetime+proposal.OutcomeRetention+time.Hour))
	if listed := h.proposals(t).Proposals; len(listed) != 0 {
		t.Fatalf("an old outcome is still listed: %+v", listed)
	}
}

func TestAgentReadsShowOnlyTheCallingGrant(t *testing.T) {
	h := newToolHarness(t)
	h.proposed(t, AgentUpdateResumeMetadata, AgentCall{Payload: json.RawMessage(`{"title":"Private title"}`)})
	first := h.agent
	h.agent = h.newAgent(t)
	if listed := h.proposals(t).Proposals; len(listed) != 0 {
		t.Fatalf("another grant sees %+v", listed)
	}
	for _, operation := range []AgentOperation{AgentGetResume, AgentListResumes} {
		if body := string(h.call(t, operation, AgentCall{}).Body); strings.Contains(body, "Private title") || strings.Contains(body, `"view"`) {
			t.Fatalf("%s shows another grant's view: %s", operation, body)
		}
	}
	h.agent = first
	if body := string(h.call(t, AgentListResumes, AgentCall{}).Body); !strings.Contains(body, `"review":{"effective":true,"pending_changes":1},"view":{"title":"Private title"`) {
		t.Fatalf("list_resumes = %s", body)
	}
	h.set(t, `review_enabled = false`)
	if body := string(h.call(t, AgentGetResume, AgentCall{}).Body); !strings.Contains(body, `"review":{"effective":false}`) || !strings.Contains(body, "Private title") {
		t.Fatalf("get_resume without effective review = %s", body)
	}
	h.service.changeReviewEnabled = false
	if body := string(h.call(t, AgentGetResume, AgentCall{}).Body); strings.Contains(body, `"review":`) || strings.Contains(body, `"view"`) {
		t.Fatalf("get_resume with the flag off = %s", body)
	}
	if response := h.call(t, AgentListProposals, AgentCall{}); response.Status != http.StatusNotFound {
		t.Fatalf("list_proposals with the flag off = %d", response.Status)
	}
}
