package proposal

import (
	"bytes"
	"cmp"
	"slices"
	"time"

	"github.com/google/uuid"

	schema "danny.vn/aboutme/packages/schema/gen/go"

	"danny.vn/aboutme/apps/server/internal/resume"
)

type PartState string

const (
	StateOpen  PartState = "open"
	StateDone  PartState = "done"
	StateMoved PartState = "moved"
)

type Sanitize func(schema.Resume) schema.Resume

type ChangeState struct {
	Stale bool
	Parts []PartState
	Pins  []PinState
}

type Evaluation struct {
	View    View
	Stored  *Values
	Changes []ChangeState
}

func (v *Values) State(key Key, part Part) PartState {
	value, held := v.Value(key)
	switch {
	case held && bytes.Equal(value, part.Base):
		return StateOpen
	case held && bytes.Equal(value, part.Result):
		return StateDone
	default:
		return StateMoved
	}
}

func Evaluate(stored Snapshot, changes []Change, library map[uuid.UUID]int64, sanitize Sanitize) (Evaluation, error) {
	values, err := ReadValues(stored)
	if err != nil {
		return Evaluation{}, err
	}
	view, err := viewOf(values, stored, changes)
	if err != nil {
		return Evaluation{}, err
	}
	cleaned, err := view.sanitizedValues(sanitize)
	if err != nil {
		return Evaluation{}, err
	}
	out := Evaluation{View: view, Stored: values, Changes: make([]ChangeState, len(changes))}
	for i, change := range changes {
		out.Changes[i], err = changeState(values, view, cleaned, change, stored.version(), library)
		if err != nil {
			return Evaluation{}, err
		}
	}
	return out, nil
}

func changeState(stored *Values, view View, cleaned *Values, change Change, version int32, library map[uuid.UUID]int64) (ChangeState, error) {
	state := ChangeState{Parts: make([]PartState, len(change.Parts)), Pins: make([]PinState, len(change.Projects))}
	for i, pin := range change.Projects {
		state.Pins[i] = pin.state(library)
		state.Stale = state.Stale || state.Pins[i] != PinCurrent
	}
	if change.SchemaVersion != version {
		state.Stale = true
		for i := range state.Parts {
			state.Parts[i] = StateMoved
		}
		return state, nil
	}
	for i, part := range change.Parts {
		key, err := ParseKey(part.Key)
		if err != nil {
			return ChangeState{}, err
		}
		state.Parts[i] = stored.State(key, part)
		if state.Parts[i] == StateMoved {
			state.Stale = true
		}
		if view.Applied[part.Key] {
			value, held := cleaned.Value(key)
			state.Stale = state.Stale || !held || !bytes.Equal(value, part.Result)
		}
	}
	return state, nil
}

func AllDone(snapshot Snapshot, parts []Part) (bool, error) {
	values, err := ReadValues(snapshot)
	if err != nil {
		return false, err
	}
	parsed, err := parseParts(parts)
	if err != nil {
		return false, err
	}
	for _, part := range parsed {
		value, held := values.Value(part.key)
		if !held || !bytes.Equal(value, part.Result) {
			return false, nil
		}
	}
	return true, nil
}

func (s Snapshot) version() int32 { return int32(s.Doc.SchemaVersion) }

const (
	StatePending   = "pending"
	StateDecided   = "decided"
	StateAccepted  = "accepted"
	StateRejected  = "rejected"
	StateDismissed = "dismissed"
	StateExpired   = "expired"
	StateWithdrawn = "withdrawn"
)

type Change struct {
	ID            uuid.UUID
	Sequence      int64
	Parts         []Part
	Projects      []Pin
	SchemaVersion int32
	CreatedAt     time.Time
	UpdatedAt     time.Time
}

type Proposal struct {
	ID           uuid.UUID
	ResumeID     uuid.UUID
	GrantID      *uuid.UUID
	ClientName   string
	NextSequence int64
	ByteSize     int32
	CreatedAt    time.Time
	UpdatedAt    time.Time
	ExpiresAt    time.Time
	Changes      []Change
}

func Effective(flag bool, current resume.Resume) bool {
	return flag && current.Live && current.ReviewEnabled
}

func (c Change) Keys() []string {
	keys := make([]string, len(c.Parts))
	for i, part := range c.Parts {
		keys[i] = part.Key
	}
	return keys
}

func compareChanges(a, b Change) int {
	if order := a.CreatedAt.Compare(b.CreatedAt); order != 0 {
		return order
	}
	switch {
	case a.ID == b.ID:
		return 0
	case a.ID == uuid.Nil:
		return 1
	case b.ID == uuid.Nil:
		return -1
	default:
		return slices.Compare(a.ID[:], b.ID[:])
	}
}

func sortParts(parts []Part) {
	slices.SortFunc(parts, func(a, b Part) int { return cmp.Compare(a.Key, b.Key) })
}

func currentParts(changes []Change, version int32) ([]parsedPart, error) {
	var parts []parsedPart
	for _, change := range changes {
		if change.SchemaVersion != version {
			continue
		}
		parsed, err := parseParts(change.Parts)
		if err != nil {
			return nil, err
		}
		parts = append(parts, parsed...)
	}
	slices.SortFunc(parts, func(a, b parsedPart) int { return cmp.Compare(a.Key, b.Key) })
	return parts, nil
}
