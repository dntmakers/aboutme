package proposal

import (
	"context"
	"fmt"
	"time"

	"github.com/google/uuid"

	"danny.vn/aboutme/apps/server/internal/store"
)

type Outcome struct {
	ID        uuid.UUID
	State     string
	Keys      []string
	UpdatedAt time.Time
	DecidedAt *time.Time
}

type GrantRecord struct {
	Proposal
	State    string
	Outcomes []Outcome
}

func AccountPending(ctx context.Context, q *store.Queries, userID uuid.UUID, now time.Time) ([]Proposal, error) {
	rows, err := q.ListAccountPendingResumeProposals(ctx, store.ListAccountPendingResumeProposalsParams{UserID: userID, Now: now})
	if err != nil {
		return nil, fmt.Errorf("proposal: list account proposals: %w", err)
	}
	return loadAll(ctx, q, userID, rows)
}

func GrantPending(ctx context.Context, q *store.Queries, userID, grantID uuid.UUID, now time.Time) (map[uuid.UUID]Proposal, error) {
	rows, err := q.ListGrantResumeProposals(ctx, store.ListGrantResumeProposalsParams{UserID: userID, GrantID: grantID, OutcomesAfter: now})
	if err != nil {
		return nil, fmt.Errorf("proposal: list grant proposals: %w", err)
	}
	var live []store.ResumeProposal
	for _, row := range rows {
		if row.State == StatePending && row.ExpiresAt.After(now) {
			live = append(live, row)
		}
	}
	loaded, err := loadAll(ctx, q, userID, live)
	if err != nil {
		return nil, err
	}
	out := make(map[uuid.UUID]Proposal, len(loaded))
	for _, item := range loaded {
		out[item.ResumeID] = item
	}
	return out, nil
}

func loadAll(ctx context.Context, q *store.Queries, userID uuid.UUID, rows []store.ResumeProposal) ([]Proposal, error) {
	ids := make([]uuid.UUID, len(rows))
	for i, row := range rows {
		ids[i] = row.ID
	}
	changes, err := LoadChanges(ctx, q, userID, ids)
	if err != nil {
		return nil, err
	}
	out := make([]Proposal, len(rows))
	for i, row := range rows {
		out[i] = fromRow(row)
		out[i].Changes = changes[row.ID]
	}
	return out, nil
}

func GrantRecords(ctx context.Context, q *store.Queries, userID, grantID uuid.UUID, now time.Time) ([]GrantRecord, error) {
	after := now.Add(-OutcomeRetention)
	rows, err := q.ListGrantResumeProposals(ctx, store.ListGrantResumeProposalsParams{UserID: userID, GrantID: grantID, OutcomesAfter: after})
	if err != nil {
		return nil, fmt.Errorf("proposal: list grant records: %w", err)
	}
	var records []GrantRecord
	index := map[uuid.UUID]int{}
	var ids []uuid.UUID
	for _, row := range rows {
		record := GrantRecord{Proposal: fromRow(row), State: row.State}
		if row.State == StatePending && !row.ExpiresAt.After(now) {
			if !row.ExpiresAt.After(after) {
				continue
			}
			record.State = StateExpired
		}
		index[row.ID] = len(records)
		ids = append(ids, row.ID)
		records = append(records, record)
	}
	if len(ids) == 0 {
		return nil, nil
	}
	changes, err := q.ListResumeProposalChanges(ctx, store.ListResumeProposalChangesParams{UserID: userID, ProposalIds: ids, OutcomesAfter: after})
	if err != nil {
		return nil, fmt.Errorf("proposal: list grant outcomes: %w", err)
	}
	for _, row := range changes {
		if err = records[index[row.ProposalID]].add(row); err != nil {
			return nil, err
		}
	}
	return records, nil
}

func (r *GrantRecord) add(row store.ResumeProposalChange) error {
	outcome := Outcome{ID: row.ID, State: row.State, Keys: row.PartKeys, UpdatedAt: row.UpdatedAt, DecidedAt: row.DecidedAt}
	switch {
	case row.State != StatePending:
	case r.State == StatePending:
		change, err := decodeChange(row)
		if err != nil {
			return fmt.Errorf("proposal: decode change: %w", err)
		}
		r.Changes = append(r.Changes, change)
	default:
		outcome.State, outcome.DecidedAt = r.State, &r.ExpiresAt
	}
	r.Outcomes = append(r.Outcomes, outcome)
	return nil
}
