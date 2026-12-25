package projectapi

import (
	"context"
	"encoding/json"
	"net/http"
	"reflect"

	"danny.vn/aboutme/apps/server/internal/project"
	"danny.vn/aboutme/apps/server/internal/proposal"
	"danny.vn/aboutme/apps/server/internal/resume"
	"danny.vn/aboutme/apps/server/internal/resumeclaim"
	"danny.vn/aboutme/apps/server/internal/store"
)

const outcomeProposed = "proposed"

type proposedUpdate struct {
	Outcome        string                 `json:"outcome"`
	Project        resource               `json:"project"`
	View           proposal.ProjectValues `json:"view"`
	ChangedResumes []changedResume        `json:"changedResumes"`

	UnsourcedClaims []resumeclaim.Item `json:"unsourced_claims,omitempty"`
}

type proposedDeletion struct {
	Outcome        string          `json:"outcome"`
	ChangedResumes []changedResume `json:"changedResumes"`
}

func (b boundApply) propose(ctx context.Context, q *store.Queries) (resume.StoredResponse, error) {
	if err := b.actor.authorize(ctx, q); err != nil {
		return resume.StoredResponse{}, err
	}
	if err := b.confirmReview(ctx, q); err != nil {
		return resume.StoredResponse{}, err
	}
	current, err := b.service.match(ctx, q, b.actor.owner, b.id, b.revision)
	if err != nil {
		return resume.StoredResponse{}, err
	}
	if b.method == http.MethodDelete {
		return b.proposeDeletion(ctx, q)
	}
	return b.proposeUpdate(ctx, q, current)
}

func (b boundApply) proposeDeletion(ctx context.Context, q *store.Queries) (resume.StoredResponse, error) {
	if _, err := proposal.SaveProjectTx(ctx, q, proposal.ProjectInput{
		UserID: b.actor.owner, GrantID: *b.actor.grantID, ProjectID: b.id,
		Kind: proposal.ProjectDelete, BaseRevision: b.revision, Now: b.service.now(),
	}); err != nil {
		return resume.StoredResponse{}, err
	}
	return stored(http.StatusOK, proposedDeletion{Outcome: outcomeProposed, ChangedResumes: []changedResume{}}, nil)
}

func (b boundApply) proposeUpdate(ctx context.Context, q *store.Queries, current project.Project) (resume.StoredResponse, error) {
	s, owner, grant, now := b.service, b.actor.owner, *b.actor.grantID, b.service.now()
	checked, err := s.projects.CheckTx(ctx, q, owner, b.id, b.revision, b.input.slug(), b.input.Document, now, b.admitSlug(now))
	if err != nil {
		return resume.StoredResponse{}, err
	}
	change, err := checked.ChangeTx(ctx, q, owner)
	if err != nil {
		return resume.StoredResponse{}, err
	}
	values := proposal.ProjectValues{Slug: checked.Slug, Document: checked.Document}
	var unsourced []resumeclaim.Item
	if change == project.Unchanged {
		err = proposal.DropProjectTx(ctx, q, owner, grant, b.id, now)
	} else {
		var claims []resumeclaim.Claim
		var written bool
		written, err = proposal.SaveProjectTx(ctx, q, proposal.ProjectInput{
			UserID: owner, GrantID: grant, ProjectID: b.id,
			Kind: proposal.ProjectUpdate, BaseRevision: b.revision, Result: &values, Now: now,
			Claim: func(pending *proposal.ProjectProposal, sequence int64) (json.RawMessage, bool, error) {
				update := resumeclaim.ProjectUpdate{Stored: current.Document, Next: checked.Document, Source: b.actor.source}
				if pending != nil {
					update.Claims, update.Sequence = pending.Claims, pending.Sequence
					if pending.Result != nil {
						update.Previous = &pending.Result.Document
						update.SameResult = pending.Result.Slug == values.Slug && reflect.DeepEqual(pending.Result.Document, values.Document)
					}
				}
				var changed bool
				claims, changed = resumeclaim.UpdateProject(update)
				encoded, encodeErr := resumeclaim.Encode(claims, sequence)
				return encoded, changed, encodeErr
			},
		})
		if written {
			for _, item := range resumeclaim.Items(claims, []string{resumeclaim.ProjectPart}) {
				if item.Source == nil {
					unsourced = append(unsourced, item)
				}
			}
		}
	}
	if err != nil {
		return resume.StoredResponse{}, err
	}
	one, err := b.described(ctx, q, current)
	if err != nil {
		return resume.StoredResponse{}, err
	}
	return stored(http.StatusOK, proposedUpdate{Outcome: outcomeProposed, Project: one, View: values, ChangedResumes: []changedResume{}, UnsourcedClaims: unsourced}, nil)
}
