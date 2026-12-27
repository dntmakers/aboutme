package publicpage

import (
	"encoding/json"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

type corpusCase struct {
	Input  string   `json:"input"`
	Stored *string  `json:"stored"`
	Codes  []string `json:"codes"`
}

type publicPageCorpus struct {
	Titles       []corpusCase `json:"titles"`
	Emoji        []corpusCase `json:"emoji"`
	FaviconHrefs []struct {
		Emoji string `json:"emoji"`
		Href  string `json:"href"`
	} `json:"faviconHrefs"`
}

func loadCorpus(t *testing.T) publicPageCorpus {
	t.Helper()
	raw, err := os.ReadFile(filepath.Join("testdata", "public-page-corpus.json"))
	if err != nil {
		t.Fatal(err)
	}
	var corpus publicPageCorpus
	if err := json.Unmarshal(raw, &corpus); err != nil {
		t.Fatal(err)
	}
	return corpus
}

func checkCase(t *testing.T, got Result, want corpusCase) {
	t.Helper()
	if !slices.Equal(got.Codes, want.Codes) && (len(got.Codes) != 0 || len(want.Codes) != 0) {
		t.Fatalf("%q: codes = %v, want %v", want.Input, got.Codes, want.Codes)
	}
	if len(want.Codes) != 0 {
		return
	}
	switch {
	case want.Stored == nil && got.Value != nil:
		t.Fatalf("%q: stored %q, want cleared", want.Input, *got.Value)
	case want.Stored != nil && (got.Value == nil || *got.Value != *want.Stored):
		t.Fatalf("%q: stored %v, want %q", want.Input, got.Value, *want.Stored)
	}
}

func TestNormalizeTitleCorpus(t *testing.T) {
	for _, test := range loadCorpus(t).Titles {
		checkCase(t, NormalizeTitle(test.Input), test)
	}
}

func TestNormalizeFaviconEmojiCorpus(t *testing.T) {
	for _, test := range loadCorpus(t).Emoji {
		checkCase(t, NormalizeFaviconEmoji(test.Input), test)
	}
}

func TestFaviconHrefCorpus(t *testing.T) {
	for _, test := range loadCorpus(t).FaviconHrefs {
		if got := FaviconHref(test.Emoji); got != test.Href {
			t.Fatalf("FaviconHref(%q) = %q, want %q", test.Emoji, got, test.Href)
		}
	}
}

func TestFaviconHrefStaysInsideItsAttribute(t *testing.T) {
	href := FaviconHref("\U0001F680")
	if !strings.HasPrefix(href, "data:image/svg+xml,") {
		t.Fatalf("href = %q", href)
	}
	for _, forbidden := range []string{`"`, "'", "<", ">", "&", " ", "\\"} {
		if strings.Contains(strings.TrimPrefix(href, "data:image/svg+xml,"), forbidden) {
			t.Fatalf("href carries %q unescaped: %s", forbidden, href)
		}
	}
}

func TestDefaultTitleCases(t *testing.T) {
	raw, err := os.ReadFile(filepath.Join("testdata", "default-title-cases.json"))
	if err != nil {
		t.Fatal(err)
	}
	var cases []struct {
		Name     string `json:"name"`
		FullName string `json:"fullName"`
		Lng      string `json:"lng"`
		Title    string `json:"title"`
	}
	if err := json.Unmarshal(raw, &cases); err != nil {
		t.Fatal(err)
	}
	if len(cases) == 0 {
		t.Fatal("no cases")
	}
	for _, test := range cases {
		t.Run(test.Name, func(t *testing.T) {
			if got := DefaultTitle(test.FullName, test.Lng); got != test.Title {
				t.Errorf("DefaultTitle(%q, %q) = %q, want %q", test.FullName, test.Lng, got, test.Title)
			}
			if got := EffectiveTitle(nil, test.FullName, test.Lng); got != test.Title {
				t.Errorf("EffectiveTitle(nil, %q, %q) = %q, want %q", test.FullName, test.Lng, got, test.Title)
			}
		})
	}
}

func TestEffectiveTitleKeepsTheOwnersTitle(t *testing.T) {
	custom := "Danny from aboutme.vn"
	for _, lng := range []string{"vi", "en"} {
		if got := EffectiveTitle(&custom, "Danny", lng); got != custom {
			t.Fatalf("%s: custom title = %q", lng, got)
		}
	}
	empty := ""
	if got := EffectiveTitle(&empty, "Ada", "vi"); got != "Ada — CV" {
		t.Fatalf("empty title = %q", got)
	}
}
