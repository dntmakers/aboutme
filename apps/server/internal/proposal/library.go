package proposal

import (
	"bytes"
	"encoding/json"
	"errors"
	"time"

	"github.com/google/uuid"

	"danny.vn/aboutme/apps/server/internal/project"
	"danny.vn/aboutme/apps/server/internal/store"
)

const (
	ProjectUpdate = "update"
	ProjectDelete = "delete"
)

type ProjectValues struct {
	Slug     string           `json:"slug"`
	Document project.Document `json:"document"`
}

type ProjectProposal struct {
	ID           uuid.UUID
	ProjectID    uuid.UUID
	ClientName   string
	Kind         string
	State        string
	Sequence     int64
	BaseRevision int64
	Result       *ProjectValues
	ByteSize     int32
	Claims       json.RawMessage
	CreatedAt    time.Time
	UpdatedAt    time.Time
	ExpiresAt    time.Time
	ClosedAt     *time.Time
	Unreadable   bool
}

func (p ProjectProposal) Stale(revision int64) (bool, error) {
	if revision != p.BaseRevision || p.Unreadable {
		return true, nil
	}
	if p.Result == nil {
		return false, nil
	}
	cleaned, err := project.Prepare(p.Result.Document)
	if errors.Is(err, project.ErrInvalid) {
		return true, nil
	}
	if err != nil {
		return false, err
	}
	same, err := sameValues(p.Result, &ProjectValues{Slug: p.Result.Slug, Document: cleaned})
	return !same, err
}

func sameValues(a, b *ProjectValues) (bool, error) {
	if a == nil || b == nil {
		return a == b, nil
	}
	left, err := encode(a)
	if err != nil {
		return false, err
	}
	right, err := encode(b)
	return bytes.Equal(left, right), err
}

func projectFromRow(row store.ProjectProposal) ProjectProposal {
	out := ProjectProposal{
		ID: row.ID, ProjectID: row.ProjectID, ClientName: row.ClientName, Kind: row.Kind, State: row.State,
		Sequence: row.Sequence, BaseRevision: row.BaseRevision, ByteSize: row.ByteSize, Claims: row.Claims,
		CreatedAt: row.CreatedAt, UpdatedAt: row.UpdatedAt, ExpiresAt: row.ExpiresAt, ClosedAt: row.ClosedAt,
	}
	if row.Result == nil {
		return out
	}
	var result ProjectValues
	if json.Unmarshal(row.Result, &result) != nil {
		out.Unreadable = true
		return out
	}
	out.Result = &result
	return out
}

func projectsFromRows(rows []store.ProjectProposal) []ProjectProposal {
	out := make([]ProjectProposal, len(rows))
	for i, row := range rows {
		out[i] = projectFromRow(row)
	}
	return out
}
