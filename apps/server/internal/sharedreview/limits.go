package sharedreview

import (
	"context"
	"fmt"
	"time"

	"github.com/google/uuid"

	"danny.vn/aboutme/apps/server/internal/store"
)

const (
	MaxAge             = 180 * 24 * time.Hour
	SweepAge           = 178 * 24 * time.Hour
	RemovalAge         = 7 * 24 * time.Hour
	MaxPerResume       = 50
	MaxPerWriter       = 50
	MaxNewPerDay       = 10
	MaxBlocks          = 200
	MaxNameRunes       = 80
	MaxOverallRunes    = 2000
	MaxCommentRunes    = 1000
	MaxAnchored        = 20
	MaxCommentBytes    = 8 * 1024
	newReviewWindow    = 24 * time.Hour
	SavesPerHour       = 30
	MaxSeenPerRequest  = MaxPerResume
	MaxCommentsPerSave = MaxAnchored + 1
)

func StandingAfter(now time.Time) time.Time { return now.Add(-MaxAge) }

func RemovedAfter(now time.Time) time.Time { return now.Add(-RemovalAge) }

func resumeFull(ctx context.Context, q *store.Queries, resumeID uuid.UUID, now time.Time) (bool, error) {
	count, err := q.CountReviewsOfResume(ctx, store.CountReviewsOfResumeParams{ResumeID: resumeID, StandingAfter: StandingAfter(now)})
	if err != nil {
		return false, fmt.Errorf("sharedreview: count resume reviews: %w", err)
	}
	return count >= MaxPerResume, nil
}

func admitNewReview(ctx context.Context, q *store.Queries, resumeID, writer uuid.UUID, now time.Time) error {
	full, err := resumeFull(ctx, q, resumeID, now)
	if err != nil {
		return err
	}
	if full {
		return ErrUnavailable
	}
	counts, err := q.CountReviewsByWriter(ctx, store.CountReviewsByWriterParams{
		ReviewerID: writer, StandingAfter: StandingAfter(now), RemovedAfter: RemovedAfter(now), CreatedAfter: now.Add(-newReviewWindow),
	})
	if err != nil {
		return fmt.Errorf("sharedreview: count written reviews: %w", err)
	}
	if counts.Standing >= MaxPerWriter {
		return ErrAccountFull
	}
	if counts.Recent >= MaxNewPerDay {
		return ErrDailyLimit
	}
	return nil
}
