package assistantguide

import (
	"errors"
	"os"
	"regexp"
	"strings"
	"testing"
	"unicode/utf8"
)

const maxGuideBytes = 16 << 10

func TestText_IsTheBlocksInOrderJoinedByOneEmptyLine(t *testing.T) {
	wantBlocks := map[string][]string{
		ReviewResume:      {"rules", "review_resume", "rubric"},
		CompareJobPost:    {"rules", "compare_job_post"},
		PlanCareerPath:    {"rules", "plan_career_path"},
		PracticeInterview: {"rules", "practice_interview"},
	}
	if got := len(All()); got != len(wantBlocks) {
		t.Fatalf("registry has %d guides, want %d", got, len(wantBlocks))
	}
	for _, guide := range All() {
		for _, language := range Languages() {
			t.Run(guide.Name+"/"+language, func(t *testing.T) {
				parts := make([]string, 0, len(wantBlocks[guide.Name]))
				for _, block := range wantBlocks[guide.Name] {
					content, err := os.ReadFile("text/" + block + "." + language + ".md")
					if err != nil {
						t.Fatalf("read block: %v", err)
					}
					if !strings.HasSuffix(string(content), "\n") || strings.HasSuffix(string(content), "\n\n") {
						t.Fatalf("block %s does not end with exactly one newline", block)
					}
					parts = append(parts, string(content))
				}
				got, err := Text(guide.Name, language)
				if err != nil {
					t.Fatalf("Text: %v", err)
				}
				if got != strings.Join(parts, "\n") {
					t.Fatalf("text differs from the joined blocks")
				}
				if len(got) > maxGuideBytes || !utf8.ValidString(got) {
					t.Fatalf("size = %d, valid UTF-8 = %t", len(got), utf8.ValidString(got))
				}
			})
		}
	}
}

func TestText_RefusesAnUnknownNameOrLanguage(t *testing.T) {
	for name, input := range map[string][2]string{
		"unknown name":     {"score_resume", English},
		"unknown language": {ReviewResume, "fr"},
		"empty language":   {ReviewResume, ""},
		"path":             {"../guide", English},
	} {
		t.Run(name, func(t *testing.T) {
			if _, err := Text(input[0], input[1]); !errors.Is(err, ErrUnknown) {
				t.Fatalf("Text error = %v, want ErrUnknown", err)
			}
		})
	}
}

func TestRegistry_NamesFollowTheNamingRules(t *testing.T) {
	name := regexp.MustCompile(`^[a-z]+(_[a-z]+)+$`)
	for _, guide := range All() {
		if !name.MatchString(guide.Name) || len(guide.Name) > 40 {
			t.Errorf("guide name %q breaks the naming rule", guide.Name)
		}
		if !strings.Contains(guide.Title, " / ") || !strings.Contains(guide.Description, " / ") {
			t.Errorf("guide %q title or description lacks a language", guide.Name)
		}
	}
}
