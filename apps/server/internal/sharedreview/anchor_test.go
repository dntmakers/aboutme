package sharedreview

import (
	"encoding/json"
	"reflect"
	"slices"
	"testing"

	"github.com/google/uuid"

	schema "danny.vn/aboutme/packages/schema/gen/go"

	"danny.vn/aboutme/apps/server/internal/publicresume"
)

const (
	shownEntry  = "6f0d8f5e-6d0b-4b8e-9b55-2f7c2a0c9e11"
	secondEntry = "6f0d8f5e-6d0b-4b8e-9b55-2f7c2a0c9e12"
	hiddenEntry = "6f0d8f5e-6d0b-4b8e-9b55-2f7c2a0c9e13"
	secretEntry = "6f0d8f5e-6d0b-4b8e-9b55-2f7c2a0c9e14"
)

const reviewedDocument = `{"schemaVersion":6,"personalDetails":{"fullName":"Ada","details":[]},` +
	`"content":{"projects":{"sectionType":"project","entries":[` +
	`{"id":"` + shownEntry + `","title":"Shown"},{"id":"` + secondEntry + `","title":"Second"},{"id":"` + hiddenEntry + `","title":"Hidden","isHidden":true}]},` +
	`"skills":{"sectionType":"skill","entries":[{"id":"` + secretEntry + `","name":"Secret","isHidden":true}]}},` +
	`"customization":{"font":{"family":"inter","baseSizePx":14},"colors":{"primary":"#1a1a1a","text":"#1a1a1a","background":"#ffffff"},` +
	`"spacing":{"sectionGap":16,"entryGap":8,"lineHeight":1.4},"heading":{"style":"normal","showRule":false},` +
	`"layout":{"columns":1,"sections":{"main":["projects","skills"],"sidebar":[]}},"sectionDisplay":{"skill":{"style":"text"},"language":{"style":"text"}},` +
	`"pageFormat":"a4","dateFormat":"MM/YYYY"}}`

func reviewedResume(t *testing.T) schema.Resume {
	t.Helper()
	var doc schema.Resume
	if err := json.Unmarshal([]byte(reviewedDocument), &doc); err != nil {
		t.Fatal(err)
	}
	return doc
}

func reviewedAnchors(t *testing.T) publicAnchors {
	t.Helper()
	return anchorsOf(publicresume.ProjectDocument(reviewedResume(t), "").Content)
}

func entryRef(sectionKey, entry string) *AnchorRef {
	ref := &AnchorRef{SectionKey: sectionKey}
	if entry != "" {
		id := uuid.MustParse(entry)
		ref.EntryID = &id
	}
	return ref
}

func TestPlanComments_PublicPartsTakeTheirSectionType(t *testing.T) {
	t.Parallel()
	planned, err := planComments(nil, []DraftComment{
		{Anchor: entryRef("projects", shownEntry), Body: "a"}, {Anchor: entryRef("projects", ""), Body: "b"}, {Body: "c"},
	}, reviewedAnchors(t))
	if err != nil {
		t.Fatal(err)
	}
	shown := uuid.MustParse(shownEntry)
	want := []*Anchor{{SectionKey: "projects", SectionType: "project", EntryID: &shown}, {SectionKey: "projects", SectionType: "project"}, nil}
	for i, comment := range planned {
		if !reflect.DeepEqual(comment.anchor, want[i]) || comment.id != nil || comment.resolved {
			t.Errorf("comment %d = %+v, want anchor %+v", i, comment, want[i])
		}
	}
}

func TestPlanComments_HiddenPartsLookLikeMissingOnes(t *testing.T) {
	t.Parallel()
	anchors := reviewedAnchors(t)
	want := []Issue{{Path: "comments[0].anchor", Code: CodeAnchorUnknown}}
	for name, ref := range map[string]*AnchorRef{
		"hidden entry":                  entryRef("projects", hiddenEntry),
		"deleted or random entry":       entryRef("projects", uuid.NewString()),
		"entry of another section":      entryRef("projects", secretEntry),
		"section with only hidden":      entryRef("skills", ""),
		"entry in an invisible section": entryRef("skills", secretEntry),
		"missing section":               entryRef("awards", ""),
	} {
		_, err := planComments(nil, []DraftComment{{Anchor: ref, Body: "a"}}, anchors)
		if got := issueList(t, err); !slices.Equal(got, want) {
			t.Errorf("%s: issues = %v, want %v", name, got, want)
		}
	}
}

func TestPlanComments_StoredAnchorToAHiddenEntrySurvivesAnEdit(t *testing.T) {
	t.Parallel()
	anchors := reviewedAnchors(t)
	hidden, commentID := uuid.MustParse(hiddenEntry), uuid.New()
	stored := []Comment{{
		ID: commentID, Body: "before", Resolved: true,
		Anchor: &Anchor{SectionKey: "projects", SectionType: "project", EntryID: &hidden},
	}}
	kept, err := planComments(stored, []DraftComment{{ID: &commentID, Anchor: entryRef("projects", hiddenEntry), Body: "after"}}, anchors)
	if err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(kept[0].anchor, stored[0].Anchor) || kept[0].resolved || *kept[0].id != commentID {
		t.Fatalf("edited comment = %+v, want its anchor and ID kept and reopened", kept[0])
	}
	_, err = planComments(stored, []DraftComment{{Anchor: entryRef("projects", hiddenEntry), Body: "after"}}, anchors)
	if got := issueList(t, err); !slices.Equal(got, []Issue{{Path: "comments[0].anchor", Code: CodeAnchorUnknown}}) {
		t.Fatalf("a new comment on the hidden entry gave %v", got)
	}
}

func TestPlanComments_ResolvedStaysOnlyWhileUnchanged(t *testing.T) {
	t.Parallel()
	anchors := reviewedAnchors(t)
	shown, commentID := uuid.MustParse(shownEntry), uuid.New()
	stored := []Comment{{
		ID: commentID, Body: "same", Resolved: true,
		Anchor: &Anchor{SectionKey: "projects", SectionType: "project", EntryID: &shown},
	}}
	for _, tc := range []struct {
		name string
		next DraftComment
		want bool
	}{
		{"unchanged", DraftComment{ID: &commentID, Anchor: entryRef("projects", shownEntry), Body: "same"}, true},
		{"other text", DraftComment{ID: &commentID, Anchor: entryRef("projects", shownEntry), Body: "other"}, false},
		{"other anchor", DraftComment{ID: &commentID, Anchor: entryRef("projects", secondEntry), Body: "same"}, false},
		{"no ID", DraftComment{Anchor: entryRef("projects", shownEntry), Body: "same"}, false},
	} {
		planned, err := planComments(stored, []DraftComment{tc.next}, anchors)
		if err != nil || planned[0].resolved != tc.want {
			t.Errorf("%s: resolved = %v error = %v, want %v", tc.name, planned, err, tc.want)
		}
	}
	unknown := uuid.New()
	_, err := planComments(stored, []DraftComment{{ID: &unknown, Body: "x"}}, anchors)
	if got := issueList(t, err); !slices.Equal(got, []Issue{{Path: "comments[0].id", Code: CodeCommentUnknown}}) {
		t.Fatalf("unknown comment gave %v", got)
	}
}
