package projectapi

import (
	"context"
	"encoding/json"
	"net/http"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"danny.vn/aboutme/apps/server/internal/proposal"
	"danny.vn/aboutme/apps/server/internal/resume"
	"danny.vn/aboutme/apps/server/internal/resumeapi"
	"danny.vn/aboutme/apps/server/internal/store"
)

func (s *Service) snapshot(ctx context.Context, read func(*store.Queries) error) error {
	options := pgx.TxOptions{IsoLevel: pgx.RepeatableRead, AccessMode: pgx.ReadOnly}
	return pgx.BeginTxFunc(ctx, s.pool, options, func(tx pgx.Tx) error { return read(s.q.WithTx(tx)) })
}

func (s *Service) pendingProposalCounts(ctx context.Context, owner uuid.UUID) (map[uuid.UUID]int64, error) {
	if !s.changeReview {
		return nil, nil
	}
	return proposal.CountProjects(ctx, s.q, owner, s.now())
}

func (s *Service) readReviewed(w http.ResponseWriter, r *http.Request, agent resumeapi.AgentPrincipal) {
	ctx, owner := r.Context(), agent.UserID()
	read := func(q *store.Queries) (any, error) {
		list, err := s.agentProjects(ctx, q, owner)
		return struct {
			Data agentProjectList `json:"data"`
		}{Data: list}, err
	}
	if raw := r.PathValue("id"); raw != "" {
		id, err := uuid.Parse(raw)
		if err != nil {
			writeError(w, requestError())
			return
		}
		read = func(q *store.Queries) (any, error) { return s.agentProject(ctx, q, owner, agent.GrantID(), id) }
	}
	var body []byte
	if err := s.snapshot(ctx, func(q *store.Queries) error {
		result, err := read(q)
		if err != nil {
			return err
		}
		body, err = json.Marshal(result)
		return err
	}); err != nil {
		writeError(w, mapError(err))
		return
	}
	writeStored(w, resume.StoredResponse{Status: http.StatusOK, Body: body})
}

type agentReview struct {
	Effective bool `json:"effective"`
}

type agentProject struct {
	Data   resource                `json:"data"`
	Review agentReview             `json:"review"`
	View   *proposal.ProjectValues `json:"view,omitempty"`
}

type agentListedProject struct {
	resource
	Review agentReview `json:"review"`
}

type agentProjectList struct {
	Projects []agentListedProject `json:"projects"`
}

func (s *Service) agentProject(ctx context.Context, q *store.Queries, owner, grant, id uuid.UUID) (agentProject, error) {
	p, err := s.projects.GetTx(ctx, q, owner, id)
	if err != nil {
		return agentProject{}, err
	}
	links, err := s.links.LinkedResumeIDs(ctx, q, owner)
	if err != nil {
		return agentProject{}, err
	}
	one, err := s.single(ctx, q, owner, p, links)
	if err != nil {
		return agentProject{}, err
	}
	underReview, err := s.links.ProjectUnderReviewTx(ctx, q, owner, id)
	if err != nil {
		return agentProject{}, err
	}
	out := agentProject{Data: one, Review: agentReview{Effective: underReview}}
	held, err := proposal.GrantProject(ctx, q, owner, grant, id, s.now())
	if err != nil || held == nil {
		return out, err
	}
	stale, err := held.Stale(p.Revision)
	if err == nil && !stale {
		out.View = held.Result
	}
	return out, err
}

func (s *Service) agentProjects(ctx context.Context, q *store.Queries, owner uuid.UUID) (agentProjectList, error) {
	links, err := s.links.LinkedResumeIDs(ctx, q, owner)
	if err != nil {
		return agentProjectList{}, err
	}
	reviewed, err := s.links.ProjectsUnderReviewTx(ctx, q, owner)
	if err != nil {
		return agentProjectList{}, err
	}
	projects, err := s.projects.ListTx(ctx, q, owner)
	if err != nil {
		return agentProjectList{}, err
	}
	out := agentProjectList{Projects: make([]agentListedProject, len(projects))}
	for i, p := range projects {
		out.Projects[i] = agentListedProject{resource: resourceOf(p, links), Review: agentReview{Effective: reviewed[p.ID]}}
	}
	return out, nil
}
