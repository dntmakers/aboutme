package sharedreview

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"danny.vn/aboutme/apps/server/internal/publicresume"
	"danny.vn/aboutme/apps/server/internal/store"
)

type save struct {
	writer uuid.UUID
	slug   string
	draft  Draft
	match  Precondition
	now    time.Time
}

func (s *Service) Save(ctx context.Context, writer uuid.UUID, slug string, draft Draft, match Precondition) (Written, error) {
	clean, err := cleanDraft(draft)
	if err != nil {
		return Written{}, err
	}
	s.reachLocks()
	var written Written
	err = pgx.BeginFunc(ctx, s.pool, func(tx pgx.Tx) error {
		var saveErr error
		written, saveErr = s.saveTx(ctx, s.q.WithTx(tx), save{writer: writer, slug: slug, draft: clean, match: match, now: s.instant()})
		return saveErr
	})
	if err != nil {
		return Written{}, err
	}
	return written, nil
}

func (s *Service) saveTx(ctx context.Context, q *store.Queries, in save) (Written, error) {
	resume, err := lockTarget(ctx, q, in.writer, in.slug)
	if err != nil {
		return Written{}, err
	}
	stored, found, err := lockStored(ctx, q, resume.ID, in)
	if err != nil {
		return Written{}, err
	}
	if found && sameContent(stored, in.draft) {
		return followRename(ctx, q, stored, in.slug)
	}
	if in.match.Create == found || !in.match.Create && in.match.Revision != stored.Revision {
		return Written{}, ErrChanged
	}
	if !found {
		if limitErr := admitNewReview(ctx, q, resume.ID, in.writer, in.now); limitErr != nil {
			return Written{}, limitErr
		}
	}
	anchors, err := anchorsOfRow(s.projector, resume)
	if err != nil {
		return Written{}, err
	}
	comments, err := planComments(stored.Comments, in.draft.Comments, anchors)
	if err != nil {
		return Written{}, err
	}
	row, err := writeReview(ctx, q, resume.ID, stored.ID, found, in)
	if err != nil {
		return Written{}, err
	}
	written, err := replaceComments(ctx, q, row.ID, comments)
	if err != nil {
		return Written{}, err
	}
	return Written{Review: reviewOf(row, written), Slug: row.SlugSeen, Open: true}, nil
}

func lockTarget(ctx context.Context, q *store.Queries, writer uuid.UUID, slug string) (store.Resume, error) {
	users, err := q.LockReviewUsers(ctx, []uuid.UUID{writer})
	if err != nil {
		return store.Resume{}, fmt.Errorf("sharedreview: lock writer: %w", err)
	}
	if len(users) != 1 {
		return store.Resume{}, ErrAccountGone
	}
	resume, err := q.LockReviewResumeBySlug(ctx, slug)
	if errors.Is(err, pgx.ErrNoRows) {
		return store.Resume{}, ErrUnavailable
	}
	if err != nil {
		return store.Resume{}, fmt.Errorf("sharedreview: lock resume: %w", err)
	}
	if err := admitWriter(ctx, q, writer, resume.UserID, publicresume.FeedbackOpen(resume)); err != nil {
		return store.Resume{}, err
	}
	return resume, nil
}

func admitWriter(ctx context.Context, q *store.Queries, writer, owner uuid.UUID, open bool) error {
	if owner == writer {
		return ErrOwnResume
	}
	if !open {
		return ErrUnavailable
	}
	blocked, err := q.HasReviewBlock(ctx, store.HasReviewBlockParams{OwnerID: owner, BlockedID: writer})
	if err != nil {
		return fmt.Errorf("sharedreview: read block: %w", err)
	}
	if blocked {
		return ErrUnavailable
	}
	return nil
}

func lockStored(ctx context.Context, q *store.Queries, resumeID uuid.UUID, in save) (Written, bool, error) {
	row, err := q.LockReviewByWriter(ctx, store.LockReviewByWriterParams{ResumeID: resumeID, ReviewerID: in.writer})
	if errors.Is(err, pgx.ErrNoRows) {
		return Written{}, false, nil
	}
	if err != nil {
		return Written{}, false, fmt.Errorf("sharedreview: lock review: %w", err)
	}
	if !row.UpdatedAt.After(StandingAfter(in.now)) {
		if _, deleteErr := q.DeleteReviews(ctx, []uuid.UUID{row.ID}); deleteErr != nil {
			return Written{}, false, fmt.Errorf("sharedreview: delete expired review: %w", deleteErr)
		}
		return Written{}, false, nil
	}
	reviews, err := withComments(ctx, q, []store.ResumeReview{row})
	if err != nil {
		return Written{}, false, err
	}
	return Written{Review: reviews[0], Slug: row.SlugSeen, Open: row.SlugSeen == in.slug}, true, nil
}

func followRename(ctx context.Context, q *store.Queries, stored Written, slug string) (Written, error) {
	if stored.Slug == slug {
		return stored, nil
	}
	if err := q.SetReviewSlug(ctx, store.SetReviewSlugParams{ID: stored.ID, SlugSeen: slug}); err != nil {
		return Written{}, fmt.Errorf("sharedreview: follow renamed resume: %w", err)
	}
	stored.Slug, stored.Open = slug, true
	return stored, nil
}

func sameContent(stored Written, draft Draft) bool {
	if stored.ReviewerName != draft.ReviewerName || len(stored.Comments) != len(draft.Comments) {
		return false
	}
	for i, comment := range stored.Comments {
		if comment.Body != draft.Comments[i].Body || !sameTarget(comment.Anchor, draft.Comments[i].Anchor) {
			return false
		}
	}
	return true
}

func writeReview(ctx context.Context, q *store.Queries, resumeID, reviewID uuid.UUID, found bool, in save) (store.ResumeReview, error) {
	if !found {
		row, err := q.InsertReview(ctx, store.InsertReviewParams{
			ResumeID: resumeID, ReviewerID: in.writer, ReviewerName: in.draft.ReviewerName, SlugSeen: in.slug, SavedAt: in.now,
		})
		if err != nil {
			return store.ResumeReview{}, fmt.Errorf("sharedreview: create review: %w", err)
		}
		return row, nil
	}
	row, err := q.UpdateReview(ctx, store.UpdateReviewParams{
		ID: reviewID, ReviewerName: in.draft.ReviewerName, SlugSeen: in.slug, SavedAt: in.now,
	})
	if err != nil {
		return store.ResumeReview{}, fmt.Errorf("sharedreview: replace review: %w", err)
	}
	if err := q.DeleteReviewComments(ctx, reviewID); err != nil {
		return store.ResumeReview{}, fmt.Errorf("sharedreview: replace comments: %w", err)
	}
	return row, nil
}

func replaceComments(ctx context.Context, q *store.Queries, reviewID uuid.UUID, planned []plannedComment) ([]Comment, error) {
	written := make([]Comment, len(planned))
	for i, comment := range planned {
		params := store.InsertReviewCommentParams{
			ID: comment.id, ReviewID: reviewID, Position: int16(i), Body: comment.body, Resolved: comment.resolved, //nolint:gosec // The text rules allow at most 21 comments.
		}
		if comment.anchor != nil {
			params.SectionKey = &comment.anchor.SectionKey
			params.SectionType = &comment.anchor.SectionType
			params.EntryID = comment.anchor.EntryID
		}
		row, err := q.InsertReviewComment(ctx, params)
		if err != nil {
			return nil, fmt.Errorf("sharedreview: write comment: %w", err)
		}
		written[i] = commentOf(row)
	}
	return written, nil
}
