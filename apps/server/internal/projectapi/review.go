package projectapi

import (
	"context"
	"net/http"

	"github.com/google/uuid"

	"danny.vn/aboutme/apps/server/internal/store"
)

func (s *Service) preflightReview(ctx context.Context, actor mutationActor, id uuid.UUID) error {
	if actor.grantID == nil {
		return nil
	}
	return decideAgentEdit(s.links.ProjectUnderReview(ctx, actor.owner, id))
}

func (s *Service) transactionReview(ctx context.Context, q *store.Queries, actor mutationActor, id uuid.UUID) error {
	if actor.grantID == nil {
		return nil
	}
	return decideAgentEdit(s.links.ProjectUnderReviewTx(ctx, q, actor.owner, id))
}

func decideAgentEdit(underReview bool, err error) error {
	if err != nil || !underReview {
		return err
	}
	return failure(http.StatusConflict, "owner_review_required", "only the owner can make this change")
}
