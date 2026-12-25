package projectapi

import (
	"errors"
	"net/http"
	"testing"

	"github.com/google/uuid"
)

func TestDecideAgentEdit(t *testing.T) {
	broken := errors.New("read failed")
	if err := decideAgentEdit(false, nil); err != nil {
		t.Fatalf("a project on no reviewed page is refused: %v", err)
	}
	if err := decideAgentEdit(false, broken); !errors.Is(err, broken) {
		t.Fatalf("a failed read passed: %v", err)
	}
	refused := mapError(decideAgentEdit(true, nil))
	if refused.status != http.StatusConflict || refused.code != "owner_review_required" {
		t.Fatalf("refusal = %+v", refused)
	}
}

func TestOwnerProjectEditsSkipReview(t *testing.T) {
	service := &Service{links: &routeLinks{}}
	owner := mutationActor{owner: uuid.New()}
	if err := service.preflightReview(t.Context(), owner, uuid.New()); err != nil {
		t.Fatalf("owner preflight = %v", err)
	}
	if err := service.transactionReview(t.Context(), nil, owner, uuid.New()); err != nil {
		t.Fatalf("owner transaction = %v", err)
	}
	grant := uuid.New()
	owner.grantID = &grant
	if err := service.preflightReview(t.Context(), owner, uuid.New()); err == nil {
		t.Fatal("an agent edit skipped the review read")
	}
}
