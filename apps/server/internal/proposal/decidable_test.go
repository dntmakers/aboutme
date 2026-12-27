package proposal

import (
	"errors"
	"fmt"
	"slices"
	"testing"

	"github.com/google/uuid"
)

func (f *flow) wantDecidable(want ...[]string) Evaluation {
	f.t.Helper()
	evaluation := f.evaluate()
	got := make([][]string, len(evaluation.Decidable))
	for i, item := range evaluation.Decidable {
		got[i] = item.Keys()
	}
	if fmt.Sprint(got) != fmt.Sprint(want) {
		f.t.Fatalf("the owner decides %v, want %v: %s", got, want, f.describe())
	}
	return evaluation
}

func TestOwnerDecidesRelatedChangesTogetherAfterARevert(t *testing.T) {
	t.Parallel()
	f := newFlow(t)
	f.tool(deleteEntry("work", workTwo))
	f.owner(setField(workTwo, "employer", "Edited"))
	f.tool(insertEntry("work", 2, map[string]any{"id": newEntry, "jobTitle": "Author"}))
	if len(f.changes) != 2 {
		t.Fatalf("changes = %s", f.describe())
	}
	f.wantStale(true, false)
	f.owner(setField(workTwo, "employer", "Second"))
	f.wantStale(false, false)

	removed, inserted, order := "entry:work:"+workTwo, "entry:work:"+newEntry, "section:work:entryOrder"
	evaluation := f.wantDecidable([]string{removed, inserted, order})
	item := evaluation.Decidable[0]
	if item.ID == f.changes[0].ID || item.ID == f.changes[1].ID || item.Sequence != max(f.changes[0].Sequence, f.changes[1].Sequence) || len(item.Members) != 2 {
		t.Fatalf("joined change = %+v", item)
	}
	if got := string(item.Parts[2].Result); got != `["`+workOne+`","`+newEntry+`"]` {
		t.Fatalf("joined order = %s", got)
	}
	f.accept(0)
	if ids := mustValues(t, f.stored).entryIDs("work"); !slices.Equal(ids, []string{workOne, newEntry}) || len(f.changes) != 0 {
		t.Fatalf("stored entries = %v with %d changes left", ids, len(f.changes))
	}
}

func TestListedJoinCoversEveryMember(t *testing.T) {
	t.Parallel()
	headline := func(value string) func(*Values) {
		return func(v *Values) { put(v.object("personalDetails"), "headline", value) }
	}
	f := newFlow(t)
	f.tool(func(v *Values) {
		deleteEntry("project", plainTwo)(v)
		headline("One")(v)
	})
	f.owner(setField(plainTwo, "title", "Edited"))
	f.tool(insertEntry("project", 2, map[string]any{"id": newEntry, "title": "Replacement", "projectId": libraryTwo.String()}))
	f.tool(headline("Two"))
	f.wantStale(true, false)
	alone := Decision{ID: f.changes[0].ID, Sequence: f.changes[0].Sequence}
	f.owner(setField(plainTwo, "title", "Plain"))
	items := f.evaluate().Decidable
	if len(items) != 1 || len(items[0].Members) != 2 || items[0].Sequence != f.changes[0].Sequence || f.changes[0].Sequence <= f.changes[1].Sequence {
		t.Fatalf("want one join whose oldest member was touched last: %+v", items)
	}
	listed := Decision{ID: items[0].ID, Sequence: items[0].Sequence}
	if selected, err := Select(items, []Decision{listed}); err != nil || len(selected[0].Members) != 2 {
		t.Fatalf("the listed join = %+v, %v", selected, err)
	}
	if selected, err := Select(items, []Decision{alone}); !errors.Is(err, ErrChanged) {
		t.Errorf("a change listed alone selects %+v, %v", selected, err)
	}

	f.library[libraryTwo] = libraryProject(libraryTwo, 2)
	f.wantStale(false, true)
	if selected, err := Select(f.evaluate().Decidable, []Decision{listed}); !errors.Is(err, ErrChanged) {
		t.Errorf("the listed join selects %+v, %v after it lost a member", selected, err)
	}
}

func TestOwnerDecidesOnlyThePhotoRemovalWhenACropReturns(t *testing.T) {
	t.Parallel()
	crop := func(width float64) func(*Values) {
		return func(v *Values) {
			put(v.object("personalDetails", "photo"), "crop", map[string]any{"x": 0, "y": 0, "width": width, "height": 1})
		}
	}
	f := newFlow(t)
	f.tool(crop(0.5))
	f.owner(crop(0.7))
	f.tool(func(v *Values) { put(v.object("personalDetails"), "photo", nil) })
	f.owner(crop(1))
	f.wantDecidable([]string{"photo:object"})
	f.accept(0)
	if mustValues(t, f.stored).photoDigest() != "" || len(f.changes) != 0 {
		t.Fatalf("photo left with %d changes", len(f.changes))
	}
}

func TestStaleChangeNeverJoinsAPendingOne(t *testing.T) {
	t.Parallel()
	f := newFlow(t)
	f.tool(deleteEntry("work", workTwo))
	f.owner(setField(workTwo, "employer", "Edited"))
	f.tool(insertEntry("work", 2, map[string]any{"id": newEntry}))
	evaluation := f.evaluate()
	if len(evaluation.Decidable) != 2 || !evaluation.Decidable[0].State.Stale || evaluation.Decidable[1].State.Stale {
		t.Fatalf("decidable = %+v", evaluation.Decidable)
	}
}

func TestUnusableChangesAreStaleAndLeaveTheOthersAlone(t *testing.T) {
	t.Parallel()
	title := Change{ID: uuid.New(), Sequence: 9, SchemaVersion: baseSnapshot(t).version(), CreatedAt: startTime, Parts: []Part{
		{Key: "metadata:title", Base: rawValue(t, "Resume"), Result: rawValue(t, "Renamed")},
	}}
	for _, tc := range []struct {
		name   string
		broken Change
	}{
		{"unknown key", Change{SchemaVersion: title.SchemaVersion, Parts: []Part{{Key: "customization:colors.gone", Result: rawValue(t, "x")}}}},
		{"unknown key of an older version", Change{SchemaVersion: title.SchemaVersion - 1, Parts: []Part{{Key: "customization:colors.gone", Result: rawValue(t, "x")}}}},
		{"value of another type", Change{SchemaVersion: title.SchemaVersion, Parts: []Part{{Key: "personal:headline", Result: rawValue(t, map[string]any{"a": 1})}}}},
		{"entry of another section type", Change{SchemaVersion: title.SchemaVersion, Parts: []Part{
			{Key: "entry:skill:" + newEntry, Result: rawValue(t, map[string]any{"id": newEntry, "jobTitle": "Engineer"})},
		}}},
		{"unreadable values", Change{SchemaVersion: title.SchemaVersion, Unreadable: true, Parts: []Part{{Key: "personal:headline"}}}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			f := newFlow(t)
			tc.broken.ID, tc.broken.Sequence, tc.broken.CreatedAt = uuid.New(), 8, startTime
			f.changes, f.next = []Change{tc.broken, title}, 10
			f.wantStale(true, false)
			if view := f.view(); view.Title != "Renamed" {
				t.Fatalf("view title = %q", view.Title)
			}
			f.tool(func(v *Values) { put(v.object("personalDetails"), "headline", "Author") })
			if len(f.changes) < 2 || !f.evaluate().Changes[0].Stale && f.changes[0].ID == tc.broken.ID {
				t.Fatalf("after a write: %s", f.describe())
			}
			selected, err := Select(f.evaluate().Decidable, []Decision{{ID: title.ID, Sequence: title.Sequence}})
			if err != nil || len(selected) != 1 || selected[0].State.Stale {
				t.Fatalf("the other change = %+v, %v", selected, err)
			}
		})
	}
}

func TestDescribeKeyNamesEveryKey(t *testing.T) {
	t.Parallel()
	for raw, want := range map[string]Key{
		"metadata:title":                  {Kind: KindTitle},
		"customization:colors.gone":       {Kind: KindCustomization, Field: "colors.gone"},
		"entry:work:" + workOne + ":gone": {Kind: KindEntryField, Section: "work", Entry: workOne, Field: "gone"},
		"entry:work:not-an-id:jobTitle":   {Kind: KindCustomization, Field: "entry:work:not-an-id:jobTitle"},
		"section:work:gone":               {Kind: KindCustomization, Field: "section:work:gone"},
	} {
		if got := DescribeKey(raw); got != want {
			t.Errorf("DescribeKey(%s) = %+v, want %+v", raw, got, want)
		}
	}
}
