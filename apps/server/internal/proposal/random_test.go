package proposal

import (
	"fmt"
	"maps"
	"math/rand/v2"
	"slices"
	"testing"

	"github.com/google/uuid"
)

type randomEditor struct {
	random *rand.Rand
	prefix string
	ids    int
}

func newRandomEditor(random *rand.Rand, prefix string) *randomEditor {
	return &randomEditor{random: random, prefix: prefix}
}

func (r *randomEditor) edits(count int) func(*Values) {
	return func(v *Values) {
		for range count {
			r.edit(v)
		}
	}
}

func (r *randomEditor) freshID() string {
	r.ids++
	return fmt.Sprintf("018f5b6a-9a3e-7c21-8b1%s-%012x", r.prefix, r.ids)
}

func (r *randomEditor) edit(v *Values) {
	sections := slices.Sorted(maps.Keys(v.object("content")))
	section := ""
	if len(sections) > 0 {
		section = sections[r.random.IntN(len(sections))]
	}
	entries := v.entries(section)
	var id string
	if len(entries) > 0 {
		id = entryIDOf(entries[r.random.IntN(len(entries))])
	}
	switch r.random.IntN(15) {
	case 0, 1, 2:
		if id != "" {
			setField(id, r.textField(v, section), r.word())(v)
		}
	case 3, 4:
		if section != "" {
			insertEntry(section, r.random.IntN(len(entries)+1), map[string]any{"id": r.freshID(), r.textField(v, section): r.word()})(v)
		}
	case 5:
		if id != "" {
			deleteEntry(section, id)(v)
		}
	case 6:
		order := v.entryIDs(section)
		r.random.Shuffle(len(order), func(a, b int) { order[a], order[b] = order[b], order[a] })
		if section != "" {
			reorder(section, order...)(v)
		}
	case 7:
		r.moveSection(v, sections)
	case 8:
		r.toggleSection(v)
	case 9:
		r.toggleLink(v)
	case 10:
		r.moveEntry(v)
	case 11:
		r.style(v)
	case 12:
		v.title = r.word()
		put(v.object("personalDetails"), "headline", r.word())
	case 13:
		r.photo(v)
	default:
		if section != "" {
			put(v.object("content", section), "displayName", r.word())
		}
	}
}

func (r *randomEditor) photo(v *Values) {
	if r.random.IntN(3) == 0 {
		put(v.object("personalDetails"), "photo", nil)
		return
	}
	put(v.object("personalDetails", "photo"), "crop", map[string]any{"x": 0, "y": 0, "width": []any{0.5, 1}[r.random.IntN(2)], "height": 1})
}

func (r *randomEditor) word() string {
	return []string{"alpha", "beta <i>", "gamma & delta", ""}[r.random.IntN(4)]
}

func (r *randomEditor) textField(v *Values, section string) string {
	return map[string]string{
		"work": "jobTitle", "skill": "name", "project": "title", "language": "name", "custom": "title",
	}[string(v.sectionType(section))]
}

func (r *randomEditor) moveSection(v *Values, sections []string) {
	if len(sections) == 0 {
		return
	}
	moved := sections[r.random.IntN(len(sections))]
	without := func(column []string) []string {
		return slices.DeleteFunc(column, func(key string) bool { return key == moved })
	}
	main, sidebar := without(v.column("main")), without(v.column("sidebar"))
	if r.random.IntN(2) == 0 {
		main = slices.Insert(main, r.random.IntN(len(main)+1), moved)
	} else {
		sidebar = slices.Insert(sidebar, r.random.IntN(len(sidebar)+1), moved)
	}
	setColumns(v, main, sidebar)
}

func (r *randomEditor) toggleSection(v *Values) {
	key := []string{"language", customKey, "skill"}[r.random.IntN(3)]
	content := v.object("content")
	remove := func(column []string) []string {
		return slices.DeleteFunc(column, func(other string) bool { return other == key })
	}
	main, sidebar := v.column("main"), v.column("sidebar")
	if _, ok := content[key]; ok {
		delete(content, key)
		setColumns(v, remove(main), remove(sidebar))
		return
	}
	kind := key
	if key == customKey {
		kind = "project"
	}
	content[key] = map[string]any{"sectionType": kind, "entries": []any{map[string]any{"id": r.freshID()}}}
	setColumns(v, slices.Insert(main, r.random.IntN(len(main)+1), key), sidebar)
}

func (r *randomEditor) projectEntries(v *Values) (free []string, linked map[string]string) {
	linked = map[string]string{}
	for _, section := range slices.Sorted(maps.Keys(v.object("content"))) {
		if v.sectionType(section) != "project" {
			continue
		}
		for _, item := range v.entries(section) {
			if id, ok := projectOf(item); ok {
				linked[id.String()] = entryIDOf(item)
			} else {
				free = append(free, entryIDOf(item))
			}
		}
	}
	return free, linked
}

func (r *randomEditor) toggleLink(v *Values) {
	free, linked := r.projectEntries(v)
	id := []uuid.UUID{libraryOne, libraryTwo}[r.random.IntN(2)].String()
	if holder, ok := linked[id]; ok {
		setField(holder, "projectId", nil)(v)
	}
	if len(free) > 0 && r.random.IntN(3) > 0 {
		setField(free[r.random.IntN(len(free))], "projectId", id)(v)
	}
}

func (r *randomEditor) moveEntry(v *Values) {
	if v.object("content", customKey) == nil || v.object("content", "project") == nil {
		return
	}
	from, to := "project", customKey
	if r.random.IntN(2) == 0 {
		from, to = to, from
	}
	entries := v.entries(from)
	if len(entries) == 0 {
		return
	}
	moved, ok := entries[r.random.IntN(len(entries))].(map[string]any)
	if !ok {
		return
	}
	deleteEntry(from, entryIDOf(moved))(v)
	insertEntry(to, r.random.IntN(len(v.entries(to))+1), moved)(v)
}

func (r *randomEditor) style(v *Values) {
	customization := v.object("customization")
	switch r.random.IntN(3) {
	case 0:
		put(v.object("customization", "colors"), "accent", []any{nil, "#111111", "#222222"}[r.random.IntN(3)])
	case 1:
		put(customization, "header", nil)
	default:
		customization["header"] = map[string]any{
			"align": []string{"left", "center"}[r.random.IntN(2)], "detailsLayout": "inline", "iconStyle": "none",
		}
	}
}

func TestGeneratedProposalsKeepTheirRules(t *testing.T) {
	t.Parallel()
	for seed := range uint64(400) {
		t.Run(fmt.Sprint(seed), func(t *testing.T) {
			random := rand.New(rand.NewPCG(seed, 2))
			assistant, owner := newRandomEditor(random, "a"), newRandomEditor(random, "b")
			f := newFlow(t)
			checkpoints := []Snapshot{f.stored}
			for range 12 {
				switch random.IntN(5) {
				case 0:
					f.owner(owner.edits(1 + random.IntN(2)))
				case 1:
					f.stored = checkpoints[random.IntN(len(checkpoints))]
				case 2:
					acceptOne(f, random)
				default:
					f.tool(assistant.edits(1 + random.IntN(3)))
					if again := f.tool(func(*Values) {}); again.Changed() {
						t.Fatalf("a repeated write touched a change: %s", f.describe())
					}
				}
				checkpoints = append(checkpoints, f.stored)
				f.checkDecidable()
			}
		})
	}
}

func (f *flow) checkDecidable() {
	f.t.Helper()
	members := map[uuid.UUID]bool{}
	var open []Decidable
	for _, item := range f.evaluate().Decidable {
		for _, id := range item.Members {
			if members[id] {
				f.t.Fatalf("change %s is decided twice: %s", id, f.describe())
			}
			members[id] = true
		}
		if !item.State.Stale {
			open = append(open, item)
		}
	}
	if len(members) != len(f.changes) {
		f.t.Fatalf("%d of %d changes can be decided", len(members), len(f.changes))
	}
	for _, group := range append([][]Decidable{open}, singles(open)...) {
		parts := PartsOf(group)
		next, err := Apply(f.stored, parts)
		if err != nil {
			f.t.Fatal(err)
		}
		if done, doneErr := AllDone(next, parts); !hasClash(f.t, next) && (doneErr != nil || !done) {
			f.t.Fatalf("accepting %v together does not store every part (%v): %s", parts, doneErr, f.describe())
		}
	}
}

func singles(items []Decidable) [][]Decidable {
	out := make([][]Decidable, len(items))
	for i, item := range items {
		out[i] = []Decidable{item}
	}
	return out
}

func acceptOne(f *flow, random *rand.Rand) {
	f.t.Helper()
	items := f.evaluate().Decidable
	for _, index := range random.Perm(len(items)) {
		if items[index].State.Stale {
			continue
		}
		next, err := Apply(f.stored, items[index].Parts)
		if err != nil {
			f.t.Fatal(err)
		}
		if hasClash(f.t, next) {
			continue
		}
		pending := map[uuid.UUID]bool{}
		for _, item := range items {
			for _, id := range item.Members {
				pending[id] = !item.State.Stale
			}
		}
		before := f.describe()
		f.accept(index)
		after := f.evaluate()
		for i, change := range f.changes {
			if pending[change.ID] && after.Changes[i].Stale {
				f.t.Fatalf("accepting one change made %v stale: %s", change.Keys(), before)
			}
		}
		return
	}
}

func mustValues(t *testing.T, snapshot Snapshot) *Values {
	t.Helper()
	values, err := ReadValues(snapshot)
	if err != nil {
		t.Fatal(err)
	}
	return values
}

func hasClash(t *testing.T, snapshot Snapshot) bool {
	t.Helper()
	values := mustValues(t, snapshot)
	seen := map[string]bool{}
	for section := range values.object("content") {
		for _, item := range values.entries(section) {
			names := []string{entryIDOf(item)}
			if id, ok := projectOf(item); ok {
				names = append(names, id.String())
			}
			for _, name := range names {
				if seen[name] {
					return true
				}
				seen[name] = true
			}
		}
	}
	return false
}
