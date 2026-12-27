package resumeapi

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"strconv"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"danny.vn/aboutme/apps/server/internal/auth"
	"danny.vn/aboutme/apps/server/internal/proposal"
	"danny.vn/aboutme/apps/server/internal/resume"
	"danny.vn/aboutme/apps/server/internal/resumeclaim"
	"danny.vn/aboutme/apps/server/internal/store"
)

const (
	proposalCollectionPath = apiResumePath + "/{id}/proposals"
	proposalItemPath       = proposalCollectionPath + "/{proposalId}"
	maxProposalDecisions   = 200
)

func proposalRoutes() []routeSpec {
	return []routeSpec{
		{Method: http.MethodGet, Pattern: proposalCollectionPath, Operation: "listResumeProposals", RefusesAssistants: true, Handler: (*Service).handleListProposals},
		{Method: http.MethodPost, Pattern: proposalItemPath + "/accept", Operation: "acceptResumeProposal", Mutation: true, RefusesAssistants: true,
			OperationKind: operationProposalAccept, AcceptsWireVersion: true, EmitsWireVersion: true, Handler: (*Service).handleAcceptProposal},
		{Method: http.MethodPost, Pattern: proposalItemPath + "/reject", Operation: "rejectResumeProposal", Mutation: true, RefusesAssistants: true,
			OperationKind: operationProposalReject, Handler: (*Service).handleRejectProposal},
	}
}

func (s *Service) proposalRouteOpen(w http.ResponseWriter, r *http.Request) bool {
	if _, agent := agentPrincipalFromContext(r.Context()); agent || !s.changeReviewEnabled {
		writeResumeError(w, mapMutationError(resume.ErrNotFound))
		return false
	}
	return true
}

func (s *Service) refuseAssistants(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if auth.RefusesAuthorization(s.sessions, r) {
			writeResumeError(w, mapMutationError(resume.ErrNotFound))
			return
		}
		next.ServeHTTP(w, r)
	})
}

func (s *Service) handleAcceptProposal(w http.ResponseWriter, r *http.Request) {
	if s.proposalRouteOpen(w, r) {
		s.executeMutation(w, r, s.proposalAcceptSpec(decodeProposalDecision))
	}
}

func (s *Service) handleRejectProposal(w http.ResponseWriter, r *http.Request) {
	if s.proposalRouteOpen(w, r) {
		s.executeMutation(w, r, s.proposalRejectSpec(decodeProposalDecision))
	}
}

type proposalDecisionBody struct {
	Changes []proposalDecisionItem `json:"changes"`
}

type proposalDecisionItem struct {
	ID       string `json:"id"`
	Sequence int64  `json:"sequence"`
}

func decodeProposalDecision(r *http.Request) (boundedInput, error) {
	resumeID, pathErr := parseResumePathID(r)
	if pathErr != nil {
		return boundedInput{}, pathErr
	}
	proposalID, ok := canonicalUUID(r.PathValue("proposalId"))
	if !ok {
		return boundedInput{}, requestInvalid("proposal id must be one canonical UUID")
	}
	var body proposalDecisionBody
	input, err := decodeJSONBody(r, &body)
	if err != nil {
		return boundedInput{}, err
	}
	if len(body.Changes) == 0 || len(body.Changes) > maxProposalDecisions {
		return boundedInput{}, requestInvalid("changes must hold 1 to 200 items")
	}
	decision := proposalDecisionInput{ResumeID: resumeID, ProposalID: proposalID, Changes: make([]proposal.Decision, len(body.Changes))}
	seen := make(map[uuid.UUID]bool, len(body.Changes))
	for i, item := range body.Changes {
		id, valid := canonicalUUID(item.ID)
		if !valid || item.Sequence < 1 {
			return boundedInput{}, requestInvalid("each change needs a canonical id and a positive sequence")
		}
		if seen[id] {
			return boundedInput{}, requestInvalid("a change id is repeated")
		}
		seen[id] = true
		decision.Changes[i] = proposal.Decision{ID: id, Sequence: item.Sequence}
	}
	input.Value = decision
	return input, nil
}

func canonicalUUID(raw string) (uuid.UUID, bool) {
	id, err := uuid.Parse(raw)
	return id, err == nil && id != uuid.Nil && id.String() == raw
}

func (s *Service) handleListProposals(w http.ResponseWriter, r *http.Request) {
	if !s.proposalRouteOpen(w, r) {
		return
	}
	userID, userErr := requestUserID(r)
	if userErr != nil {
		writeResumeError(w, userErr)
		return
	}
	resumeID, pathErr := parseResumePathID(r)
	if pathErr != nil {
		writeResumeError(w, pathErr)
		return
	}
	list, err := s.listProposals(r.Context(), userID, resumeID)
	if err != nil {
		writeResumeError(w, mapMutationError(err))
		return
	}
	body, err := json.Marshal(struct {
		Data proposalListJSON `json:"data"`
	}{Data: list})
	if err != nil {
		writeResumeError(w, internalClientError())
		return
	}
	writeStoredResponse(w, resume.StoredResponse{Status: http.StatusOK, Body: body})
}

func (s *Service) listProposals(ctx context.Context, userID, resumeID uuid.UUID) (proposalListJSON, error) {
	if s.recoveryPool == nil {
		return proposalListJSON{}, internalClientError()
	}
	tx, err := s.recoveryPool.BeginTx(ctx, pgx.TxOptions{IsoLevel: pgx.RepeatableRead, AccessMode: pgx.ReadOnly})
	if err != nil {
		return proposalListJSON{}, fmt.Errorf("resumeapi: begin proposal read: %w", err)
	}
	defer func() {
		if rollbackErr := tx.Rollback(context.WithoutCancel(ctx)); rollbackErr != nil {
			s.logger.ErrorContext(ctx, "resume proposal read rollback failed")
		}
	}()
	q := store.New(tx)
	current, err := s.resumes.GetTx(ctx, q, userID, resumeID)
	if err != nil {
		return proposalListJSON{}, err
	}
	pending, err := proposal.ListPending(ctx, q, userID, resumeID, s.clock())
	if err != nil {
		return proposalListJSON{}, err
	}
	var changes []proposal.Change
	for _, item := range pending {
		changes = append(changes, item.Changes...)
	}
	library, err := proposal.Library(ctx, q, userID, changes)
	if err != nil {
		return proposalListJSON{}, err
	}
	stored := s.proposalSnapshot(current)
	out := proposalListJSON{Revision: strconv.FormatInt(current.Revision, 10), Proposals: []proposalJSON{}}
	for _, item := range pending {
		if len(item.Changes) == 0 {
			continue
		}
		evaluation, evaluateErr := proposal.Evaluate(stored, item.Changes, library, s.sanitizeForPersistence)
		if evaluateErr != nil {
			return proposalListJSON{}, evaluateErr
		}
		claims, claimsErr := resumeclaim.ForResume(stored.Doc, item.Changes, item.Claims, item.NextSequence-1)
		if claimsErr != nil {
			return proposalListJSON{}, claimsErr
		}
		described, describeErr := describeProposal(item, evaluation, claims)
		if describeErr != nil {
			return proposalListJSON{}, describeErr
		}
		out.Proposals = append(out.Proposals, described)
	}
	return out, nil
}

func (s *Service) pendingChangeCounts(ctx context.Context, userID uuid.UUID) (map[uuid.UUID]int64, error) {
	if !s.changeReviewEnabled {
		return nil, nil
	}
	if s.recoveryPool == nil {
		return nil, internalClientError()
	}
	rows, err := store.New(s.recoveryPool).CountPendingResumeProposalChanges(ctx, store.CountPendingResumeProposalChangesParams{
		UserID: userID, Now: s.clock(),
	})
	if err != nil {
		return nil, fmt.Errorf("resumeapi: count pending proposal changes: %w", err)
	}
	counts := make(map[uuid.UUID]int64, len(rows))
	for _, row := range rows {
		counts[row.ResumeID] = row.Changes
	}
	return counts, nil
}
