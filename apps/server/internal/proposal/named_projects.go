package proposal

import "github.com/google/uuid"

func NamedProjects(changes []Change) map[uuid.UUID]bool {
	out := map[uuid.UUID]bool{}
	for _, change := range changes {
		for _, pin := range change.Projects {
			out[pin.ID] = true
		}
		for _, part := range change.Parts {
			key, err := ParseKey(part.Key)
			if err != nil {
				continue
			}
			for id := range referencesOf(key, part.Result).projects {
				out[id] = true
			}
		}
	}
	return out
}
