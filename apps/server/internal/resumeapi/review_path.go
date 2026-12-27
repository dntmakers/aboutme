package resumeapi

import (
	"context"
	"errors"
	"net/http"

	"github.com/google/uuid"

	"danny.vn/aboutme/apps/server/internal/proposal"
	"danny.vn/aboutme/apps/server/internal/resume"
	"danny.vn/aboutme/apps/server/internal/store"
)

type reviewPolicy uint8

const (
	reviewUnset reviewPolicy = iota
	reviewProposes
	reviewRefuses
)

func ownerReviewRequired() *clientError {
	return &clientError{Status: http.StatusConflict, Code: "owner_review_required", Message: "only the owner can make this change"}
}

func publicStateBusy() *clientError {
	return &clientError{
		Status: http.StatusServiceUnavailable, Code: "public_state_busy", Message: "public state is busy",
		Headers: map[string]string{"Retry-After": "1"},
	}
}

func (s *Service) agentProposes(ctx context.Context, userID uuid.UUID, policy reviewPolicy, expected *int64, targets []string) (bool, error) {
	if !s.changeReviewEnabled {
		return false, nil
	}
	id, ok := targetedResume(targets)
	if !ok {
		if expected != nil {
			return false, internalClientError()
		}
		return false, nil
	}
	reader, ok := s.resumes.(resumePoolReader)
	if !ok {
		return false, internalClientError()
	}
	current, err := reader.Get(ctx, userID, id)
	if errors.Is(err, resume.ErrNotFound) {
		return false, nil
	}
	if err != nil {
		return false, err
	}
	if expected != nil && current.Revision != *expected || !proposal.Effective(s.changeReviewEnabled, current) {
		return false, nil
	}
	if policy != reviewProposes || expected == nil {
		return false, ownerReviewRequired()
	}
	return true, nil
}

func targetedResume(targets []string) (uuid.UUID, bool) {
	for i := 0; i+1 < len(targets); i += 2 {
		if targets[i] == "resume_id" {
			id, err := uuid.Parse(targets[i+1])
			return id, err == nil
		}
	}
	return uuid.Nil, false
}

func (s *Service) requireStillSaving(mutation mutationContext, current resume.Resume) error {
	if mutation.Agent != nil && proposal.Effective(s.changeReviewEnabled, current) {
		return publicStateBusy()
	}
	return nil
}

func (s *Service) requireTargetStillSaving(ctx context.Context, q *store.Queries, mutation mutationContext) error {
	if mutation.Agent == nil || mutation.TargetResume == uuid.Nil || !s.changeReviewEnabled {
		return nil
	}
	current, err := s.resumes.GetTx(ctx, q, mutation.UserID, mutation.TargetResume)
	if errors.Is(err, resume.ErrNotFound) {
		return nil
	}
	if err != nil {
		return err
	}
	if err = s.requireStillSaving(mutation, current); err != nil && mutation.ExpectedRevision != nil && current.Revision != *mutation.ExpectedRevision {
		return &resume.RevisionMismatchError{CurrentRevision: current.Revision, Current: current}
	}
	return err
}
