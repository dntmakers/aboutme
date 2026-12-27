package projectapi

import (
	"context"
	"net/http"

	"danny.vn/aboutme/apps/server/internal/proposal"
	"danny.vn/aboutme/apps/server/internal/resume"
	"danny.vn/aboutme/apps/server/internal/resumeapi"
	"danny.vn/aboutme/apps/server/internal/store"
)

type acceptedDeletion struct {
	Project        *resource       `json:"project"`
	ChangedResumes []changedResume `json:"changedResumes"`
}

func (s *Service) acceptProposal(w http.ResponseWriter, r *http.Request) {
	s.decideProposal(w, r, verbAccept, s.accept)
}

func (s *Service) rejectProposal(w http.ResponseWriter, r *http.Request) {
	s.decideProposal(w, r, verbReject, s.reject)
}

func (s *Service) decideProposal(w http.ResponseWriter, r *http.Request, verb string,
	decide func(context.Context, proposalCall) (resume.ExecuteResult, error),
) {
	call, callErr := s.readProposalCall(r, verb)
	if callErr != nil {
		writeError(w, callErr)
		return
	}
	request := call.request
	cached, replayed, err := s.idempotency.Inspect(r.Context(), call.actor.owner, request.operation, request.key, request.hash)
	if err != nil {
		writeError(w, mapError(err))
		return
	}
	if replayed {
		writeStored(w, cached)
		return
	}
	result, err := decide(r.Context(), call)
	if err != nil {
		writeError(w, mapError(err))
		return
	}
	writeStored(w, result.Response)
}

func (s *Service) accept(ctx context.Context, call proposalCall) (resume.ExecuteResult, error) {
	notAttempted := resume.ExecuteResult{Outcome: resume.CommitNotAttempted}
	owner := call.actor.owner
	if _, err := s.match(ctx, s.q, owner, call.project, call.revision); err != nil {
		return notAttempted, err
	}
	planned, err := proposal.GetProject(ctx, s.q, owner, call.project, call.proposal, s.now())
	if err != nil {
		return notAttempted, err
	}
	if planned.Sequence != call.sequence {
		return notAttempted, proposal.ErrChanged
	}
	save := boundApply{service: s, ctx: ctx, actor: call.actor, request: call.request, id: call.project, revision: call.revision}
	authorize := func(ctx context.Context, q *store.Queries) error { return s.authorizeAccept(ctx, q, call) }
	closeAccepted := func(ctx context.Context, q *store.Queries) error {
		return proposal.CloseProjectTx(ctx, q, owner, call.proposal, proposal.StateAccepted, s.now())
	}
	if planned.Kind == proposal.ProjectDelete {
		return s.links.RemoveProject(ctx, resumeapi.ProjectRemoval{
			UserID: owner, ProjectID: call.project, Operation: call.request.operation, Key: call.request.key, RequestHash: call.request.hash,
			Authorize: authorize,
			Remove: func(ctx context.Context, q *store.Queries, changed []resumeapi.ChangedResume) (resume.StoredResponse, error) {
				if closeErr := closeAccepted(ctx, q); closeErr != nil {
					return resume.StoredResponse{}, closeErr
				}
				if deleteErr := s.projects.DeleteTx(ctx, q, owner, call.project, call.revision, s.now()); deleteErr != nil {
					return resume.StoredResponse{}, deleteErr
				}
				return stored(http.StatusOK, acceptedDeletion{ChangedResumes: changedResumes(changed)}, nil)
			},
		})
	}
	if planned.Result == nil {
		return notAttempted, proposal.ErrStale
	}
	save.input = projectInput{Slug: &planned.Result.Slug, Document: planned.Result.Document}
	return s.links.ReplaceProject(ctx, resumeapi.ProjectReplacement{
		UserID: owner, ProjectID: call.project, Operation: call.request.operation, Key: call.request.key, RequestHash: call.request.hash,
		Change: save.change, Authorize: authorize,
		Replace: func(ctx context.Context, q *store.Queries, changed []resumeapi.ChangedResume) (resume.StoredResponse, error) {
			if closeErr := closeAccepted(ctx, q); closeErr != nil {
				return resume.StoredResponse{}, closeErr
			}
			return save.replace(ctx, q, changed)
		},
	})
}

func (s *Service) authorizeAccept(ctx context.Context, q *store.Queries, call proposalCall) error {
	if err := call.actor.authorize(ctx, q); err != nil {
		return err
	}
	current, err := s.match(ctx, q, call.actor.owner, call.project, call.revision)
	if err != nil {
		return err
	}
	pending, err := s.lockDecided(ctx, q, call)
	if err != nil {
		return err
	}
	stale, err := pending.Stale(current.Revision)
	if err != nil {
		return err
	}
	if stale {
		return proposal.ErrStale
	}
	if pending.Kind == proposal.ProjectDelete || pending.Result.Slug != current.Slug {
		return call.actor.recent(ctx, q)
	}
	return nil
}

func (s *Service) lockDecided(ctx context.Context, q *store.Queries, call proposalCall) (proposal.ProjectProposal, error) {
	pending, err := proposal.LockProjectTx(ctx, q, call.actor.owner, call.project, call.proposal, s.now())
	if err != nil {
		return proposal.ProjectProposal{}, err
	}
	if pending.Sequence != call.sequence {
		return proposal.ProjectProposal{}, proposal.ErrChanged
	}
	return pending, nil
}

func (s *Service) reject(ctx context.Context, call proposalCall) (resume.ExecuteResult, error) {
	owner, request := call.actor.owner, call.request
	return s.idempotency.Execute(ctx, owner, request.operation, request.key, request.hash, func(q *store.Queries) (resume.StoredResponse, error) {
		if err := call.actor.authorize(ctx, q); err != nil {
			return resume.StoredResponse{}, err
		}
		current, err := s.projects.GetTx(ctx, q, owner, call.project)
		if err != nil {
			return resume.StoredResponse{}, err
		}
		pending, err := s.lockDecided(ctx, q, call)
		if err != nil {
			return resume.StoredResponse{}, err
		}
		stale, err := pending.Stale(current.Revision)
		if err != nil {
			return resume.StoredResponse{}, err
		}
		state := proposal.StateRejected
		if stale {
			state = proposal.StateDismissed
		}
		if err = proposal.CloseProjectTx(ctx, q, owner, pending.ID, state, s.now()); err != nil {
			return resume.StoredResponse{}, err
		}
		return resume.StoredResponse{Status: http.StatusNoContent}, nil
	})
}
