package resumeapi

import (
	"context"
	"errors"

	"github.com/google/uuid"

	schema "danny.vn/aboutme/packages/schema/gen/go"

	"danny.vn/aboutme/apps/server/internal/resume"
	"danny.vn/aboutme/apps/server/internal/store"
)

type resumeWriter interface {
	GetTx(context.Context, *store.Queries, uuid.UUID, uuid.UUID) (resume.Resume, error)
	SaveDocumentTx(context.Context, *store.Queries, uuid.UUID, uuid.UUID, schema.Resume, int64, resume.CheckpointWrite) (resume.Resume, error)
	SaveMetadataAndDocumentTx(context.Context, *store.Queries, uuid.UUID, uuid.UUID, string, *string, schema.Resume, int64, resume.CheckpointWrite) (int64, error)
	RequireSaved(saved resume.Resume, expected int64) error
	Persists() bool
}

func (s *Service) writerFor(mutation mutationContext) resumeWriter {
	if mutation.Writer != nil {
		return mutation.Writer
	}
	return savingWriter{resumeBoundary: s.resumes}
}

type savingWriter struct{ resumeBoundary }

func (savingWriter) RequireSaved(saved resume.Resume, expected int64) error {
	return requireNextRevision(saved, expected)
}

func (savingWriter) Persists() bool { return true }

type proposingWriter struct {
	current resume.Resume
	written bool
}

func (w *proposingWriter) GetTx(_ context.Context, _ *store.Queries, userID, id uuid.UUID) (resume.Resume, error) {
	if w.current.ID != id || w.current.UserID != userID {
		return resume.Resume{}, resume.ErrNotFound
	}
	return w.current, nil
}

func (w *proposingWriter) SaveDocumentTx(ctx context.Context, q *store.Queries, userID, id uuid.UUID, doc schema.Resume,
	expected int64, checkpoint resume.CheckpointWrite,
) (resume.Resume, error) {
	if _, err := w.SaveMetadataAndDocumentTx(ctx, q, userID, id, w.current.Title, w.current.Lng, doc, expected, checkpoint); err != nil {
		return resume.Resume{}, err
	}
	return w.current, nil
}

func (w *proposingWriter) SaveMetadataAndDocumentTx(ctx context.Context, q *store.Queries, userID, id uuid.UUID,
	title string, lng *string, doc schema.Resume, expected int64, _ resume.CheckpointWrite,
) (int64, error) {
	if w.written || w.current.ID != id || w.current.UserID != userID || w.current.Revision != expected {
		return 0, errors.New("resumeapi: proposed write does not match the locked resume")
	}
	checked, err := resume.CheckWriteTx(ctx, q, userID, title, lng, doc)
	if err != nil {
		return 0, err
	}
	w.current.Title, w.current.Lng, w.current.Doc, w.written = title, lng, checked, true
	return expected, nil
}

func (*proposingWriter) RequireSaved(saved resume.Resume, expected int64) error {
	if saved.Revision != expected {
		return errors.New("resumeapi: proposed resume is not at the expected revision")
	}
	return nil
}

func (*proposingWriter) Persists() bool { return false }
