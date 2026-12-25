package assistantguide_test

import (
	"regexp"
	"slices"
	"strings"
	"testing"

	"danny.vn/aboutme/apps/server/internal/assistantguide"
	"danny.vn/aboutme/apps/server/internal/mcpapi"
)

func TestCareerGuides_NameOnlyReadTools(t *testing.T) {
	identifier := regexp.MustCompile(`\b[a-z]+(?:_[a-z]+)+\b`)
	notTools := []string{"scope_denied"}
	for _, name := range []string{assistantguide.PlanCareerPath, assistantguide.PracticeInterview} {
		for _, language := range assistantguide.Languages() {
			t.Run(name+"/"+language, func(t *testing.T) {
				text, err := assistantguide.Text(name, language, true)
				if err != nil {
					t.Fatalf("Text: %v", err)
				}
				named := identifier.FindAllString(text, -1)
				if !slices.Contains(named, "get_skill_evidence") {
					t.Fatalf("named = %v, want get_skill_evidence", named)
				}
				for _, tool := range named {
					if !slices.Contains(notTools, tool) && !mcpapi.IsReadOnlyTool(tool) {
						t.Errorf("guide names %q, which is not a read-only tool", tool)
					}
				}
				if strings.Contains(text, "\u2014") {
					t.Error("guide holds an em dash")
				}
			})
		}
	}
}
