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
		{"zero width space in an address", "https:\u200b//evil.example/login", CodeInvalidCharacters},
		{"zero width non-joiner", "one\u200ctwo", CodeInvalidCharacters},
		{"word joiner", "one\u2060two", CodeInvalidCharacters},
		{"byte order mark inside", "one\ufefftwo", CodeInvalidCharacters},
		{"soft hyphen", "one\u00adtwo", CodeInvalidCharacters},
		{"tag characters", "one\U000e0041\U000e007ftwo", CodeInvalidCharacters},
		{"line separator", "one\u2028two", CodeInvalidCharacters},
		{"paragraph separator", "one\u2029two", CodeInvalidCharacters},
		{"grapheme joiner", "one\u034ftwo", CodeInvalidCharacters},
		{"Hangul filler", "one\u3164two", CodeInvalidCharacters},
		{"text variation selector", "https:\ufe00//evil.example", CodeInvalidCharacters},
		{"supplementary variation selector", "one\U000e0100two", CodeInvalidCharacters},
		{"emoji with joiners", "Great \U0001f469\u200d\U0001f4bb and \u2764\ufe0f", ""},
		{"decomposed Vietnamese", "Vie\u0302\u0323t", ""},
		{"address split by a joiner", "https:\u200d//evil.example", CodeLinkNotAllowed},
		{"address split by an emoji selector", "https:\ufe0f//evil.example", CodeLinkNotAllowed},
		{"www split by a joiner", "ww\u200dw.evil.example", CodeLinkNotAllowed},
		{"only joiners", "\u200d\ufe0f \u200d", CodeRequired},
		{"only a blank pattern", "\u2800", CodeRequired},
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
		{"only a word joiner", "\u2060", CodeInvalidCharacters},
		{"only a joiner", "\u200d", CodeRequired},
		{"hidden tag text", "Ada\U000e0061\U000e0064", CodeInvalidCharacters},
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
