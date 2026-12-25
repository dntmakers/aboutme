package resumeclaim

import (
	"errors"
	"strings"
	"testing"
	"unicode/utf8"
)

func TestParseSourceNoteRules(t *testing.T) {
	t.Parallel()
	note := func(value string) *string { return &value }
	accepted := []struct {
		kind string
		note *string
		want string
	}{
		{KindOwnerStatement, nil, ""},
		{KindOwnerDocument, note("  Review 2025  "), "Review 2025"},
		{KindResume, note("CV"), "CV"},
		{KindLibraryProject, note(strings.Repeat("a", 80)), strings.Repeat("a", 80)},
		{KindOwnerDocument, note("một hai ba bốn năm sáu bảy tám chín mười mốt hai"), "một hai ba bốn năm sáu bảy tám chín mười mốt hai"},
		{KindOwnerDocument, note("Đánh gia\u0301"), "Đánh giá"},
	}
	for _, c := range accepted {
		got, err := ParseSource(c.kind, c.note)
		if err != nil || got.Kind != c.kind || got.Note != c.want {
			t.Errorf("ParseSource(%q, %v) = %+v, %v", c.kind, c.note, got, err)
		}
	}
	refused := map[string]struct {
		kind string
		note *string
	}{
		"unknown kind":        {"job_post", note("Acme role")},
		"empty kind":          {"", nil},
		"statement with note": {KindOwnerStatement, note("said so")},
		"statement empty":     {KindOwnerStatement, note("")},
		"note missing":        {KindResume, nil},
		"one character":       {KindResume, note(" a ")},
		"eighty one":          {KindResume, note(strings.Repeat("a", 81))},
		"thirteen words":      {KindResume, note("a b c d e f g h i j k l m")},
		"line break":          {KindResume, note("Old\nresume")},
		"tab":                 {KindResume, note("Old\tresume")},
		"control":             {KindResume, note("Old\x07resume")},
		"line separator":      {KindResume, note("Old\u2028resume")},
		"scheme":              {KindResume, note("see https://x.example")},
		"www":                 {KindResume, note("see WWW.example.com")},
		"address":             {KindResume, note("from hr@example.com")},
		"invalid utf8":        {KindResume, note("ab\xff")},
		"override":            {KindResume, note("Old\u202eresume")},
		"isolate":             {KindResume, note("Old\u2066resume\u2069")},
		"zero width":          {KindResume, note("Old\u200bresume")},
		"only zero width":     {KindResume, note("\u200b\u200f")},
		"byte order mark":     {KindResume, note("Old\ufeffresume")},
		"soft hyphen":         {KindResume, note("Old\u00adresume")},
		"tag character":       {KindResume, note("Old\U000e0041resume")},
	}
	for name, c := range refused {
		got, err := ParseSource(c.kind, c.note)
		if !errors.Is(err, ErrSource) || got != nil {
			t.Errorf("%s: %+v, %v", name, got, err)
		}
		if c.note != nil && len(*c.note) > 2 && err != nil && strings.Contains(err.Error(), *c.note) {
			t.Errorf("%s: the refusal repeats the note", name)
		}
	}
}

func TestLibrarySourceStaysWithinTheLimits(t *testing.T) {
	t.Parallel()
	for _, name := range []string{
		"Atlas", "Atlas\nbeacon", "see https://example.com now", "a@b.example mail", strings.Repeat("word ", 40),
		strings.Repeat("x", 500), "ab\xffcd", "Old\u202eresume\u200b", "Old\U000e0041resume",
	} {
		got := LibrarySource(name)
		if got.Kind != KindLibraryProject || utf8.RuneCountInString(got.Note) > maxNoteRunes || len(strings.Fields(got.Note)) > maxNoteWords ||
			holdsAddress(got.Note) || strings.ContainsFunc(got.Note, breaksNote) || !utf8.ValidString(got.Note) {
			t.Errorf("LibrarySource(%q) = %q", name, got.Note)
		}
	}
}

func TestLibraryNameOfInvisibleCharactersIsNoSource(t *testing.T) {
	t.Parallel()
	for _, name := range []string{"", "   ", "\u200b\u200b", "\u202e \ufeff"} {
		if got := LibrarySource(name); got != nil {
			t.Errorf("LibrarySource(%q) = %+v", name, got)
		}
	}
}
