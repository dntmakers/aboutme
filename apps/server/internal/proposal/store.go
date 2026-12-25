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

var (
	ErrNotFound = errors.New("proposal not found")
	ErrChanged  = errors.New("proposal changed")
	ErrStale    = errors.New("proposal is stale")
)

type OwnerProposal struct {
	Proposal
	Connected bool
}

type SaveInput struct {
	UserID     uuid.UUID
	GrantID    uuid.UUID
	ResumeID   uuid.UUID
	Current    *Proposal
	Merged     Merged
	Claims     json.RawMessage
	ExtraBytes int
	Now        time.Time
}

func LockGrantProposalTx(ctx context.Context, q *store.Queries, userID, grantID, resumeID uuid.UUID, now time.Time) (*Proposal, error) {
	row, err := q.GetGrantResumeProposalForUpdate(ctx, store.GetGrantResumeProposalForUpdateParams{
		UserID: userID, GrantID: grantID, ResumeID: resumeID,
	})
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, fmt.Errorf("proposal: lock grant proposal: %w", err)
	}
	if !row.ExpiresAt.After(now) {
		return nil, ExpireTx(ctx, q, userID, row.ID, now)
	}
	return loadOne(ctx, q, userID, row)
}

func GrantProposal(ctx context.Context, q *store.Queries, userID, grantID, resumeID uuid.UUID, now time.Time) (*Proposal, error) {
	row, err := q.GetGrantResumeProposal(ctx, store.GetGrantResumeProposalParams{
		UserID: userID, GrantID: grantID, ResumeID: resumeID, Now: now,
	})
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, fmt.Errorf("proposal: read grant proposal: %w", err)
	}
	return loadOne(ctx, q, userID, row)
}

func LockProposalTx(ctx context.Context, q *store.Queries, userID, resumeID, proposalID uuid.UUID, now time.Time) (Proposal, error) {
	row, err := q.GetResumeProposalForUpdate(ctx, store.GetResumeProposalForUpdateParams{
		UserID: userID, ResumeID: resumeID, ProposalID: proposalID,
	})
	if errors.Is(err, pgx.ErrNoRows) {
		return Proposal{}, ErrNotFound
	}
	if err != nil {
		return Proposal{}, fmt.Errorf("proposal: lock: %w", err)
	}
	if row.State != StatePending || !row.ExpiresAt.After(now) {
		return Proposal{}, ErrChanged
	}
	loaded, err := loadOne(ctx, q, userID, row)
	if err != nil {
		return Proposal{}, err
	}
	return *loaded, nil
}

func ListPending(ctx context.Context, q *store.Queries, userID, resumeID uuid.UUID, now time.Time) ([]OwnerProposal, error) {
	rows, err := q.ListPendingResumeProposals(ctx, store.ListPendingResumeProposalsParams{
		UserID: userID, ResumeID: resumeID, Now: now,
	})
	if err != nil {
		return nil, fmt.Errorf("proposal: list: %w", err)
	}
	out := make([]OwnerProposal, len(rows))
	ids := make([]uuid.UUID, len(rows))
	for i, row := range rows {
		out[i] = OwnerProposal{Proposal: fromRow(row.ResumeProposal), Connected: row.Connected}
		ids[i] = row.ResumeProposal.ID
	}
	changes, err := LoadChanges(ctx, q, userID, ids)
	if err != nil {
		return nil, err
	}
	for i := range out {
		out[i].Changes = changes[out[i].ID]
	}
	return out, nil
}

func loadOne(ctx context.Context, q *store.Queries, userID uuid.UUID, row store.ResumeProposal) (*Proposal, error) {
	out := fromRow(row)
	changes, err := LoadChanges(ctx, q, userID, []uuid.UUID{row.ID})
	if err != nil {
		return nil, err
	}
	out.Changes = changes[row.ID]
	return &out, nil
}

func fromRow(row store.ResumeProposal) Proposal {
	return Proposal{
		ID: row.ID, ResumeID: row.ResumeID, GrantID: row.GrantID, ClientName: row.ClientName,
		NextSequence: row.NextSequence, ByteSize: row.ByteSize, Claims: row.Claims,
		CreatedAt: row.CreatedAt, UpdatedAt: row.UpdatedAt, ExpiresAt: row.ExpiresAt,
	}
}

func LoadChanges(ctx context.Context, q *store.Queries, userID uuid.UUID, proposals []uuid.UUID) (map[uuid.UUID][]Change, error) {
	out := make(map[uuid.UUID][]Change, len(proposals))
	if len(proposals) == 0 {
		return out, nil
	}
	rows, err := q.ListPendingResumeProposalChanges(ctx, store.ListPendingResumeProposalChangesParams{UserID: userID, ProposalIds: proposals})
	if err != nil {
		return nil, fmt.Errorf("proposal: load changes: %w", err)
	}
	for _, row := range rows {
		out[row.ProposalID] = append(out[row.ProposalID], decodeChange(row))
	}
	return out, nil
}

func decodeChange(row store.ResumeProposalChange) Change {
	change := Change{
		ID: row.ID, Sequence: row.Sequence, SchemaVersion: row.SchemaVersion,
		CreatedAt: row.CreatedAt, UpdatedAt: row.UpdatedAt,
	}
	parts, projects, err := decodeValues(row)
	if err != nil {
		change.Unreadable = true
		for _, key := range row.PartKeys {
			change.Parts = append(change.Parts, Part{Key: key})
		}
		return change
	}
	change.Parts, change.Projects = parts, projects
	return change
}

func decodeValues(row store.ResumeProposalChange) (parts []Part, projects []Pin, err error) {
	if err = json.Unmarshal(row.Parts, &parts); err != nil {
		return nil, nil, err
	}
	if err = json.Unmarshal(row.Projects, &projects); err != nil {
		return nil, nil, err
	}
	for i := range parts {
		if parts[i].Base, err = canonicalValue(parts[i].Base); err != nil {
			return nil, nil, err
		}
		if parts[i].Result, err = canonicalValue(parts[i].Result); err != nil {
			return nil, nil, err
		}
	}
	return parts, projects, nil
}

func Library(ctx context.Context, q *store.Queries, userID uuid.UUID, changes []Change) (map[uuid.UUID]int64, error) {
	var ids []uuid.UUID
	for _, change := range changes {
		for _, pin := range change.Projects {
			ids = append(ids, pin.ID)
		}
	}
	return revisions(ctx, q, userID, ids)
}

func revisions(ctx context.Context, q *store.Queries, userID uuid.UUID, ids []uuid.UUID) (map[uuid.UUID]int64, error) {
	library := make(map[uuid.UUID]int64, len(ids))
	if len(ids) == 0 {
		return library, nil
	}
	rows, err := q.ListProjectRevisions(ctx, store.ListProjectRevisionsParams{UserID: userID, Ids: ids})
	if err != nil {
		return nil, fmt.Errorf("proposal: read project revisions: %w", err)
	}
	for _, row := range rows {
		library[row.ID] = row.Revision
	}
	return library, nil
}

func SaveTx(ctx context.Context, q *store.Queries, input SaveInput) (*Proposal, error) {
	if !input.Merged.Changed() {
		return input.Current, nil
	}
	next, stored := int64(1), int64(0)
	if input.Current != nil {
		next, stored = input.Current.NextSequence, int64(input.Current.ByteSize)
	}
	changes, next, err := number(input.Merged.Changes, next, input.Now)
	if err != nil {
		return nil, err
	}
	size, err := Size(changes)
	if err != nil {
		return nil, err
	}
	size += input.ExtraBytes
	if storedTextSize(input.Claims) > MaxProposalBytes {
		return nil, ErrLimit
	}
	total, err := AccountBytesTx(ctx, q, input.UserID, input.Now)
	if err != nil {
		return nil, err
	}
	if err = CheckLimits(len(changes), size, total-stored); err != nil {
		return nil, err
	}
	saved, err := openTx(ctx, q, input, next, size, len(changes))
	if err != nil || saved == nil {
		return nil, err
	}
	for i := range changes {
		if !input.Merged.Changes[i].Touched {
			continue
		}
		if err = saveChangeTx(ctx, q, input.UserID, saved.ID, &changes[i]); err != nil {
			return nil, err
		}
	}
	saved.Changes = changes
	if len(changes) == 0 {
		return nil, settleTx(ctx, q, input.UserID, saved.ID, next, nil, nil, input.Now)
	}
	return saved, nil
}

func openTx(ctx context.Context, q *store.Queries, input SaveInput, next int64, size, changes int) (*Proposal, error) {
	bytes, err := storedBytes(size)
	if err != nil {
		return nil, err
	}
	if input.Current == nil {
		if changes == 0 {
			return nil, nil
		}
		row, insertErr := q.InsertResumeProposal(ctx, store.InsertResumeProposalParams{
			UserID: input.UserID, GrantID: input.GrantID, ResumeID: input.ResumeID,
			NextSequence: next, ByteSize: bytes, Claims: input.Claims,
			CreatedAt: input.Now, ExpiresAt: input.Now.Add(PendingLifetime),
		})
		if errors.Is(insertErr, pgx.ErrNoRows) {
			return nil, ErrNotFound
		}
		if insertErr != nil {
			return nil, fmt.Errorf("proposal: insert: %w", insertErr)
		}
		saved := fromRow(row)
		return &saved, nil
	}
	saved := *input.Current
	if removed := input.Merged.Removed; len(removed) > 0 {
		deleted, deleteErr := q.DeleteResumeProposalChanges(ctx, store.DeleteResumeProposalChangesParams{
			UserID: input.UserID, ProposalID: saved.ID, ChangeIds: removed,
		})
		if deleteErr != nil {
			return nil, fmt.Errorf("proposal: delete changes: %w", deleteErr)
		}
		if deleted != int64(len(removed)) {
			return nil, ErrChanged
		}
	}
	saved.NextSequence, saved.ByteSize, saved.UpdatedAt = next, bytes, input.Now
	saved.Claims = input.Claims
	if changes == 0 {
		return &saved, nil
	}
	return &saved, updateTx(ctx, q, input.UserID, saved.ID, next, size, input.Claims, input.Now)
}

func number(merged []MergedChange, next int64, now time.Time) ([]Change, int64, error) {
	out := make([]Change, len(merged))
	for i, change := range merged {
		if change.Touched {
			if next == math.MaxInt64 {
				return nil, 0, ErrLimit
			}
			change.Sequence, change.UpdatedAt = next, now
			next++
		}
		out[i] = change.Change
	}
	return out, next, nil
}

func saveChangeTx(ctx context.Context, q *store.Queries, userID, proposalID uuid.UUID, change *Change) error {
	parts, err := encode(nonNil(change.Parts))
	if err != nil {
		return err
	}
	projects, err := encode(nonNil(change.Projects))
	if err != nil {
		return err
	}
	if change.ID == uuid.Nil {
		change.ID, err = q.InsertResumeProposalChange(ctx, store.InsertResumeProposalChangeParams{
			UserID: userID, ProposalID: proposalID, Sequence: change.Sequence, PartKeys: change.Keys(),
			Parts: parts, Projects: projects, SchemaVersion: change.SchemaVersion,
			CreatedAt: change.CreatedAt, UpdatedAt: change.UpdatedAt,
		})
		if err != nil {
			return fmt.Errorf("proposal: insert change: %w", err)
		}
		return nil
	}
	updated, err := q.UpdateResumeProposalChange(ctx, store.UpdateResumeProposalChangeParams{
		UserID: userID, ProposalID: proposalID, ChangeID: change.ID, Sequence: change.Sequence,
		PartKeys: change.Keys(), Parts: parts, Projects: projects, UpdatedAt: change.UpdatedAt,
	})
	if err != nil {
		return fmt.Errorf("proposal: update change: %w", err)
	}
	if updated != 1 {
		return ErrChanged
	}
	return nil
}
