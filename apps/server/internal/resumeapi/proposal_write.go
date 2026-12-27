package resumeapi

import (
	"encoding/json"
	"errors"
	"net/http"

	"github.com/google/uuid"

	schema "danny.vn/aboutme/packages/schema/gen/go"

	"danny.vn/aboutme/apps/server/internal/project"
	"danny.vn/aboutme/apps/server/internal/proposal"
	"danny.vn/aboutme/apps/server/internal/resume"
	"danny.vn/aboutme/apps/server/internal/resume/docmigrate"
	"danny.vn/aboutme/apps/server/internal/resumeclaim"
	"danny.vn/aboutme/apps/server/internal/store"
)

type proposingMutation struct{ boundMutation }

type resumeViewJSON struct {
	Title    string          `json:"title"`
	Lng      string          `json:"lng"`
	Document json.RawMessage `json:"document"`
}

type proposedResumeJSON struct {
	Outcome string         `json:"outcome"`
	Resume  resumeJSON     `json:"resume"`
	View    resumeViewJSON `json:"view"`

	UnsourcedClaims []resumeclaim.Item `json:"unsourced_claims,omitempty"`
}

func (p proposingMutation) run(q *store.Queries) (resume.StoredResponse, error) {
	s := p.service
	mutation, err := s.transactionMutation(p.ctx, q, p.mutation)
	if err != nil {
		return resume.StoredResponse{}, err
	}
	if mutation.Agent == nil || mutation.ExpectedRevision == nil {
		return resume.StoredResponse{}, internalClientError()
	}
	current, err := s.lockResumeAtRevision(p.ctx, q, mutation.UserID, resumeIDFromPrepared(p.prepared), *mutation.ExpectedRevision)
	if err != nil {
		return resume.StoredResponse{}, err
	}
	if !proposal.Effective(s.changeReviewEnabled, current) {
		return resume.StoredResponse{}, publicStateBusy()
	}
	now, grantID := s.clock(), mutation.Agent.GrantID()
	pending, err := proposal.LockGrantProposalTx(p.ctx, q, mutation.UserID, grantID, current.ID, now)
	if err != nil {
		return resume.StoredResponse{}, err
	}
	stored := s.proposalSnapshot(current)
	changes := changesOf(pending)
	next, err := p.resultOn(q, mutation, current, stored, changes)
	if err != nil {
		return resume.StoredResponse{}, err
	}
	merged, err := proposal.Merge(proposal.MergeInput{
		Stored: stored, Result: next, Changes: changes, Refreshed: refreshedEntries(p.prepared), Now: now,
		Project: func(id uuid.UUID) (project.Project, error) {
			found, readErr := project.NewStore().GetTx(p.ctx, q, mutation.UserID, id)
			if errors.Is(readErr, project.ErrNotFound) {
				return project.Project{}, resume.ErrProjectNotFound
			}
			return found, readErr
		},
	})
	if err != nil {
		return resume.StoredResponse{}, err
	}
	claims, encoded, err := p.claims(q, mutation, current, pending, stored, next, merged)
	if err != nil {
		return resume.StoredResponse{}, err
	}
	saved, err := proposal.SaveTx(p.ctx, q, proposal.SaveInput{
		UserID: mutation.UserID, GrantID: grantID, ResumeID: current.ID, Current: pending, Merged: merged, Now: now,
		Claims: encoded, ExtraBytes: len(encoded),
	})
	if err != nil {
		return resume.StoredResponse{}, err
	}
	return s.proposedResponse(current, stored, changesOf(saved), resumeclaim.Unsourced(merged.Changes, claims), mutation.WireVersion)
}

func (p proposingMutation) resultOn(q *store.Queries, mutation mutationContext, current resume.Resume,
	stored proposal.Snapshot, changes []proposal.Change,
) (proposal.Snapshot, error) {
	view, err := proposal.ViewOf(stored, changes)
	if err != nil {
		return proposal.Snapshot{}, err
	}
	viewed := current
	viewed.Title, viewed.Lng, viewed.Doc = view.Title, view.Lng, view.Doc
	writer := &proposingWriter{current: viewed}
	mutation.CurrentResume, mutation.Writer = &viewed, writer
	if _, err = p.operation.Run(p.ctx, q, mutation, p.prepared); err != nil {
		return proposal.Snapshot{}, err
	}
	if !writer.written {
		return proposal.Snapshot{}, errors.New("resumeapi: proposing operation wrote nothing")
	}
	return proposal.Snapshot{Title: writer.current.Title, Lng: writer.current.Lng, Doc: writer.current.Doc}, nil
}

func changesOf(pending *proposal.Proposal) []proposal.Change {
	if pending == nil {
		return nil
	}
	return pending.Changes
}

func refreshedEntries(prepared preparedInput) []string {
	if link, ok := prepared.Value.(projectLinkPrepared); ok && link.refresh() {
		return []string{link.EntryID}
	}
	return nil
}

func (s *Service) proposedResponse(current resume.Resume, stored proposal.Snapshot, changes []proposal.Change,
	unsourced []resumeclaim.Item, version int32,
) (resume.StoredResponse, error) {
	data, err := s.makeResumeData(current, current.Doc, version)
	if err != nil {
		return resume.StoredResponse{}, err
	}
	view, err := s.makeResumeView(stored, changes, version)
	if err != nil {
		return resume.StoredResponse{}, err
	}
	body, err := json.Marshal(struct {
		Data proposedResumeJSON `json:"data"`
	}{Data: proposedResumeJSON{Outcome: "proposed", Resume: data, View: view, UnsourcedClaims: unsourced}})
	if err != nil {
		return resume.StoredResponse{}, err
	}
	return resume.StoredResponse{Status: http.StatusOK, Body: body, Headers: resumeHeaders(current, version)}, nil
}

func (s *Service) makeResumeView(stored proposal.Snapshot, changes []proposal.Change, version int32) (resumeViewJSON, error) {
	view, err := proposal.ViewOf(stored, changes)
	if err != nil {
		return resumeViewJSON{}, err
	}
	document, err := s.viewDocument(view.Doc, version)
	if err != nil {
		return resumeViewJSON{}, err
	}
	return resumeViewJSON{Title: view.Title, Lng: projectResumeLanguage(view.Lng), Document: document}, nil
}

func (s *Service) viewDocument(doc schema.Resume, version int32) (json.RawMessage, error) {
	if version == docmigrate.CurrentVersion {
		return resume.AssembleCanonical(doc)
	}
	return s.emitDocument(doc, version)
}
