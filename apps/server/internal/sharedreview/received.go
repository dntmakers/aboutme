package sharedreview

import (
	"context"
	"fmt"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"danny.vn/aboutme/apps/server/internal/store"
)

func (s *Service) Counts(ctx context.Context, owner uuid.UUID) ([]Count, error) {
	rows, err := s.q.ListReviewCounts(ctx, store.ListReviewCountsParams{OwnerID: owner, StandingAfter: StandingAfter(s.instant())})
	if err != nil {
		return nil, fmt.Errorf("sharedreview: count received reviews: %w", err)
	}
	counts := make([]Count, len(rows))
	for i, row := range rows {
		counts[i] = Count{ResumeID: row.ResumeID, Total: row.Total, Unseen: row.Unseen}
	}
	return counts, nil
}

func (s *Service) ListReceived(ctx context.Context, owner, resumeID uuid.UUID) (Received, error) {
	var received Received
	err := pgx.BeginTxFunc(ctx, s.pool, snapshot(), func(tx pgx.Tx) error {
		q, now := s.q.WithTx(tx), s.instant()
		if err := requireOwner(ctx, q, owner, resumeID); err != nil {
			return err
		}
		var err error
		if received.Reviews, err = ReceivedTx(ctx, q, owner, resumeID, now); err != nil {
			return err
		}
		received.Removed, err = receivedRemovals(ctx, q, store.ListReceivedRemovalsParams{
			ResumeID: resumeID, OwnerID: owner, RemovedAfter: RemovedAfter(now),
		})
		return err
	})
	if err != nil {
		return Received{}, err
	}
	return received, nil
}

func ReceivedTx(ctx context.Context, q *store.Queries, owner, resumeID uuid.UUID, now time.Time) ([]Review, error) {
	rows, err := q.ListReceivedReviews(ctx, store.ListReceivedReviewsParams{
		ResumeID: resumeID, OwnerID: owner, StandingAfter: StandingAfter(now),
	})
	if err != nil {
		return nil, fmt.Errorf("sharedreview: list received reviews: %w", err)
	}
	return withComments(ctx, q, rows)
}

func (s *Service) MarkSeen(ctx context.Context, owner, resumeID uuid.UUID, shown []Seen) error {
	return s.onReceived(ctx, owner, resumeID, seenIDs(shown), func(q *store.Queries, rows []store.ResumeReview) error {
		highest := make(map[uuid.UUID]int64, len(shown))
		for _, item := range shown {
			highest[item.ID] = max(highest[item.ID], item.Revision)
		}
		for _, row := range rows {
			if err := q.MarkReviewSeen(ctx, store.MarkReviewSeenParams{ID: row.ID, ShownRevision: highest[row.ID]}); err != nil {
				return fmt.Errorf("sharedreview: mark seen: %w", err)
			}
		}
		return nil
	})
}

func (s *Service) DeleteReceived(ctx context.Context, owner, resumeID, reviewID uuid.UUID) error {
	if err := requireOwner(ctx, s.q, owner, resumeID); err != nil {
		return err
	}
	now := s.instant()
	writer, err := receivedWriter(ctx, s.q, owner, resumeID, reviewID, now)
	if err != nil {
		return err
	}
	return s.remove(ctx, removal{writer: writer, resumeID: resumeID, reviewID: reviewID, by: RemovedByOwner, now: now})
}

func (s *Service) SetResolved(ctx context.Context, owner, resumeID, reviewID, commentID uuid.UUID, resolved bool, revision int64) (Review, error) {
	var updated Review
	err := s.onReceived(ctx, owner, resumeID, []uuid.UUID{reviewID}, func(q *store.Queries, rows []store.ResumeReview) error {
		if len(rows) == 0 {
			return ErrNotFound
		}
		changed, err := q.SetReviewCommentResolved(ctx, store.SetReviewCommentResolvedParams{ID: commentID, ReviewID: reviewID, Resolved: resolved})
		if err != nil {
			return fmt.Errorf("sharedreview: resolve comment: %w", err)
		}
		if changed == 0 {
			return ErrNotFound
		}
		if rows[0].Revision != revision {
			return ErrChanged
		}
		reviews, err := withComments(ctx, q, rows)
		if err != nil {
			return err
		}
		updated = reviews[0]
		return nil
	})
	return updated, err
}

func (s *Service) onReceived(ctx context.Context, owner, resumeID uuid.UUID, ids []uuid.UUID, act func(*store.Queries, []store.ResumeReview) error) error {
	return pgx.BeginFunc(ctx, s.pool, func(tx pgx.Tx) error {
		q := s.q.WithTx(tx)
		if err := requireOwner(ctx, q, owner, resumeID); err != nil {
			return err
		}
		rows, err := q.LockReceivedReviews(ctx, store.LockReceivedReviewsParams{
			ResumeID: resumeID, OwnerID: owner, Ids: ids, StandingAfter: StandingAfter(s.instant()),
		})
		if err != nil {
			return fmt.Errorf("sharedreview: lock received reviews: %w", err)
		}
		return act(q, rows)
	})
}

func requireOwner(ctx context.Context, q *store.Queries, owner, resumeID uuid.UUID) error {
	owns, err := q.OwnsReviewedResume(ctx, store.OwnsReviewedResumeParams{ID: resumeID, OwnerID: owner})
	if err != nil {
		return fmt.Errorf("sharedreview: read resume owner: %w", err)
	}
	if !owns {
		return ErrResumeNotFound
	}
	return nil
}

func seenIDs(shown []Seen) []uuid.UUID {
	ids := make([]uuid.UUID, len(shown))
	for i, item := range shown {
		ids[i] = item.ID
	}
	return ids
}
