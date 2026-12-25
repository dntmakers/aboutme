package mcpapi

import (
	"encoding/json"
	"maps"
	"os"
	"slices"
	"strconv"
	"strings"
	"testing"

	"github.com/modelcontextprotocol/go-sdk/mcp"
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

func answerText(t *testing.T, w *reviewWorld, step toolStep) string {
	t.Helper()
	result, err := callProjectTool(w.session, step.tool, step.arguments)
	if err != nil || result.IsError || len(result.Content) != 1 {
		t.Fatalf("%s = %+v, %v", step.tool, result, err)
	}
	text, ok := result.Content[0].(*mcp.TextContent)
	if !ok {
		t.Fatalf("%s answers %T", step.tool, result.Content[0])
	}
	return text.Text
}

func rawFields(t *testing.T, body string) map[string]json.RawMessage {
	t.Helper()
	var out map[string]json.RawMessage
	if err := json.Unmarshal([]byte(body), &out); err != nil {
		t.Fatal(err)
	}
	return out
}

func TestChangeReviewOff_HiddenProposalsChangeNoAnswerByte(t *testing.T) {
	w := newReviewWorld(t)
	reviewed, off := w.toolServer, startToolServer(t, w.h, false)
	resumeID, projectID := map[string]any{"resume_id": w.resume.ID.String()}, map[string]any{"project_id": w.atlas.ID.String()}
	reads := []toolStep{
		{"list_resumes", map[string]any{}},
		{"get_resume", resumeID},
		{"get_resume_for_comparison", resumeID},
		{"get_guide", map[string]any{"guide": "review_resume", "language": "en"}},
		{"list_projects", map[string]any{}},
		{"get_project", projectID},
	}
	answers := func() []string {
		w.toolServer = off
		out := make([]string, len(reads))
		for i, step := range reads {
			out[i] = answerText(t, w, step)
		}
		return out
	}
	before := answers()
	w.toolServer = reviewed
	w.requireProposed(t, toolStep{"update_resume_metadata", w.write(map[string]any{"title": "Hidden proposal"})})
	w.requireProposed(t, w.editProject(w.atlas.ID, w.atlas.Slug, w.atlas.Revision)[0])
	for i, after := range answers() {
		if after != before[i] {
			t.Errorf("%s answers\n%s\nwant the bytes from before the proposals\n%s", reads[i].tool, after, before[i])
		}
	}

	saved := answerText(t, w, toolStep{"update_resume_metadata", w.write(map[string]any{"title": "Saved title"})})
	state := rawFields(t, answerText(t, w, toolStep{"get_resume", resumeID}))["state"]
	if want := `{"revision":"` + strconv.FormatInt(w.resume.Revision+1, 10) + `","state":` + string(state) + `}`; saved != want {
		t.Errorf("update_resume_metadata answers\n%s\nwant\n%s", saved, want)
	}
	edited := answerText(t, w, w.editProject(w.atlas.ID, w.atlas.Slug, w.atlas.Revision)[0])
	stored := rawFields(t, answerText(t, w, toolStep{"get_project", projectID}))["project"]
	want := `{"changed_resumes":[{"id":"` + w.resume.ID.String() + `","revision":"` + strconv.FormatInt(w.resume.Revision+2, 10) + `"}],"project":` +
		string(stored) + `,"revision":"` + strconv.FormatInt(w.atlas.Revision+1, 10) + `"}`
	if edited != want {
		t.Errorf("update_project answers\n%s\nwant\n%s", edited, want)
	}

	resumeFields := []string{
		"createdAt", "document", "downloadEnabled", "faviconEmoji", "id", "live", "lng", "publicTitle", "revision", "schemaVersion",
		"seoGeoEnabled", "slug", "title", "updatedAt",
	}
	for i, tool := range []string{
		"list_resumes", "get_resume", "get_resume_for_comparison", "get_guide", "list_projects", "get_project", "update_resume_metadata", "update_project",
	} {
		var got map[string]any
		if err := json.Unmarshal([]byte(append(slices.Clone(before), saved, edited)[i]), &got); err != nil {
			t.Fatal(err)
		}
		if fields := sortedKeys(goldenResult(t, tool)); !slices.Equal(sortedKeys(got), fields) {
			t.Errorf("%s answers %v, want %v", tool, sortedKeys(got), fields)
		}
		if found := reviewFieldsIn(got); len(found) > 0 {
			t.Errorf("%s shows %v", tool, found)
		}
		if held, ok := got["state"].(map[string]any); ok && !slices.Equal(sortedKeys(held), resumeFields) {
			t.Errorf("%s state has %v, want %v", tool, sortedKeys(held), resumeFields)
		}
	}
	if row := w.storedResume(t); row.Title != "Saved title" || row.Revision != w.resume.Revision+2 {
		t.Fatalf("resume is %q at revision %d, want both saves", row.Title, row.Revision)
	}
}
