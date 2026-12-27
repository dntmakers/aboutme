package accountapi

import (
	"context"
	"errors"
	"fmt"
	"sort"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"danny.vn/aboutme/apps/server/internal/sharedreview"
	"danny.vn/aboutme/apps/server/internal/store"
)

var (
	ErrReviewNotFound = errors.New("accountapi: no such review")
	ErrReviewMismatch = errors.New("accountapi: the review was not written by the named account")
)

type ReportedReview struct {
	Account
	ReviewID uuid.UUID
	Name     string
	SavedAt  time.Time
	Comments []string
}

func (s *Service) ReviewForOperator(ctx context.Context, reviewID uuid.UUID) (ReportedReview, error) {
	var reported ReportedReview
	err := pgx.BeginTxFunc(ctx, s.pool, pgx.TxOptions{IsoLevel: pgx.RepeatableRead, AccessMode: pgx.ReadOnly}, func(tx pgx.Tx) error {
		q := store.New(tx)
		row, err := operatorReview(ctx, q, reviewID, s.now())
		if err != nil {
			return err
		}
		account, err := accountOf(ctx, q, row.ReviewerID)
		if err != nil {
			return err
		}
		comments, err := q.ListReviewComments(ctx, []uuid.UUID{reviewID})
		if err != nil {
			return fmt.Errorf("accountapi: read review comments: %w", err)
		}
		reported = ReportedReview{Account: account, ReviewID: row.ID, Name: row.ReviewerName, SavedAt: row.UpdatedAt.UTC()}
		for _, comment := range comments {
			reported.Comments = append(reported.Comments, comment.Body)
		}
		return nil
	})
	return reported, err
}

func (s *Service) DeleteAccountByReview(ctx context.Context, reviewID, userID uuid.UUID) (Account, error) {
	plan, err := s.deleteAccountForUser(ctx, deletionRequest{userID: userID, reportedReview: reviewID})
	if err != nil {
		return Account{}, err
	}
	return plan.account(), nil
}

func (p accountDeletionPlan) account() Account {
	account := Account{UserID: p.user.ID, Slugs: []string{}}
	for _, item := range p.resumes {
		if item.Slug != nil {
			account.Slugs = append(account.Slugs, *item.Slug)
		}
	}
	sort.Strings(account.Slugs)
	return account
}

func operatorReview(ctx context.Context, q *store.Queries, reviewID uuid.UUID, now time.Time) (store.ResumeReview, error) {
	row, err := q.GetOperatorReview(ctx, store.GetOperatorReviewParams{ID: reviewID, StandingAfter: sharedreview.StandingAfter(now)})
	if errors.Is(err, pgx.ErrNoRows) {
		return store.ResumeReview{}, ErrReviewNotFound
	}
	if err != nil {
		return store.ResumeReview{}, fmt.Errorf("accountapi: read reported review: %w", err)
	}
	return row, nil
}

func requireReviewWriter(ctx context.Context, q *store.Queries, reviewID, userID uuid.UUID, now time.Time) error {
	writer, err := q.GetOperatorReviewWriter(ctx, store.GetOperatorReviewWriterParams{
		ID: reviewID, StandingAfter: sharedreview.StandingAfter(now), RemovedAfter: sharedreview.RemovedAfter(now),
	})
	if errors.Is(err, pgx.ErrNoRows) {
		return ErrReviewNotFound
	}
	if err != nil {
		return fmt.Errorf("accountapi: read reported writer: %w", err)
	}
	if writer != userID {
		return ErrReviewMismatch
	}
	return nil
}

func lockDeletedReviews(ctx context.Context, qtx *store.Queries, plan accountDeletionPlan) error {
	if _, err := qtx.LockAccountDeletionReviews(ctx, plan.user.ID); err != nil {
		return fmt.Errorf("accountapi: lock reviews: %w", err)
	}
	if _, err := qtx.LockAccountDeletionReviewRemovals(ctx, plan.user.ID); err != nil {
		return fmt.Errorf("accountapi: lock removed reviews: %w", err)
	}
	if plan.operatorReview != uuid.Nil {
		if err := requireReviewWriter(ctx, qtx, plan.operatorReview, plan.user.ID, plan.occurredAt); err != nil {
			return err
		}
	}
	blocks, err := qtx.ListAccountDeletionReviewBlocks(ctx, plan.user.ID)
	if err != nil {
		return fmt.Errorf("accountapi: list review blocks: %w", err)
	}
	for _, id := range blocks {
		if err := qtx.DeleteAccountReviewBlock(ctx, id); err != nil {
			return fmt.Errorf("accountapi: delete review block: %w", err)
		}
	}
	return nil
}
