package proposal

import (
	"encoding/json"
	"testing"

	"github.com/google/uuid"

	"danny.vn/aboutme/apps/server/internal/project"
	"danny.vn/aboutme/apps/server/internal/store"
)

func projectValues(t *testing.T, slug, description string) *ProjectValues {
	t.Helper()
	document, err := project.Prepare(project.Document{
		DefaultLanguage: "en", Technologies: []string{"Go"}, Text: map[string]project.Text{"en": {Name: "Atlas", Description: description}},
	})
	if err != nil {
		t.Fatal(err)
	}
	return &ProjectValues{Slug: slug, Document: document}
}

func TestProjectProposalStaleness(t *testing.T) {
	unsafe := projectValues(t, "atlas", "<p>Work</p>")
	text := unsafe.Document.Text["en"]
	text.Description = `<p onclick="x()">Work</p>`
	unsafe.Document.Text["en"] = text
	refused := projectValues(t, "atlas", "<p>Work</p>")
	refused.Document.DefaultLanguage = "vi"
	for _, tc := range []struct {
		name     string
		proposal ProjectProposal
		revision int64
		want     bool
	}{
		{"update at its revision", ProjectProposal{Kind: ProjectUpdate, BaseRevision: 3, Result: projectValues(t, "atlas", "<p>Work</p>")}, 3, false},
		{"update after the project moved", ProjectProposal{Kind: ProjectUpdate, BaseRevision: 3, Result: projectValues(t, "atlas", "<p>Work</p>")}, 4, true},
		{"deletion at its revision", ProjectProposal{Kind: ProjectDelete, BaseRevision: 3}, 3, false},
		{"deletion after the project moved", ProjectProposal{Kind: ProjectDelete, BaseRevision: 3}, 4, true},
		{"result the sanitizer now changes", ProjectProposal{Kind: ProjectUpdate, BaseRevision: 3, Result: unsafe}, 3, true},
		{"result the rules now refuse", ProjectProposal{Kind: ProjectUpdate, BaseRevision: 3, Result: refused}, 3, true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			if got, err := tc.proposal.Stale(tc.revision); err != nil || got != tc.want {
				t.Fatalf("Stale(%d) = %t, %v, want %t", tc.revision, got, err, tc.want)
			}
		})
	}
}

func TestProjectValuesSurviveStorage(t *testing.T) {
	values := projectValues(t, "atlas", "<p>a &amp; b</p>")
	raw, err := encode(values)
	if err != nil {
		t.Fatal(err)
	}
	var reordered any
	if err = json.Unmarshal(raw, &reordered); err != nil {
		t.Fatal(err)
	}
	stored, err := json.Marshal(reordered)
	if err != nil {
		t.Fatal(err)
	}
	loaded := projectFromRow(store.ProjectProposal{ID: uuid.New(), Kind: ProjectUpdate, State: StatePending, BaseRevision: 1, Result: stored})
	if same, compareErr := sameValues(values, loaded.Result); compareErr != nil || !same {
		t.Fatalf("stored values = %+v, want %+v (%v)", loaded.Result, values, compareErr)
	}
	other := *values
	other.Slug = "renamed"
	for _, pair := range [][2]*ProjectValues{{values, &other}, {values, nil}, {nil, values}} {
		if same, compareErr := sameValues(pair[0], pair[1]); compareErr != nil || same {
			t.Fatalf("different values compare equal: %v", compareErr)
		}
	}
	if closed := projectFromRow(store.ProjectProposal{Kind: ProjectUpdate, State: StateRejected}); closed.Result != nil || closed.Unreadable {
		t.Fatalf("closed row = %+v", closed)
	}
	unreadable := projectFromRow(store.ProjectProposal{Kind: ProjectUpdate, State: StatePending, BaseRevision: 1, Result: json.RawMessage(`[]`)})
	if stale, staleErr := unreadable.Stale(1); staleErr != nil || !stale || unreadable.Result != nil {
		t.Fatalf("unreadable row = %+v, stale %t, %v", unreadable, stale, staleErr)
	}
}
