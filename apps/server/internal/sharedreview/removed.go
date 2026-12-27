package sharedreview

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"danny.vn/aboutme/apps/server/internal/store"
)

type removal struct {
	writer   uuid.UUID
	resumeID uuid.UUID
	reviewID uuid.UUID
	by       RemovedBy
	now      time.Time
}

func (s *Service) remove(ctx context.Context, in removal) error {
	s.reachLocks()
	return pgx.BeginFunc(ctx, s.pool, func(tx pgx.Tx) error {
		q := s.q.WithTx(tx)
		users, err := q.LockReviewUsers(ctx, []uuid.UUID{in.writer})
		if err != nil {
			return fmt.Errorf("sharedreview: lock removed writer: %w", err)
		}
		resumes, err := q.LockReviewResume(ctx, in.resumeID)
		if err != nil {
			return fmt.Errorf("sharedreview: lock removed review resume: %w", err)
		}
		if len(users) != 1 || len(resumes) != 1 {
			return ErrNotFound
		}
		removed, err := removeReviews(ctx, q, []uuid.UUID{in.reviewID}, in.by, in.now)
		if err != nil {
			return err
		}
		if removed == 0 {
			return ErrNotFound
		}
		return nil
	})
}

func removeReviews(ctx context.Context, q *store.Queries, ids []uuid.UUID, by RemovedBy, now time.Time) (int64, error) {
	removed, err := q.RemoveReviews(ctx, store.RemoveReviewsParams{Ids: ids, RemovedBy: string(by), RemovedAt: now})
	if err != nil {
		return 0, fmt.Errorf("sharedreview: remove reviews: %w", err)
	}
	return removed, nil
}

func receivedWriter(ctx context.Context, q *store.Queries, owner, resumeID, reviewID uuid.UUID, now time.Time) (uuid.UUID, error) {
	writer, err := q.GetReceivedReviewWriter(ctx, store.GetReceivedReviewWriterParams{
		ID: reviewID, ResumeID: resumeID, OwnerID: owner, StandingAfter: StandingAfter(now),
	})
	if errors.Is(err, pgx.ErrNoRows) {
		return uuid.Nil, ErrNotFound
	}
	if err != nil {
		return uuid.Nil, fmt.Errorf("sharedreview: read review writer: %w", err)
	}
	return writer, nil
}

func receivedRemoval(ctx context.Context, q *store.Queries, owner, resumeID, reviewID uuid.UUID, now time.Time) (store.ReviewRemoval, error) {
	row, err := q.GetReceivedRemoval(ctx, store.GetReceivedRemovalParams{
		ID: reviewID, ResumeID: resumeID, OwnerID: owner, RemovedAfter: RemovedAfter(now),
	})
	if errors.Is(err, pgx.ErrNoRows) {
		return store.ReviewRemoval{}, ErrNotFound
	}
	if err != nil {
		return store.ReviewRemoval{}, fmt.Errorf("sharedreview: read removed review: %w", err)
	}
	return row, nil
}

func ReceivedRemovalsTx(ctx context.Context, q *store.Queries, owner, resumeID uuid.UUID, now time.Time) ([]Removal, error) {
	return receivedRemovals(ctx, q, store.ListReceivedRemovalsParams{
		ResumeID: resumeID, OwnerID: owner, RemovedAfter: RemovedAfter(now), IncludeBlocked: true,
	})
}

func receivedRemovals(ctx context.Context, q *store.Queries, params store.ListReceivedRemovalsParams) ([]Removal, error) {
	rows, err := q.ListReceivedRemovals(ctx, params)
	if err != nil {
		return nil, fmt.Errorf("sharedreview: list received removals: %w", err)
	}
	return removalsOf(rows), nil
}

func WrittenRemovalsTx(ctx context.Context, q *store.Queries, writer uuid.UUID, now time.Time) ([]Removal, error) {
	rows, err := q.ListWrittenRemovals(ctx, store.ListWrittenRemovalsParams{ReviewerID: writer, RemovedAfter: RemovedAfter(now)})
	if err != nil {
		return nil, fmt.Errorf("sharedreview: list written removals: %w", err)
	}
	return removalsOf(rows), nil
}

func removalsOf(rows []store.ReviewRemoval) []Removal {
	removals := make([]Removal, len(rows))
	for i, row := range rows {
		removals[i] = Removal{
			ID: row.ID, ReviewerName: row.ReviewerName, By: RemovedBy(row.RemovedBy), CreatedAt: row.CreatedAt.UTC(), RemovedAt: row.RemovedAt.UTC(),
		}
	}
	return removals
}
