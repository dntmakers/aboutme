package skillevidenceapi

import (
	"context"
	"fmt"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"danny.vn/aboutme/apps/server/internal/project"
	"danny.vn/aboutme/apps/server/internal/skillevidence"
)

func (s *Service) view(ctx context.Context, owner uuid.UUID, resumeID *uuid.UUID) (skillevidence.View, error) {
	var in skillevidence.Input
	options := pgx.TxOptions{IsoLevel: pgx.RepeatableRead, AccessMode: pgx.ReadOnly}
	err := pgx.BeginTxFunc(ctx, s.pool, options, func(tx pgx.Tx) error {
		q := s.q.WithTx(tx)
		documents, err := s.documents.SkillDocumentsTx(ctx, q, owner)
		if err != nil {
			return err
		}
		for _, d := range documents {
			if resumeID == nil || d.ID == *resumeID {
				in.Resumes = append(in.Resumes, skillevidence.Resume{ID: d.ID, Title: d.Title, Lng: d.Lng, Document: d.Document})
			}
		}
		if resumeID != nil && len(in.Resumes) == 0 {
			return errResumeNotFound
		}
		if s.readHook != nil {
			s.readHook()
		}
		if in.Projects, err = s.projects.ListTx(ctx, q, owner); err != nil {
			return err
		}
		in.EvidenceAvailable = s.evidence != nil && s.evidence.Enabled()
		if !in.EvidenceAvailable || len(in.Projects) == 0 {
			return nil
		}
		in.Evidence, err = s.projects.EvidenceByProjectTx(ctx, q, owner, projectIDs(in.Projects))
		return err
	})
	if err != nil {
		return skillevidence.View{}, fmt.Errorf("skillevidenceapi: read: %w", err)
	}
	return s.aliases.Build(in)
}

func projectIDs(projects []project.Project) []uuid.UUID {
	ids := make([]uuid.UUID, len(projects))
	for i, p := range projects {
		ids[i] = p.ID
	}
	return ids
}
