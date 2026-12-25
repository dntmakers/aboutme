package resumeapi

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	schema "danny.vn/aboutme/packages/schema/gen/go"

	"danny.vn/aboutme/apps/server/internal/proposal"
	"danny.vn/aboutme/apps/server/internal/store"
)

func TestAcceptSavesTheSelectedChangesOnce(t *testing.T) {
	h := newProposalHarness(t)
	h.propose(t, setHeadline("Analyst"))
	h.at(time.Now().Add(time.Second))
	pending := h.propose(t, setTitle("Renamed"))
	before := h.current(t)
	key := uuid.New()
	input := proposalDecisionInput{ResumeID: h.resumeID, ProposalID: pending.ID, Changes: decisions(pending.Changes[0])}
	first := h.decide(t, true, key, input, before.Revision)
	var answer struct {
		Data struct {
			ReviewEnabled bool `json:"reviewEnabled"`
		} `json:"data"`
	}
	if err := json.Unmarshal(first.body, &answer); err != nil || first.status != http.StatusOK || !answer.Data.ReviewEnabled {
		t.Fatalf("accept = %d %s, %v", first.status, first.body, err)
	}
	saved := h.current(t)
	if saved.Revision != before.Revision+1 || saved.Title != before.Title || *saved.Doc.PersonalDetails.Headline != "Analyst" {
		t.Fatalf("saved revision %d title %q headline %v", saved.Revision, saved.Title, saved.Doc.PersonalDetails.Headline)
	}
	h.wantState(t, pending.ID, "pending", "accepted", "pending")
	replay := h.decide(t, true, key, input, before.Revision)
	if replay.status != first.status || string(replay.body) != string(first.body) {
		t.Fatalf("replay = %d %s", replay.status, replay.body)
	}
	input.Changes = decisions(pending.Changes[1])
	reused := h.decide(t, true, key, input, before.Revision)
	assertRouteError(t, reused, http.StatusConflict, "idempotency_key_reuse")
	if checkpoints := h.count(t, `SELECT count(*) FROM resume_checkpoints WHERE resume_id = $1 AND cause = 'accept'
		AND actor_grant_id IS NULL AND personal_details->>'headline' IS NULL`, h.resumeID); checkpoints != 1 {
		t.Fatalf("accept stored %d checkpoints of the state before", checkpoints)
	}
	if last := h.accept(t, pending, pending.Changes[1]); last.status != http.StatusOK {
		t.Fatalf("second accept = %d %s", last.status, last.body)
	}
	if got := h.current(t); got.Title != "Renamed" || got.Revision != before.Revision+2 {
		t.Fatalf("title %q at revision %d", got.Title, got.Revision)
	}
	h.wantState(t, pending.ID, "decided", "accepted", "accepted")
}

func TestAcceptSavesPartsTheOwnerAlreadyWrote(t *testing.T) {
	h := newProposalHarness(t)
	pending := h.propose(t, setHeadline("Analyst"))
	h.owner(t, func(doc *schema.Resume) { doc.PersonalDetails.Headline = stringPointer("Analyst") })
	before := h.current(t)
	if got := h.accept(t, pending, pending.Changes[0]); got.status != http.StatusOK {
		t.Fatalf("accept = %d %s", got.status, got.body)
	}
	if after := h.current(t); after.Revision != before.Revision+1 {
		t.Fatalf("revision = %d, want %d", after.Revision, before.Revision+1)
	}
}

func TestDecisionRefusalsWriteNothing(t *testing.T) {
	for _, tc := range []struct {
		name   string
		reject bool
		setup  func(*testing.T, *proposalHarness, proposal.Proposal, *proposalDecisionInput, *int64)
		status int
		code   string
	}{
		{"old revision", false, func(t *testing.T, h *proposalHarness, _ proposal.Proposal, _ *proposalDecisionInput, _ *int64) {
			h.owner(t, func(doc *schema.Resume) { doc.PersonalDetails.FullName = stringPointer("Ada King") })
		}, http.StatusPreconditionFailed, "revision_mismatch"},
		{"unknown proposal", false, func(_ *testing.T, _ *proposalHarness, _ proposal.Proposal, in *proposalDecisionInput, _ *int64) {
			in.ProposalID = uuid.New()
		}, http.StatusNotFound, "resume_not_found"},
		{"unknown proposal on reject", true, func(_ *testing.T, _ *proposalHarness, _ proposal.Proposal, in *proposalDecisionInput, _ *int64) {
			in.ProposalID = uuid.New()
		}, http.StatusNotFound, "resume_not_found"},
		{"proposal of another resume", false, func(t *testing.T, h *proposalHarness, _ proposal.Proposal, in *proposalDecisionInput, revision *int64) {
			other := h.createResume(t)
			in.ResumeID, *revision = other.ID, other.Revision
		}, http.StatusNotFound, "resume_not_found"},
		{"reject on another resume", true, func(t *testing.T, h *proposalHarness, _ proposal.Proposal, in *proposalDecisionInput, _ *int64) {
			in.ResumeID = h.createResume(t).ID
		}, http.StatusNotFound, "resume_not_found"},
		{"changed sequence", false, func(_ *testing.T, _ *proposalHarness, _ proposal.Proposal, in *proposalDecisionInput, _ *int64) {
			in.Changes[0].Sequence++
		}, http.StatusConflict, "proposal_changed"},
		{"changed sequence on reject", true, func(_ *testing.T, _ *proposalHarness, _ proposal.Proposal, in *proposalDecisionInput, _ *int64) {
			in.Changes[0].Sequence++
		}, http.StatusConflict, "proposal_changed"},
		{"expired", false, func(_ *testing.T, h *proposalHarness, p proposal.Proposal, _ *proposalDecisionInput, _ *int64) {
			h.at(p.ExpiresAt)
		}, http.StatusConflict, "proposal_changed"},
		{"stale", false, func(t *testing.T, h *proposalHarness, _ proposal.Proposal, _ *proposalDecisionInput, revision *int64) {
			h.owner(t, func(doc *schema.Resume) { doc.PersonalDetails.Headline = stringPointer("Mine") })
			*revision = h.current(t).Revision
		}, http.StatusConflict, "proposal_stale"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			h := newProposalHarness(t)
			pending := h.propose(t, setHeadline("Analyst"))
			input := proposalDecisionInput{ResumeID: h.resumeID, ProposalID: pending.ID, Changes: decisions(pending.Changes[0])}
			revision := h.current(t).Revision
			tc.setup(t, h, pending, &input, &revision)
			before := h.snapshotUserTable(t, "resumes")
			got := h.decide(t, !tc.reject, uuid.New(), input, revision)
			assertRouteError(t, got, tc.status, tc.code)
			if h.snapshotUserTable(t, "resumes") != before {
				t.Fatal("a refused decision changed a resume")
			}
			h.wantState(t, pending.ID, "pending", "pending")
		})
	}
}

func TestDecisionHidesAnotherAccountsProposal(t *testing.T) {
	owner, other := newProposalHarness(t), newProposalHarness(t)
	pending := owner.propose(t, setHeadline("Analyst"))
	input := proposalDecisionInput{ResumeID: owner.resumeID, ProposalID: pending.ID, Changes: decisions(pending.Changes[0])}
	for _, accept := range []bool{true, false} {
		assertRouteError(t, other.decide(t, accept, uuid.New(), input, 1), http.StatusNotFound, "resume_not_found")
	}
	owner.wantState(t, pending.ID, "pending", "pending")
}

func TestAcceptRefusesAnInvalidDocument(t *testing.T) {
	h := newProposalHarness(t)
	pending := h.propose(t, func(s *proposal.Snapshot) { s.Doc.Customization.Font.BaseSizePx = 9999 })
	assertRouteError(t, h.accept(t, pending, pending.Changes[0]), http.StatusUnprocessableEntity, "document_invalid")
	h.wantState(t, pending.ID, "pending", "pending")
}

func TestAcceptProjectLinks(t *testing.T) {
	h := newProposalHarness(t)
	linked := createLinkProject(t, h.resumeAPITestHarness, h.userID, "proposal-link", linkProjectDocument("Library"))
	h.owner(t, func(doc *schema.Resume) {
		*doc = withProjectSection(*doc, "project", linkedEntry(uuid.Nil, "One"), linkedEntry(uuid.Nil, "Two"))
	})
	link := func(index int, id uuid.UUID) func(*schema.Resume) {
		return func(doc *schema.Resume) {
			doc.Content["project"].ProjectEntries[index].ProjectID = stringPointer(id.String())
		}
	}
	pending := h.propose(t, func(s *proposal.Snapshot) { link(0, linked.ID)(&s.Doc) })
	if pins := pending.Changes[0].Projects; len(pins) != 1 || pins[0].Revision != linked.Revision {
		t.Fatalf("pins = %+v", pins)
	}
	h.owner(t, link(1, linked.ID))
	assertRouteError(t, h.accept(t, pending, pending.Changes[0]), http.StatusConflict, "project_already_linked")

	h.owner(t, func(doc *schema.Resume) { doc.Content["project"].ProjectEntries[1].ProjectID = nil })
	if _, err := h.pool.Exec(h.ctx, `UPDATE projects SET revision = revision + 1 WHERE id = $1`, linked.ID); err != nil {
		t.Fatal(err)
	}
	assertRouteError(t, h.accept(t, pending, pending.Changes[0]), http.StatusConflict, "proposal_stale")
	if _, err := h.pool.Exec(h.ctx, `UPDATE projects SET revision = revision - 1 WHERE id = $1`, linked.ID); err != nil {
		t.Fatal(err)
	}
	if got := h.accept(t, pending, pending.Changes[0]); got.status != http.StatusOK {
		t.Fatalf("accept = %d %s", got.status, got.body)
	}
	if links := storedLinks(t, h.resumeAPITestHarness, h.resumeID); len(links) != 1 {
		t.Fatalf("links = %v", links)
	}
}

func TestAcceptPhotoRemovalDeletesOneObject(t *testing.T) {
	h := newProposalHarness(t)
	key := "resumes/" + h.resumeID.String() + "/photo-0123456789abcdef0123456789abcdef.jpg"
	if _, err := h.pool.Exec(h.ctx, `UPDATE resumes SET personal_details = jsonb_set(personal_details, '{photo}', $2::jsonb) WHERE id = $1`,
		h.resumeID, mustResumeTestJSON(t, map[string]any{"key": key})); err != nil {
		t.Fatal(err)
	}
	pending := h.propose(t, func(s *proposal.Snapshot) { s.Doc.PersonalDetails.Photo = nil })
	if stored := h.count(t, `SELECT count(*) FROM resume_proposal_changes WHERE proposal_id = $1 AND parts::text LIKE '%photo-0123%'`, pending.ID); stored != 0 {
		t.Fatal("a stored part holds the object key")
	}
	if got := h.accept(t, pending, pending.Changes[0]); got.status != http.StatusOK {
		t.Fatalf("accept = %d %s", got.status, got.body)
	}
	jobs := h.count(t, `SELECT count(*) FROM media_deletion_jobs WHERE resume_id = $1 AND object_key = $2`, h.resumeID, key)
	if h.current(t).Doc.PersonalDetails.Photo != nil || jobs != 1 {
		t.Fatalf("photo left or %d deletion jobs", jobs)
	}
}

func TestRejectClosesWithoutSaving(t *testing.T) {
	h := newProposalHarness(t)
	h.propose(t, setHeadline("Analyst"))
	h.at(time.Now().Add(time.Second))
	pending := h.propose(t, setTitle("Renamed"))
	h.owner(t, func(doc *schema.Resume) { doc.PersonalDetails.Headline = stringPointer("Mine") })
	before := h.snapshotUserTable(t, "resumes")
	got := h.reject(t, pending, pending.Changes...)
	if got.status != http.StatusNoContent || len(got.body) != 0 {
		t.Fatalf("reject = %d %s", got.status, got.body)
	}
	if h.snapshotUserTable(t, "resumes") != before {
		t.Fatal("reject wrote the resume")
	}
	h.wantState(t, pending.ID, "decided", "dismissed", "rejected")
	assertRouteError(t, h.reject(t, pending, pending.Changes[0]), http.StatusConflict, "proposal_changed")
}

func TestAcceptMakesAnotherAssistantsSamePartStale(t *testing.T) {
	h := newProposalHarness(t)
	first := h.propose(t, setHeadline("Analyst"))
	second, err := h.tryPropose(h.newGrant(t, "Other"), setHeadline("Author"))
	if err != nil {
		t.Fatal(err)
	}
	if got := h.accept(t, first, first.Changes[0]); got.status != http.StatusOK {
		t.Fatalf("accept = %d %s", got.status, got.body)
	}
	assertRouteError(t, h.accept(t, *second, second.Changes[0]), http.StatusConflict, "proposal_stale")
}

func TestProposalLimitWritesNoRow(t *testing.T) {
	h := newProposalHarness(t)
	large := strings.Repeat("a", proposal.MaxProposalBytes)
	if _, err := h.tryPropose(h.grant, setHeadline(large)); !errors.Is(err, proposal.ErrLimit) {
		t.Fatalf("error = %v, want ErrLimit", err)
	}
	if rows := h.count(t, `SELECT count(*) FROM resume_proposals WHERE resume_id = $1`, h.resumeID); rows != 0 {
		t.Fatalf("a refused proposal left %d rows", rows)
	}
	for i := range 4 {
		grant := h.newGrant(t, "Assistant")
		if _, err := h.tryPropose(grant, setHeadline(large[:proposal.MaxProposalBytes-200])); err != nil {
			t.Fatalf("proposal %d: %v", i, err)
		}
	}
	if _, err := h.tryPropose(h.grant, setHeadline(large[:2000])); !errors.Is(err, proposal.ErrLimit) {
		t.Fatalf("a fifth assistant passed the account limit: %v", err)
	}
}

func TestConcurrentAcceptsSaveOnce(t *testing.T) {
	h := newProposalHarness(t)
	pending := h.propose(t, setHeadline("Analyst"))
	before := h.current(t)
	input := proposalDecisionInput{ResumeID: h.resumeID, ProposalID: pending.ID, Changes: decisions(pending.Changes[0])}
	statuses := make([]int, 4)
	var wait sync.WaitGroup
	for i := range statuses {
		wait.Go(func() { statuses[i] = h.decide(t, true, uuid.New(), input, before.Revision).status })
	}
	wait.Wait()
	saved := 0
	for _, status := range statuses {
		if status == http.StatusOK {
			saved++
		} else if status != http.StatusConflict && status != http.StatusPreconditionFailed {
			t.Errorf("a losing accept answered %d", status)
		}
	}
	if saved != 1 || h.current(t).Revision != before.Revision+1 {
		t.Fatalf("statuses = %v at revision %d", statuses, h.current(t).Revision)
	}
}

func TestDecisionSendsOneNotification(t *testing.T) {
	h := newProposalHarness(t)
	pending := h.propose(t, func(s *proposal.Snapshot) { setHeadline("Analyst")(s); setTitle("Renamed")(s) })
	conn, err := pgx.Connect(h.ctx, h.pool.Config().ConnString())
	if err != nil {
		t.Fatal(err)
	}
	defer func() {
		if closeErr := conn.Close(context.Background()); closeErr != nil {
			t.Error(closeErr)
		}
	}()
	if _, err = conn.Exec(h.ctx, `LISTEN aboutme_proposal`); err != nil {
		t.Fatal(err)
	}
	if got := h.accept(t, pending, pending.Changes[0]); got.status != http.StatusOK {
		t.Fatalf("accept = %d %s", got.status, got.body)
	}
	seen := 0
	for {
		ctx, cancel := context.WithTimeout(h.ctx, time.Second)
		note, waitErr := conn.WaitForNotification(ctx)
		cancel()
		if waitErr != nil {
			break
		}
		if strings.Contains(note.Payload, h.resumeID.String()) && strings.Contains(note.Payload, h.userID.String()) {
			seen++
		}
	}
	if seen != 1 {
		t.Fatalf("one decision sent %d notifications", seen)
	}
}

func TestExpiredAndWithdrawnProposalsLoseTheirValues(t *testing.T) {
	h := newProposalHarness(t)
	expired := h.propose(t, setHeadline("Analyst"))
	h.at(expired.ExpiresAt)
	next := h.propose(t, setHeadline("Analyst"))
	h.wantState(t, expired.ID, "expired", "expired")
	if next.ID == expired.ID || next.Changes[0].Sequence != 1 {
		t.Fatalf("a call after expiry kept the proposal: %+v", next)
	}
	if _, err := h.queries.WithdrawResumeProposalsForGrant(h.ctx, store.WithdrawResumeProposalsForGrantParams{
		UserID: h.userID, GrantID: h.grant, Now: h.service.clock(),
	}); err != nil {
		t.Fatal(err)
	}
	h.wantState(t, next.ID, "withdrawn", "withdrawn")
	assertRouteError(t, h.accept(t, next, next.Changes[0]), http.StatusConflict, "proposal_changed")
}

func TestRevertedProposalLeavesNoRow(t *testing.T) {
	h := newProposalHarness(t)
	pending := h.propose(t, setHeadline("Analyst"))
	saved, err := h.tryPropose(h.grant, func(s *proposal.Snapshot) { s.Doc.PersonalDetails.Headline = nil })
	if err != nil || saved != nil {
		t.Fatalf("revert = %v, %v", saved, err)
	}
	if rows := h.count(t, `SELECT count(*) FROM resume_proposals WHERE id = $1`, pending.ID); rows != 0 {
		t.Fatal("a reverted proposal kept its row")
	}
}

func TestProposalCustomizationPathsMatchTheAllowlist(t *testing.T) {
	t.Parallel()
	paths := proposal.CustomizationPaths()
	if len(paths) != len(fixedCustomizationAllowlist.Set) {
		t.Fatalf("proposal lists %d paths, the allowlist %d", len(paths), len(fixedCustomizationAllowlist.Set))
	}
	for _, path := range paths {
		if _, ok := fixedCustomizationAllowlist.Set[path]; !ok {
			t.Errorf("path %s is not in the allowlist", path)
		}
	}
}

func TestProposalErrorsMapToTheirCodes(t *testing.T) {
	t.Parallel()
	for _, tc := range []struct {
		err    error
		status int
		code   string
	}{
		{proposal.ErrNotFound, http.StatusNotFound, "resume_not_found"},
		{proposal.ErrChanged, http.StatusConflict, "proposal_changed"},
		{proposal.ErrStale, http.StatusConflict, "proposal_stale"},
		{proposal.ErrLimit, http.StatusConflict, "proposal_limit"},
	} {
		if got := mapMutationError(tc.err); got.Status != tc.status || got.Code != tc.code {
			t.Errorf("%v maps to %d %s", tc.err, got.Status, got.Code)
		}
	}
}
