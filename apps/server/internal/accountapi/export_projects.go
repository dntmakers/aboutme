package accountapi

import (
	"context"
	"fmt"
	"time"

	"github.com/google/uuid"

	"danny.vn/aboutme/apps/server/internal/project"
	"danny.vn/aboutme/apps/server/internal/proposal"
	"danny.vn/aboutme/apps/server/internal/resumeclaim"
	"danny.vn/aboutme/apps/server/internal/store"
)

type exportProject struct {
	project.Project
	Evidence  []project.Evidence      `json:"evidence"`
	Proposals []exportProjectProposal `json:"proposals"`
}

type exportProjectProposal struct {
	ID            uuid.UUID               `json:"id"`
	AssistantName string                  `json:"assistantName"`
	CreatedAt     time.Time               `json:"createdAt"`
	UpdatedAt     time.Time               `json:"updatedAt"`
	ExpiresAt     time.Time               `json:"expiresAt"`
	Kind          string                  `json:"kind"`
	Sequence      int64                   `json:"sequence"`
	BaseRevision  int64                   `json:"baseRevision,string"`
	Result        *proposal.ProjectValues `json:"result"`
	Claims        []resumeclaim.Portable  `json:"claims"`
}

func (s *Service) exportProjects(ctx context.Context, q *store.Queries, owner uuid.UUID, now time.Time) ([]exportProject, error) {
	rows, err := q.ListAccountExportProjects(ctx, owner)
	if err != nil {
		return nil, fmt.Errorf("read export projects: %w", err)
	}
	if len(rows) > project.MaxProjects {
		return nil, fmt.Errorf("account export project count exceeds limit")
	}
	ids := make([]uuid.UUID, len(rows))
	for i, row := range rows {
		ids[i] = row.ID
	}
	evidence, err := project.NewStore().EvidenceByProjectTx(ctx, q, owner, ids)
	if err != nil {
		return nil, fmt.Errorf("read export evidence: %w", err)
	}
	pending, err := proposal.AccountProjects(ctx, q, owner, now)
	if err != nil {
		return nil, fmt.Errorf("read export project proposals: %w", err)
	}
	proposals := make(map[uuid.UUID][]proposal.ProjectProposal, len(rows))
	for _, item := range pending {
		proposals[item.ProjectID] = append(proposals[item.ProjectID], item)
	}
	projects := make([]exportProject, len(rows))
	for i, row := range rows {
		projects[i].Project, err = project.FromRow(row)
		if err != nil {
			return nil, err
		}
		projects[i].Evidence = evidence[row.ID]
		projects[i].Proposals = exportedProjectProposals(projects[i].Document, proposals[row.ID])
	}
	return projects, nil
}

func exportedProjectProposals(stored project.Document, pending []proposal.ProjectProposal) []exportProjectProposal {
	out := make([]exportProjectProposal, len(pending))
	for i, item := range pending {
		var proposed *project.Document
		if item.Result != nil {
			proposed = &item.Result.Document
		}
		claims := resumeclaim.ForProject(stored, proposed, item.Claims, item.Sequence)
		out[i] = exportProjectProposal{
			ID: item.ID, AssistantName: item.ClientName, CreatedAt: item.CreatedAt, UpdatedAt: item.UpdatedAt, ExpiresAt: item.ExpiresAt,
			Kind: item.Kind, Sequence: item.Sequence, BaseRevision: item.BaseRevision, Result: item.Result,
			Claims: resumeclaim.Portables(claims, []string{resumeclaim.ProjectPart}),
		}
	}
	return out
}
