package proposal

import (
	"context"
	"encoding/json"
	"fmt"
	"time"

	"github.com/google/uuid"

	"danny.vn/aboutme/apps/server/internal/store"
)

func ExpireTx(ctx context.Context, q *store.Queries, userID, proposalID uuid.UUID, now time.Time) error {
	if _, err := q.ExpireResumeProposal(ctx, store.ExpireResumeProposalParams{
		UserID: userID, ProposalID: proposalID, Now: now,
	}); err != nil {
		return fmt.Errorf("proposal: expire: %w", err)
	}
	return nil
}

func DecideTx(ctx context.Context, q *store.Queries, userID uuid.UUID, current Proposal, outcomes map[uuid.UUID]string, now time.Time) error {
	byState := map[string][]uuid.UUID{}
	var kept []Change
	for _, change := range current.Changes {
		if state, ok := outcomes[change.ID]; ok {
			byState[state] = append(byState[state], change.ID)
		} else {
			kept = append(kept, change)
		}
	}
	for state, ids := range byState {
		decided, err := q.DecideResumeProposalChanges(ctx, store.DecideResumeProposalChangesParams{
			UserID: userID, ProposalID: current.ID, ChangeIds: ids, State: state, DecidedAt: now,
		})
		if err != nil {
			return fmt.Errorf("proposal: decide changes: %w", err)
		}
		if decided != int64(len(ids)) {
			return ErrChanged
		}
	}
	claims, err := keptClaims(current.Claims, kept)
	if err != nil {
		return err
	}
	return settleTx(ctx, q, userID, current.ID, current.NextSequence, kept, claims, now)
}

func settleTx(ctx context.Context, q *store.Queries, userID, proposalID uuid.UUID, nextSequence int64, kept []Change, claims json.RawMessage, now time.Time) error {
	if len(kept) > 0 {
		size, err := Size(kept)
		if err != nil {
			return err
		}
		return updateTx(ctx, q, userID, proposalID, nextSequence, size+len(claims), claims, now)
	}
	finished, err := q.FinishResumeProposal(ctx, store.FinishResumeProposalParams{UserID: userID, ProposalID: proposalID, ClosedAt: now})
	if err != nil {
		return fmt.Errorf("proposal: finish: %w", err)
	}
	if finished == 1 {
		return nil
	}
	deleted, err := q.DeleteEmptyResumeProposal(ctx, store.DeleteEmptyResumeProposalParams{UserID: userID, ProposalID: proposalID})
	if err != nil {
		return fmt.Errorf("proposal: delete empty: %w", err)
	}
	if deleted != 1 {
		return ErrChanged
	}
	return nil
}

func updateTx(ctx context.Context, q *store.Queries, userID, proposalID uuid.UUID, nextSequence int64, size int,
	claims json.RawMessage, now time.Time,
) error {
	bytes, err := storedBytes(size)
	if err != nil {
		return err
	}
	updated, err := q.UpdateResumeProposal(ctx, store.UpdateResumeProposalParams{
		UserID: userID, ProposalID: proposalID, NextSequence: nextSequence, ByteSize: bytes, Claims: claims, UpdatedAt: now,
	})
	if err != nil {
		return fmt.Errorf("proposal: update: %w", err)
	}
	if updated != 1 {
		return ErrChanged
	}
	return nil
}

type Decision struct {
	ID       uuid.UUID
	Sequence int64
}

func Select(changes []Decidable, decisions []Decision) ([]Decidable, error) {
	byID := make(map[uuid.UUID]Decidable, len(changes))
	for _, change := range changes {
		byID[change.ID] = change
	}
	selected := make([]Decidable, 0, len(decisions))
	for _, decision := range decisions {
		change, ok := byID[decision.ID]
		if !ok || change.Sequence != decision.Sequence {
			return nil, ErrChanged
		}
		delete(byID, decision.ID)
		selected = append(selected, change)
	}
	return selected, nil
}

func PartsOf(changes []Decidable) []Part {
	var parts []Part
	for _, change := range changes {
		parts = append(parts, change.Parts...)
	}
	sortParts(parts)
	return parts
}
