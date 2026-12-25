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
	if !s.changeReviewEnabled {
		return false, nil
	}
	lister, ok := s.resumes.(resumeTxLister)
	if !ok {
		return false, errors.New("resumeapi: resume lister is unavailable")
	}
	owned, err := lister.ListTx(ctx, q, owner)
	if err != nil {
		return false, err
	}
	reviewed := make(map[uuid.UUID]resume.Resume)
	for _, item := range owned {
		if proposal.Effective(s.changeReviewEnabled, item) {
			reviewed[item.ID] = item
		}
	}
	if len(reviewed) == 0 {
		return false, nil
	}
	linking, err := linkingResumes(owned, projectID)
	if err != nil {
		return false, err
	}
	for _, item := range linking {
		if _, ok := reviewed[item.ID]; ok {
			return true, nil
		}
	}
	return s.projectProposed(ctx, q, owner, projectID, reviewed)
}

func (s *Service) projectProposed(ctx context.Context, q *store.Queries, owner, projectID uuid.UUID, reviewed map[uuid.UUID]resume.Resume) (bool, error) {
	pending, err := proposal.AccountPending(ctx, q, owner, s.clock())
	if err != nil {
		return false, err
	}
	for _, item := range pending {
		current, ok := reviewed[item.ResumeID]
		if !ok {
			continue
		}
		projects, openErr := proposal.OpenProjects(s.proposalSnapshot(current), item.Changes)
		if openErr != nil {
			return false, openErr
		}
		if projects[projectID] {
			return true, nil
		}
	}
	return false, nil
}
