package mcpapi

import (
	"os"
	"strings"
	"testing"
)

const (
	flagOffGolden  = "testdata/change_review_off.txt"
	initializeBody = `{"protocolVersion":"2025-06-18","capabilities":{},"clientInfo":{"name":"golden","version":"1"}}`
)

func flagOffAnswers(t *testing.T) string {
	t.Helper()
	handler, raw := newStaticMCPServer(t, staticAllScopes, ServerDependencies{Resumes: cannedResumes{}, Projects: cannedProjects{}})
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

func TestChangeReviewOff_EveryAnswerKeepsItsBytes(t *testing.T) {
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
