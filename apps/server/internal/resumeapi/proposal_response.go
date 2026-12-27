package resumeapi

import (
	"bytes"
	"encoding/json"
	"slices"
	"strings"
	"time"

	"github.com/google/uuid"

	schema "danny.vn/aboutme/packages/schema/gen/go"

	"danny.vn/aboutme/apps/server/internal/project"
	"danny.vn/aboutme/apps/server/internal/proposal"
	"danny.vn/aboutme/apps/server/internal/resumeclaim"
)

type proposalListJSON struct {
	Revision  string         `json:"revision"`
	Proposals []proposalJSON `json:"proposals"`
}

type proposalJSON struct {
	ID        uuid.UUID             `json:"id"`
	Assistant proposalAssistantJSON `json:"assistant"`
	CreatedAt time.Time             `json:"createdAt"`
	ExpiresAt time.Time             `json:"expiresAt"`
	Changes   []proposalChangeJSON  `json:"changes"`
}

type proposalAssistantJSON struct {
	Name      string `json:"name"`
	Connected bool   `json:"connected"`
}

type proposalChangeJSON struct {
	ID        uuid.UUID             `json:"id"`
	Sequence  int64                 `json:"sequence"`
	Status    string                `json:"status"`
	CreatedAt time.Time             `json:"createdAt"`
	UpdatedAt time.Time             `json:"updatedAt"`
	Items     []proposalItemJSON    `json:"items"`
	Projects  []proposalProjectJSON `json:"projects"`
	Claims    []resumeclaim.Item    `json:"claims"`
}

type proposalItemJSON struct {
	Key      string             `json:"key"`
	Kind     proposal.Kind      `json:"kind"`
	Status   string             `json:"status"`
	Target   proposalTargetJSON `json:"target"`
	Current  json.RawMessage    `json:"current"`
	Proposed json.RawMessage    `json:"proposed"`
}

type proposalProjectJSON struct {
	project.Document
	ID        uuid.UUID         `json:"id"`
	EntryID   string            `json:"entryId"`
	Slug      string            `json:"slug"`
	Revision  int64             `json:"revision,string"`
	UpdatedAt time.Time         `json:"updatedAt"`
	Status    proposal.PinState `json:"status"`
}

const (
	proposalStatusPending = "pending"
	proposalStatusApplied = "applied"
	proposalStatusStale   = "stale"
)

func describeProposal(item proposal.OwnerProposal, evaluation proposal.Evaluation, claims []resumeclaim.Claim) (proposalJSON, error) {
	index, err := newProposalIndex(item, evaluation)
	if err != nil {
		return proposalJSON{}, err
	}
	out := proposalJSON{
		ID: item.ID, Assistant: proposalAssistantJSON{Name: item.ClientName, Connected: item.Connected},
		CreatedAt: item.CreatedAt, ExpiresAt: item.ExpiresAt, Changes: make([]proposalChangeJSON, len(evaluation.Decidable)),
	}
	for i, change := range evaluation.Decidable {
		described := proposalChangeJSON{
			ID: change.ID, Sequence: change.Sequence, Status: proposalStatusPending,
			CreatedAt: change.CreatedAt, UpdatedAt: change.UpdatedAt,
			Items: make([]proposalItemJSON, len(change.Parts)), Projects: make([]proposalProjectJSON, len(change.Projects)),
			Claims: resumeclaim.Items(claims, change.Keys()),
		}
		if change.State.Stale {
			described.Status = proposalStatusStale
		}
		for j, part := range change.Parts {
			described.Items[j], err = index.item(evaluation.Stored, part, change.State.Parts[j])
			if err != nil {
				return proposalJSON{}, err
			}
		}
		slices.SortFunc(described.Items, func(a, b proposalItemJSON) int { return strings.Compare(a.Key, b.Key) })
		for j, pin := range change.Projects {
			described.Projects[j] = proposalProjectJSON{
				Document: pin.Document, ID: pin.ID, EntryID: index.entryNaming(change.Change, pin.ID),
				Slug: pin.Slug, Revision: pin.Revision, UpdatedAt: pin.UpdatedAt, Status: change.State.Pins[j],
			}
		}
		out.Changes[i] = described
	}
	return out, nil
}

func (x *proposalIndex) item(stored *proposal.Values, part proposal.Part, state proposal.PartState) (proposalItemJSON, error) {
	key := proposal.DescribeKey(part.Key)
	status := proposalStatusPending
	switch state {
	case proposal.StateDone:
		status = proposalStatusApplied
	case proposal.StateMoved:
		status = proposalStatusStale
	}
	current, _ := stored.Value(key)
	out := proposalItemJSON{Key: part.Key, Kind: key.Kind, Status: status, Target: x.target(key)}
	var err error
	if out.Current, err = x.present(key, current); err != nil {
		return proposalItemJSON{}, err
	}
	out.Proposed, err = x.present(key, part.Result)
	return out, err
}

func (x *proposalIndex) present(key proposal.Key, value json.RawMessage) (json.RawMessage, error) {
	switch key.Kind {
	case proposal.KindPhoto:
		return json.Marshal(len(value) > 0)
	case proposal.KindPhotoCrop:
		return cropOf(value), nil
	case proposal.KindStructure:
		columns, ok := read[schema.Sections](value)
		if !ok {
			return nil, nil
		}
		return json.Marshal(proposalStructureJSON{Main: x.sectionRefs(columns.Main), Sidebar: x.sectionRefs(columns.Sidebar)})
	case proposal.KindEntryOrder:
		ids, ok := read[[]string](value)
		if !ok {
			return nil, nil
		}
		refs := make([]proposalEntryRefJSON, len(ids))
		for i, id := range ids {
			refs[i] = x.entryRef(key.Section, id)
		}
		return json.Marshal(refs)
	case proposal.KindDetails:
		return shaped[[]map[string]any](value), nil
	case proposal.KindSection, proposal.KindEntry:
		return shaped[map[string]any](value), nil
	case proposal.KindEntryField, proposal.KindCustomization:
		return bytes.Clone(value), nil
	default:
		return shaped[string](value), nil
	}
}

func read[T any](value json.RawMessage) (T, bool) {
	var out T
	if len(value) == 0 || json.Unmarshal(value, &out) != nil {
		var none T
		return none, false
	}
	return out, true
}

func shaped[T any](value json.RawMessage) json.RawMessage {
	if _, ok := read[T](value); !ok {
		return nil
	}
	return bytes.Clone(value)
}

func cropOf(value json.RawMessage) json.RawMessage {
	held, _ := read[struct {
		Crop json.RawMessage `json:"crop"`
	}](value)
	return held.Crop
}
