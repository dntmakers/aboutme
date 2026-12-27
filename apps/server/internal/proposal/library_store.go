package proposal

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"math"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"danny.vn/aboutme/apps/server/internal/store"
)

type OwnerProjectProposal struct {
	ProjectProposal
	Connected bool
}

type ProjectInput struct {
	UserID       uuid.UUID
	GrantID      uuid.UUID
	ProjectID    uuid.UUID
	Kind         string
	BaseRevision int64
	Result       *ProjectValues
	Claim        func(current *ProjectProposal, sequence int64) (claims json.RawMessage, changed bool, err error)
	Now          time.Time
}

func SaveProjectTx(ctx context.Context, q *store.Queries, input ProjectInput) (bool, error) {
	current, err := lockGrantProjectTx(ctx, q, input.UserID, input.GrantID, input.ProjectID, input.Now)
	if err != nil {
		return false, err
	}
	var held int64
	sequence := int64(1)
	same := false
	if current != nil {
		held = int64(current.ByteSize)
		if !current.Unreadable && current.Kind == input.Kind && current.BaseRevision == input.BaseRevision {
			if same, err = sameValues(current.Result, input.Result); err != nil {
				return false, err
			}
		}
		if current.Sequence == math.MaxInt64 {
			return false, ErrLimit
		}
		sequence = current.Sequence + 1
	}
	var claims json.RawMessage
	reclaimed := false
	if input.Claim != nil {
		if claims, reclaimed, err = input.Claim(current, sequence); err != nil {
			return false, err
		}
	}
	if same && !reclaimed {
		return false, nil
	}
	var result json.RawMessage
	if input.Result != nil {
		if result, err = encode(input.Result); err != nil {
			return false, err
		}
	}
	total, err := AccountBytesTx(ctx, q, input.UserID, input.Now)
	if err != nil {
		return false, err
	}
	if storedTextSize(claims) > MaxProposalBytes {
		return false, ErrLimit
	}
	size := len(result) + len(claims)
	if err = CheckLimits(1, size, total-held); err != nil {
		return false, err
	}
	bytes, err := storedBytes(size)
	if err != nil {
		return false, err
	}
	if current == nil {
		_, err = q.InsertProjectProposal(ctx, store.InsertProjectProposalParams{
			UserID: input.UserID, GrantID: input.GrantID, ProjectID: input.ProjectID, Kind: input.Kind,
			BaseRevision: input.BaseRevision, Result: result, Claims: claims, ByteSize: bytes,
			CreatedAt: input.Now, ExpiresAt: input.Now.Add(PendingLifetime),
		})
	} else {
		_, err = q.UpdateProjectProposal(ctx, store.UpdateProjectProposalParams{
			UserID: input.UserID, ProposalID: current.ID, Kind: input.Kind, BaseRevision: input.BaseRevision,
			Result: result, Claims: claims, ByteSize: bytes, UpdatedAt: input.Now,
		})
	}
	if errors.Is(err, pgx.ErrNoRows) {
		return false, ErrNotFound
	}
	if err != nil {
		return false, fmt.Errorf("proposal: save project proposal: %w", err)
	}
	return true, nil
}

func DropProjectTx(ctx context.Context, q *store.Queries, userID, grantID, projectID uuid.UUID, now time.Time) error {
	current, err := lockGrantProjectTx(ctx, q, userID, grantID, projectID, now)
	if err != nil || current == nil {
		return err
	}
	deleted, err := q.DeletePendingProjectProposal(ctx, store.DeletePendingProjectProposalParams{UserID: userID, ProposalID: current.ID})
	if err != nil {
		return fmt.Errorf("proposal: delete project proposal: %w", err)
	}
	if deleted != 1 {
		return ErrChanged
	}
	return nil
}

func lockGrantProjectTx(ctx context.Context, q *store.Queries, userID, grantID, projectID uuid.UUID, now time.Time) (*ProjectProposal, error) {
	row, err := q.GetGrantProjectProposalForUpdate(ctx, store.GetGrantProjectProposalForUpdateParams{
		UserID: userID, GrantID: grantID, ProjectID: projectID,
	})
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, fmt.Errorf("proposal: lock grant project proposal: %w", err)
	}
	if !row.ExpiresAt.After(now) {
		return nil, CloseProjectTx(ctx, q, userID, row.ID, StateExpired, now)
	}
	current := projectFromRow(row)
	return &current, nil
}

func CloseProjectTx(ctx context.Context, q *store.Queries, userID, proposalID uuid.UUID, state string, now time.Time) error {
	closed, err := q.CloseProjectProposal(ctx, store.CloseProjectProposalParams{
		UserID: userID, ProposalID: proposalID, State: state, Now: now,
	})
	if err != nil {
		return fmt.Errorf("proposal: close project proposal: %w", err)
	}
	if closed != 1 {
		return ErrChanged
	}
	return nil
}

func GetProject(ctx context.Context, q *store.Queries, userID, projectID, proposalID uuid.UUID, now time.Time) (ProjectProposal, error) {
	row, err := q.GetProjectProposal(ctx, store.GetProjectProposalParams{UserID: userID, ProjectID: projectID, ProposalID: proposalID})
	return openProject(row, err, now)
}

func LockProjectTx(ctx context.Context, q *store.Queries, userID, projectID, proposalID uuid.UUID, now time.Time) (ProjectProposal, error) {
	row, err := q.GetProjectProposalForUpdate(ctx, store.GetProjectProposalForUpdateParams{UserID: userID, ProjectID: projectID, ProposalID: proposalID})
	return openProject(row, err, now)
}

func openProject(row store.ProjectProposal, err error, now time.Time) (ProjectProposal, error) {
	if errors.Is(err, pgx.ErrNoRows) {
		return ProjectProposal{}, ErrNotFound
	}
	if err != nil {
		return ProjectProposal{}, fmt.Errorf("proposal: read project proposal: %w", err)
	}
	if row.State != StatePending || !row.ExpiresAt.After(now) {
		return ProjectProposal{}, ErrChanged
	}
	return projectFromRow(row), nil
}

func GrantProject(ctx context.Context, q *store.Queries, userID, grantID, projectID uuid.UUID, now time.Time) (*ProjectProposal, error) {
	row, err := q.GetGrantProjectProposal(ctx, store.GetGrantProjectProposalParams{
		UserID: userID, GrantID: grantID, ProjectID: projectID, Now: now,
	})
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, fmt.Errorf("proposal: read grant project proposal: %w", err)
	}
	current := projectFromRow(row)
	return &current, nil
}

func ListProject(ctx context.Context, q *store.Queries, userID, projectID uuid.UUID, now time.Time) ([]OwnerProjectProposal, error) {
	rows, err := q.ListPendingProjectProposals(ctx, store.ListPendingProjectProposalsParams{UserID: userID, ProjectID: projectID, Now: now})
	if err != nil {
		return nil, fmt.Errorf("proposal: list project proposals: %w", err)
	}
	out := make([]OwnerProjectProposal, len(rows))
	for i, row := range rows {
		out[i] = OwnerProjectProposal{ProjectProposal: projectFromRow(row.ProjectProposal), Connected: row.Connected}
	}
	return out, nil
}

func AccountProjects(ctx context.Context, q *store.Queries, userID uuid.UUID, now time.Time) ([]ProjectProposal, error) {
	rows, err := q.ListAccountPendingProjectProposals(ctx, store.ListAccountPendingProjectProposalsParams{UserID: userID, Now: now})
	if err != nil {
		return nil, fmt.Errorf("proposal: list account project proposals: %w", err)
	}
	return projectsFromRows(rows), nil
}

func GrantProjectRecords(ctx context.Context, q *store.Queries, userID, grantID uuid.UUID, now time.Time) ([]ProjectProposal, error) {
	after := now.Add(-OutcomeRetention)
	rows, err := q.ListGrantProjectProposals(ctx, store.ListGrantProjectProposalsParams{UserID: userID, GrantID: grantID, OutcomesAfter: after})
	if err != nil {
		return nil, fmt.Errorf("proposal: list grant project records: %w", err)
	}
	out := make([]ProjectProposal, 0, len(rows))
	for _, record := range projectsFromRows(rows) {
		if record.State == StatePending && !record.ExpiresAt.After(now) {
			if !record.ExpiresAt.After(after) {
				continue
			}
			record.State, record.ClosedAt = StateExpired, &record.ExpiresAt
		}
		out = append(out, record)
	}
	return out, nil
}

func CountProjects(ctx context.Context, q *store.Queries, userID uuid.UUID, now time.Time) (map[uuid.UUID]int64, error) {
	rows, err := q.CountPendingProjectProposals(ctx, store.CountPendingProjectProposalsParams{UserID: userID, Now: now})
	if err != nil {
		return nil, fmt.Errorf("proposal: count project proposals: %w", err)
	}
	counts := make(map[uuid.UUID]int64, len(rows))
	for _, row := range rows {
		counts[row.ProjectID] = row.Proposals
	}
	return counts, nil
}

func ProjectRevisions(ctx context.Context, q *store.Queries, userID uuid.UUID, records []ProjectProposal) (map[uuid.UUID]int64, error) {
	ids := make([]uuid.UUID, len(records))
	for i, record := range records {
		ids[i] = record.ProjectID
	}
	return revisions(ctx, q, userID, ids)
}
