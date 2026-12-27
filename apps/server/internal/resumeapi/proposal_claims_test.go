package resumeapi

import (
	"net/http"
	"testing"
	"time"

	"github.com/google/uuid"
)

func TestDecisionsLeaveNoClaimsOfClosedChanges(t *testing.T) {
	h := newProposalHarness(t)
	h.propose(t, setHeadline("Analyst"))
	h.at(time.Now().Add(time.Second))
	pending := h.propose(t, setTitle("Renamed"))
	if _, err := h.pool.Exec(h.ctx, `UPDATE resume_proposals SET claims =
		'{"sequence":"2","claims":[{"part":"personal:headline"},{"part":"metadata:title"}]}' WHERE id = $1`, pending.ID); err != nil {
		t.Fatal(err)
	}
	claimed := func(id uuid.UUID) int {
		t.Helper()
		return h.count(t, `SELECT coalesce(sum(jsonb_array_length(claims -> 'claims')), 0)::int FROM resume_proposals WHERE id = $1`, id)
	}
	if got := h.accept(t, pending, pending.Changes[0]); got.status != http.StatusOK {
		t.Fatalf("accept = %d %s", got.status, got.body)
	}
	if got := claimed(pending.ID); got != 1 {
		t.Fatalf("claims after accept = %d, want 1", got)
	}
	if got := h.reject(t, pending, pending.Changes[1]); got.status >= http.StatusBadRequest {
		t.Fatalf("reject = %d %s", got.status, got.body)
	}
	if h.count(t, `SELECT count(*) FROM resume_proposals WHERE id = $1 AND claims IS NULL`, pending.ID) != 1 {
		t.Fatal("a decided proposal keeps claims")
	}
}
