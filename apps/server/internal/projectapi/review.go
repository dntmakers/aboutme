package projectapi

import (
	"context"
	"errors"
	"net/http"

	"github.com/google/uuid"

	"danny.vn/aboutme/apps/server/internal/resume"
	"danny.vn/aboutme/apps/server/internal/resumeapi"
	"danny.vn/aboutme/apps/server/internal/store"
)

const reviewAttempts = 3

var errReviewMoved = errors.New("projectapi: the project's review state changed")

func (s *Service) preflightReview(ctx context.Context, actor mutationActor, id uuid.UUID) (bool, error) {
	if actor.grantID == nil {
		return false, nil
	}
	return s.links.ProjectUnderReview(ctx, actor.owner, id)
}

func (b boundApply) edit(ctx context.Context) (resume.ExecuteResult, error) {
	notAttempted := resume.ExecuteResult{Outcome: resume.CommitNotAttempted}
	for range reviewAttempts {
		underReview, err := b.service.preflightReview(ctx, b.actor, b.id)
		if err != nil {
			return notAttempted, err
		}
		b.underReview = underReview
		result, err := b.editOnce(ctx)
		if !errors.Is(err, errReviewMoved) {
			return result, err
		}
	}
	return notAttempted, resumeapi.ErrPublicStateBusy
}

func (b boundApply) editOnce(ctx context.Context) (resume.ExecuteResult, error) {
	s, request := b.service, b.request
	switch {
	case b.underReview:
		return s.idempotency.Execute(ctx, b.actor.owner, request.operation, request.key, request.hash,
			func(q *store.Queries) (resume.StoredResponse, error) { return b.propose(ctx, q) })
	case b.method == http.MethodDelete:
		return s.links.RemoveProject(ctx, resumeapi.ProjectRemoval{
			UserID: b.actor.owner, ProjectID: b.id, Operation: request.operation, Key: request.key, RequestHash: request.hash,
			GrantID: b.actor.grantID, Authorize: b.authorizeDelete, Remove: b.remove,
		})
	default:
		return s.links.ReplaceProject(ctx, resumeapi.ProjectReplacement{
			UserID: b.actor.owner, ProjectID: b.id, Operation: request.operation, Key: request.key, RequestHash: request.hash,
			Change: b.change, Authorize: b.authorizeReplace, Replace: b.replace,
		})
	}
}

func (b boundApply) confirmReview(ctx context.Context, q *store.Queries) error {
	if b.actor.grantID == nil {
		return nil
	}
	underReview, err := b.service.links.ProjectUnderReviewTx(ctx, q, b.actor.owner, b.id)
	if err != nil {
		return err
	}
	if underReview != b.underReview {
		return errReviewMoved
	}
	return nil
}
