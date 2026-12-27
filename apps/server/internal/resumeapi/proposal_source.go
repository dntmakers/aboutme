package resumeapi

import (
	"context"
	"errors"

	"github.com/google/uuid"

	"danny.vn/aboutme/apps/server/internal/project"
	"danny.vn/aboutme/apps/server/internal/proposal"
	"danny.vn/aboutme/apps/server/internal/resume"
	"danny.vn/aboutme/apps/server/internal/resumeclaim"
	"danny.vn/aboutme/apps/server/internal/store"
)

type agentSourceKey struct{}

func contextWithAgentSource(ctx context.Context, source *resumeclaim.Source) context.Context {
	if source == nil {
		return ctx
	}
	return context.WithValue(ctx, agentSourceKey{}, source)
}

func agentSourceFromContext(ctx context.Context) *resumeclaim.Source {
	source, ok := ctx.Value(agentSourceKey{}).(*resumeclaim.Source)
	if !ok {
		return nil
	}
	return source
}

func sourceInputs(source *resumeclaim.Source) []string {
	if source == nil {
		return nil
	}
	return []string{"source_kind", source.Kind, "source_note", source.Note}
}

func claimTarget(prepared preparedInput) resumeclaim.Target {
	switch input := prepared.Input.Value.(type) {
	case entryMutationInput:
		return resumeclaim.Target{Entry: input.EntryID}
	case personalDetailsInput:
		return resumeclaim.Target{Headline: true}
	case projectLinkPrepared:
		return resumeclaim.Target{Entry: input.EntryID}
	default:
		return resumeclaim.Target{}
	}
}

func (p proposingMutation) claimSource(q *store.Queries, mutation mutationContext, current resume.Resume,
	next proposal.Snapshot,
) (*resumeclaim.Source, error) {
	link, ok := p.prepared.Value.(projectLinkPrepared)
	if !ok {
		return mutation.Source, nil
	}
	projectID := link.ProjectID
	if link.refresh() {
		_, entry, found := findProjectEntry(next.Doc, link.EntryID)
		if !found || entry.ProjectID == nil {
			return nil, nil
		}
		parsed, err := uuid.Parse(*entry.ProjectID)
		if err != nil {
			return nil, resume.ErrProjectNotFound
		}
		projectID = parsed
	}
	library, err := project.NewStore().GetTx(p.ctx, q, mutation.UserID, projectID)
	if errors.Is(err, project.ErrNotFound) {
		return nil, resume.ErrProjectNotFound
	}
	if err != nil {
		return nil, err
	}
	return resumeclaim.LibrarySource(projectTextFor(library, current.Lng).Name), nil
}

func (p proposingMutation) claims(q *store.Queries, mutation mutationContext, current resume.Resume,
	pending *proposal.Proposal, stored, next proposal.Snapshot, merged proposal.Merged,
) ([]resumeclaim.Claim, []byte, error) {
	source, err := p.claimSource(q, mutation, current, next)
	if err != nil {
		return nil, nil, err
	}
	update := resumeclaim.ResumeUpdate{
		Stored: stored.Doc, Next: merged.Changes, ViewChanged: merged.ViewChanged,
		Source: source, Target: claimTarget(p.prepared),
	}
	sequence := int64(1)
	if pending != nil {
		update.Previous, update.Claims, update.Sequence = pending.Changes, pending.Claims, pending.NextSequence-1
		sequence = pending.NextSequence
	}
	claims, err := resumeclaim.UpdateResume(update)
	if err != nil {
		return nil, nil, err
	}
	for _, change := range merged.Changes {
		if change.Touched {
			sequence++
		}
	}
	encoded, err := resumeclaim.Encode(claims, sequence-1)
	return claims, encoded, err
}
