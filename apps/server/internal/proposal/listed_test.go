package proposal

import (
	"maps"
	"math/rand/v2"
	"slices"
	"testing"

	"github.com/google/uuid"
)

func TestGeneratedJoinsAreDecidedAsListed(t *testing.T) {
	t.Parallel()
	joins, hidden := 0, 0
	for seed := range uint64(200) {
		random := rand.New(rand.NewPCG(seed, 3))
		assistant := newRandomEditor(random, "a")
		f := newFlow(t)
		start, listed := f.stored, map[Decision][]uuid.UUID{}
		for range 12 {
			switch random.IntN(5) {
			case 0:
				f.owner(assistant.retitle)
			case 1:
				f.stored = start
			default:
				f.tool(assistant.replace)
			}
			for _, item := range f.checkListed(listed) {
				if len(item.Members) < 2 {
					continue
				}
				joins++
				oldest := slices.IndexFunc(f.changes, func(change Change) bool { return change.ID == item.Members[0] })
				if f.changes[oldest].Sequence == item.Sequence {
					hidden++
				}
			}
		}
	}
	if joins == 0 || hidden == 0 {
		t.Fatalf("the histories hold %d joins, %d of them with the oldest member touched last", joins, hidden)
	}
}

func (r *randomEditor) retitle(v *Values) {
	if entries := v.entries("project"); len(entries) > 0 {
		setField(entryIDOf(entries[r.random.IntN(len(entries))]), "title", "Edited")(v)
	}
}

func (r *randomEditor) replace(v *Values) {
	entries := v.entries("project")
	headline := func() { put(v.object("personalDetails"), "headline", r.freshID()) }
	switch r.random.IntN(3) {
	case 0:
		if len(entries) > 0 {
			deleteEntry("project", entryIDOf(entries[r.random.IntN(len(entries))]))(v)
		}
		headline()
	case 1:
		entry := map[string]any{"id": r.freshID()}
		if _, linked := r.projectEntries(v); linked[libraryTwo.String()] == "" {
			entry["projectId"] = libraryTwo.String()
		}
		insertEntry("project", len(entries), entry)(v)
	default:
		headline()
	}
}

func (f *flow) checkListed(listed map[Decision][]uuid.UUID) []Decidable {
	f.t.Helper()
	items := f.evaluate().Decidable
	check := func(event string) {
		f.t.Helper()
		now := f.evaluate().Decidable
		for decision, members := range listed {
			if selected, err := Select(now, []Decision{decision}); err == nil && !slices.Equal(selected[0].Members, members) {
				f.t.Fatalf("after %s the decision on %v selects %v: %s", event, members, selected[0].Members, f.describe())
			}
		}
		for _, item := range items {
			selected, err := Select(now, []Decision{{ID: item.ID, Sequence: item.Sequence}})
			if err == nil && !selected[0].State.Stale && string(rawValue(f.t, selected[0].Parts)) != string(rawValue(f.t, item.Parts)) {
				f.t.Fatalf("after %s the decision on %v selects %v: %s", event, item.Parts, selected[0].Parts, f.describe())
			}
		}
	}
	check("an edit")
	for _, item := range items {
		listed[Decision{ID: item.ID, Sequence: item.Sequence}] = item.Members
	}
	library, changes := f.library, f.changes
	for id, source := range library {
		f.library = maps.Clone(library)
		f.library[id] = libraryProject(id, source.Revision+1)
		check("a library save")
	}
	f.library = library
	for i := range changes {
		f.changes = slices.Delete(slices.Clone(changes), i, i+1)
		check("another decision")
	}
	f.changes = changes
	return items
}
