package mcpapi

import (
	"encoding/json"
	"maps"
	"os"
	"slices"
	"strings"
	"testing"
)

const (
	flagOffGolden  = "testdata/change_review_off.txt"
	initializeBody = `{"protocolVersion":"2025-06-18","capabilities":{},"clientInfo":{"name":"golden","version":"1"}}`
)

func flagOffAnswers(t *testing.T) string {
	t.Helper()
	handler, raw := newStaticMCPServer(t, staticAllScopes, ServerDependencies{Resumes: cannedResumes{}, Projects: cannedProjects{}, Tracks: cannedTracks{}})
	var out strings.Builder
	record := func(name, body string) { out.WriteString(name + "\t" + strings.TrimSpace(body) + "\n") }
	record("initialize", staticAnswer(t, handler, raw, "initialize", initializeBody))
	record("tools/list", staticAnswer(t, handler, raw, "tools/list", `{}`))
	record("prompts/list", staticAnswer(t, handler, raw, "prompts/list", `{}`))
	for _, name := range staticToolNames("list_proposals") {
		record(name, staticAnswer(t, handler, raw, "tools/call", `{"name":"`+name+`","arguments":`+staticToolArguments()[name]+`}`))
	}
	return out.String()
}

func TestChangeReviewOff_ToolsAndTheirShapingKeepTheirBytes(t *testing.T) {
	got := flagOffAnswers(t)
	if os.Getenv("UPDATE_GOLDEN") == "1" {
		if err := os.WriteFile(flagOffGolden, []byte(got), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	want, err := os.ReadFile(flagOffGolden)
	if err != nil {
		t.Fatal(err)
	}
	gotLines, wantLines := strings.Split(got, "\n"), strings.Split(string(want), "\n")
	if len(gotLines) != len(wantLines) {
		t.Fatalf("%d answers, want %d", len(gotLines), len(wantLines))
	}
	for i := range wantLines {
		if gotLines[i] != wantLines[i] {
			t.Errorf("answer changed:\ngot  %s\nwant %s", gotLines[i], wantLines[i])
		}
	}
}

func goldenResult(t *testing.T, name string) map[string]any {
	t.Helper()
	golden, err := os.ReadFile(flagOffGolden)
	if err != nil {
		t.Fatal(err)
	}
	for line := range strings.Lines(string(golden)) {
		tool, body, _ := strings.Cut(line, "\t")
		if tool != name {
			continue
		}
		var response struct {
			Result struct {
				Structured map[string]any `json:"structuredContent"`
			} `json:"result"`
		}
		if err = json.Unmarshal([]byte(body), &response); err != nil {
			t.Fatal(err)
		}
		return response.Result.Structured
	}
	t.Fatalf("the golden has no answer for %s", name)
	return nil
}

func sortedKeys(fields map[string]any) []string { return slices.Sorted(maps.Keys(fields)) }

func reviewFieldsIn(value any) []string {
	var found []string
	switch held := value.(type) {
	case []any:
		for _, item := range held {
			found = append(found, reviewFieldsIn(item)...)
		}
	case map[string]any:
		for name, item := range held {
			if slices.Contains([]string{"outcome", "review", "view", "reviewEnabled", "pendingChangeCount", "pendingProposalCount", "pending_changes"}, name) {
				found = append(found, name)
			}
			found = append(found, reviewFieldsIn(item)...)
		}
	}
	return found
}

func TestChangeReviewOff_RealHandlersAnswerAsBefore(t *testing.T) {
	w := newReviewWorld(t)
	w.call(t, toolStep{"update_resume_metadata", w.write(map[string]any{"title": "Hidden proposal"})})
	w.requireProposed(t, w.editProject(w.atlas.ID, w.atlas.Slug, w.atlas.Revision)[0])
	w.toolServer = startToolServer(t, w.h, false)

	resumeFields := []string{
		"createdAt", "document", "downloadEnabled", "faviconEmoji", "id", "live", "lng", "publicTitle", "revision", "schemaVersion",
		"seoGeoEnabled", "slug", "title", "updatedAt",
	}
	resumeID := map[string]any{"resume_id": w.resume.ID.String()}
	edits := w.editProject(w.atlas.ID, w.atlas.Slug, w.atlas.Revision)
	for _, step := range []toolStep{
		{"list_resumes", map[string]any{}},
		{"get_resume", resumeID},
		{"get_resume_for_comparison", resumeID},
		{"list_projects", map[string]any{}},
		{"get_project", map[string]any{"project_id": w.atlas.ID.String()}},
		{"update_resume_metadata", w.write(map[string]any{"title": "Saved title"})},
		edits[0],
	} {
		got := w.call(t, step)
		if want := goldenResult(t, step.tool); !slices.Equal(sortedKeys(got), sortedKeys(want)) {
			t.Errorf("%s answers %v, want %v", step.tool, sortedKeys(got), sortedKeys(want))
		}
		if found := reviewFieldsIn(got); len(found) > 0 {
			t.Errorf("%s shows %v", step.tool, found)
		}
		if state, ok := got["state"].(map[string]any); ok && !slices.Equal(sortedKeys(state), resumeFields) {
			t.Errorf("%s state has %v, want %v", step.tool, sortedKeys(state), resumeFields)
		}
	}
	if stored := w.storedResume(t); stored.Title != "Saved title" || stored.Revision != w.resume.Revision+2 {
		t.Fatalf("resume is %q at revision %d, want both saves", stored.Title, stored.Revision)
	}
	if revision := w.count(t, `SELECT revision FROM projects WHERE id = $1`, w.atlas.ID); int64(revision) != w.atlas.Revision+1 {
		t.Fatalf("project revision = %d", revision)
	}
}
