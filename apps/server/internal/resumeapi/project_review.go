package resumeapi

import (
	"context"
	"errors"
	"fmt"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"danny.vn/aboutme/apps/server/internal/proposal"
	"danny.vn/aboutme/apps/server/internal/resume"
	"danny.vn/aboutme/apps/server/internal/store"
)

func (s *Service) ProjectUnderReview(ctx context.Context, owner, projectID uuid.UUID) (bool, error) {
	if !s.changeReviewEnabled {
		return false, nil
	}
	if s.recoveryPool == nil {
		return false, errors.New("resumeapi: project review pool is unavailable")
	}
	under := false
	err := pgx.BeginFunc(ctx, s.recoveryPool, func(tx pgx.Tx) error {
		q := store.New(tx)
		if _, lockErr := q.LockUserForResumeWrite(ctx, owner); lockErr != nil {
			return fmt.Errorf("resumeapi: lock project owner: %w", lockErr)
		}
		var readErr error
		under, readErr = s.ProjectUnderReviewTx(ctx, q, owner, projectID)
		return readErr
	})
	return under, err
}

func (s *Service) ProjectUnderReviewTx(ctx context.Context, q *store.Queries, owner, projectID uuid.UUID) (bool, error) {
	reviewed, err := s.ProjectsUnderReviewTx(ctx, q, owner)
	return reviewed[projectID], err
}

func (s *Service) ProjectsUnderReviewTx(ctx context.Context, q *store.Queries, owner uuid.UUID) (map[uuid.UUID]bool, error) {
	if !s.changeReviewEnabled {
		return nil, nil
	}
	lister, ok := s.resumes.(resumeTxLister)
	if !ok {
		return nil, errors.New("resumeapi: resume lister is unavailable")
	}
	owned, err := lister.ListTx(ctx, q, owner)
	if err != nil {
		return nil, err
	}
	projects := map[uuid.UUID]bool{}
	resumes := map[uuid.UUID]bool{}
	for _, item := range owned {
		if !proposal.Effective(s.changeReviewEnabled, item) {
			continue
		}
		resumes[item.ID] = true
		links, linkErr := resume.ProjectLinks(item.Doc)
		if linkErr != nil {
			return nil, fmt.Errorf("resumeapi: stored project links: %w", linkErr)
		}
		for _, id := range links {
			projects[id] = true
		}
	}
	if len(resumes) == 0 {
		return projects, nil
	}
	pending, err := proposal.AccountPending(ctx, q, owner, s.clock())
	if err != nil {
		return nil, err
	}
	for _, item := range pending {
		if !resumes[item.ResumeID] {
			continue
		}
		for id := range proposal.NamedProjects(item.Changes) {
			projects[id] = true
		}
	}
	return projects, nil
}

func (s *Service) PublishedLinks(ctx context.Context, q *store.Queries, owner, projectID uuid.UUID) ([]uuid.UUID, error) {
	lister, ok := s.resumes.(resumeTxLister)
	if !ok {
		return nil, errors.New("resumeapi: resume lister is unavailable")
	}
	owned, err := lister.ListTx(ctx, q, owner)
	if err != nil {
		return nil, err
	}
	linking, err := linkingResumes(owned, projectID)
	if err != nil {
		return nil, err
	}
	published := []uuid.UUID{}
	for _, item := range linking {
		if item.Live {
			published = append(published, item.ID)
		}
	}
	return published, nil
}
