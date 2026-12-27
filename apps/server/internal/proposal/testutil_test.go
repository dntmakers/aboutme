package proposal

import (
	"encoding/json"
	"fmt"
	"os"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/google/uuid"

	schema "danny.vn/aboutme/packages/schema/gen/go"

	"danny.vn/aboutme/apps/server/internal/project"
)

const (
	workOne    = "018f5b6a-9a3e-7c21-8b1e-0000000000a1"
	workTwo    = "018f5b6a-9a3e-7c21-8b1e-0000000000a2"
	linkedOne  = "018f5b6a-9a3e-7c21-8b1e-0000000000b1"
	plainTwo   = "018f5b6a-9a3e-7c21-8b1e-0000000000b2"
	newEntry   = "018f5b6a-9a3e-7c21-8b1e-0000000000c1"
	otherEntry = "018f5b6a-9a3e-7c21-8b1e-0000000000c2"
	customKey  = "018f5b6a-9a3e-7c21-8b1e-0000000000d1"
	photoKey   = "resumes/018f5b6a-9a3e-7c21-8b1e-000000000010/photo-0123456789abcdef0123456789abcdef.jpg"
)

var (
	libraryOne = uuid.MustParse("018f5b6a-9a3e-7c21-8b1e-0000000000f1")
	libraryTwo = uuid.MustParse("018f5b6a-9a3e-7c21-8b1e-0000000000f2")
	startTime  = time.Date(2026, 12, 25, 9, 0, 0, 0, time.UTC)
)

func baseSnapshot(t *testing.T) Snapshot {
	t.Helper()
	raw, err := os.ReadFile("../../../../packages/schema/fixtures/minimal.json")
	if err != nil {
		t.Fatal(err)
	}
	var doc schema.Resume
	if err = json.Unmarshal(raw, &doc); err != nil {
		t.Fatal(err)
	}
	lng := "en"
	return change(t, Snapshot{Title: "Resume", Lng: &lng, Doc: doc}, func(v *Values) {
		content := v.object("content")
		content["work"] = object(t, `{"sectionType":"work","entries":[
			{"id":"`+workOne+`","jobTitle":"Engineer","employer":"First"},
			{"id":"`+workTwo+`","jobTitle":"Analyst","employer":"Second"}]}`)
		content["project"] = object(t, `{"sectionType":"project","displayName":"Projects","entries":[
			{"id":"`+linkedOne+`","title":"Linked","projectId":"`+libraryOne.String()+`"},
			{"id":"`+plainTwo+`","title":"Plain"}]}`)
		content["skill"] = object(t, `{"sectionType":"skill","entries":[]}`)
		setColumns(v, []string{"work", "project"}, []string{"skill"})
		v.object("personalDetails")["photo"] = object(t, `{"key":"`+photoKey+`","crop":{"x":0,"y":0,"width":1,"height":1}}`)
	})
}

func object(t *testing.T, raw string) map[string]any {
	t.Helper()
	var out map[string]any
	if err := json.Unmarshal([]byte(raw), &out); err != nil {
		t.Fatalf("test object %s: %v", raw, err)
	}
	return out
}

func setColumns(v *Values, main, sidebar []string) {
	v.object("customization", "layout")["sections"] = structureValue(main, sidebar)
}

func change(t *testing.T, from Snapshot, edit func(*Values)) Snapshot {
	t.Helper()
	values, err := ReadValues(from)
	if err != nil {
		t.Fatal(err)
	}
	edit(values)
	out, err := values.snapshot()
	if err != nil {
		t.Fatal(err)
	}
	return out
}

func setField(entry, field string, value any) func(*Values) {
	return func(v *Values) {
		for section := range v.object("content") {
			if found := v.entry(section, entry); found != nil {
				put(found, field, value)
			}
		}
	}
}

func insertEntry(section string, at int, entry map[string]any) func(*Values) {
	return func(v *Values) {
		v.object("content", section)["entries"] = slices.Insert(slices.Clone(v.entries(section)), at, any(entry))
	}
}

func deleteEntry(section, id string) func(*Values) {
	return func(v *Values) {
		v.object("content", section)["entries"] = slices.DeleteFunc(slices.Clone(v.entries(section)), func(item any) bool {
			return entryIDOf(item) == id
		})
	}
}

func reorder(section string, ids ...string) func(*Values) {
	return func(v *Values) {
		entries := slices.Clone(v.entries(section))
		slices.SortStableFunc(entries, func(a, b any) int { return position(ids, entryIDOf(a)) - position(ids, entryIDOf(b)) })
		v.object("content", section)["entries"] = entries
	}
}

func canonicalSnapshot(t *testing.T, snapshot Snapshot) string {
	t.Helper()
	values, err := ReadValues(snapshot)
	if err != nil {
		t.Fatal(err)
	}
	language, _ := values.Value(Key{Kind: KindLanguage})
	raw, err := encode(map[string]any{"title": values.title, "lng": string(language), "doc": values.doc})
	if err != nil {
		t.Fatal(err)
	}
	return string(raw)
}

func rawValue(t *testing.T, value any) json.RawMessage {
	t.Helper()
	raw, err := encode(value)
	if err != nil {
		t.Fatal(err)
	}
	return raw
}

func unchanged(doc schema.Resume) schema.Resume { return doc }

type flow struct {
	t       *testing.T
	stored  Snapshot
	changes []Change
	next    int64
	now     time.Time
	library map[uuid.UUID]project.Project
	ids     int
}

func newFlow(t *testing.T) *flow {
	t.Helper()
	return &flow{t: t, stored: baseSnapshot(t), next: 1, now: startTime, library: map[uuid.UUID]project.Project{
		libraryOne: libraryProject(libraryOne, 1), libraryTwo: libraryProject(libraryTwo, 1),
	}}
}

func libraryProject(id uuid.UUID, revision int64) project.Project {
	return project.Project{
		ID: id, Slug: "library-" + id.String()[35:], Revision: revision, UpdatedAt: startTime,
		Document: project.Document{DefaultLanguage: "en", Text: map[string]project.Text{"en": {Name: fmt.Sprintf("Name <%d>", revision)}}},
	}
}

func (f *flow) revisions() map[uuid.UUID]int64 {
	out := map[uuid.UUID]int64{}
	for id, source := range f.library {
		out[id] = source.Revision
	}
	return out
}

func (f *flow) view() View {
	f.t.Helper()
	view, err := ViewOf(f.stored, f.changes)
	if err != nil {
		f.t.Fatal(err)
	}
	return view
}

func (f *flow) owner(edit func(*Values)) {
	f.t.Helper()
	f.stored = change(f.t, f.stored, edit)
}

func (f *flow) tool(edit func(*Values), refreshed ...string) Merged {
	f.t.Helper()
	f.now = f.now.Add(time.Minute)
	result := change(f.t, f.view().Snapshot, edit)
	merged, err := Merge(MergeInput{
		Stored: f.stored, Result: result, Changes: f.changes, Refreshed: refreshed, Now: f.now,
		Project: func(id uuid.UUID) (project.Project, error) {
			source, ok := f.library[id]
			if !ok {
				return project.Project{}, project.ErrNotFound
			}
			return source, nil
		},
	})
	if err != nil {
		f.t.Fatal(err)
	}
	changes, next, err := number(merged.Changes, f.next, f.now)
	if err != nil {
		f.t.Fatal(err)
	}
	f.changes, f.next = changes, next
	for i := range f.changes {
		if f.changes[i].ID == uuid.Nil {
			f.ids++
			f.changes[i].ID = uuid.MustParse(fmt.Sprintf("018f5b6a-9a3e-7c21-8b1e-%012x", 0xe0000+f.ids))
		}
	}
	f.checkKeys()
	if got, want := canonicalSnapshot(f.t, f.view().Snapshot), canonicalSnapshot(f.t, result); got != want {
		f.t.Fatalf("view after the merge differs from the tool result\n got %s\nwant %s\nparts %s", got, want, f.describe())
	}
	return merged
}

func (f *flow) checkKeys() {
	f.t.Helper()
	keys, sequences := map[string]bool{}, map[int64]bool{}
	for _, item := range f.changes {
		if len(item.Parts) == 0 || sequences[item.Sequence] || item.Sequence >= f.next {
			f.t.Fatalf("change %s has %d parts and sequence %d of %d", item.ID, len(item.Parts), item.Sequence, f.next)
		}
		sequences[item.Sequence] = true
		if !slices.IsSorted(item.Keys()) {
			f.t.Fatalf("keys are not sorted: %v", item.Keys())
		}
		if item.Unreadable {
			continue
		}
		for _, key := range item.Keys() {
			if keys[key] {
				f.t.Fatalf("key %s is in two changes: %s", key, f.describe())
			}
			keys[key] = true
		}
		for _, part := range item.Parts {
			key, err := ParseKey(part.Key)
			if err != nil {
				continue
			}
			for id := range referencesOf(key, part.Result).projects {
				if !slices.ContainsFunc(item.Projects, func(pin Pin) bool { return pin.ID == id }) {
					f.t.Fatalf("%s links project %s without a pin: %s", part.Key, id, f.describe())
				}
			}
		}
	}
}

func (f *flow) evaluate() Evaluation {
	f.t.Helper()
	evaluation, err := Evaluate(f.stored, f.changes, f.revisions(), unchanged)
	if err != nil {
		f.t.Fatal(err)
	}
	return evaluation
}

func (f *flow) accept(index int) {
	f.t.Helper()
	item := f.evaluate().Decidable[index]
	parts := PartsOf([]Decidable{item})
	next, err := Apply(f.stored, parts)
	if err != nil {
		f.t.Fatal(err)
	}
	done, err := AllDone(next, parts)
	if err != nil || !done {
		f.t.Fatalf("accepting %v did not store every part: %v", item.Keys(), err)
	}
	f.stored = next
	f.changes = slices.DeleteFunc(slices.Clone(f.changes), func(change Change) bool { return slices.Contains(item.Members, change.ID) })
}

func (f *flow) describe() string {
	var out strings.Builder
	for _, item := range f.changes {
		fmt.Fprintf(&out, "\n%d %v:", item.Sequence, item.CreatedAt.Format("15:04"))
		for _, part := range item.Parts {
			fmt.Fprintf(&out, " [%s %s -> %s]", part.Key, part.Base, part.Result)
		}
	}
	return out.String()
}

func (f *flow) wantKeys(want ...[]string) {
	f.t.Helper()
	got := make([][]string, len(f.changes))
	for i, item := range f.changes {
		got[i] = item.Keys()
	}
	if fmt.Sprint(got) != fmt.Sprint(want) {
		f.t.Fatalf("changes hold %v, want %v", got, want)
	}
}

func (f *flow) wantStale(want ...bool) {
	f.t.Helper()
	evaluation := f.evaluate()
	got := make([]bool, len(evaluation.Changes))
	for i, state := range evaluation.Changes {
		got[i] = state.Stale
	}
	if fmt.Sprint(got) != fmt.Sprint(want) {
		f.t.Fatalf("stale = %v, want %v: %s", got, want, f.describe())
	}
}
