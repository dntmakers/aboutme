package proposal

import (
	"cmp"
	"slices"

	"github.com/google/uuid"
)

type View struct {
	Snapshot
	Applied map[string]bool
	Broken  []bool
}

func ViewOf(stored Snapshot, changes []Change) (View, error) {
	values, err := ReadValues(stored)
	if err != nil {
		return View{}, err
	}
	return viewOf(values, stored, changes)
}

func viewOf(values *Values, stored Snapshot, changes []Change) (View, error) {
	s := sifter{values: values, parts: make([][]parsedPart, len(changes)), broken: make([]bool, len(changes))}
	var usable []int
	for i, change := range changes {
		if change.SchemaVersion != stored.version() {
			continue
		}
		parsed, err := parseParts(change.Parts)
		if err != nil || change.Unreadable {
			s.broken[i] = true
			continue
		}
		s.parts[i] = parsed
		usable = append(usable, i)
	}
	view, err := buildView(values, nil)
	if err != nil {
		return View{}, err
	}
	_, view = s.sift(nil, usable, view)
	view.Broken = s.broken
	return view, nil
}

type sifter struct {
	values *Values
	parts  [][]parsedPart
	broken []bool
}

func (s sifter) sift(kept, candidates []int, current View) ([]int, View) {
	if len(candidates) == 0 {
		return kept, current
	}
	all := slices.Concat(kept, candidates)
	var parts []parsedPart
	for _, index := range all {
		parts = append(parts, s.parts[index]...)
	}
	if view, err := buildView(s.values, parts); err == nil {
		return all, view
	}
	if len(candidates) == 1 {
		s.broken[candidates[0]] = true
		return kept, current
	}
	half := len(candidates) / 2
	kept, current = s.sift(kept, candidates[:half], current)
	return s.sift(kept, candidates[half:], current)
}

func buildView(values *Values, parts []parsedPart) (View, error) {
	slices.SortFunc(parts, func(a, b parsedPart) int { return cmp.Compare(a.Key, b.Key) })
	skip := map[string]bool{}
	for {
		result, err := applyParts(values, parts, skip)
		if err != nil {
			return View{}, err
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
