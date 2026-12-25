package accountapi

import (
	"context"
	"encoding/json"
	"fmt"
	"time"

	"github.com/google/uuid"

	"danny.vn/aboutme/apps/server/internal/proposal"
	"danny.vn/aboutme/apps/server/internal/store"
)

type exportProposal struct {
	ID            uuid.UUID        `json:"id"`
	AssistantName string           `json:"assistantName"`
	CreatedAt     time.Time        `json:"createdAt"`
	ExpiresAt     time.Time        `json:"expiresAt"`
	Changes       []exportProposed `json:"changes"`
}

type exportProposed struct {
	ID            uuid.UUID       `json:"id"`
	Sequence      int64           `json:"sequence"`
	SchemaVersion int32           `json:"schemaVersion"`
	UpdatedAt     time.Time       `json:"updatedAt"`
	Parts         []proposal.Part `json:"parts"`
	Projects      []proposal.Pin  `json:"projects"`
}

func (s *Service) exportProposals(ctx context.Context, q *store.Queries, userID uuid.UUID, now time.Time) (map[uuid.UUID][]exportProposal, error) {
	rows, err := q.ListAccountPendingResumeProposals(ctx, store.ListAccountPendingResumeProposalsParams{UserID: userID, Now: now})
	if err != nil {
		return nil, fmt.Errorf("read export proposals: %w", err)
	}
	ids := make([]uuid.UUID, len(rows))
	for i, row := range rows {
		ids[i] = row.ID
	}
	changes, err := proposal.LoadChanges(ctx, q, userID, ids)
	if err != nil {
		return nil, fmt.Errorf("read export proposal changes: %w", err)
	}
	out := make(map[uuid.UUID][]exportProposal)
	for _, row := range rows {
		if len(changes[row.ID]) == 0 {
			continue
		}
		item := exportProposal{
			ID: row.ID, AssistantName: row.ClientName, CreatedAt: row.CreatedAt, ExpiresAt: row.ExpiresAt,
			Changes: make([]exportProposed, len(changes[row.ID])),
		}
		for i, change := range changes[row.ID] {
			parts, err := portableParts(change.Parts)
			if err != nil {
				return nil, err
			}
			item.Changes[i] = exportProposed{
				ID: change.ID, Sequence: change.Sequence, SchemaVersion: change.SchemaVersion, UpdatedAt: change.UpdatedAt,
				Parts: parts, Projects: append([]proposal.Pin{}, change.Projects...),
			}
		}
		out[row.ResumeID] = append(out[row.ResumeID], item)
	}
	return out, nil
}

func portableParts(parts []proposal.Part) ([]proposal.Part, error) {
	out := make([]proposal.Part, len(parts))
	for i, part := range parts {
		key, err := proposal.ParseKey(part.Key)
		if err != nil {
			return nil, fmt.Errorf("read export proposal part: %w", err)
		}
		if part.Base, err = portableValue(key.Kind, part.Base); err != nil {
			return nil, err
		}
		if part.Result, err = portableValue(key.Kind, part.Result); err != nil {
			return nil, err
		}
		out[i] = part
	}
	return out, nil
}

func portableValue(kind proposal.Kind, value json.RawMessage) (json.RawMessage, error) {
	if len(value) == 0 {
		return nil, nil
	}
	switch kind {
	case proposal.KindPhoto:
		return json.RawMessage("true"), nil
	case proposal.KindPhotoCrop:
		var held struct {
			Crop json.RawMessage `json:"crop"`
		}
		if err := json.Unmarshal(value, &held); err != nil {
			return nil, fmt.Errorf("read export proposal crop: %w", err)
		}
		return held.Crop, nil
	default:
		return value, nil
	}
}
