package resumeapi

import (
	"encoding/json"
	"net/http"
	"slices"
	"sync"
	"testing"
	"time"

	"github.com/google/uuid"

	schema "danny.vn/aboutme/packages/schema/gen/go"

	"danny.vn/aboutme/apps/server/internal/project"
	"danny.vn/aboutme/apps/server/internal/proposal"
	"danny.vn/aboutme/apps/server/internal/store"
)

func workEntryIDs(t *testing.T, h *proposalHarness) []string {
	t.Helper()
	var ids []string
	for _, entry := range h.current(t).Doc.Content["work"].WorkEntries {
		ids = append(ids, entry.ID)
	}
	return ids
}

func TestRelatedChangesAreDecidedTogetherAfterTheOwnersRevert(t *testing.T) {
	for _, verb := range []string{"accept", "reject"} {
		t.Run(verb, func(t *testing.T) {
			h := newProposalHarness(t).open()
			kept, removed, inserted := uuid.NewString(), uuid.NewString(), uuid.NewString()
			employer := func(value string) func(*schema.Resume) {
				return func(doc *schema.Resume) {
					for i := range doc.Content["work"].WorkEntries {
						if entry := &doc.Content["work"].WorkEntries[i]; entry.ID == removed {
							entry.Employer = stringPointer(value)
						}
					}
				}
			}
			setWork := func(doc *schema.Resume, entries []schema.WorkEntry) {
				section := doc.Content["work"]
				section.WorkEntries = entries
				doc.Content["work"] = section
			}
			h.owner(t, func(doc *schema.Resume) {
				doc.Content["work"] = schema.NewWorkSection(nil, nil, []schema.WorkEntry{{ID: kept}, {ID: removed, Employer: stringPointer("Before")}})
			})
			h.propose(t, func(s *proposal.Snapshot) {
				setWork(&s.Doc, slices.DeleteFunc(slices.Clone(s.Doc.Content["work"].WorkEntries), func(entry schema.WorkEntry) bool { return entry.ID == removed }))
			})
			h.owner(t, employer("Edited"))
			h.at(time.Now().Add(time.Second))
			pending := h.propose(t, func(s *proposal.Snapshot) {
				setWork(&s.Doc, append(slices.Clone(s.Doc.Content["work"].WorkEntries), schema.WorkEntry{ID: inserted}))
			})
			listed := h.listRoute(t).Proposals[0]
			if len(listed.Changes) != 2 || listed.Changes[0].Status != "stale" || listed.Changes[1].Status != "pending" {
				t.Fatalf("before the revert = %+v", listed.Changes)
			}
			h.owner(t, employer("Before"))
			listed = h.listRoute(t).Proposals[0]
			if len(listed.Changes) != 1 || listed.Changes[0].Status != "pending" || listed.Changes[0].Sequence != pending.Changes[1].Sequence {
				t.Fatalf("after the revert = %+v", listed.Changes)
			}
			decision := func(id uuid.UUID, sequence int64) string {
				return string(mustResumeTestJSON(t, proposalDecisionBody{Changes: []proposalDecisionItem{{ID: id.String(), Sequence: sequence}}}))
			}
			revision := h.current(t).Revision
			for _, member := range pending.Changes {
				assertRouteError(t, h.post(t, pending.ID, verb, decision(member.ID, member.Sequence), revision, uuid.New()),
					http.StatusConflict, "proposal_changed")
			}
			got := h.post(t, pending.ID, verb, decision(listed.Changes[0].ID, listed.Changes[0].Sequence), revision, uuid.New())
			want, state, status := []string{kept, inserted}, proposal.StateAccepted, http.StatusOK
			if verb == "reject" {
				want, state, status = []string{kept, removed}, proposal.StateRejected, http.StatusNoContent
			}
			if got.status != status || !slices.Equal(workEntryIDs(t, h), want) {
				t.Fatalf("%s = %d %s, entries %v, want %v", verb, got.status, got.body, workEntryIDs(t, h), want)
			}
			h.wantState(t, pending.ID, proposal.StateDecided, state, state)
		})
	}
}

func TestDecisionOnAJoinThatLostAMemberWritesNothing(t *testing.T) {
	for _, verb := range []string{"accept", "reject"} {
		t.Run(verb, func(t *testing.T) {
			h := newProposalHarness(t).open()
			library := createLinkProject(t, h.resumeAPITestHarness, h.userID, "join-"+uuid.NewString()[:8], project.Document{
				DefaultLanguage: "en", Text: map[string]project.Text{"en": {Name: "Atlas"}},
			})
			removed, inserted, link := uuid.NewString(), uuid.NewString(), library.ID.String()
			setProjects := func(doc *schema.Resume, entries ...schema.ProjectEntry) {
				section := doc.Content["project"]
				section.ProjectEntries = append([]schema.ProjectEntry{}, entries...)
				doc.Content["project"] = section
			}
			title := func(value string) func(*schema.Resume) {
				return func(doc *schema.Resume) {
					setProjects(doc, schema.ProjectEntry{ID: removed, Title: stringPointer(value)})
				}
			}
			h.owner(t, func(doc *schema.Resume) {
				*doc = withProjectSection(*doc, "project", schema.ProjectEntry{ID: removed, Title: stringPointer("Before")})
			})
			h.propose(t, func(s *proposal.Snapshot) {
				setProjects(&s.Doc)
				setHeadline("One")(s)
			})
			h.owner(t, title("Edited"))
			h.at(time.Now().Add(time.Second))
			h.propose(t, func(s *proposal.Snapshot) {
				setProjects(&s.Doc, append(slices.Clone(s.Doc.Content["project"].ProjectEntries),
					schema.ProjectEntry{ID: inserted, Title: stringPointer("Replacement"), ProjectID: &link})...)
			})
			h.at(time.Now().Add(2 * time.Second))
			pending := h.propose(t, setHeadline("Two"))
			h.owner(t, title("Before"))
			listed := h.listRoute(t).Proposals[0].Changes
			if len(listed) != 1 || len(pending.Changes) != 2 || listed[0].Sequence != pending.Changes[0].Sequence {
				t.Fatalf("list = %+v", listed)
			}
			if _, err := h.pool.Exec(h.ctx, `UPDATE projects SET revision = revision + 1 WHERE id = $1`, library.ID); err != nil {
				t.Fatal(err)
			}
			before := h.current(t)
			body := string(mustResumeTestJSON(t, proposalDecisionBody{Changes: []proposalDecisionItem{{ID: listed[0].ID.String(), Sequence: listed[0].Sequence}}}))
			assertRouteError(t, h.post(t, pending.ID, verb, body, before.Revision, uuid.New()), http.StatusConflict, "proposal_changed")
			if after := h.current(t); after.Revision != before.Revision {
				t.Fatalf("resume moved from revision %d to %d", before.Revision, after.Revision)
			}
			h.wantState(t, pending.ID, proposal.StatePending, proposal.StatePending, proposal.StatePending)
			if listed = h.listRoute(t).Proposals[0].Changes; len(listed) != 2 || listed[0].Status != "pending" || listed[1].Status != "stale" {
				t.Fatalf("list after the library save = %+v", listed)
			}
		})
	}
}

func TestUnusableChangeIsStaleEverywhere(t *testing.T) {
	entry := uuid.NewString()
	for name, breakIt := range map[string]func(*testing.T, *toolHarness, uuid.UUID){
		"key of an older version": func(t *testing.T, h *toolHarness, change uuid.UUID) {
			if _, err := h.pool.Exec(h.ctx, `UPDATE resume_proposal_changes SET schema_version = schema_version - 1, part_keys = ARRAY['customization:colors.gone'],
				parts = '[{"key":"customization:colors.gone","result":"red"}]' WHERE id = $1`, change); err != nil {
				t.Fatal(err)
			}
		},
		"section of another type": func(t *testing.T, h *toolHarness, _ uuid.UUID) {
			h.owner(t, func(doc *schema.Resume) {
				doc.Content["work"] = schema.Section{SectionType: schema.Skill, SkillEntries: []schema.SkillEntry{{ID: uuid.NewString(), Name: stringPointer("Go")}}}
			})
		},
	} {
		t.Run(name, func(t *testing.T) {
			h := newToolHarness(t)
			h.proposed(t, AgentUpsertEntry, AgentCall{SectionKey: "work", Payload: json.RawMessage(`{"entry":{"id":"` + entry + `","jobTitle":"Analyst"}}`)})
			h.moveTo(t, time.Now().UTC().Add(time.Second))
			h.proposed(t, AgentUpdateResumeMetadata, AgentCall{Payload: json.RawMessage(`{"title":"Renamed"}`)})
			pending, err := proposal.GrantProposal(h.ctx, h.queries, h.userID, h.grant, h.resumeID, h.service.clock())
			if err != nil || pending == nil || len(pending.Changes) != 2 {
				t.Fatalf("proposal = %+v, %v", pending, err)
			}
			breakIt(t, h, pending.Changes[0].ID)
			listed := h.listRoute(t).Proposals[0].Changes
			if len(listed) != 2 || listed[0].Status != "stale" || listed[1].Status != "pending" {
				t.Fatalf("list = %+v", listed)
			}
			h.wantOutcomes(t, "pending", "stale", "pending")
			read := h.call(t, AgentGetResume, AgentCall{})
			var body struct {
				View struct {
					Title string `json:"title"`
				} `json:"view"`
			}
			if err = json.Unmarshal(read.Body, &body); err != nil || body.View.Title != "Renamed" {
				t.Fatalf("get_resume = %d %s", read.Status, read.Body)
			}
			assertRouteError(t, h.accept(t, *pending, pending.Changes[0]), http.StatusConflict, "proposal_stale")
			if got := h.reject(t, *pending, pending.Changes[0]); got.status != http.StatusNoContent {
				t.Fatalf("reject = %d %s", got.status, got.body)
			}
			if got := h.accept(t, *pending, pending.Changes[1]); got.status != http.StatusOK || h.current(t).Title != "Renamed" {
				t.Fatalf("accept of the other change = %d %s", got.status, got.body)
			}
			h.wantState(t, pending.ID, proposal.StateDecided, proposal.StateDismissed, proposal.StateAccepted)
		})
	}
}

func TestAcceptRacesTheOtherWriters(t *testing.T) {
	for name, writer := range map[string]func(*testing.T, *toolHarness){
		"a tool call": func(t *testing.T, h *toolHarness) {
			h.call(t, AgentUpdatePersonalDetails, AgentCall{Revision: "2", Payload: json.RawMessage(`{"headline":"Unseen"}`)})
		},
		"the sweep": func(t *testing.T, h *toolHarness) {
			if _, err := h.queries.ExpireResumeProposalsPage(h.ctx, store.ExpireResumeProposalsPageParams{
				Now: time.Now().Add(proposal.PendingLifetime + time.Hour), PageLimit: 1000,
			}); err != nil {
				t.Error(err)
			}
		},
		"an owner save": func(t *testing.T, h *toolHarness) {
			if _, err := h.pool.Exec(h.ctx, `UPDATE resumes SET title = 'Owner', revision = revision + 1 WHERE id = $1`, h.resumeID); err != nil {
				t.Error(err)
			}
		},
	} {
		t.Run(name, func(t *testing.T) {
			for range 5 {
				h := newToolHarness(t)
				pending := h.propose(t, setHeadline("Seen"))
				before := h.current(t)
				if before.Revision != 2 {
					t.Fatalf("revision = %d", before.Revision)
				}
				input := proposalDecisionInput{ResumeID: h.resumeID, ProposalID: pending.ID, Changes: decisions(pending.Changes...)}
				var accepted testHTTPResponse
				var wait sync.WaitGroup
				wait.Go(func() { accepted = h.decide(t, true, uuid.New(), input, before.Revision) })
				wait.Go(func() { writer(t, h) })
				wait.Wait()
				headline := h.current(t).Doc.PersonalDetails.Headline
				saved := headline != nil && *headline == "Seen"
				if saved != (accepted.status == http.StatusOK) || headline != nil && *headline == "Unseen" {
					t.Fatalf("accept = %d %s with headline %v", accepted.status, accepted.body, headline)
				}
				if !saved && accepted.status != http.StatusConflict && accepted.status != http.StatusPreconditionFailed {
					t.Fatalf("a losing accept = %d %s", accepted.status, accepted.body)
				}
			}
		})
	}
}

func TestListProposalsHidesLibraryProposalsWithoutTheirScope(t *testing.T) {
	h := newToolHarness(t)
	linked := createLinkProject(t, h.resumeAPITestHarness, h.userID, "scoped", linkProjectDocument("Library"))
	if _, err := h.pool.Exec(h.ctx, `INSERT INTO project_proposals (user_id, grant_id, client_name, project_id, base_revision, kind, byte_size, created_at, updated_at, expires_at)
		SELECT $1, $2, 'Resume agent', $3, 1, 'delete', 0, now(), now(), now() + interval '1 day'`, h.userID, h.grant, linked.ID); err != nil {
		t.Fatal(err)
	}
	if listed := h.proposals(t).Proposals; len(listed) != 1 || listed[0].Kind != "project" || listed[0].ProjectID != linked.ID.String() || listed[0].State != "pending" {
		t.Fatalf("proposals = %+v", listed)
	}
	if _, err := h.pool.Exec(h.ctx, `UPDATE oauth_grants SET scopes = 'resumes:read resumes:write' WHERE id = $1`, h.grant); err != nil {
		t.Fatal(err)
	}
	if listed := h.proposals(t).Proposals; len(listed) != 0 {
		t.Fatalf("a grant without projects:read sees %+v", listed)
	}
}
