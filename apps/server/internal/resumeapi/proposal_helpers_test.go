package resumeapi

import (
	"bytes"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"strconv"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	schema "danny.vn/aboutme/packages/schema/gen/go"

	"danny.vn/aboutme/apps/server/internal/auth"
	"danny.vn/aboutme/apps/server/internal/project"
	"danny.vn/aboutme/apps/server/internal/proposal"
	"danny.vn/aboutme/apps/server/internal/publicstate"
	"danny.vn/aboutme/apps/server/internal/resume"
	"danny.vn/aboutme/apps/server/internal/store"
)

type proposalHarness struct {
	*resumeAPITestHarness
	grant    uuid.UUID
	resumeID uuid.UUID
}

func newProposalHarness(t *testing.T) *proposalHarness {
	t.Helper()
	h := &proposalHarness{resumeAPITestHarness: newResumeAPITestHarness(t)}
	h.grant = h.newGrant(t, "Assistant")
	created, err := h.resumes.Create(h.ctx, h.userID, "Proposal resume", publishCompleteDocument(t))
	if err != nil {
		t.Fatal(err)
	}
	h.resumeID = created.ID
	return h
}

func (h *proposalHarness) newGrant(t *testing.T, name string) uuid.UUID {
	t.Helper()
	now := h.service.clock()
	client, err := h.queries.CreateOAuthClient(h.ctx, store.CreateOAuthClientParams{
		ClientName: name, RedirectURIs: []byte(`["https://example.test/callback"]`), CreatedAt: now,
	})
	if err != nil {
		t.Fatal(err)
	}
	grant, err := h.queries.UpsertOAuthGrant(h.ctx, store.UpsertOAuthGrantParams{
		UserID: h.userID, ClientID: client.ID, Scopes: "resumes:write", CreatedAt: now,
	})
	if err != nil {
		t.Fatal(err)
	}
	return grant.ID
}

func (h *proposalHarness) current(t *testing.T) resume.Resume {
	t.Helper()
	current, err := h.resumes.Get(h.ctx, h.userID, h.resumeID)
	if err != nil {
		t.Fatal(err)
	}
	return current
}

func (h *proposalHarness) tryPropose(grant uuid.UUID, edit func(*proposal.Snapshot)) (*proposal.Proposal, error) {
	var saved *proposal.Proposal
	now := h.service.clock()
	err := pgx.BeginFunc(h.ctx, h.pool, func(tx pgx.Tx) error {
		q := h.queries.WithTx(tx)
		if _, err := tx.Exec(h.ctx, `SELECT 1 FROM users WHERE id = $1 FOR UPDATE`, h.userID); err != nil {
			return err
		}
		current, err := h.resumes.GetTx(h.ctx, q, h.userID, h.resumeID)
		if err != nil {
			return err
		}
		pending, err := proposal.LockGrantProposalTx(h.ctx, q, h.userID, grant, h.resumeID, now)
		if err != nil {
			return err
		}
		input := proposal.MergeInput{Stored: h.service.proposalSnapshot(current), Now: now}
		if pending != nil {
			input.Changes = pending.Changes
		}
		view, err := proposal.ViewOf(input.Stored, input.Changes)
		if err != nil {
			return err
		}
		raw, err := json.Marshal(view.Doc)
		if err != nil {
			return err
		}
		input.Result = proposal.Snapshot{Title: view.Title, Lng: view.Lng}
		if err = json.Unmarshal(raw, &input.Result.Doc); err != nil {
			return err
		}
		edit(&input.Result)
		input.Project = func(id uuid.UUID) (project.Project, error) {
			return project.NewStore().GetTx(h.ctx, q, h.userID, id)
		}
		merged, err := proposal.Merge(input)
		if err != nil {
			return err
		}
		saved, err = proposal.SaveTx(h.ctx, q, proposal.SaveInput{
			UserID: h.userID, GrantID: grant, ResumeID: h.resumeID, Current: pending, Merged: merged, Now: now,
		})
		return err
	})
	return saved, err
}

func (h *proposalHarness) propose(t *testing.T, edit func(*proposal.Snapshot)) proposal.Proposal {
	t.Helper()
	saved, err := h.tryPropose(h.grant, edit)
	if err != nil || saved == nil {
		t.Fatalf("propose = %v, %v", saved, err)
	}
	return *saved
}

func (h *proposalHarness) owner(t *testing.T, edit func(*schema.Resume)) {
	t.Helper()
	current := h.current(t)
	edit(&current.Doc)
	fence, err := h.service.coordinator.Begin(h.ctx, publicstate.Plan{Resumes: []publicstate.ResumeTarget{{
		ID: h.resumeID, ExpectedRevision: current.Revision, Class: publicstate.NonDraining,
	}}})
	if err != nil {
		t.Fatal(err)
	}
	if err = fence.Close(h.ctx, time.Now().Add(5*time.Second)); err != nil {
		t.Fatal(err)
	}
	err = pgx.BeginFunc(h.ctx, h.pool, func(tx pgx.Tx) error {
		_, saveErr := h.resumes.SaveDocumentTx(h.ctx, h.queries.WithTx(tx), h.userID, h.resumeID, current.Doc, current.Revision, resume.CheckpointWrite{})
		return saveErr
	})
	if err != nil {
		t.Fatal(err)
	}
	if err = fence.Commit(publicstate.CommittedState{ResumeRevisions: map[uuid.UUID]int64{h.resumeID: current.Revision + 1}}); err != nil {
		t.Fatal(err)
	}
}

func decisions(changes ...proposal.Change) []proposal.Decision {
	out := make([]proposal.Decision, len(changes))
	for i, change := range changes {
		out[i] = proposal.Decision{ID: change.ID, Sequence: change.Sequence}
	}
	return out
}

func (h *proposalHarness) decide(t *testing.T, accept bool, key uuid.UUID, input proposalDecisionInput, revision int64) testHTTPResponse {
	t.Helper()
	payload, err := json.Marshal(input.Changes)
	if err != nil {
		t.Fatal(err)
	}
	decode := func(r *http.Request) (boundedInput, error) {
		raw, readErr := io.ReadAll(r.Body)
		return boundedInput{Payload: raw, Value: input}, readErr
	}
	spec, name := h.service.proposalRejectSpec(decode), "reject"
	if accept {
		spec, name = h.service.proposalAcceptSpec(decode), "accept"
	}
	r := httptest.NewRequestWithContext(auth.ContextWithSession(h.ctx, h.session), http.MethodPost,
		apiResumePath+"/"+input.ResumeID.String()+"/proposals/"+input.ProposalID.String()+"/"+name, bytes.NewReader(payload))
	r.Header.Set("Idempotency-Key", key.String())
	r.Header.Set("Content-Type", "application/json")
	if accept {
		r.Header.Set("If-Match", `"r`+strconv.FormatInt(revision, 10)+`"`)
	}
	w := httptest.NewRecorder()
	h.service.executeMutation(w, r, spec)
	return testHTTPResponse{status: w.Code, header: w.Header(), body: w.Body.Bytes()}
}

func (h *proposalHarness) accept(t *testing.T, from proposal.Proposal, changes ...proposal.Change) testHTTPResponse {
	t.Helper()
	return h.decide(t, true, uuid.New(), proposalDecisionInput{ResumeID: h.resumeID, ProposalID: from.ID, Changes: decisions(changes...)}, h.current(t).Revision)
}

func (h *proposalHarness) reject(t *testing.T, from proposal.Proposal, changes ...proposal.Change) testHTTPResponse {
	t.Helper()
	return h.decide(t, false, uuid.New(), proposalDecisionInput{ResumeID: h.resumeID, ProposalID: from.ID, Changes: decisions(changes...)}, 0)
}

func (h *proposalHarness) wantState(t *testing.T, id uuid.UUID, proposalState string, changeStates ...string) {
	t.Helper()
	var state string
	var size int
	if err := h.pool.QueryRow(h.ctx, `SELECT state, byte_size FROM resume_proposals WHERE id = $1`, id).Scan(&state, &size); err != nil {
		t.Fatal(err)
	}
	if state != proposalState || (size == 0) != (state != proposal.StatePending) {
		t.Fatalf("proposal is %s with %d bytes, want %s", state, size, proposalState)
	}
	rows, err := h.pool.Query(h.ctx, `SELECT state, parts IS NULL AND projects IS NULL FROM resume_proposal_changes
		WHERE proposal_id = $1 ORDER BY created_at, id`, id)
	if err != nil {
		t.Fatal(err)
	}
	defer rows.Close()
	var got []string
	for rows.Next() {
		var change string
		var cleared bool
		if err = rows.Scan(&change, &cleared); err != nil {
			t.Fatal(err)
		}
		if cleared != (change != proposal.StatePending) {
			t.Fatalf("a %s change has cleared = %t", change, cleared)
		}
		got = append(got, change)
	}
	if err = rows.Err(); err != nil {
		t.Fatal(err)
	}
	if len(got) != len(changeStates) {
		t.Fatalf("changes are %v, want %v", got, changeStates)
	}
	for i := range got {
		if got[i] != changeStates[i] {
			t.Fatalf("changes are %v, want %v", got, changeStates)
		}
	}
}

func (h *proposalHarness) count(t *testing.T, query string, args ...any) int {
	t.Helper()
	var count int
	if err := h.pool.QueryRow(h.ctx, query, args...).Scan(&count); err != nil {
		t.Fatal(err)
	}
	return count
}

func setHeadline(value string) func(*proposal.Snapshot) {
	return func(s *proposal.Snapshot) { s.Doc.PersonalDetails.Headline = &value }
}

func setTitle(value string) func(*proposal.Snapshot) {
	return func(s *proposal.Snapshot) { s.Title = value }
}

func (h *proposalHarness) at(now time.Time) { h.service.clock = func() time.Time { return now } }
