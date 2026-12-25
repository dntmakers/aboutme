package resumeapi

import (
	"context"
	"net/http"

	"github.com/google/uuid"

	"danny.vn/aboutme/apps/server/internal/proposal"
	"danny.vn/aboutme/apps/server/internal/resume"
	"danny.vn/aboutme/apps/server/internal/store"
)

func (s *Service) proposalRejectSpec(decode func(*http.Request) (boundedInput, error)) mutationSpec {
	return mutationSpec{
		RegisteredOperation: "rejectResumeProposal", Versionless: true, Decode: decode,
		CanonicalTargets: proposalDecisionTargets, Run: proposalRejectMutation{service: s},
	}
}

type proposalRejectMutation struct{ service *Service }

func (op proposalRejectMutation) Run(ctx context.Context, q *store.Queries, m mutationContext, prepared preparedInput) (mutationRunResult, error) {
	input, ok := prepared.Value.(proposalDecisionInput)
	if !ok || m.Agent != nil {
		return mutationRunResult{}, internalClientError()
	}
	s := op.service
	now := s.clock()
	pending, err := proposal.LockProposalTx(ctx, q, m.UserID, input.ResumeID, input.ProposalID, now)
	if err != nil {
		return mutationRunResult{}, err
	}
	selected, err := proposal.Select(pending, input.Changes)
	if err != nil {
		return mutationRunResult{}, err
	}
	current, err := s.resumes.GetTx(ctx, q, m.UserID, input.ResumeID)
	if err != nil {
		return mutationRunResult{}, err
	}
	stale, err := s.staleChanges(ctx, q, m.UserID, s.proposalSnapshot(current), pending)
	if err != nil {
		return mutationRunResult{}, err
	}
	outcomes := make(map[uuid.UUID]string, len(selected))
	for _, change := range selected {
		outcomes[change.ID] = proposal.StateRejected
		if stale[change.ID] {
			outcomes[change.ID] = proposal.StateDismissed
		}
	}
	if err = proposal.DecideTx(ctx, q, m.UserID, pending, outcomes, now); err != nil {
		return mutationRunResult{}, err
	}
	return mutationRunResult{Response: resume.StoredResponse{Status: http.StatusNoContent}}, nil
}
