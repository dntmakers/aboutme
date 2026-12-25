package accountapi

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"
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
			item.Changes[i] = exportProposed{
				ID: change.ID, Sequence: change.Sequence, SchemaVersion: change.SchemaVersion, UpdatedAt: change.UpdatedAt,
				Parts: portableParts(change.Parts), Projects: append([]proposal.Pin{}, change.Projects...),
			}
		}
		out[row.ResumeID] = append(out[row.ResumeID], item)
	}
	return out, nil
}

func portableParts(parts []proposal.Part) []proposal.Part {
	out := make([]proposal.Part, len(parts))
	for i, part := range parts {
		kind := proposal.DescribeKey(part.Key).Kind
		if strings.HasPrefix(part.Key, "photo:") && kind != proposal.KindPhoto && kind != proposal.KindPhotoCrop {
			out[i] = proposal.Part{Key: part.Key}
			continue
		}
		out[i] = proposal.Part{Key: part.Key, Base: portableValue(kind, part.Base), Result: portableValue(kind, part.Result)}
	}
	return out
}

func portableValue(kind proposal.Kind, value json.RawMessage) json.RawMessage {
	if len(value) == 0 {
		return nil
	}
	switch kind {
	case proposal.KindPhoto:
		return json.RawMessage("true")
	case proposal.KindPhotoCrop:
		var held struct {
			Crop json.RawMessage `json:"crop"`
		}
		if json.Unmarshal(value, &held) != nil {
			return nil
		}
		return held.Crop
	default:
		return value
	}
}
