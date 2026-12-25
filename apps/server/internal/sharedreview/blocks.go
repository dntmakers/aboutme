package sharedreview

import (
	"context"
	"errors"
	"fmt"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"danny.vn/aboutme/apps/server/internal/store"
)

func (s *Service) Block(ctx context.Context, owner, resumeID, reviewID uuid.UUID) error {
	writer, err := s.writerOf(ctx, owner, resumeID, reviewID)
	if err != nil {
		return err
	}
	s.reachLocks()
	return pgx.BeginFunc(ctx, s.pool, func(tx pgx.Tx) error {
		return s.blockTx(ctx, s.q.WithTx(tx), owner, resumeID, reviewID, writer)
	})
}

func (s *Service) writerOf(ctx context.Context, owner, resumeID, reviewID uuid.UUID) (uuid.UUID, error) {
	if err := requireOwner(ctx, s.q, owner, resumeID); err != nil {
		return uuid.Nil, err
	}
	now := s.instant()
	writer, err := receivedWriter(ctx, s.q, owner, resumeID, reviewID, now)
	if !errors.Is(err, ErrNotFound) {
		return writer, err
	}
	removed, err := receivedRemoval(ctx, s.q, owner, resumeID, reviewID, now)
	return removed.ReviewerID, err
}

func (s *Service) blockTx(ctx context.Context, q *store.Queries, owner, resumeID, reviewID, writer uuid.UUID) error {
	users, err := q.LockReviewUsers(ctx, []uuid.UUID{owner, writer})
	if err != nil {
		return fmt.Errorf("sharedreview: lock block accounts: %w", err)
	}
	if len(users) != 2 {
		return ErrNotFound
	}
	if _, lockErr := q.LockReviewResumesOfOwner(ctx, owner); lockErr != nil {
		return fmt.Errorf("sharedreview: lock blocked resumes: %w", lockErr)
	}
	rows, err := q.LockReviewsByWriterForOwner(ctx, store.LockReviewsByWriterForOwnerParams{OwnerID: owner, ReviewerID: writer})
	if err != nil {
		return fmt.Errorf("sharedreview: lock blocked reviews: %w", err)
	}
	now := s.instant()
	name := ""
	var standing, expired []uuid.UUID
	for _, row := range rows {
		if !row.UpdatedAt.After(StandingAfter(now)) {
			expired = append(expired, row.ID)
			continue
		}
		standing = append(standing, row.ID)
		if row.ID == reviewID && row.ResumeID == resumeID {
			name = row.ReviewerName
		}
	}
	if name == "" {
		removed, removedErr := receivedRemoval(ctx, q, owner, resumeID, reviewID, now)
		if removedErr != nil {
			return removedErr
		}
		name = removed.ReviewerName
	}
	if err := addBlock(ctx, q, store.InsertReviewBlockParams{OwnerID: owner, BlockedID: writer, BlockedName: name, CreatedAt: now}); err != nil {
		return err
	}
	if _, err := removeReviews(ctx, q, standing, RemovedByOwner, now); err != nil {
		return err
	}
	if _, err := q.DeleteReviews(ctx, expired); err != nil {
		return fmt.Errorf("sharedreview: delete expired reviews: %w", err)
	}
	return nil
}

func addBlock(ctx context.Context, q *store.Queries, block store.InsertReviewBlockParams) error {
	blocked, err := q.HasReviewBlock(ctx, store.HasReviewBlockParams{OwnerID: block.OwnerID, BlockedID: block.BlockedID})
	if err != nil {
		return fmt.Errorf("sharedreview: read block: %w", err)
	}
	if blocked {
		return nil
	}
	count, err := q.CountReviewBlocks(ctx, block.OwnerID)
	if err != nil {
		return fmt.Errorf("sharedreview: count blocks: %w", err)
	}
	if count >= MaxBlocks {
		return ErrBlockLimit
	}
	if err := q.InsertReviewBlock(ctx, block); err != nil {
		return fmt.Errorf("sharedreview: create block: %w", err)
	}
	return nil
}

func (s *Service) Unblock(ctx context.Context, owner, blockID uuid.UUID) error {
	deleted, err := s.q.DeleteReviewBlock(ctx, store.DeleteReviewBlockParams{ID: blockID, OwnerID: owner})
	if err != nil {
		return fmt.Errorf("sharedreview: delete block: %w", err)
	}
	if deleted == 0 {
		return ErrNotFound
	}
	return nil
}

func (s *Service) ListBlocks(ctx context.Context, owner uuid.UUID) ([]Block, error) {
	return BlocksTx(ctx, s.q, owner)
}

func BlocksTx(ctx context.Context, q *store.Queries, owner uuid.UUID) ([]Block, error) {
	rows, err := q.ListReviewBlocks(ctx, owner)
	if err != nil {
		return nil, fmt.Errorf("sharedreview: list blocks: %w", err)
	}
	blocks := make([]Block, len(rows))
	for i, row := range rows {
		blocks[i] = Block{ID: row.ID, Name: row.BlockedName, CreatedAt: row.CreatedAt.UTC()}
	}
	return blocks, nil
}
