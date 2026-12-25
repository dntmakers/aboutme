package resumeapi

import (
	"context"
	"time"

	"danny.vn/aboutme/apps/server/internal/proposal"
	"danny.vn/aboutme/apps/server/internal/store"
)

const projectProposalPart = "project"

func agentProjectProposals(ctx context.Context, q *store.Queries, agent AgentPrincipal, now time.Time) ([]AgentProposal, error) {
	records, err := proposal.GrantProjectRecords(ctx, q, agent.userID, agent.grantID, now)
	if err != nil {
		return nil, err
	}
	library, err := proposal.ProjectRevisions(ctx, q, agent.userID, records)
	if err != nil {
		return nil, err
	}
	out := make([]AgentProposal, len(records))
	for i, record := range records {
		if out[i], err = agentProjectProposal(record, library[record.ProjectID]); err != nil {
			return nil, err
		}
	}
	return out, nil
}

func agentProjectProposal(record proposal.ProjectProposal, revision int64) (AgentProposal, error) {
	change := AgentProposalChange{
		ID: record.ID.String(), State: record.State, Parts: []string{projectProposalPart}, Action: record.Kind, UpdatedAt: record.UpdatedAt.UTC(),
	}
	if record.ClosedAt != nil {
		change.DecidedAt = new(record.ClosedAt.UTC())
	}
	state := record.State
	switch record.State {
	case proposal.StatePending:
		stale, err := record.Stale(revision)
		if err != nil {
			return AgentProposal{}, err
		}
		if stale {
			change.State = proposalStatusStale
		}
	case proposal.StateAccepted, proposal.StateRejected, proposal.StateDismissed:
		state = proposal.StateDecided
	}
	return AgentProposal{
		ID: record.ID.String(), Kind: projectProposalPart, ProjectID: record.ProjectID.String(), State: state,
		CreatedAt: record.CreatedAt.UTC(), ExpiresAt: record.ExpiresAt.UTC(), Changes: []AgentProposalChange{change},
	}, nil
}
