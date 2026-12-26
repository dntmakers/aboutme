package track

import (
	"strings"
	"time"
	"unicode"
	"unicode/utf8"

	"danny.vn/aboutme/apps/server/internal/project"
)

func Prepare(c Content, now time.Time) (Content, int, error) {
	if !validDate(c.Date, now) || !validKind(c.Kind) {
		return Content{}, 0, ErrInvalid
	}
	out := Content{Date: c.Date, Kind: c.Kind, Title: strings.TrimSpace(c.Title), ProjectID: c.ProjectID}
	if !singleLine(out.Title) || !runesBetween(out.Title, 1, MaxTitleRunes) {
		return Content{}, 0, ErrInvalid
	}
	out.Body = normalizeNewlines(c.Body)
	if len(out.Body) > MaxBodyBytes || !plainText(out.Body, true) {
		return Content{}, 0, ErrInvalid
	}
	technologies, ok := prepareTechnologies(c.Technologies)
	if !ok {
		return Content{}, 0, ErrInvalid
	}
	links, ok := prepareLinks(c.Links)
	if !ok {
		return Content{}, 0, ErrInvalid
	}
	out.Technologies, out.Links = technologies, links
	return out, byteSize(out), nil
}

func byteSize(c Content) int {
	size := len(c.Title) + len(c.Body)
	for _, name := range c.Technologies {
		size += len(name)
	}
	for _, link := range c.Links {
		size += len(link.URL) + len(link.Label)
	}
	return size
}

func parseDate(value string) (time.Time, bool) {
	parsed, err := time.Parse(dateLayout, value)
	return parsed, err == nil
}

func validDate(value string, now time.Time) bool {
	date, ok := parseDate(value)
	if !ok {
		return false
	}
	year, month, day := now.UTC().Add(easternmostOffset).Date()
	latest := time.Date(year, month, day+1, 0, 0, 0, 0, time.UTC)
	earliest := time.Date(1970, time.January, 1, 0, 0, 0, 0, time.UTC)
	return !date.Before(earliest) && !date.After(latest)
}

func validKind(kind string) bool {
	switch kind {
	case "learning", "work", "project", "achievement", "note":
		return true
	default:
		return false
	}
}

func normalizeNewlines(s string) string {
	return strings.ReplaceAll(strings.ReplaceAll(s, "\r\n", "\n"), "\r", "\n")
}

func plainText(s string, multiline bool) bool {
	if !utf8.ValidString(s) {
		return false
	}
	for _, r := range s {
		if r == '\t' || multiline && r == '\n' {
			continue
		}
		if unicode.IsControl(r) {
			return false
		}
	}
	return true
}

func singleLine(s string) bool {
	return plainText(s, false) && !strings.ContainsAny(s, "\u2028\u2029")
}

func runesBetween(s string, low, high int) bool {
	n := utf8.RuneCountInString(s)
	return n >= low && n <= high
}

func prepareTechnologies(in []string) ([]string, bool) {
	if len(in) > MaxTechnologies {
		return nil, false
	}
	out := make([]string, 0, len(in))
	seen := make(map[string]bool, len(in))
	for _, value := range in {
		name := strings.TrimSpace(value)
		key := strings.ToLower(name)
		if !singleLine(name) || !runesBetween(name, 1, MaxTechnologyRunes) || seen[key] {
			return nil, false
		}
		seen[key] = true
		out = append(out, name)
	}
	return out, true
}

func prepareLinks(in []Link) ([]Link, bool) {
	if len(in) > MaxLinks {
		return nil, false
	}
	out := make([]Link, 0, len(in))
	for _, link := range in {
		if link.URL == "" || strings.IndexFunc(link.URL, spaceOrControl) >= 0 {
			return nil, false
		}
		address, ok := project.NormalizeLink(link.URL)
		if !ok || len(address) > MaxLinkBytes || !singleLine(link.Label) || !runesBetween(link.Label, 0, MaxLabelRunes) {
			return nil, false
		}
		out = append(out, Link{URL: address, Label: link.Label})
	}
	return out, true
}

func spaceOrControl(r rune) bool { return unicode.IsSpace(r) || unicode.IsControl(r) }
