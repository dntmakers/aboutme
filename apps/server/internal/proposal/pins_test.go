package proposal

import (
	"testing"

	"github.com/google/uuid"
)

func TestPinOutlivesTheSectionThatHoldsItsLink(t *testing.T) {
	t.Parallel()
	insertLinked := insertEntry("project", 2, map[string]any{"id": newEntry, "projectId": libraryTwo.String()})
	for name, link := range map[string]func(*Values){
		"new entry":      insertLinked,
		"existing entry": setField(plainTwo, "projectId", libraryTwo.String()),
	} {
		t.Run(name, func(t *testing.T) {
			f := newFlow(t)
			f.tool(link)
			published := f.stored
			f.owner(func(v *Values) {
				delete(v.object("content"), "project")
				setColumns(v, []string{"work"}, []string{"skill"})
			})
			f.wantStale(true)
			f.tool(func(v *Values) { v.title = "Another change" })
			if !NamedProjects(f.changes)[libraryTwo] {
				t.Fatalf("the moved link no longer puts its project under review: %s", f.describe())
			}
			f.library[libraryTwo] = libraryProject(libraryTwo, 2)
			f.stored = published
			f.wantStale(true, false)
			f.library[libraryTwo] = libraryProject(libraryTwo, 1)
			f.wantStale(false, false)
			if pins := f.changes[0].Projects; len(pins) != 1 || pins[0].ID != libraryTwo || pins[0].Revision != 1 {
				t.Fatalf("pins = %+v", pins)
			}
			f.changes[0].Projects = nil
			f.wantStale(true, false)
		})
	}
}

func TestRefreshPinOutlivesItsMovedParts(t *testing.T) {
	t.Parallel()
	f := newFlow(t)
	f.tool(setField(linkedOne, "title", "Library title"), linkedOne)
	published := f.stored
	f.owner(deleteEntry("project", linkedOne))
	f.tool(func(v *Values) { v.title = "Another change" })
	f.library[libraryOne] = libraryProject(libraryOne, 2)
	f.stored = published
	if !NamedProjects(f.changes)[libraryOne] {
		t.Fatalf("the refreshed project left review: %s", f.describe())
	}
	f.wantStale(true, false)
}

func TestNamedProjectsReadsEveryPendingChange(t *testing.T) {
	t.Parallel()
	pinned := uuid.New()
	changes := []Change{
		{SchemaVersion: 1, Parts: []Part{{Key: "gone:key"}, {Key: "entry:project:" + newEntry, Result: rawValue(t, map[string]any{"id": newEntry, "projectId": libraryOne.String()})}}},
		{Unreadable: true, Parts: []Part{{Key: "gone:key"}}, Projects: []Pin{{ID: pinned}}},
		{Parts: []Part{{Key: "entry:project:" + linkedOne, Base: rawValue(t, map[string]any{"projectId": libraryTwo.String()})}}},
	}
	got := NamedProjects(changes)
	if len(got) != 2 || !got[libraryOne] || !got[pinned] {
		t.Fatalf("named projects = %v", got)
	}
}
