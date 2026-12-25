package proposal

import (
	"encoding/json"

	"github.com/google/uuid"
)

type references struct {
	entries  map[string]bool
	projects map[uuid.UUID]bool
}

func referencesOf(key Key, raw json.RawMessage) references {
	out := references{entries: map[string]bool{}, projects: map[uuid.UUID]bool{}}
	if raw == nil {
		return out
	}
	value, err := decodeValue(raw)
	if err != nil {
		return out
	}
	add := func(entry any) {
		if id := entryIDOf(entry); id != "" {
			out.entries[id] = true
		}
		if id, ok := projectOf(entry); ok {
			out.projects[id] = true
		}
	}
	switch {
	case key.Kind == KindEntry:
		add(value)
	case key.Kind == KindSection:
		section, ok := value.(map[string]any)
		if !ok {
			return out
		}
		entries, ok := section["entries"].([]any)
		if !ok {
			return out
		}
		for _, entry := range entries {
			add(entry)
		}
	case key.Kind == KindEntryField && key.Field == "projectId":
		if id, ok := parseProject(value); ok {
			out.projects[id] = true
		}
	}
	return out
}

func projectOf(item any) (uuid.UUID, bool) {
	entry, ok := item.(map[string]any)
	if !ok {
		return uuid.Nil, false
	}
	return parseProject(entry["projectId"])
}

func parseProject(value any) (uuid.UUID, bool) {
	text, ok := value.(string)
	if !ok {
		return uuid.Nil, false
	}
	id, err := uuid.Parse(text)
	return id, err == nil
}

type relation struct {
	key           Key
	before, after references
}

func relationOf(key Key, part Part) relation {
	return relation{key: key, before: referencesOf(key, part.Base), after: referencesOf(key, part.Result)}
}

func related(a, b relation) bool {
	return holdsPlace(a.key, b.key) || holdsPlace(b.key, a.key) || a.passesTo(b) || b.passesTo(a) ||
		a.key.Kind == KindPhoto && b.key.Kind == KindPhotoCrop || a.key.Kind == KindPhotoCrop && b.key.Kind == KindPhoto
}

func relatedGroups(relations [][]relation) [][]int {
	root := make([]int, len(relations))
	for i := range relations {
		root[i] = i
		for j := range i {
			if root[j] == root[i] || !anyRelated(relations[i], relations[j]) {
				continue
			}
			from, to := max(root[i], root[j]), min(root[i], root[j])
			for k := range i + 1 {
				if root[k] == from {
					root[k] = to
				}
			}
		}
	}
	var out [][]int
	for i := range relations {
		if root[i] != i {
			continue
		}
		var group []int
		for j := i; j < len(relations); j++ {
			if root[j] == i {
				group = append(group, j)
			}
		}
		out = append(out, group)
	}
	return out
}

func anyRelated(a, b []relation) bool {
	for _, left := range a {
		for _, right := range b {
			if related(left, right) {
				return true
			}
		}
	}
	return false
}

func holdsPlace(order, object Key) bool {
	return order.Kind == KindEntryOrder && object.Kind == KindEntry && order.Section == object.Section ||
		order.Kind == KindStructure && object.Kind == KindSection
}

func (r relation) passesTo(next relation) bool {
	for id := range r.before.entries {
		if next.after.entries[id] {
			return true
		}
	}
	for id := range r.before.projects {
		if next.after.projects[id] {
			return true
		}
	}
	return false
}
