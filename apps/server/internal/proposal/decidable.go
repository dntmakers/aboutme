package proposal

import (
	"slices"

	"github.com/google/uuid"
)

type Decidable struct {
	Change
	State   ChangeState
	Members []uuid.UUID
}

func decidable(stored *Values, changes []Change, states []ChangeState) []Decidable {
	relations := make([][]relation, len(changes))
	for i, change := range changes {
		if states[i].Stale {
			continue
		}
		for _, part := range change.Parts {
			if key, err := ParseKey(part.Key); err == nil && stored.State(key, part) == StateOpen {
				relations[i] = append(relations[i], relationOf(key, part))
			}
		}
	}
	groups := relatedGroups(relations)
	out := make([]Decidable, len(groups))
	for i, group := range groups {
		first := group[0]
		if states[first].Stale {
			out[i] = Decidable{Change: changes[first], State: states[first], Members: []uuid.UUID{changes[first].ID}}
			continue
		}
		out[i] = joined(stored, changes, group)
	}
	return out
}

func joined(stored *Values, changes []Change, group []int) Decidable {
	oldest := slices.MinFunc(group, func(a, b int) int { return compareChanges(changes[a], changes[b]) })
	out := Decidable{Change: changes[oldest]}
	out.Parts, out.Projects = nil, nil
	for _, index := range group {
		member := changes[index]
		out.Members = append(out.Members, member.ID)
		out.Parts = append(out.Parts, member.Parts...)
		out.Sequence = max(out.Sequence, member.Sequence)
		if member.UpdatedAt.After(out.UpdatedAt) {
			out.UpdatedAt = member.UpdatedAt
		}
		for _, pin := range member.Projects {
			if !slices.ContainsFunc(out.Projects, func(held Pin) bool { return held.ID == pin.ID }) {
				out.Projects = append(out.Projects, pin)
			}
		}
	}
	if len(out.Members) > 1 {
		out.ID = joinedID(out.Members)
	}
	sortParts(out.Parts)
	out.Parts = settled(stored, out.Parts)
	slices.SortFunc(out.Projects, func(a, b Pin) int { return slices.Compare(a.ID[:], b.ID[:]) })
	out.State = ChangeState{Parts: make([]PartState, len(out.Parts)), Pins: make([]PinState, len(out.Projects))}
	for i, part := range out.Parts {
		key, err := ParseKey(part.Key)
		if err != nil {
			out.State.Stale = true
			continue
		}
		out.State.Parts[i] = stored.State(key, part)
	}
	for i := range out.State.Pins {
		out.State.Pins[i] = PinCurrent
	}
	return out
}

func joinedID(members []uuid.UUID) uuid.UUID {
	sorted := slices.SortedFunc(slices.Values(members), func(a, b uuid.UUID) int { return slices.Compare(a[:], b[:]) })
	names := make([]byte, 0, len(sorted)*len(uuid.UUID{}))
	for _, member := range sorted {
		names = append(names, member[:]...)
	}
	return uuid.NewSHA1(sorted[0], names)
}

func settled(stored *Values, parts []Part) []Part {
	parsed, err := parseParts(parts)
	if err != nil {
		return parts
	}
	result, err := applyParts(stored, parsed, nil)
	if err != nil {
		return parts
	}
	out := make([]Part, 0, len(parts))
	for _, part := range parsed {
		if stored.State(part.key, part.Part) == StateOpen && !result.applied[part.Key] {
			value, held := result.values.Value(part.key)
			if !part.key.isOrder() || !held {
				continue
			}
			part.Result = value
		}
		out = append(out, part.Part)
	}
	return out
}
