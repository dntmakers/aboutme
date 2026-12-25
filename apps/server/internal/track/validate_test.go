package track

import (
	"encoding/base64"
	"errors"
	"fmt"
	"strings"
	"testing"
	"time"

	"github.com/google/uuid"

	"danny.vn/aboutme/apps/server/internal/api"
)

var testNow = time.Date(2026, 12, 25, 23, 30, 0, 0, time.UTC)

func validContent() Content {
	return Content{Date: "2026-12-25", Kind: "learning", Title: "Learned indexes"}
}

func TestPrepare_Bounds(t *testing.T) {
	technologies := func(n int) []string {
		out := make([]string, n)
		for i := range out {
			out[i] = fmt.Sprintf("tech-%d", i)
		}
		return out
	}
	links := func(n int) []Link {
		out := make([]Link, n)
		for i := range out {
			out[i] = Link{URL: "https://example.test/x"}
		}
		return out
	}
	address := func(n int) string {
		return "https://example.test/" + strings.Repeat("a", n-len("https://example.test/"))
	}
	for _, test := range []struct {
		name string
		edit func(*Content)
		ok   bool
	}{
		{"minimal", func(*Content) {}, true},
		{"earliest date", func(c *Content) { c.Date = "1970-01-01" }, true},
		{"before earliest date", func(c *Content) { c.Date = "1969-12-31" }, false},
		{"day after the UTC date", func(c *Content) { c.Date = "2026-12-26" }, true},
		{"two days after", func(c *Content) { c.Date = "2026-12-27" }, false},
		{"short date", func(c *Content) { c.Date = "2026-1-5" }, false},
		{"impossible date", func(c *Content) { c.Date = "2026-02-30" }, false},
		{"every kind: work", func(c *Content) { c.Kind = "work" }, true},
		{"every kind: project", func(c *Content) { c.Kind = "project" }, true},
		{"every kind: achievement", func(c *Content) { c.Kind = "achievement" }, true},
		{"every kind: note", func(c *Content) { c.Kind = "note" }, true},
		{"unknown kind", func(c *Content) { c.Kind = "diary" }, false},
		{"blank title", func(c *Content) { c.Title = "   " }, false},
		{"title of one", func(c *Content) { c.Title = "a" }, true},
		{"title of 120 runes", func(c *Content) { c.Title = strings.Repeat("ộ", 120) }, true},
		{"title of 121 runes", func(c *Content) { c.Title = strings.Repeat("a", 121) }, false},
		{"title with a line break", func(c *Content) { c.Title = "a\nb" }, false},
		{"title with a line separator", func(c *Content) { c.Title = "a\u2028b" }, false},
		{"title with a tab", func(c *Content) { c.Title = "a\tb" }, true},
		{"body at the limit", func(c *Content) { c.Body = strings.Repeat("a", 8192) }, true},
		{"body over the limit", func(c *Content) { c.Body = strings.Repeat("a", 8193) }, false},
		{"body tab and newline", func(c *Content) { c.Body = "a\tb\nc" }, true},
		{"body with NUL", func(c *Content) { c.Body = "a\x00b" }, false},
		{"body with escape", func(c *Content) { c.Body = "a\x1bb" }, false},
		{"body with C1 control", func(c *Content) { c.Body = "a\u0085b" }, false},
		{"body with invalid UTF-8", func(c *Content) { c.Body = "a\xffb" }, false},
		{"10 technologies", func(c *Content) { c.Technologies = technologies(10) }, true},
		{"11 technologies", func(c *Content) { c.Technologies = technologies(11) }, false},
		{"technology of 40", func(c *Content) { c.Technologies = []string{strings.Repeat("a", 40)} }, true},
		{"technology of 41", func(c *Content) { c.Technologies = []string{strings.Repeat("a", 41)} }, false},
		{"blank technology", func(c *Content) { c.Technologies = []string{" "} }, false},
		{"technologies equal ignoring case", func(c *Content) { c.Technologies = []string{"Go", " go "} }, false},
		{"5 links", func(c *Content) { c.Links = links(5) }, true},
		{"6 links", func(c *Content) { c.Links = links(6) }, false},
		{"address of 1024", func(c *Content) { c.Links = []Link{{URL: address(1024)}} }, true},
		{"address of 1025", func(c *Content) { c.Links = []Link{{URL: address(1025)}} }, false},
		{"label of 80", func(c *Content) { c.Links = []Link{{URL: "https://a.test", Label: strings.Repeat("ộ", 80)}} }, true},
		{"label of 81", func(c *Content) { c.Links = []Link{{URL: "https://a.test", Label: strings.Repeat("a", 81)}} }, false},
		{"empty address", func(c *Content) { c.Links = []Link{{}} }, false},
		{"http", func(c *Content) { c.Links = []Link{{URL: "http://a.test"}} }, false},
		{"javascript", func(c *Content) { c.Links = []Link{{URL: "javascript:alert(1)"}} }, false},
		{"relative", func(c *Content) { c.Links = []Link{{URL: "/a"}} }, false},
		{"no host", func(c *Content) { c.Links = []Link{{URL: "https:///a"}} }, false},
		{"address with a space", func(c *Content) { c.Links = []Link{{URL: "https://a.test/a b"}} }, false},
	} {
		t.Run(test.name, func(t *testing.T) {
			content := validContent()
			test.edit(&content)
			_, _, err := Prepare(content, testNow)
			if test.ok && err != nil || !test.ok && !errors.Is(err, ErrInvalid) {
				t.Fatalf("Prepare() error = %v, want ok %t", err, test.ok)
			}
		})
	}
}

func TestPrepare_NormalizesAndSumsSize(t *testing.T) {
	content := validContent()
	content.Title = "  Title  "
	content.Body = "a\r\nb\rc"
	content.Technologies = []string{" Go "}
	content.Links = []Link{{URL: "HTTPS://Example.test/A", Label: "ab"}}
	got, size, err := Prepare(content, testNow)
	if err != nil {
		t.Fatal(err)
	}
	if got.Title != "Title" || got.Body != "a\nb\nc" || got.Technologies[0] != "Go" || got.Links[0].URL != "https://Example.test/A" {
		t.Fatalf("prepared = %+v", got)
	}
	if want := len("Title") + len("a\nb\nc") + len("Go") + len("https://Example.test/A") + len("ab"); size != want {
		t.Fatalf("size = %d, want %d", size, want)
	}
	empty, _, err := Prepare(validContent(), testNow)
	if err != nil || empty.Technologies == nil || empty.Links == nil {
		t.Fatalf("empty lists = %+v, %v", empty, err)
	}
}

func TestPrepare_LargestEntryFitsTheStoredCeiling(t *testing.T) {
	content := Content{Date: "2026-01-01", Kind: "note", Title: strings.Repeat("𝕏", 120), Body: strings.Repeat("a", 8192)}
	for i := range 10 {
		content.Technologies = append(content.Technologies, fmt.Sprintf("%d", i)+strings.Repeat("𝕏", 39))
	}
	for range 5 {
		content.Links = append(content.Links, Link{URL: "https://a.test/" + strings.Repeat("a", 1024-15), Label: strings.Repeat("𝕏", 80)})
	}
	_, size, err := Prepare(content, testNow)
	if err != nil || size > 16992 {
		t.Fatalf("size = %d, %v", size, err)
	}
}

func TestDecode_IsStrict(t *testing.T) {
	valid := `{"date":"2026-01-01","kind":"note","title":"t","projectId":null}`
	var content Content
	if err := Decode([]byte(valid), &content); err != nil || content.ProjectID != nil {
		t.Fatalf("Decode() = %+v, %v", content, err)
	}
	for name, raw := range map[string]string{
		"unknown":       `{"date":"2026-01-01","kind":"note","title":"t","extra":1}`,
		"case variant":  `{"date":"2026-01-01","kind":"note","Title":"t"}`,
		"repeated":      `{"date":"2026-01-01","kind":"note","title":"t","title":"u"}`,
		"missing":       `{"date":"2026-01-01","kind":"note"}`,
		"null list":     `{"date":"2026-01-01","kind":"note","title":"t","links":null}`,
		"link no url":   `{"date":"2026-01-01","kind":"note","title":"t","links":[{"label":"a"}]}`,
		"server field":  `{"date":"2026-01-01","kind":"note","title":"t","updatedBy":"owner"}`,
		"trailing data": valid + `{}`,
		"not an object": `[]`,
		"bad project":   `{"date":"2026-01-01","kind":"note","title":"t","projectId":"x"}`,
	} {
		t.Run(name, func(t *testing.T) {
			var target Content
			err := Decode([]byte(raw), &target)
			if !errors.Is(err, ErrInvalid) {
				t.Fatalf("Decode(%s) error = %v", raw, err)
			}
			var path *api.JSONPathError
			if name == "unknown" && !errors.As(err, &path) {
				t.Fatalf("error %v carries no path", err)
			}
		})
	}
}

func TestParseFilter(t *testing.T) {
	id := uuid.MustParse("018f5b6a-9a3e-7c21-8b1e-000000000001")
	cursor := Cursor{Date: "2026-01-01", ID: id}
	got, err := ParseFilter("kind=work&technology=Go&projectId=" + id.String() +
		"&from=2026-01-01&to=2026-01-01&q=+a%25+&cursor=" + cursor.String() + "&limit=100")
	if err != nil || got.Kind != "work" || got.Text != "a%" || got.Limit != 100 || got.After == nil || *got.After != cursor || *got.ProjectID != id {
		t.Fatalf("filter = %+v, %v", got, err)
	}
	if got, err = ParseFilter(""); err != nil || got.Limit != DefaultPageSize {
		t.Fatalf("default filter = %+v, %v", got, err)
	}
	for _, raw := range []string{
		"extra=1", "kind=work&kind=work", "kind=", "kind=diary", "technology=" + strings.Repeat("a", 41), "projectId=x",
		"from=2026-1-1", "from=2026-01-02&to=2026-01-01", "q=+", "q=" + strings.Repeat("a", 81), "q=%00",
		"cursor=x", "cursor=" + base64.RawURLEncoding.EncodeToString([]byte("2026-01-01/x")),
		"limit=0", "limit=101", "limit=05", "limit=%2B5", "q=%zz",
	} {
		if _, err := ParseFilter(raw); !errors.Is(err, ErrFilter) {
			t.Errorf("ParseFilter(%q) error = %v", raw, err)
		}
	}
	if got := likePattern(`a%_\b`); got != `%a\%\_\\b%` {
		t.Fatalf("pattern = %q", got)
	}
}
