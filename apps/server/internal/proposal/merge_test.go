package proposal

import (
	"errors"
	"slices"
	"testing"
	"time"

	"github.com/google/uuid"

	"danny.vn/aboutme/apps/server/internal/project"
)

func TestMergeOneCallIsOneChange(t *testing.T) {
	t.Parallel()
	f := newFlow(t)
	merged := f.tool(func(v *Values) {
		setField(workOne, "jobTitle", "Lead")(v)
		setField(workOne, "city", "Hanoi")(v)
	})
	f.wantKeys([]string{"entry:work:" + workOne + ":city", "entry:work:" + workOne + ":jobTitle"})
	if len(merged.Written) != 2 || f.changes[0].Sequence != 1 || f.next != 2 || !f.changes[0].UpdatedAt.Equal(f.now) {
		t.Fatalf("written %v, change %+v", merged.Written, f.changes[0])
	}
	f.tool(setField(workTwo, "city", "Hue"))
	f.wantKeys(f.changes[0].Keys(), []string{"entry:work:" + workTwo + ":city"})
	f.wantStale(false, false)
}

func TestMergeRepeatTouchesNothing(t *testing.T) {
	t.Parallel()
	f := newFlow(t)
	f.tool(setField(workOne, "jobTitle", "Lead"))
	merged := f.tool(setField(workOne, "jobTitle", "Lead"))
	if merged.Changed() || f.changes[0].Sequence != 1 || f.next != 2 {
		t.Fatalf("a repeated write gave out a number: %+v", f.changes[0])
	}
	empty := newFlow(t)
	if merged = empty.tool(func(*Values) {}); merged.Changed() || len(empty.changes) != 0 {
		t.Fatal("a write without a difference opened a change")
	}
}

func TestMergeNamesKeysOfUnchangedWrites(t *testing.T) {
	t.Parallel()
	f := newFlow(t)
	f.tool(setField(workOne, "jobTitle", "Lead"))
	key := Key{Kind: KindEntryField, Section: "work", Entry: workOne, Field: "jobTitle"}
	merged, err := Merge(MergeInput{
		Stored: f.stored, Result: f.view().Snapshot, Changes: f.changes, Now: f.now,
		Named: []Key{key, {Kind: KindTitle}},
	})
	if err != nil || merged.Changed() || !slices.Equal(merged.Written, []Key{key}) {
		t.Fatalf("written = %v, changed = %t, error = %v", merged.Written, merged.Changed(), err)
	}
}

func TestMergeKeepsBaseAndTakesNewResult(t *testing.T) {
	t.Parallel()
	f := newFlow(t)
	f.tool(func(v *Values) {
		setField(workOne, "jobTitle", "Lead")(v)
		setField(workOne, "city", "Hanoi")(v)
	})
	first := f.changes[0]
	f.tool(setField(workOne, "jobTitle", "Chief"))
	f.wantKeys(first.Keys())
	got := f.changes[0]
	if got.ID != first.ID || !got.CreatedAt.Equal(first.CreatedAt) || got.Sequence != 2 || !got.UpdatedAt.Equal(f.now) {
		t.Fatalf("updated change = %+v, first = %+v", got, first)
	}
	if string(got.Parts[1].Base) != `"Engineer"` || string(got.Parts[1].Result) != `"Chief"` {
		t.Fatalf("part = %s -> %s", got.Parts[1].Base, got.Parts[1].Result)
	}
}

func TestMergeRevertDropsThePart(t *testing.T) {
	t.Parallel()
	f := newFlow(t)
	f.tool(func(v *Values) {
		setField(workOne, "jobTitle", "Lead")(v)
		setField(workOne, "city", "Hanoi")(v)
	})
	f.tool(setField(workOne, "jobTitle", "Engineer"))
	f.wantKeys([]string{"entry:work:" + workOne + ":city"})
	if f.changes[0].Sequence != 2 {
		t.Fatalf("a lost part kept sequence %d", f.changes[0].Sequence)
	}
	id := f.changes[0].ID
	merged := f.tool(setField(workOne, "city", nil))
	if len(f.changes) != 0 || !merged.Changed() || !slices.Equal(merged.Removed, []uuid.UUID{id}) {
		t.Fatalf("a full revert left %s, removed %v", f.describe(), merged.Removed)
	}
}

func TestMergeJoinsChangesOneCallWrites(t *testing.T) {
	t.Parallel()
	f := newFlow(t)
	f.tool(setField(workOne, "city", "Hanoi"))
	f.tool(setField(workTwo, "city", "Hue"))
	f.tool(func(v *Values) { v.title = "Third" })
	oldest, second := f.changes[0], f.changes[1]
	merged := f.tool(func(v *Values) {
		setField(workOne, "city", "Vinh")(v)
		setField(workTwo, "city", "Da Nang")(v)
	})
	f.wantKeys([]string{"entry:work:" + workOne + ":city", "entry:work:" + workTwo + ":city"}, []string{"metadata:title"})
	if f.changes[0].ID != oldest.ID || !f.changes[0].CreatedAt.Equal(oldest.CreatedAt) || !slices.Equal(merged.Removed, []uuid.UUID{second.ID}) {
		t.Fatalf("merged change %+v, removed %v", f.changes[0], merged.Removed)
	}
	if f.changes[0].Sequence != 4 || f.changes[1].Sequence != 3 {
		t.Fatalf("sequences = %d, %d, want 4, 3", f.changes[0].Sequence, f.changes[1].Sequence)
	}
}

func TestMergeEditsAProposedInsertion(t *testing.T) {
	t.Parallel()
	f := newFlow(t)
	f.tool(insertEntry("work", 0, map[string]any{"id": newEntry, "jobTitle": "Intern"}))
	want := []string{"entry:work:" + newEntry, "section:work:entryOrder"}
	f.wantKeys(want)
	f.tool(setField(newEntry, "jobTitle", "Trainee"))
	f.wantKeys(want)
	f.tool(insertEntry("work", 3, map[string]any{"id": otherEntry}))
	f.wantKeys([]string{"entry:work:" + newEntry, "entry:work:" + otherEntry, "section:work:entryOrder"})
	f.tool(deleteEntry("work", newEntry))
	f.wantKeys([]string{"entry:work:" + otherEntry, "section:work:entryOrder"})
	f.tool(deleteEntry("work", otherEntry))
	if len(f.changes) != 0 {
		t.Fatalf("deleting every insertion left %s", f.describe())
	}
}

func TestMergeEditsAProposedSection(t *testing.T) {
	t.Parallel()
	f := newFlow(t)
	f.tool(func(v *Values) {
		v.object("content")["language"] = object(t, `{"sectionType":"language","entries":[]}`)
		setColumns(v, []string{"work", "project"}, []string{"language", "skill"})
	})
	want := []string{"section:language", "structure"}
	f.wantKeys(want)
	f.tool(insertEntry("language", 0, map[string]any{"id": newEntry, "name": "Vietnamese"}))
	f.wantKeys(want)
	f.owner(func(v *Values) { setColumns(v, []string{"project", "work"}, []string{"skill"}) })
	f.wantStale(true)
	if got := mustValues(t, f.view().Snapshot).column("sidebar"); !slices.Equal(got, []string{"skill", "language"}) {
		t.Fatalf("an inserted section lost the column its structure names: %v", got)
	}
	f.tool(func(*Values) {})
	f.wantKeys(want)
	f.wantStale(false)
}

func TestMergeOwnerEdits(t *testing.T) {
	t.Parallel()
	f := newFlow(t)
	f.tool(func(v *Values) {
		setField(workOne, "jobTitle", "Lead")(v)
		setField(workOne, "city", "Hanoi")(v)
	})
	f.owner(setField(workTwo, "jobTitle", "Senior analyst"))
	f.wantStale(false)
	f.owner(setField(workOne, "jobTitle", "Staff engineer"))
	f.wantStale(true)
	values := mustValues(t, f.view().Snapshot)
	if got := values.entry("work", workOne); got["jobTitle"] != "Staff engineer" || got["city"] != "Hanoi" {
		t.Fatalf("view = %v, want the owner's title and the open city", got)
	}
	stale := f.changes[0]
	f.tool(setField(workOne, "jobTitle", "Principal engineer"))
	f.wantKeys([]string{"entry:work:" + workOne + ":city"}, []string{"entry:work:" + workOne + ":jobTitle"})
	if f.changes[0].ID != stale.ID || string(f.changes[1].Parts[0].Base) != `"Staff engineer"` {
		t.Fatalf("changes = %s", f.describe())
	}
	f.wantStale(false, false)
	f.owner(setField(workOne, "city", "Hanoi"))
	if state := f.evaluate().Changes[0]; state.Stale || state.Parts[0] != StateDone {
		t.Fatalf("a part the owner already wrote = %+v, want done", state)
	}
}

func TestMergeRefreshesOrderInPlace(t *testing.T) {
	t.Parallel()
	f := newFlow(t)
	f.tool(insertEntry("work", 0, map[string]any{"id": newEntry}))
	change := f.changes[0]
	f.owner(reorder("work", workTwo, workOne))
	f.wantStale(true)
	if got := mustValues(t, f.view().Snapshot).entryIDs("work"); !slices.Equal(got, []string{workTwo, workOne, newEntry}) {
		t.Fatalf("view order = %v", got)
	}
	f.tool(func(*Values) {})
	f.wantStale(false)
	f.wantKeys([]string{"entry:work:" + newEntry, "section:work:entryOrder"})
	if f.changes[0].ID != change.ID || f.changes[0].Sequence != 2 {
		t.Fatalf("refreshed change = %+v", f.changes[0])
	}
	f.accept(0)
	if got := mustValues(t, f.stored).entryIDs("work"); !slices.Equal(got, []string{workTwo, workOne, newEntry}) {
		t.Fatalf("accepted order = %v", got)
	}
}

func TestMergeDeleteAfterEdit(t *testing.T) {
	t.Parallel()
	f := newFlow(t)
	f.tool(setField(workOne, "city", "Hanoi"))
	f.tool(deleteEntry("work", workOne))
	f.wantKeys([]string{"entry:work:" + workOne, "section:work:entryOrder"})
	if part := f.changes[0].Parts[0]; part.Result != nil || part.Base == nil {
		t.Fatalf("a deletion holds %s -> %s", part.Base, part.Result)
	}
}

func TestMergeDeletedEntryMovesWhenTheOwnerEditsIt(t *testing.T) {
	t.Parallel()
	f := newFlow(t)
	f.tool(deleteEntry("work", workOne))
	f.owner(setField(workOne, "city", "Hanoi"))
	f.wantStale(true)
	if got := mustValues(t, f.view().Snapshot).entryIDs("work"); !slices.Equal(got, []string{workOne, workTwo}) {
		t.Fatalf("view dropped an entry the owner edited: %v", got)
	}
	f.tool(deleteEntry("work", workOne))
	f.wantStale(false)
}

func TestMergeReordersBesideAStaleDeletion(t *testing.T) {
	t.Parallel()
	f := newFlow(t)
	f.tool(deleteEntry("work", workOne))
	f.owner(setField(workOne, "city", "Hanoi"))
	f.tool(reorder("work", workTwo, workOne))
	f.wantKeys([]string{"entry:work:" + workOne}, []string{"section:work:entryOrder"})
	f.wantStale(true, false)
	if merged := f.tool(reorder("work", workTwo, workOne)); merged.Changed() {
		t.Fatalf("a repeated reorder touched a change: %s", f.describe())
	}
}

func TestMergeMovesASectionBesideAStaleInsertion(t *testing.T) {
	t.Parallel()
	f := newFlow(t)
	f.tool(func(v *Values) {
		v.object("content")["language"] = object(t, `{"sectionType":"language","entries":[]}`)
		setColumns(v, []string{"work", "project", "language"}, []string{"skill"})
	})
	f.owner(func(v *Values) {
		v.object("content")["language"] = object(t, `{"sectionType":"language","displayName":"Languages","entries":[]}`)
		setColumns(v, []string{"work", "project", "language"}, []string{"skill"})
	})
	f.tool(func(v *Values) { setColumns(v, []string{"language", "work", "project"}, []string{"skill"}) })
	f.wantKeys([]string{"section:language"}, []string{"structure"})
	f.wantStale(true, false)
}

func TestMergeMovesEntryBetweenSections(t *testing.T) {
	t.Parallel()
	f := newFlow(t)
	f.owner(func(v *Values) {
		v.object("content")[customKey] = object(t, `{"sectionType":"project","entries":[]}`)
		setColumns(v, []string{"work", "project", customKey}, []string{"skill"})
	})
	f.tool(deleteEntry("project", plainTwo))
	f.tool(insertEntry(customKey, 0, map[string]any{"id": plainTwo, "title": "Plain"}))
	f.wantKeys([]string{
		"entry:" + customKey + ":" + plainTwo, "entry:project:" + plainTwo,
		"section:" + customKey + ":entryOrder", "section:project:entryOrder",
	})
	f.owner(setField(plainTwo, "title", "Edited"))
	view := mustValues(t, f.view().Snapshot)
	if view.entry(customKey, plainTwo) != nil || view.entry("project", plainTwo)["title"] != "Edited" {
		t.Fatal("the view holds one entry in two sections, or not where the owner has it")
	}
	f.wantStale(true)
	f.tool(setField(workOne, "city", "Hanoi"))
	if len(f.changes) != 2 {
		t.Fatalf("an unrelated write joined a stale move: %s", f.describe())
	}
}

func TestMergeUnlinkAndLinkAreOneChange(t *testing.T) {
	t.Parallel()
	f := newFlow(t)
	f.tool(setField(linkedOne, "projectId", nil))
	f.tool(setField(plainTwo, "projectId", libraryOne.String()))
	f.wantKeys([]string{"entry:project:" + linkedOne + ":projectId", "entry:project:" + plainTwo + ":projectId"})
	if pins := f.changes[0].Projects; len(pins) != 1 || pins[0].ID != libraryOne || pins[0].Revision != 1 {
		t.Fatalf("pins = %+v", pins)
	}
	f.tool(setField(plainTwo, "projectId", libraryTwo.String()))
	f.wantKeys([]string{"entry:project:" + linkedOne + ":projectId", "entry:project:" + plainTwo + ":projectId"})
	if pins := f.changes[0].Projects; len(pins) != 1 || pins[0].ID != libraryTwo {
		t.Fatalf("a new link kept the old pin: %+v", pins)
	}
}

func TestViewLeavesOutASecondEntryForOneProject(t *testing.T) {
	t.Parallel()
	f := newFlow(t)
	f.tool(setField(plainTwo, "projectId", libraryTwo.String()))
	f.owner(setField(linkedOne, "projectId", libraryTwo.String()))
	f.wantStale(false)
	view := f.view()
	if entry := mustValues(t, view.Snapshot).entry("project", plainTwo); entry["projectId"] != nil || view.Applied["entry:project:"+plainTwo+":projectId"] {
		t.Fatalf("view links one project twice: %v", entry)
	}
}

func TestMergePins(t *testing.T) {
	t.Parallel()
	f := newFlow(t)
	f.tool(setField(linkedOne, "title", "Renamed"))
	if pins := f.changes[0].Projects; len(pins) != 1 || pins[0].Revision != 1 || pins[0].Document.Text["en"].Name != "Name <1>" {
		t.Fatalf("pins = %+v", pins)
	}
	f.library[libraryOne] = libraryProject(libraryOne, 2)
	f.wantStale(true)
	if state := f.evaluate().Changes[0]; state.Pins[0] != PinChanged || state.Parts[0] != StateOpen {
		t.Fatalf("state = %+v", state)
	}
	if merged := f.tool(func(*Values) {}); merged.Changed() {
		t.Fatal("an unrelated repeat moved a pin")
	}
	merged := f.tool(func(*Values) {}, linkedOne)
	if !merged.Changed() || f.changes[0].Projects[0].Revision != 2 || f.changes[0].Sequence != 2 {
		t.Fatalf("refresh left %+v", f.changes[0])
	}
	f.wantStale(false)
	delete(f.library, libraryOne)
	if state := f.evaluate().Changes[0]; !state.Stale || state.Pins[0] != PinMissing {
		t.Fatalf("state without the project = %+v", state)
	}
	f.tool(func(v *Values) {
		setField(linkedOne, "projectId", nil)(v)
	})
	if pins := f.changes[0].Projects; len(pins) != 0 {
		t.Fatalf("an unlinked entry kept its pin: %+v", pins)
	}
	_, err := Merge(MergeInput{
		Stored: f.stored, Changes: f.changes, Now: f.now,
		Result:  change(t, f.view().Snapshot, setField(plainTwo, "projectId", libraryOne.String())),
		Project: func(uuid.UUID) (project.Project, error) { return project.Project{}, project.ErrNotFound },
	})
	if !errors.Is(err, project.ErrNotFound) {
		t.Fatalf("a missing project gave %v", err)
	}
}

func TestMergeLeavesOlderDocumentVersionsAlone(t *testing.T) {
	t.Parallel()
	f := newFlow(t)
	f.tool(insertEntry("work", 0, map[string]any{"id": newEntry}))
	f.changes[0].SchemaVersion--
	f.wantStale(true)
	if got := mustValues(t, f.view().Snapshot).entry("work", newEntry); got != nil {
		t.Fatal("the view applied an older document version")
	}
	old := f.changes[0]
	f.tool(insertEntry("work", 2, map[string]any{"id": otherEntry}))
	if len(f.changes) != 2 || f.changes[0].SchemaVersion != old.SchemaVersion || !slices.Equal(f.changes[0].Keys(), []string{"entry:work:" + newEntry}) {
		t.Fatalf("changes = %s", f.describe())
	}
	f.wantStale(true, false)
	result := f.view().Snapshot
	result.Doc.SchemaVersion--
	if _, err := Merge(MergeInput{Stored: f.stored, Result: result, Now: f.now}); !errors.Is(err, ErrDocumentVersion) {
		t.Fatalf("a result at another version gave %v", err)
	}
}

func TestMergeNeverStartsAProposalOnPhotoReplacement(t *testing.T) {
	t.Parallel()
	f := newFlow(t)
	result := change(t, f.stored, func(v *Values) { v.object("personalDetails", "photo")["key"] = "other.jpg" })
	if _, err := Merge(MergeInput{Stored: f.stored, Result: result, Now: f.now}); !errors.Is(err, ErrPhotoReplaced) {
		t.Fatalf("error = %v", err)
	}
	f.tool(func(v *Values) { v.object("personalDetails", "photo")["crop"].(map[string]any)["width"] = 0.5 })
	f.tool(func(v *Values) { delete(v.object("personalDetails"), "photo") })
	f.wantKeys([]string{"photo:object"})
	f.owner(func(v *Values) { v.object("personalDetails", "photo")["key"] = "replaced.jpg" })
	f.wantStale(true)
}

func TestNumberFollowsCreationOrder(t *testing.T) {
	t.Parallel()
	later := startTime.Add(time.Hour)
	changes, next, err := number([]MergedChange{
		{Change: Change{Sequence: 3}, Touched: true}, {Change: Change{Sequence: 5}}, {Change: Change{}, Touched: true},
	}, 9, later)
	if err != nil || next != 11 || changes[0].Sequence != 9 || changes[1].Sequence != 5 || changes[2].Sequence != 10 {
		t.Fatalf("changes = %+v, next = %d, error = %v", changes, next, err)
	}
	if !changes[0].UpdatedAt.Equal(later) || !changes[1].UpdatedAt.IsZero() {
		t.Fatal("only touched changes take a new time")
	}
	if _, _, err = number([]MergedChange{{Touched: true}}, 1<<63-1, later); !errors.Is(err, ErrLimit) {
		t.Fatalf("an exhausted sequence gave %v", err)
	}
}
