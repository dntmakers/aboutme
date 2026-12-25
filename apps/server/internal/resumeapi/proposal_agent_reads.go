package resumeapi

import (
	"context"
	"encoding/json"
	"net/http"
	"slices"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"danny.vn/aboutme/apps/server/internal/oauthsrv"
	"danny.vn/aboutme/apps/server/internal/proposal"
	"danny.vn/aboutme/apps/server/internal/resume"
	"danny.vn/aboutme/apps/server/internal/resume/docmigrate"
	"danny.vn/aboutme/apps/server/internal/resumeclaim"
	"danny.vn/aboutme/apps/server/internal/store"
)

type agentReviewJSON struct {
	Effective      bool `json:"effective"`
	PendingChanges *int `json:"pending_changes,omitempty"`
}

type agentResumeJSON struct {
	Data   resumeJSON      `json:"data"`
	Review agentReviewJSON `json:"review"`
	View   *resumeViewJSON `json:"view,omitempty"`
}

type agentListedViewJSON struct {
	Title string `json:"title"`
	Lng   string `json:"lng"`
}

type agentListedResumeJSON struct {
	resumeSummaryJSON
	Review agentReviewJSON      `json:"review"`
	View   *agentListedViewJSON `json:"view,omitempty"`
}

type agentResumeListJSON struct {
	Data []agentListedResumeJSON `json:"data"`
}

type AgentProposals struct {
	Proposals []AgentProposal `json:"proposals"`
}

type AgentProposal struct {
	ID        string                `json:"id"`
	Kind      string                `json:"kind"`
	ResumeID  string                `json:"resume_id,omitempty"`
	ProjectID string                `json:"project_id,omitempty"`
	State     string                `json:"state"`
	CreatedAt time.Time             `json:"created_at"`
	ExpiresAt time.Time             `json:"expires_at"`
	Changes   []AgentProposalChange `json:"changes"`
}

type AgentProposalChange struct {
	ID        string     `json:"id"`
	State     string     `json:"state"`
	Parts     []string   `json:"parts"`
	Action    string     `json:"action,omitempty"`
	UpdatedAt time.Time  `json:"updated_at"`
	DecidedAt *time.Time `json:"decided_at,omitempty"`

	Claims *[]resumeclaim.Item `json:"claims,omitempty"`
}

func (s *Service) reviewedAgent(ctx context.Context) (AgentPrincipal, bool) {
	principal, ok := agentPrincipalFromContext(ctx)
	return principal, ok && s.changeReviewEnabled
}

func (s *Service) writeAgentResult(ctx context.Context, w http.ResponseWriter, version int32, read func(*store.Queries) (any, error)) {
	if s.recoveryPool == nil {
		writeResumeError(w, internalClientError())
		return
	}
	var body []byte
	options := pgx.TxOptions{IsoLevel: pgx.RepeatableRead, AccessMode: pgx.ReadOnly}
	err := pgx.BeginTxFunc(ctx, s.recoveryPool, options, func(tx pgx.Tx) error {
		result, readErr := read(store.New(tx))
		if readErr != nil {
			return readErr
		}
		body, readErr = json.Marshal(result)
		return readErr
	})
	if err != nil {
		writeResumeError(w, mapMutationError(err))
		return
	}
	writeStoredResponse(w, resume.StoredResponse{
		Status: http.StatusOK, Body: body,
		Headers: map[string]string{wireVersionHeader: wireVersionString(version)},
	})
}

func (s *Service) agentResume(ctx context.Context, q *store.Queries, agent AgentPrincipal, id uuid.UUID, version int32) (agentResumeJSON, error) {
	row, err := s.resumes.GetTx(ctx, q, agent.userID, id)
	if err != nil {
		return agentResumeJSON{}, err
	}
	data, err := s.makeResumeData(row, row.Doc, version)
	if err != nil {
		return agentResumeJSON{}, err
	}
	out := agentResumeJSON{Data: data, Review: agentReviewJSON{Effective: proposal.Effective(s.changeReviewEnabled, row)}}
	pending, err := proposal.GrantProposal(ctx, q, agent.userID, agent.grantID, id, s.clock())
	if err != nil || pending == nil {
		return out, err
	}
	view, err := s.makeResumeView(s.proposalSnapshot(row), pending.Changes, version)
	if err != nil {
		return agentResumeJSON{}, err
	}
	out.View = &view
	return out, nil
}

func (s *Service) agentResumeList(ctx context.Context, q *store.Queries, agent AgentPrincipal, version int32) (agentResumeListJSON, error) {
	lister, ok := s.resumes.(resumeTxLister)
	if !ok {
		return agentResumeListJSON{}, internalClientError()
	}
	rows, err := lister.ListTx(ctx, q, agent.userID)
	if err != nil {
		return agentResumeListJSON{}, err
	}
	pending, err := proposal.GrantPending(ctx, q, agent.userID, agent.grantID, s.clock())
	if err != nil {
		return agentResumeListJSON{}, err
	}
	out := agentResumeListJSON{Data: make([]agentListedResumeJSON, len(rows))}
	for i, row := range rows {
		count := 0
		item := agentListedResumeJSON{
			resumeSummaryJSON: makeResumeSummary(row, version),
			Review:            agentReviewJSON{Effective: proposal.Effective(s.changeReviewEnabled, row), PendingChanges: &count},
		}
		if held, proposed := pending[row.ID]; proposed {
			view, viewErr := proposal.ViewOf(s.proposalSnapshot(row), held.Changes)
			if viewErr != nil {
				return agentResumeListJSON{}, viewErr
			}
			count = len(held.Changes)
			item.View = &agentListedViewJSON{Title: view.Title, Lng: projectResumeLanguage(view.Lng)}
		}
		out.Data[i] = item
	}
	return out, nil
}

func (s *Service) handleListAgentProposals(w http.ResponseWriter, r *http.Request) {
	agent, ok := s.reviewedAgent(r.Context())
	if !ok {
		writeResumeError(w, mapMutationError(resume.ErrNotFound))
		return
	}
	s.writeAgentResult(r.Context(), w, docmigrate.CurrentVersion, func(q *store.Queries) (any, error) {
		proposals, err := s.agentProposals(r.Context(), q, agent)
		return struct {
			Data AgentProposals `json:"data"`
		}{Data: proposals}, err
	})
}

func (s *Service) agentProposals(ctx context.Context, q *store.Queries, agent AgentPrincipal) (AgentProposals, error) {
	scopes, err := RequireAgentScopesTx(ctx, q, agent, s.clock(), oauthsrv.ScopeResumesRead)
	if err != nil {
		return AgentProposals{}, err
	}
	records, err := proposal.GrantRecords(ctx, q, agent.userID, agent.grantID, s.clock())
	if err != nil {
		return AgentProposals{}, err
	}
	out := AgentProposals{Proposals: make([]AgentProposal, len(records))}
	for i, record := range records {
		pending, readErr := s.pendingOutcomes(ctx, q, agent.userID, record)
		if readErr != nil {
			return AgentProposals{}, readErr
		}
		out.Proposals[i] = agentProposal(record, pending)
	}
	if !scopes.Has(oauthsrv.ScopeProjectsRead) {
		return out, nil
	}
	projects, err := agentProjectProposals(ctx, q, agent, s.clock())
	if err != nil {
		return AgentProposals{}, err
	}
	out.Proposals = append(out.Proposals, projects...)
	slices.SortStableFunc(out.Proposals, func(a, b AgentProposal) int { return b.CreatedAt.Compare(a.CreatedAt) })
	return out, nil
}

type pendingOutcome struct {
	stale  bool
	claims []resumeclaim.Item
}

func (s *Service) pendingOutcomes(ctx context.Context, q *store.Queries, userID uuid.UUID, record proposal.GrantRecord) (map[uuid.UUID]pendingOutcome, error) {
	if len(record.Changes) == 0 {
		return nil, nil
	}
	current, err := s.resumes.GetTx(ctx, q, userID, record.ResumeID)
	if err != nil {
		return nil, err
	}
	stored := s.proposalSnapshot(current)
	evaluation, err := s.evaluateProposal(ctx, q, userID, stored, record.Proposal)
	if err != nil {
		return nil, err
	}
	claims, err := resumeclaim.ForResume(stored.Doc, record.Changes, record.Claims, record.NextSequence-1)
	if err != nil {
		return nil, err
	}
	out := make(map[uuid.UUID]pendingOutcome, len(record.Changes))
	for i, change := range record.Changes {
		out[change.ID] = pendingOutcome{stale: evaluation.Changes[i].Stale, claims: resumeclaim.Items(claims, change.Keys())}
	}
	return out, nil
}

func agentProposal(record proposal.GrantRecord, pending map[uuid.UUID]pendingOutcome) AgentProposal {
	out := AgentProposal{
		ID: record.ID.String(), Kind: "resume", ResumeID: record.ResumeID.String(), State: record.State,
		CreatedAt: record.CreatedAt.UTC(), ExpiresAt: record.ExpiresAt.UTC(),
		Changes: make([]AgentProposalChange, len(record.Outcomes)),
	}
	for i, outcome := range record.Outcomes {
		change := AgentProposalChange{ID: outcome.ID.String(), State: outcome.State, Parts: outcome.Keys, UpdatedAt: outcome.UpdatedAt.UTC()}
		if held, ok := pending[outcome.ID]; ok {
			change.Claims = new(held.claims)
			if held.stale {
				change.State = "stale"
			}
		}
		if outcome.DecidedAt != nil {
			change.DecidedAt = new(outcome.DecidedAt.UTC())
		}
		out.Changes[i] = change
	}
	return out
}
