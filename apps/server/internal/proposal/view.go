package proposal

import (
	"github.com/google/uuid"
)

type View struct {
	Snapshot
	Applied map[string]bool
}

func ViewOf(stored Snapshot, changes []Change) (View, error) {
	values, err := ReadValues(stored)
	if err != nil {
		return View{}, err
	}
	return viewOf(values, stored, changes)
}

func viewOf(values *Values, stored Snapshot, changes []Change) (View, error) {
	parts, err := currentParts(changes, stored.version())
	if err != nil {
		return View{}, err
	}
	skip := map[string]bool{}
	for {
		result, applyErr := applyParts(values, parts, skip)
		if applyErr != nil {
			return View{}, applyErr
		}
		if !skipClashes(result, parts, skip) {
			snapshot, snapshotErr := result.values.snapshot()
			if snapshotErr != nil {
				return View{}, snapshotErr
			}
			return View{Snapshot: snapshot, Applied: result.applied}, nil
		}
	}
}

func (v View) sanitizedValues(sanitize Sanitize) (*Values, error) {
	cleaned := v.Snapshot
	cleaned.Doc = sanitize(cleaned.Doc)
	return ReadValues(cleaned)
}

func skipClashes(result built, parts []parsedPart, skip map[string]bool) bool {
	entries, projects := map[string]int{}, map[uuid.UUID]int{}
	for section := range result.values.object("content") {
		for _, item := range result.values.entries(section) {
			entries[entryIDOf(item)]++
			if id, ok := projectOf(item); ok {
				projects[id]++
			}
		}
	}
	found := false
	for _, part := range parts {
		if !result.applied[part.Key] {
			continue
		}
		before, after := referencesOf(part.key, part.Base), referencesOf(part.key, part.Result)
		for id := range after.entries {
			if entries[id] > 1 && !before.entries[id] {
				skip[part.Key], found = true, true
			}
		}
		for id := range after.projects {
			if projects[id] > 1 && !before.projects[id] {
				skip[part.Key], found = true, true
			}
		}
	}
	return found
}
