package projectapi

import (
	"context"
	"errors"
	"net/http"
	"testing"

	"github.com/google/uuid"

	"danny.vn/aboutme/apps/server/internal/resume"
	"danny.vn/aboutme/apps/server/internal/resumeapi"
	"danny.vn/aboutme/apps/server/internal/store"
)

var errSettled = errors.New("the transaction agrees with the first read")

type movingReview struct {
	routeLinks
	routeIdempotency
	committed, transact []bool
	last                bool
	paths               []string
}

func (m *movingReview) ProjectUnderReview(context.Context, uuid.UUID, uuid.UUID) (bool, error) {
	m.last, m.committed = m.committed[0], m.committed[1:]
	return m.last, nil
}

func (m *movingReview) ProjectUnderReviewTx(context.Context, *store.Queries, uuid.UUID, uuid.UUID) (bool, error) {
	answer := m.transact[0]
	m.transact = m.transact[1:]
	if answer == m.last {
		return answer, errSettled
	}
	return answer, nil
}

func (m *movingReview) ReplaceProject(ctx context.Context, replacement resumeapi.ProjectReplacement) (resume.ExecuteResult, error) {
	m.paths = append(m.paths, "save")
	return resume.ExecuteResult{Outcome: resume.CommitNotAttempted}, replacement.Authorize(ctx, nil)
}

func (m *movingReview) RemoveProject(ctx context.Context, removal resumeapi.ProjectRemoval) (resume.ExecuteResult, error) {
	m.paths = append(m.paths, "save")
	return resume.ExecuteResult{Outcome: resume.CommitNotAttempted}, removal.Authorize(ctx, nil)
}

func (m *movingReview) Execute(_ context.Context, _ uuid.UUID, _ string, _ uuid.UUID, _ [32]byte, write func(*store.Queries) (resume.StoredResponse, error)) (resume.ExecuteResult, error) {
	m.paths = append(m.paths, "propose")
	_, err := write(nil)
	return resume.ExecuteResult{Outcome: resume.CommitNotAttempted}, err
}

func TestAgentProjectEditFollowsTheReviewState(t *testing.T) {
	for _, tc := range []struct {
		name                string
		committed, transact []bool
		want                error
		paths               []string
	}{
		{"no review", []bool{false}, []bool{false}, errSettled, []string{"save"}},
		{"under review", []bool{true}, []bool{true}, errSettled, []string{"propose"}},
		{"turned on under the write", []bool{false, true}, []bool{true, true}, errSettled, []string{"save", "propose"}},
		{"turned off under the write", []bool{true, false}, []bool{false, false}, errSettled, []string{"propose", "save"}},
		{"keeps moving", []bool{true, false, true}, []bool{false, true, false}, resumeapi.ErrPublicStateBusy, []string{"propose", "save", "propose"}},
	} {
		for _, method := range []string{http.MethodPut, http.MethodDelete} {
			t.Run(tc.name+" "+method, func(t *testing.T) {
				links := &movingReview{committed: tc.committed, transact: tc.transact}
				grant := uuid.New()
				bound := boundApply{
					service: &Service{links: links, idempotency: links}, method: method, id: uuid.New(), revision: 1,
					actor: mutationActor{owner: uuid.New(), grantID: &grant, authorize: func(context.Context, *store.Queries) error { return nil }},
				}
				_, err := bound.edit(t.Context())
				if !errors.Is(err, tc.want) || len(links.committed)+len(links.transact) != 0 {
					t.Fatalf("edit = %v, want %v", err, tc.want)
				}
				if len(links.paths) != len(tc.paths) {
					t.Fatalf("paths = %v, want %v", links.paths, tc.paths)
				}
				for i := range tc.paths {
					if links.paths[i] != tc.paths[i] {
						t.Fatalf("paths = %v, want %v", links.paths, tc.paths)
					}
				}
			})
		}
	}
}

func TestOwnerProjectEditsSkipReview(t *testing.T) {
	service := &Service{links: &routeLinks{}}
	bound := boundApply{service: service, id: uuid.New(), actor: mutationActor{owner: uuid.New()}}
	if under, err := service.preflightReview(t.Context(), bound.actor, bound.id); under || err != nil {
		t.Fatalf("owner preflight = %t, %v", under, err)
	}
	if err := bound.confirmReview(t.Context(), nil); err != nil {
		t.Fatalf("owner transaction = %v", err)
	}
	grant := uuid.New()
	bound.actor.grantID = &grant
	if _, err := service.preflightReview(t.Context(), bound.actor, bound.id); err == nil {
		t.Fatal("an agent edit skipped the review read")
	}
	if err := bound.confirmReview(t.Context(), nil); err == nil {
		t.Fatal("an agent write skipped the review re-check")
	}
}
