package sharedreview

import (
	"errors"
	"slices"
	"strings"
	"testing"

	"github.com/google/uuid"
)

func section(key string) *AnchorRef { return &AnchorRef{SectionKey: key} }

func issueList(t *testing.T, err error) []Issue {
	t.Helper()
	if err == nil {
		return nil
	}
	var invalid *InvalidError
	if !errors.As(err, &invalid) {
		t.Fatalf("error = %v, want InvalidError", err)
	}
	return invalid.Issues
}

func TestCleanDraft_TextRules(t *testing.T) {
	t.Parallel()
	for _, tc := range []struct {
		name string
		body string
		want string
	}{
		{"plain text", "Reads well.", ""},
		{"empty", "", CodeRequired},
		{"only white space", " \t\r\n\u00a0\u3000\ufeff ", CodeRequired},
		{"section bound", strings.Repeat("ộ", MaxCommentRunes), ""},
		{"over the section bound", strings.Repeat("a", MaxCommentRunes+1), CodeTooLong},
		{"line feed", "one\ntwo", ""},
		{"carriage return and line feed", "one\r\ntwo", ""},
		{"lone carriage return", "one\rtwo", CodeInvalidCharacters},
		{"tab", "one\ttwo", CodeInvalidCharacters},
		{"null", "one\x00two", CodeInvalidCharacters},
		{"escape", "one\x1b[2Jtwo", CodeInvalidCharacters},
		{"delete", "one\x7ftwo", CodeInvalidCharacters},
		{"C1 control", "one\u0085two", CodeInvalidCharacters},
		{"right-to-left override", "one\u202etwo", CodeInvalidCharacters},
		{"right-to-left isolate", "one\u2067two", CodeInvalidCharacters},
		{"right-to-left mark", "one\u200ftwo", CodeInvalidCharacters},
		{"Arabic letter mark", "one\u061ctwo", CodeInvalidCharacters},
		{"address", "see https://example.test", CodeLinkNotAllowed},
		{"other scheme", "see ftp://example.test", CodeLinkNotAllowed},
		{"full-width address", "see https\uff1a\uff0f\uff0fexample.test", CodeLinkNotAllowed},
		{"mixed-case www", "see wWw.example.test", CodeLinkNotAllowed},
		{"full-width www", "see \uff37\uff37\uff37\uff0eexample.test", CodeLinkNotAllowed},
		{"product with a dot", "Mention node.js and vue.js", ""},
		{"markup is only text", "<script>alert(1)</script>", ""},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			_, err := cleanDraft(Draft{ReviewerName: "Ada", Comments: []DraftComment{{Anchor: section("work"), Body: tc.body}}})
			var want []Issue
			if tc.want != "" {
				want = []Issue{{Path: "comments[0].body", Code: tc.want}}
			}
			if got := issueList(t, err); !slices.Equal(got, want) {
				t.Fatalf("issues = %v, want %v", got, want)
			}
		})
	}
}

func TestCleanDraft_NormalizesWhatItStores(t *testing.T) {
	t.Parallel()
	clean, err := cleanDraft(Draft{ReviewerName: " Ngo\u0302 \u00a0", Comments: []DraftComment{{Body: "\r\n a\r\nb \n"}}})
	if err != nil {
		t.Fatal(err)
	}
	if clean.ReviewerName != "Ng\u00f4" || clean.Comments[0].Body != "a\nb" {
		t.Fatalf("stored name %q and body %q", clean.ReviewerName, clean.Comments[0].Body)
	}
}

func TestCleanDraft_NameRules(t *testing.T) {
	t.Parallel()
	for _, tc := range []struct{ name, typed, want string }{
		{"bound", strings.Repeat("ộ", MaxNameRunes), ""},
		{"over the bound", strings.Repeat("a", MaxNameRunes+1), CodeTooLong},
		{"empty", "  ", CodeRequired},
		{"two lines", "Ada\nOwner", CodeInvalidCharacters},
		{"address", "www.example.test", CodeLinkNotAllowed},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			_, err := cleanDraft(Draft{ReviewerName: tc.typed, Comments: []DraftComment{{Body: "Good"}}})
			got := issueList(t, err)
			if tc.want == "" && len(got) == 0 {
				return
			}
			if len(got) != 1 || got[0] != (Issue{Path: "reviewerName", Code: tc.want}) {
				t.Fatalf("issues = %v, want %s", got, tc.want)
			}
		})
	}
}

func TestCleanDraft_ListRules(t *testing.T) {
	t.Parallel()
	repeat := func(count int, body string) []DraftComment {
		return slices.Repeat([]DraftComment{{Anchor: section("work"), Body: body}}, count)
	}
	id := uuid.New()
	for _, tc := range []struct {
		name     string
		comments []DraftComment
		want     []Issue
	}{
		{"none", nil, []Issue{{"comments", CodeRequired}}},
		{"overall note at its bound", []DraftComment{{Body: strings.Repeat("a", MaxOverallRunes)}}, nil},
		{"overall note over its bound", []DraftComment{{Body: strings.Repeat("a", MaxOverallRunes+1)}}, []Issue{{"comments[0].body", CodeTooLong}}},
		{"most comments", append(repeat(MaxAnchored, "a"), DraftComment{Body: "a"}), nil},
		{"one comment too many", repeat(MaxAnchored+1, "a"), []Issue{{"comments", CodeTooMany}}},
		{"two overall notes", []DraftComment{{Body: "a"}, {Body: "b"}}, []Issue{{"comments[1].anchor", CodeDuplicate}}},
		{"one ID twice", []DraftComment{{ID: &id, Body: "a"}, {ID: &id, Anchor: section("work"), Body: "b"}}, []Issue{{"comments[1].id", CodeDuplicate}}},
		{"most bytes", repeat(16, strings.Repeat("a", 512)), nil},
		{"one byte too many", append(repeat(16, strings.Repeat("a", 512)), DraftComment{Body: "a"}), []Issue{{"comments", CodeTooLarge}}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			_, err := cleanDraft(Draft{ReviewerName: "Ada", Comments: tc.comments})
			if got := issueList(t, err); !slices.Equal(got, tc.want) {
				t.Fatalf("issues = %v, want %v", got, tc.want)
			}
		})
	}
}
