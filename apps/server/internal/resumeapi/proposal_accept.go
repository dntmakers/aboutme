package resumeapi

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"slices"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	schema "danny.vn/aboutme/packages/schema/gen/go"

	"danny.vn/aboutme/apps/server/internal/media"
	"danny.vn/aboutme/apps/server/internal/proposal"
	"danny.vn/aboutme/apps/server/internal/resume"
	"danny.vn/aboutme/apps/server/internal/store"
)

type proposalDecisionInput struct {
	ResumeID   uuid.UUID
	ProposalID uuid.UUID
	Changes    []proposal.Decision
}

func (s *Service) proposalAcceptSpec(decode func(*http.Request) (boundedInput, error)) mutationSpec {
	return mutationSpec{
		RegisteredOperation: "acceptResumeProposal", RequireMatch: true, Decode: decode,
		CanonicalTargets: proposalDecisionTargets, Run: proposalAcceptMutation{service: s}, Transition: s.nonDrainingTransition,
	}
}

func proposalDecisionTargets(input boundedInput) ([]string, error) {
	decision, ok := input.Value.(proposalDecisionInput)
	if !ok {
		return nil, internalClientError()
	}
	return []string{"resume_id", decision.ResumeID.String(), "proposal_id", decision.ProposalID.String()}, nil
}

type proposalAcceptMutation struct{ service *Service }

func (op proposalAcceptMutation) Run(ctx context.Context, q *store.Queries, m mutationContext, prepared preparedInput) (mutationRunResult, error) {
	input, ok := prepared.Value.(proposalDecisionInput)
	if !ok || m.ExpectedRevision == nil || m.Agent != nil {
		return mutationRunResult{}, internalClientError()
	}
	s := op.service
	current, err := s.lockResumeAtRevision(ctx, q, m.UserID, input.ResumeID, *m.ExpectedRevision)
	if err != nil {
		return mutationRunResult{}, err
	}
	now := s.clock()
	pending, err := proposal.LockProposalTx(ctx, q, m.UserID, input.ResumeID, input.ProposalID, now)
	if err != nil {
		return mutationRunResult{}, err
	}
	stored := s.proposalSnapshot(current)
	evaluation, err := s.evaluateProposal(ctx, q, m.UserID, stored, pending)
	if err != nil {
		return mutationRunResult{}, err
	}
	selected, err := proposal.Select(evaluation.Decidable, input.Changes)
	if err != nil {
		return mutationRunResult{}, err
	}
	outcomes := make(map[uuid.UUID]string, len(selected))
	for _, change := range selected {
		if change.State.Stale {
			return mutationRunResult{}, proposal.ErrStale
		}
		for _, member := range change.Members {
			outcomes[member] = proposal.StateAccepted
		}
	}
	parts := proposal.PartsOf(selected)
	next, err := s.acceptedSnapshot(stored, parts)
	if err != nil {
		return mutationRunResult{}, err
	}
	if err = s.enqueueAcceptedPhotoDeletion(ctx, q, current, parts); err != nil {
		return mutationRunResult{}, err
	}
	if _, err = s.resumes.SaveMetadataAndDocumentTx(ctx, q, m.UserID, input.ResumeID, next.Title, next.Lng, next.Doc,
		*m.ExpectedRevision, resume.CheckpointWrite{Cause: "accept", Force: true}); err != nil {
		return mutationRunResult{}, err
	}
	if err = proposal.DecideTx(ctx, q, m.UserID, pending, outcomes, now); err != nil {
		return mutationRunResult{}, err
	}
	saved, err := s.resumes.GetTx(ctx, q, m.UserID, input.ResumeID)
	if err != nil {
		return mutationRunResult{}, err
	}
	response, err := s.makeResumeResponse(saved, saved.Doc, m.WireVersion, http.StatusOK, false)
	return mutationRunResult{Response: response}, err
}

func (s *Service) lockResumeAtRevision(ctx context.Context, q *store.Queries, userID, id uuid.UUID, expected int64) (resume.Resume, error) {
	if _, err := q.GetResumeForCheckpointWrite(ctx, store.GetResumeForCheckpointWriteParams{ID: id, UserID: userID}); err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return resume.Resume{}, resume.ErrNotFound
		}
		return resume.Resume{}, fmt.Errorf("resumeapi: lock proposal resume: %w", err)
	}
	current, err := s.resumes.GetTx(ctx, q, userID, id)
	if err != nil {
		return resume.Resume{}, err
	}
	if current.Revision != expected {
		return resume.Resume{}, &resume.RevisionMismatchError{CurrentRevision: current.Revision, Current: current}
	}
	return current, nil
}

func (s *Service) proposalSnapshot(current resume.Resume) proposal.Snapshot {
	return proposal.Snapshot{Title: current.Title, Lng: current.Lng, Doc: s.sanitizeForPersistence(current.Doc)}
}

func (s *Service) evaluateProposal(ctx context.Context, q *store.Queries, userID uuid.UUID, stored proposal.Snapshot, pending proposal.Proposal) (proposal.Evaluation, error) {
	library, err := proposal.Library(ctx, q, userID, pending.Changes)
	if err != nil {
		return proposal.Evaluation{}, err
	}
	return proposal.Evaluate(stored, pending.Changes, library, s.sanitizeForPersistence)
}

func (s *Service) acceptedSnapshot(stored proposal.Snapshot, parts []proposal.Part) (proposal.Snapshot, error) {
	next, err := proposal.Apply(stored, parts)
	if err != nil {
		return proposal.Snapshot{}, err
	}
	if next.Doc, err = s.prepareDocumentForPersistence(next.Doc); err != nil {
		return proposal.Snapshot{}, err
	}
	if err = requireDistinctProjects(next.Doc); err != nil {
		return proposal.Snapshot{}, err
	}
	done, err := proposal.AllDone(next, parts)
	if err != nil {
		return proposal.Snapshot{}, err
	}
	if !done {
		return proposal.Snapshot{}, proposal.ErrStale
	}
	return next, nil
}

func requireDistinctProjects(doc schema.Resume) error {
	links, err := resume.ProjectLinks(doc)
	if err != nil {
		return err
	}
	seen := make(map[uuid.UUID]struct{}, len(links))
	for _, id := range links {
		if _, duplicate := seen[id]; duplicate {
			return resume.ErrProjectAlreadyLinked
		}
		seen[id] = struct{}{}
	}
	return nil
}

func (s *Service) enqueueAcceptedPhotoDeletion(ctx context.Context, q *store.Queries, current resume.Resume, parts []proposal.Part) error {
	photo := current.Doc.PersonalDetails.Photo
	object := proposal.Key{Kind: proposal.KindPhoto}.String()
	if photo == nil || !slices.ContainsFunc(parts, func(part proposal.Part) bool { return part.Key == object }) {
		return nil
	}
	queue, ok := s.resumes.(resumeMediaDeletionQueue)
	if !ok {
		return internalClientError()
	}
	if _, err := media.ParsePhotoKey(current.ID, photo.Key); err != nil {
		s.recordPhotoKeyInvariant(ctx)
		return err
	}
	return queue.EnqueueMediaDeletionTx(ctx, q, current.ID, photo.Key)
}
