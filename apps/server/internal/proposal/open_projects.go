package proposal

import "github.com/google/uuid"

func OpenProjects(stored Snapshot, changes []Change) (map[uuid.UUID]bool, error) {
	values, err := ReadValues(stored)
	if err != nil {
		return nil, err
	}
	parts, err := currentParts(changes, stored.version())
	if err != nil {
		return nil, err
	}
	out := map[uuid.UUID]bool{}
	for _, part := range parts {
		if values.State(part.key, part.Part) != StateOpen {
			continue
		}
		for id := range referencesOf(part.key, part.Result).projects {
			out[id] = true
		}
	}
	return out, nil
}
