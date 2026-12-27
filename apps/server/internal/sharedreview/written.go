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

func (s *Service) Target(ctx context.Context, writer uuid.UUID, slug string) (*Written, error) {
	var stored *Written
	err := pgx.BeginTxFunc(ctx, s.pool, snapshot(), func(tx pgx.Tx) error {
		q := s.q.WithTx(tx)
		now := s.instant()
		resume, err := q.GetReviewTargetResume(ctx, slug)
		if errors.Is(err, pgx.ErrNoRows) {
			return ErrUnavailable
		}
		if err != nil {
			return fmt.Errorf("sharedreview: read target: %w", err)
		}
		if admitErr := admitWriter(ctx, q, writer, resume.UserID, resume.FeedbackOpen); admitErr != nil {
			return admitErr
		}
		found, err := listWritten(ctx, q, store.ListWrittenReviewsParams{ReviewerID: writer, StandingAfter: StandingAfter(now), ResumeID: &resume.ID})
		if err != nil {
			return err
		}
		if len(found) != 0 {
			stored = &found[0]
			return nil
		}
		full, err := resumeFull(ctx, q, resume.ID, now)
		if err != nil {
			return err
		}
		if full {
			return ErrUnavailable
		}
		return nil
	})
	if err != nil {
		return nil, err
	}
	return stored, nil
}

func (s *Service) ListWritten(ctx context.Context, writer uuid.UUID) ([]Written, error) {
	var written []Written
	err := pgx.BeginTxFunc(ctx, s.pool, snapshot(), func(tx pgx.Tx) error {
		var err error
		written, err = WrittenTx(ctx, s.q.WithTx(tx), writer, s.instant())
		return err
	})
	return written, err
}

func (s *Service) GetWritten(ctx context.Context, writer, reviewID uuid.UUID) (Written, error) {
	var written []Written
	err := pgx.BeginTxFunc(ctx, s.pool, snapshot(), func(tx pgx.Tx) error {
		var err error
		written, err = listWritten(ctx, s.q.WithTx(tx), store.ListWrittenReviewsParams{
			ReviewerID: writer, StandingAfter: StandingAfter(s.instant()), ReviewID: &reviewID,
		})
		return err
	})
	if err != nil {
		return Written{}, err
	}
	if len(written) == 0 {
		return Written{}, ErrNotFound
	}
	return written[0], nil
}

func (s *Service) DeleteWritten(ctx context.Context, writer, reviewID uuid.UUID) error {
	now := s.instant()
	resumeID, err := s.q.GetWrittenReviewResume(ctx, store.GetWrittenReviewResumeParams{
		ID: reviewID, ReviewerID: writer, StandingAfter: StandingAfter(now),
	})
	if errors.Is(err, pgx.ErrNoRows) {
		return ErrNotFound
	}
	if err != nil {
		return fmt.Errorf("sharedreview: read written review: %w", err)
	}
	return s.remove(ctx, removal{writer: writer, resumeID: resumeID, reviewID: reviewID, by: RemovedByWriter, now: now})
}

func WrittenTx(ctx context.Context, q *store.Queries, writer uuid.UUID, now time.Time) ([]Written, error) {
	return listWritten(ctx, q, store.ListWrittenReviewsParams{ReviewerID: writer, StandingAfter: StandingAfter(now)})
}

func listWritten(ctx context.Context, q *store.Queries, params store.ListWrittenReviewsParams) ([]Written, error) {
	rows, err := q.ListWrittenReviews(ctx, params)
	if err != nil {
		return nil, fmt.Errorf("sharedreview: list written reviews: %w", err)
	}
	reviewRows := make([]store.ResumeReview, len(rows))
	for i, row := range rows {
		reviewRows[i] = row.ResumeReview
	}
	reviews, err := withComments(ctx, q, reviewRows)
	if err != nil {
		return nil, err
	}
	written := make([]Written, len(rows))
	for i, row := range rows {
		written[i] = Written{Review: reviews[i], Slug: row.ResumeReview.SlugSeen, Open: row.FeedbackOpen}
	}
	return written, nil
}

func withComments(ctx context.Context, q *store.Queries, rows []store.ResumeReview) ([]Review, error) {
	reviews := make([]Review, len(rows))
	if len(rows) == 0 {
		return reviews, nil
	}
	ids := make([]uuid.UUID, len(rows))
	for i, row := range rows {
		ids[i] = row.ID
	}
	commentRows, err := q.ListReviewComments(ctx, ids)
	if err != nil {
		return nil, fmt.Errorf("sharedreview: list comments: %w", err)
	}
	comments := make(map[uuid.UUID][]Comment, len(rows))
	for _, row := range commentRows {
		comments[row.ReviewID] = append(comments[row.ReviewID], commentOf(row))
	}
	for i, row := range rows {
		reviews[i] = reviewOf(row, comments[row.ID])
	}
	return reviews, nil
}
