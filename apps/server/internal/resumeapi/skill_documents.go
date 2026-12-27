package resumeapi

import (
	"context"
	"errors"
	"fmt"

	"github.com/google/uuid"

	schema "danny.vn/aboutme/packages/schema/gen/go"

	"danny.vn/aboutme/apps/server/internal/resume"
	"danny.vn/aboutme/apps/server/internal/store"
)

type SkillDocument struct {
	ID       uuid.UUID
	Title    string
	Lng      string
	Document schema.Resume
}

func (s *Service) SkillDocumentsTx(ctx context.Context, q *store.Queries, owner uuid.UUID) ([]SkillDocument, error) {
	if s.projector == nil {
		return nil, errors.New("resumeapi: no document projector")
	}
	rows, err := q.ListResumesForUser(ctx, owner)
	if err != nil {
		return nil, fmt.Errorf("resumeapi: list skill documents: %w", err)
	}
	out := make([]SkillDocument, len(rows))
	for i, row := range rows {
		personal, content, customization, projectErr := s.projector.Project(row.PersonalDetails, row.Content, row.Customization, row.SchemaVersion)
		if projectErr != nil {
			return nil, fmt.Errorf("resumeapi: project skill document: %w", projectErr)
		}
		doc, decodeErr := resume.DecodeParts(personal, content, customization, s.projector.CurrentVersion())
		if decodeErr != nil {
			return nil, fmt.Errorf("resumeapi: decode skill document: %w", decodeErr)
		}
		out[i] = SkillDocument{ID: row.ID, Title: row.Title, Lng: projectResumeLanguage(row.Lng), Document: doc}
	}
	return out, nil
}
