package mcpapi

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"reflect"
	"sort"
	"strconv"
	"strings"
	"testing"

	"github.com/google/uuid"
	"github.com/modelcontextprotocol/go-sdk/mcp"

	"danny.vn/aboutme/apps/server/internal/assistantguide"
	"danny.vn/aboutme/apps/server/internal/resumeapi"
	"danny.vn/aboutme/apps/server/internal/resumetext"
)

func connectStaticMCP(t *testing.T, scopes string, resumes AgentExecutor) *mcp.ClientSession {
	t.Helper()
	handler, raw := newStaticMCPHandlerFor(t, scopes, resumes)
	server := httptest.NewServer(handler)
	t.Cleanup(server.Close)
	return connectMCPClient(t, server.URL, raw, "")
}

func callGuide(t *testing.T, session *mcp.ClientSession, arguments map[string]any) getGuideOutput {
	t.Helper()
	result, err := session.CallTool(context.Background(), &mcp.CallToolParams{Name: "get_guide", Arguments: arguments})
	if err != nil || result.IsError {
		t.Fatalf("get_guide = %#v, tool error = %q, error = %v", result, toolErrorText(result), err)
	}
	var output getGuideOutput
	decodeToolOutput(t, result, &output)
	return output
}

func decodeToolOutput(t *testing.T, result *mcp.CallToolResult, into any) {
	t.Helper()
	raw, err := json.Marshal(result.StructuredContent)
	if err != nil {
		t.Fatalf("marshal output: %v", err)
	}
	if err := json.Unmarshal(raw, into); err != nil {
		t.Fatalf("decode output %s: %v", raw, err)
	}
}

func TestServer_PromptAndToolReturnTheSameGuideBytes(t *testing.T) {
	session := connectStaticMCP(t, "projects:read", &recordingAgentExecutor{})
	for _, guide := range assistantguide.All() {
		for _, language := range assistantguide.Languages() {
			t.Run(guide.Name+"/"+language, func(t *testing.T) {
				want, err := assistantguide.Text(guide.Name, language, false)
				if err != nil {
					t.Fatalf("Text: %v", err)
				}
				prompt, err := session.GetPrompt(context.Background(), &mcp.GetPromptParams{
					Name: guide.Name, Arguments: map[string]string{"language": language},
				})
				if err != nil {
					t.Fatalf("GetPrompt: %v", err)
				}
				if prompt.Description != guide.Description || len(prompt.Messages) != 1 || prompt.Messages[0].Role != "user" {
					t.Fatalf("prompt = %#v", prompt)
				}
				content, ok := prompt.Messages[0].Content.(*mcp.TextContent)
				if !ok || content.Text != want {
					t.Fatalf("prompt content differs from the guide")
				}
				output := callGuide(t, session, map[string]any{"guide": guide.Name, "language": language})
				if output != (getGuideOutput{Guide: guide.Name, Language: language, Text: want}) {
					t.Fatalf("tool output differs from the guide: %#v", output)
				}
			})
		}
		vietnamese, err := assistantguide.Text(guide.Name, assistantguide.Vietnamese, false)
		if err != nil {
			t.Fatalf("Text: %v", err)
		}
		if got := callGuide(t, session, map[string]any{"guide": guide.Name}); got.Language != "vi" || got.Text != vietnamese {
			t.Fatalf("absent tool language = %q", got.Language)
		}
		prompt, err := session.GetPrompt(context.Background(), &mcp.GetPromptParams{Name: guide.Name})
		if err != nil {
			t.Fatalf("GetPrompt without language: %v", err)
		}
		if content, ok := prompt.Messages[0].Content.(*mcp.TextContent); !ok || content.Text != vietnamese {
			t.Fatalf("absent prompt language is not Vietnamese")
		}
	}
}

func TestServer_EveryPromptTakesOnlyTheLanguage(t *testing.T) {
	session := connectStaticMCP(t, "resumes:read", &recordingAgentExecutor{})
	listed, err := session.ListPrompts(context.Background(), nil)
	if err != nil {
		t.Fatalf("ListPrompts: %v", err)
	}
	names := make([]string, 0, len(listed.Prompts))
	for _, prompt := range listed.Prompts {
		names = append(names, prompt.Name)
		if len(prompt.Arguments) != 1 || prompt.Arguments[0].Name != "language" || prompt.Arguments[0].Required {
			t.Errorf("prompt %q arguments = %#v", prompt.Name, prompt.Arguments)
		}
		guide, ok := assistantguide.Lookup(prompt.Name)
		if !ok || prompt.Title != guide.Title || prompt.Description != guide.Description {
			t.Errorf("prompt %q does not match the registry", prompt.Name)
		}
	}
	want := assistantguide.Names()
	sort.Strings(want)
	sort.Strings(names)
	if !reflect.DeepEqual(names, want) {
		t.Fatalf("prompts = %v, want %v", names, want)
	}
}

func TestServer_PromptRefusalsNeverRepeatTheInput(t *testing.T) {
	handler, raw := newStaticMCPHandler(t)
	const marker = "zzmarker"
	for name, tc := range map[string]struct{ params, message string }{
		"language":         {`{"name":"review_resume","arguments":{"language":"zzmarker"}}`, "validation_failed"},
		"french":           {`{"name":"review_resume","arguments":{"language":"fr"}}`, "validation_failed"},
		"extra argument":   {`{"name":"review_resume","arguments":{"language":"en","zzmarker":"zzmarker"}}`, "validation_failed"},
		"wrong typed":      {`{"name":"review_resume","arguments":{"language":{"zzmarker":1}}}`, "validation_failed"},
		"wrong typed list": {`{"name":"review_resume","arguments":["zzmarker"]}`, "validation_failed"},
		"duplicate":        {`{"name":"review_resume","arguments":{"zzmarker":5},"arguments":{}}`, ""},
		"unknown prompt":   {`{"name":"zzmarker"}`, "unknown prompt"},
	} {
		t.Run(name, func(t *testing.T) {
			served := startMCPExchange(t, handler, raw, mcpExchange{
				version: "2025-06-18",
				body:    `{"jsonrpc":"2.0","id":1,"method":"prompts/get","params":` + tc.params + `}`,
			})
			<-served.done
			body := served.recorder.Body.String()
			if strings.Contains(body, marker) {
				t.Fatalf("response repeats the input: %s", body)
			}
			if tc.message == "" {
				return
			}
			var response struct {
				Error struct {
					Code    int    `json:"code"`
					Message string `json:"message"`
				} `json:"error"`
			}
			if err := json.Unmarshal(served.recorder.Body.Bytes(), &response); err != nil {
				t.Fatalf("decode %q: %v", body, err)
			}
			if response.Error.Code != -32602 || response.Error.Message != tc.message {
				t.Fatalf("error = %#v in %s", response.Error, body)
			}
		})
	}
}

func TestServer_PromptGetSpendsTheToolAllowance(t *testing.T) {
	handler, raw := newStaticMCPHandler(t)
	for name, method := range map[string]string{
		"exact key":       `"method":"prompts/get"`,
		"shadowed method": `"method":"prompts/get","Method":"ping"`,
	} {
		if got := jsonRPCMethod([]byte(`{` + method + `}`)); got != methodGetPrompt {
			t.Fatalf("%s: method = %q", name, got)
		}
	}
	for call := 1; call <= 121; call++ {
		served := startMCPExchange(t, handler, raw, mcpExchange{
			version: "2025-06-18",
			body:    `{"jsonrpc":"2.0","id":` + strconv.Itoa(call) + `,"method":"prompts/get","params":{"name":"review_resume"}}`,
		})
		<-served.done
		want := http.StatusOK
		if call == 121 {
			want = http.StatusTooManyRequests
		}
		if served.recorder.Code != want {
			t.Fatalf("call %d = %d %q, want %d", call, served.recorder.Code, served.recorder.Body.String(), want)
		}
	}
}

func TestServer_InstructionsStartWithTheGuide(t *testing.T) {
	session := connectStaticMCP(t, "resumes:read", &recordingAgentExecutor{})
	const first = "For a resume review, a job post comparison, a career plan or interview practice, call get_guide first and follow it. "
	if got := session.InitializeResult().Instructions; !strings.HasPrefix(got, first) {
		t.Fatalf("instructions = %q", got)
	}
}

func toolInputSchema(t *testing.T, session *mcp.ClientSession, name string) map[string]any {
	t.Helper()
	listed, err := session.ListTools(context.Background(), nil)
	if err != nil {
		t.Fatalf("ListTools: %v", err)
	}
	for _, tool := range listed.Tools {
		if tool.Name == name {
			schema, ok := tool.InputSchema.(map[string]any)
			if !ok {
				t.Fatalf("%s input schema = %T", name, tool.InputSchema)
			}
			return schema
		}
	}
	t.Fatalf("tool %q is not listed", name)
	return nil
}

func TestServer_GuideAndComparisonInputsAreClosed(t *testing.T) {
	executor := &recordingAgentExecutor{}
	session := connectStaticMCP(t, "resumes:read", executor)
	for name, properties := range map[string][]string{
		"get_guide":                 {"guide", "language"},
		"get_resume_for_comparison": {"resume_id"},
	} {
		schema := toolInputSchema(t, session, name)
		listed, ok := schema["properties"].(map[string]any)
		if !ok || len(listed) != len(properties) || schema["additionalProperties"] != false {
			t.Fatalf("%s schema = %#v", name, schema)
		}
		for _, property := range properties {
			if _, ok := listed[property]; !ok {
				t.Fatalf("%s lacks %q", name, property)
			}
		}
	}
	for name, call := range map[string]mcp.CallToolParams{
		"long id":        {Name: "get_resume_for_comparison", Arguments: map[string]any{"resume_id": strings.Repeat("a", 1000)}},
		"not a uuid":     {Name: "get_resume_for_comparison", Arguments: map[string]any{"resume_id": strings.Repeat("a", 36)}},
		"extra property": {Name: "get_resume_for_comparison", Arguments: map[string]any{"resume_id": uuid.NewString(), "job_post": "text"}},
		"unknown guide":  {Name: "get_guide", Arguments: map[string]any{"guide": "score_resume"}},
		"french":         {Name: "get_guide", Arguments: map[string]any{"guide": "review_resume", "language": "fr"}},
		"guide text":     {Name: "get_guide", Arguments: map[string]any{"guide": "review_resume", "job_post": "text"}},
	} {
		t.Run(name, func(t *testing.T) {
			result, err := session.CallTool(context.Background(), &call)
			if err != nil || !result.IsError || toolErrorText(result) != "validation_failed" {
				t.Fatalf("result = %#v, tool error = %q, error = %v", result, toolErrorText(result), err)
			}
		})
	}
	if calls := executor.snapshotCalls(); len(calls) != 0 {
		t.Fatalf("a refused input reached the store: %#v", calls)
	}
}

func TestServer_ComparisonReadsOneResumeAndNeedsTheReadScope(t *testing.T) {
	id := "018f5b6a-9a3e-7c21-8b1e-000000000001"
	executor := &recordingAgentExecutor{responses: map[resumeapi.AgentOperation]resumeapi.AgentResponse{
		resumeapi.AgentGetResume: {Status: http.StatusOK, Header: make(http.Header), Body: []byte(`{"data":{` +
			`"id":"` + id + `","revision":"12","title":"Backend 2026","lng":"en","slug":"secret-slug",` +
			`"document":{"schemaVersion":6,"personalDetails":{"fullName":"secret-name","headline":"Backend engineer"},` +
			`"content":{"work":{"sectionType":"work","entries":[{"id":"w1","jobTitle":"Engineer",` +
			`"description":"<p>Built the API.</p>"}]}},` +
			`"customization":{"layout":{"columns":1,"sections":{"main":["work"],"sidebar":[]}}}}}}`)},
	}}
	session := connectStaticMCP(t, "resumes:read", executor)
	result, err := session.CallTool(context.Background(), &mcp.CallToolParams{
		Name: "get_resume_for_comparison", Arguments: map[string]any{"resume_id": id},
	})
	if err != nil || result.IsError {
		t.Fatalf("comparison = %#v, tool error = %q, error = %v", result, toolErrorText(result), err)
	}
	var got resumetext.Comparison
	decodeToolOutput(t, result, &got)
	want := resumetext.Comparison{
		ResumeID: id, Revision: "12", Title: "Backend 2026", Language: "en", Headline: "Backend engineer",
		Sections: []resumetext.Section{{SectionKey: "work", SectionType: "work", Entries: []resumetext.Entry{
			{EntryID: "w1", Title: "Engineer", Lines: []string{"Built the API."}},
		}}},
	}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("comparison = %#v, want %#v", got, want)
	}
	calls := executor.snapshotCalls()
	if len(calls) != 1 || calls[0].Operation != resumeapi.AgentGetResume || calls[0].ResumeID != id {
		t.Fatalf("calls = %#v", calls)
	}

	refused := &recordingAgentExecutor{}
	narrow := connectStaticMCP(t, "projects:read", refused)
	denied, err := narrow.CallTool(context.Background(), &mcp.CallToolParams{
		Name: "get_resume_for_comparison", Arguments: map[string]any{"resume_id": id},
	})
	if err != nil || !denied.IsError || toolErrorText(denied) != "scope_denied" || len(refused.snapshotCalls()) != 0 {
		t.Fatalf("denied = %#v, tool error = %q, error = %v", denied, toolErrorText(denied), err)
	}
}

func TestServer_EveryToolHasATitleAndFourAnnotations(t *testing.T) {
	handler, raw := newStaticMCPHandler(t)
	served := startMCPExchange(t, handler, raw, mcpExchange{
		version: "2025-06-18", body: `{"jsonrpc":"2.0","id":1,"method":"tools/list"}`,
	})
	<-served.done
	var response struct {
		Result struct {
			Tools []struct {
				Name        string          `json:"name"`
				Title       string          `json:"title"`
				Annotations map[string]bool `json:"annotations"`
			} `json:"tools"`
		} `json:"result"`
	}
	if err := json.Unmarshal(served.recorder.Body.Bytes(), &response); err != nil {
		t.Fatalf("decode %q: %v", served.recorder.Body.String(), err)
	}
	if len(response.Result.Tools) != 30 {
		t.Fatalf("registry has %d tools, want 30", len(response.Result.Tools))
	}
	read := []bool{true, false, false, true}
	create := []bool{false, false, false, false}
	write := []bool{false, true, true, true}
	privateWrite := []bool{false, true, false, true}
	want := map[string][]bool{
		"list_resumes": read, "get_resume": read, "get_photo": read, "list_projects": read,
		"get_project": read, "get_guide": read, "get_resume_for_comparison": read,
		"get_skill_evidence": read,
		"create_resume":      create, "create_project": create,
		"list_track_entries": read, "get_track_entry": read, "create_track_entry": create,
		"update_track_entry": privateWrite, "delete_track_entry": privateWrite,
		"link_project":  {false, false, true, true},
		"delete_resume": write, "update_resume_metadata": write, "upsert_entry": write, "delete_entry": write,
		"update_section": write, "update_structure": write, "update_personal_details": write,
		"update_customization": write, "upload_photo": write, "update_photo_crop": write, "delete_photo": write,
		"update_project": write, "delete_project": write, "refresh_project_entry": write,
	}
	keys := []string{"readOnlyHint", "destructiveHint", "openWorldHint", "idempotentHint"}
	for _, tool := range response.Result.Tools {
		values, ok := want[tool.Name]
		if !ok || tool.Title == "" || len(tool.Annotations) != len(keys) {
			t.Errorf("tool %q title = %q annotations = %v", tool.Name, tool.Title, tool.Annotations)
			continue
		}
		for i, key := range keys {
			if value, present := tool.Annotations[key]; !present || value != values[i] {
				t.Errorf("tool %q %s = %v present = %t, want %v", tool.Name, key, value, present, values[i])
			}
		}
	}
}
