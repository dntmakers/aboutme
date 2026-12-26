package approval

import (
	"net/http"
	"testing"
	"time"
)

func TestSinglePage_ReadsOnlyPaginationLinks(t *testing.T) {
	const base = "<https://api.github.com/x?page="
	for name, tc := range map[string]struct {
		links []string
		ok    bool
	}{
		"no link":                {nil, true},
		"version notice":         {[]string{`<https://docs.github.com/en/rest/about-the-rest-api/api-versions>; rel="deprecation"; type="text/html"`}, true},
		"only one page":          {[]string{base + `1>; rel="first", ` + base + `1>; rel="last"`}, true},
		"next after a notice":    {[]string{`<https://docs.github.com/x>; rel="deprecation", ` + base + `2>; rel="next"`}, false},
		"next in a second field": {[]string{`<https://docs.github.com/x>; rel="deprecation"`, base + `2>; rel="next"`}, false},
		"next among relations":   {[]string{base + `2>; rel="deprecation next"`}, false},
		"next in capitals":       {[]string{base + `2>; REL="Next"`}, false},
		"last beyond one":        {[]string{base + `4>; rel="last"`}, false},
		"two page numbers":       {[]string{`<https://api.github.com/x?page=1&page=2>; rel="last"`}, false},
		"no relation":            {[]string{base + `1>; type="text/html"`}, false},
		"no brackets":            {[]string{`https://api.github.com/x?page=2; rel="next"`}, false},
		"cut short":              {[]string{base + `2>; rel="ne`}, false},
		"text after an entry":    {[]string{base + `1>; rel="first" x`}, false},
		"trailing comma":         {[]string{base + `1>; rel="first",`}, false},
	} {
		if err := SinglePage(http.Header{"Link": tc.links}); (err == nil) != tc.ok {
			t.Errorf("%s: %v", name, err)
		}
	}
}

func TestFresh_ReturnsTheDate(t *testing.T) {
	at := time.Date(2026, 12, 26, 3, 0, 0, 0, time.UTC)
	got, err := Fresh(http.Header{"Date": {at.Format(http.TimeFormat)}, "Age": {"0"}}, at.Add(12*time.Second))
	if err != nil || !got.Equal(at) {
		t.Errorf("Fresh() = %s, %v", got, err)
	}
	if _, err := Fresh(http.Header{"Date": {at.Format(http.TimeFormat)}}, at.Add(60*time.Second+time.Millisecond)); err == nil {
		t.Error("an answer older than a minute passed")
	}
}
