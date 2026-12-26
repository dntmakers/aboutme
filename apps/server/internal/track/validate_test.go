package track

import (
	"bytes"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"regexp"
	"strconv"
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

type entryRules struct {
	Now        time.Time       `json:"now"`
	LatestDate string          `json:"latestDate"`
	Entry      json.RawMessage `json:"entry"`
	Cases      []struct {
		Name  string          `json:"name"`
		Valid bool            `json:"valid"`
		Set   json.RawMessage `json:"set"`
	} `json:"cases"`
}

func readEntryRules(t *testing.T) entryRules {
	t.Helper()
	raw, err := os.ReadFile("testdata/entry_rules.json")
	if err != nil {
		t.Fatal(err)
	}
	repeated := regexp.MustCompile(`\{([^{}*])\*(\d+)\}`)
	raw = repeated.ReplaceAllFunc(raw, func(match []byte) []byte {
		parts := repeated.FindSubmatch(match)
		count, countErr := strconv.Atoi(string(parts[2]))
		if countErr != nil {
			t.Fatal(countErr)
		}
		return bytes.Repeat(parts[1], count)
	})
	var rules entryRules
	if err := json.Unmarshal(raw, &rules); err != nil {
		t.Fatal(err)
	}
	return rules
}

func TestPrepare_SharedRules(t *testing.T) {
	rules := readEntryRules(t)
	if len(rules.Cases) == 0 {
		t.Fatal("no shared cases")
	}
	for _, test := range rules.Cases {
		t.Run(test.Name, func(t *testing.T) {
			var content Content
			for _, raw := range [][]byte{rules.Entry, test.Set} {
				if err := json.Unmarshal(raw, &content); err != nil {
					t.Fatal(err)
				}
			}
			_, _, err := Prepare(content, rules.Now)
			if test.Valid && err != nil || !test.Valid && !errors.Is(err, ErrInvalid) {
				t.Fatalf("Prepare() error = %v, want valid %t", err, test.Valid)
			}
		})
	}
}

func TestPrepare_RejectsInvalidUTF8(t *testing.T) {
	content := validContent()
	content.Body = "a\xffb"
	if _, _, err := Prepare(content, testNow); !errors.Is(err, ErrInvalid) {
		t.Fatalf("Prepare() error = %v, want ErrInvalid", err)
	}
}

func TestPrepare_AcceptsLocalTomorrowEverywhere(t *testing.T) {
	for _, now := range []time.Time{
		time.Date(2026, 12, 25, 0, 0, 0, 0, time.UTC),
		time.Date(2026, 12, 25, 9, 59, 59, 0, time.UTC),
		time.Date(2026, 12, 25, 10, 0, 0, 0, time.UTC),
		time.Date(2026, 12, 25, 23, 59, 59, 0, time.UTC),
	} {
		for offset := -12; offset <= 14; offset++ {
			local := now.In(time.FixedZone("", offset*60*60))
			content := validContent()
			content.Date = local.AddDate(0, 0, 1).Format(dateLayout)
			if _, _, err := Prepare(content, now); err != nil {
				t.Errorf("at %s, offset %+d: %s rejected", now, offset, content.Date)
			}
		}
		content := validContent()
		content.Date = now.Add(14*time.Hour).AddDate(0, 0, 2).Format(dateLayout)
		if _, _, err := Prepare(content, now); !errors.Is(err, ErrInvalid) {
			t.Errorf("at %s: %s accepted", now, content.Date)
		}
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
