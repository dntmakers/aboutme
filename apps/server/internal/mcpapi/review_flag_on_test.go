package mcpapi

import (
	"encoding/json"
	"maps"
	"net/http"
	"reflect"
	"slices"
	"strings"
	"testing"

	"danny.vn/aboutme/apps/server/internal/projectapi"
	"danny.vn/aboutme/apps/server/internal/resumeapi"
)

type underReview string

const (
	reviewReads    underReview = "reads"
	reviewSaves    underReview = "saves"
	reviewProposes underReview = "proposes"
	reviewRefuses  underReview = "refuses"
	reviewPrivate  underReview = "writes private entries, not under review"
)

func toolsUnderReview() map[string]underReview {
	return map[string]underReview{
		"list_resumes": reviewReads, "get_resume": reviewReads, "get_photo": reviewReads, "list_projects": reviewReads,
		"get_project": reviewReads, "get_guide": reviewReads, "get_resume_for_comparison": reviewReads, "list_proposals": reviewReads,
		"get_skill_evidence": reviewReads, "list_track_entries": reviewReads, "get_track_entry": reviewReads,
		"create_track_entry": reviewPrivate, "update_track_entry": reviewPrivate, "delete_track_entry": reviewPrivate,
		"create_resume": reviewSaves, "create_project": reviewSaves,
		"update_resume_metadata": reviewProposes, "update_personal_details": reviewProposes, "update_customization": reviewProposes,
		"upsert_entry": reviewProposes, "delete_entry": reviewProposes, "update_section": reviewProposes, "update_structure": reviewProposes,
		"link_project": reviewProposes, "refresh_project_entry": reviewProposes, "update_photo_crop": reviewProposes, "delete_photo": reviewProposes,
		"update_project": reviewProposes, "delete_project": reviewProposes,
		"upload_photo": reviewRefuses, "delete_resume": reviewRefuses,
	}
}

type listedTool struct {
	Name         string          `json:"name"`
	Title        string          `json:"title"`
	Annotations  map[string]bool `json:"annotations"`
	InputSchema  any             `json:"inputSchema"`
	OutputSchema struct {
		Properties map[string]any `json:"properties"`
		Required   []string       `json:"required"`
	} `json:"outputSchema"`
}

func staticTools(t *testing.T, changeReview bool) map[string]listedTool {
	t.Helper()
	handler, raw := newStaticMCPServer(t, staticAllScopes, ServerDependencies{
		Resumes: cannedResumes{}, Projects: cannedProjects{}, ChangeReviewEnabled: changeReview,
	})
	var response struct {
		Result struct {
			Tools []listedTool `json:"tools"`
		} `json:"result"`
	}
	if err := json.Unmarshal([]byte(staticAnswer(t, handler, raw, "tools/list", `{}`)), &response); err != nil {
		t.Fatal(err)
	}
	out := map[string]listedTool{}
	for _, tool := range response.Result.Tools {
		out[tool.Name] = tool
	}
	return out
}

func staticCall(t *testing.T, scopes string, resumes AgentExecutor, name string) (map[string]any, string) {
	t.Helper()
	return staticProjectCall(t, scopes, resumes, cannedProjects{}, name)
}

func staticProjectCall(t *testing.T, scopes string, resumes AgentExecutor, projects cannedProjects, name string) (map[string]any, string) {
	t.Helper()
	handler, raw := newStaticMCPServer(t, scopes, ServerDependencies{
		Resumes: resumes, Projects: projects, ChangeReviewEnabled: true,
	})
	body := staticAnswer(t, handler, raw, "tools/call", `{"name":"`+name+`","arguments":`+staticToolArguments()[name]+`}`)
	var response struct {
		Result struct {
			IsError bool `json:"isError"`
			Content []struct {
				Text string `json:"text"`
			} `json:"content"`
			Structured map[string]any `json:"structuredContent"`
		} `json:"result"`
	}
	if err := json.Unmarshal([]byte(body), &response); err != nil {
		t.Fatal(err)
	}
	if response.Result.IsError {
		if len(response.Result.Content) != 1 {
			t.Fatalf("%s answered %s", name, body)
		}
		return nil, response.Result.Content[0].Text
	}
	return response.Result.Structured, ""
}

const (
	staticView         = `{"title":"Proposed","lng":"en","document":{"schemaVersion":6,"personalDetails":{"fullName":"An","headline":"Proposed"},"content":{}}}`
	staticProposedBody = `{"data":{"outcome":"proposed","resume":` + staticStored + `,"view":` + staticView + `}}`
	staticReviewedRead = `{"data":` + staticStored + `,"review":{"effective":true},"view":` + staticView + `}`

	staticProjectView      = `{"slug":"atlas","document":{"defaultLanguage":"en","text":{"en":{"name":"Proposed"}}}}`
	staticProposedProject  = `{"data":{"outcome":"proposed","project":` + staticLibrary + `,"view":` + staticProjectView + `,"changedResumes":[]}}`
	staticProposedDeletion = `{"data":{"outcome":"proposed","changedResumes":[]}}`
	staticReviewedProject  = `{"data":` + staticLibrary + `,"review":{"effective":true},"view":` + staticProjectView + `}`
)

func TestChangeReviewOn_EveryToolDeclaresItsBehavior(t *testing.T) {
	tools := staticTools(t, true)
	if got, want := slices.Sorted(maps.Keys(tools)), slices.Sorted(maps.Keys(toolsUnderReview())); !slices.Equal(got, want) {
		t.Fatalf("tools = %v, want %v", got, want)
	}
	if len(tools) != 31 {
		t.Fatalf("registry has %d tools, want 31", len(tools))
	}
	for name, behavior := range toolsUnderReview() {
		tool := tools[name]
		if tool.Title == "" || len(tool.Annotations) != 4 || tool.Annotations["readOnlyHint"] != (behavior == reviewReads) {
			t.Errorf("%s: title %q, annotations %v", name, tool.Title, tool.Annotations)
		}
		if _, ok := tool.OutputSchema.Properties["outcome"]; ok == (behavior == reviewReads || behavior == reviewPrivate) {
			t.Errorf("%s: outcome in the output schema = %t", name, ok)
		}
	}
}

func TestChangeReviewOn_InputsStayAsTheyWere(t *testing.T) {
	before, after := staticTools(t, false), staticTools(t, true)
	if _, ok := before["list_proposals"]; ok || len(before) != 30 {
		t.Fatalf("registry with the flag off has %d tools", len(before))
	}
	sourced := []string{"update_personal_details", "update_project", "upsert_entry"}
	for name, tool := range before {
		input := after[name].InputSchema
		if slices.Contains(sourced, name) {
			input = withoutSource(t, name, input)
		}
		if !reflect.DeepEqual(tool.InputSchema, input) {
			t.Errorf("%s changed its input schema: %v, was %v", name, input, tool.InputSchema)
		}
		for field := range tool.OutputSchema.Properties {
			if _, ok := after[name].OutputSchema.Properties[field]; !ok {
				t.Errorf("%s lost the output field %s", name, field)
			}
		}
	}
}

func TestChangeReviewOn_InstructionsPrecedePublishing(t *testing.T) {
	off, on := serverInstructions(false), serverInstructions(true)
	if on != strings.Replace(off, publishingInstructions, reviewInstructions+publishingInstructions, 1) || !strings.HasSuffix(on, publishingInstructions) {
		t.Fatalf("instructions = %q", on)
	}
	for _, name := range []string{"review.effective", "view", "outcome proposed", "list_proposals", "owner_review_required", "proposal_limit"} {
		if !strings.Contains(on, name) || name != "view" && strings.Contains(off, name) {
			t.Errorf("instructions mention %q with the flag on: %t, off: %t", name, strings.Contains(on, name), strings.Contains(off, name))
		}
	}
}

func TestChangeReviewOn_WritesReportWhetherTheySaved(t *testing.T) {
	proposed := cannedResumes{}
	for _, operation := range proposingOperations() {
		proposed[operation] = staticProposedBody
	}
	for name, behavior := range toolsUnderReview() {
		if behavior == reviewReads || behavior == reviewPrivate {
			continue
		}
		saved, code := staticCall(t, staticAllScopes, cannedResumes{}, name)
		if code != "" || saved["outcome"] != "saved" || saved["view"] != nil {
			t.Errorf("%s saved = %v %q", name, saved, code)
		}
		if behavior != reviewProposes || name == "update_project" || name == "delete_project" {
			continue
		}
		got, code := staticCall(t, staticAllScopes, proposed, name)
		if code != "" || got["outcome"] != "proposed" || got["revision"] != "7" {
			t.Fatalf("%s proposed = %v %q", name, got, code)
		}
		if !reflect.DeepEqual(got["state"], saved["state"]) || headlineOf(got["state"]) != "Stored" || headlineOf(got["view"]) != "Proposed" {
			t.Errorf("%s state = %v, view = %v", name, got["state"], got["view"])
		}
		requireNoOwnerFields(t, name, got["state"])
	}
}

func TestChangeReviewOn_TrackToolsAnswerAsWithReviewOff(t *testing.T) {
	answers := map[bool]map[string]string{false: {}, true: {}}
	for reviewing, byTool := range answers {
		handler, raw := newStaticMCPServer(t, staticAllScopes, ServerDependencies{
			Resumes: cannedResumes{}, Projects: cannedProjects{}, Tracks: cannedTracks{}, ChangeReviewEnabled: reviewing,
		})
		for _, name := range trackToolNames {
			byTool[name] = staticAnswer(t, handler, raw, "tools/call", `{"name":"`+name+`","arguments":`+staticToolArguments()[name]+`}`)
			if strings.Contains(byTool[name], `"isError":true`) {
				t.Errorf("%s = %s", name, byTool[name])
			}
		}
	}
	if !maps.Equal(answers[true], answers[false]) {
		t.Fatalf("with review on %v, off %v", answers[true], answers[false])
	}
}

func staticJSON(t *testing.T, raw string) map[string]any {
	t.Helper()
	var out map[string]any
	if err := json.Unmarshal([]byte(raw), &out); err != nil {
		t.Fatal(err)
	}
	return out
}

func TestChangeReviewOn_ProjectEditsReportWhetherTheySaved(t *testing.T) {
	proposed := cannedProjects{
		projectapi.AgentUpdateProject: staticProposedProject, projectapi.AgentDeleteProject: staticProposedDeletion,
		projectapi.AgentGetProject: staticReviewedProject,
	}
	got, code := staticProjectCall(t, staticAllScopes, cannedResumes{}, proposed, "update_project")
	if code != "" || got["outcome"] != "proposed" || !reflect.DeepEqual(got["project"], staticJSON(t, staticLibrary)) ||
		!reflect.DeepEqual(got["view"], staticJSON(t, staticProjectView)) || !reflect.DeepEqual(got["changed_resumes"], []any{}) {
		t.Fatalf("update_project = %v %q", got, code)
	}
	got, code = staticProjectCall(t, staticAllScopes, cannedResumes{}, proposed, "delete_project")
	if code != "" || got["outcome"] != "proposed" || got["deleted"] != false || !reflect.DeepEqual(got["changed_resumes"], []any{}) {
		t.Fatalf("delete_project = %v %q", got, code)
	}
	got, code = staticProjectCall(t, staticAllScopes, cannedResumes{}, proposed, "get_project")
	if code != "" || !reflect.DeepEqual(got["review"], map[string]any{"effective": true}) || !reflect.DeepEqual(got["view"], staticJSON(t, staticProjectView)) ||
		!reflect.DeepEqual(got["project"], staticJSON(t, staticLibrary)) {
		t.Fatalf("get_project = %v %q", got, code)
	}
	if got, code = staticCall(t, staticAllScopes, cannedResumes{}, "delete_project"); code != "" || got["outcome"] != "saved" || got["deleted"] != true {
		t.Fatalf("saved delete_project = %v %q", got, code)
	}
	if got, code = staticCall(t, staticAllScopes, cannedResumes{}, "get_project"); code != "agent_access_unavailable" {
		t.Fatalf("get_project without its review state = %v %q", got, code)
	}
	noView := cannedProjects{projectapi.AgentUpdateProject: `{"data":{"outcome":"proposed","project":` + staticLibrary + `,"changedResumes":[]}}`}
	if got, code = staticProjectCall(t, staticAllScopes, cannedResumes{}, noView, "update_project"); code != "agent_access_unavailable" {
		t.Fatalf("a proposed update without its view = %v %q", got, code)
	}
}

func proposingOperations() []resumeapi.AgentOperation {
	return []resumeapi.AgentOperation{
		resumeapi.AgentUpdateResumeMetadata, resumeapi.AgentUpdatePersonalDetails, resumeapi.AgentUpdateCustomization,
		resumeapi.AgentUpsertEntry, resumeapi.AgentDeleteEntry, resumeapi.AgentUpdateSection, resumeapi.AgentUpdateStructure,
		resumeapi.AgentLinkProject, resumeapi.AgentRefreshProjectEntry, resumeapi.AgentUpdatePhotoCrop, resumeapi.AgentDeletePhoto,
	}
}

func headlineOf(value any) any {
	for _, name := range []string{"document", "personalDetails", "headline"} {
		fields, ok := value.(map[string]any)
		if !ok {
			return nil
		}
		value = fields[name]
	}
	return value
}

func requireNoOwnerFields(t *testing.T, name string, value any) {
	t.Helper()
	fields, ok := value.(map[string]any)
	if !ok {
		t.Fatalf("%s returned %v", name, value)
	}
	for _, field := range []string{"signInToView", "showcase", "reviewEnabled", "pendingChangeCount"} {
		if _, present := fields[field]; present {
			t.Errorf("%s shows %s", name, field)
		}
	}
}

func TestChangeReviewOn_ReadsCarryTheAssistantsView(t *testing.T) {
	resumes := cannedResumes{
		resumeapi.AgentGetResume: staticReviewedRead,
		resumeapi.AgentListResumes: `{"data":[{` + staticSummary +
			`,"review":{"effective":true,"pending_changes":2},"view":{"title":"Proposed","lng":"en"}}]}`,
	}
	read, code := staticCall(t, staticAllScopes, resumes, "get_resume")
	if code != "" || headlineOf(read["state"]) != "Stored" || headlineOf(read["view"]) != "Proposed" ||
		!reflect.DeepEqual(read["review"], map[string]any{"effective": true}) {
		t.Fatalf("get_resume = %v %q", read, code)
	}
	requireNoOwnerFields(t, "get_resume", read["state"])

	listed, code := staticCall(t, staticAllScopes, resumes, "list_resumes")
	items, ok := listed["resumes"].([]any)
	if code != "" || !ok || len(items) != 1 {
		t.Fatalf("list_resumes = %v %q", listed, code)
	}
	item, ok := items[0].(map[string]any)
	if !ok || item["title"] != "Backend" || !reflect.DeepEqual(item["review"], map[string]any{"effective": true, "pending_changes": float64(2)}) ||
		!reflect.DeepEqual(item["view"], map[string]any{"title": "Proposed", "lng": "en"}) {
		t.Fatalf("listed resume = %v", item)
	}
	requireNoOwnerFields(t, "list_resumes", item)

	compared, code := staticCall(t, staticAllScopes, resumes, "get_resume_for_comparison")
	if code != "" || compared["headline"] != "Proposed" || compared["title"] != "Proposed" || compared["revision"] != "7" {
		t.Fatalf("comparison = %v %q", compared, code)
	}
	plain := cannedResumes{resumeapi.AgentGetResume: `{"data":` + staticStored + `,"review":{"effective":false}}`}
	if read, code = staticCall(t, staticAllScopes, plain, "get_resume"); code != "" || len(read) != 2 {
		t.Fatalf("get_resume without a proposal = %v %q", read, code)
	}
}

func TestChangeReviewOn_ReadWithoutItsReviewStateFails(t *testing.T) {
	if read, code := staticCall(t, staticAllScopes, cannedResumes{}, "get_resume"); code != "agent_access_unavailable" {
		t.Fatalf("get_resume = %v %q", read, code)
	}
}

func TestListProposals_NeedsTheReadScopeAndReturnsOutcomes(t *testing.T) {
	proposal := `{"id":"018f5b6a-9a3e-7c21-8b1e-0000000000d1","kind":"resume","resume_id":"` + staticResumeID + `","state":"pending",` +
		`"created_at":"2026-12-25T09:00:00Z","expires_at":"2027-01-08T09:00:00Z","changes":[{"id":"018f5b6a-9a3e-7c21-8b1e-0000000000e1",` +
		`"state":"stale","parts":["personal:headline"],"updated_at":"2026-12-25T09:00:00Z"}]}`
	resumes := cannedResumes{resumeapi.AgentListProposals: `{"data":{"proposals":[` + proposal + `]}}`}
	got, code := staticCall(t, "resumes:read", resumes, "list_proposals")
	var want map[string]any
	if err := json.Unmarshal([]byte(`{"proposals":[`+proposal+`]}`), &want); err != nil {
		t.Fatal(err)
	}
	if code != "" || !reflect.DeepEqual(got, want) {
		t.Fatalf("list_proposals = %v %q, want %v", got, code, want)
	}
	if _, code = staticCall(t, "projects:read projects:write", resumes, "list_proposals"); code != "scope_denied" {
		t.Fatalf("list_proposals without resumes:read = %q", code)
	}
	resumes[resumeapi.AgentListProposals] = `{"data":{"proposals":[]}}`
	if got, code = staticCall(t, "resumes:read", resumes, "list_proposals"); code != "" || !reflect.DeepEqual(got, map[string]any{"proposals": []any{}}) {
		t.Fatalf("empty list_proposals = %v %q", got, code)
	}
}

func TestReviewErrorsStayClosed(t *testing.T) {
	for _, code := range []string{"owner_review_required", "proposal_limit"} {
		response := resumeapi.AgentResponse{Status: http.StatusConflict, Body: []byte(`{"error":{"code":"` + code + `","message":"must not escape"}}`)}
		if got := mapAgentResponseError(response).Error(); got != code {
			t.Errorf("mapAgentResponseError(%s) = %q", code, got)
		}
		if got := closedToolError(code).Error(); got != code {
			t.Errorf("closedToolError(%s) = %q", code, got)
		}
	}
}

func TestReplayedProposalKeepsTheOldShapeWithTheFlagOff(t *testing.T) {
	handler, raw := newStaticMCPServer(t, staticAllScopes, ServerDependencies{
		Resumes: cannedResumes{resumeapi.AgentDeletePhoto: staticProposedBody},
		Projects: cannedProjects{
			projectapi.AgentUpdateProject: staticProposedProject, projectapi.AgentDeleteProject: staticProposedDeletion,
		},
	})
	for name, keeps := range map[string]string{"delete_photo": "Stored", "update_project": "Atlas", "delete_project": `"deleted":false`} {
		body := staticAnswer(t, handler, raw, "tools/call", `{"name":"`+name+`","arguments":`+staticToolArguments()[name]+`}`)
		if strings.Contains(body, "Proposed") || strings.Contains(body, "outcome") || !strings.Contains(body, keeps) {
			t.Errorf("%s = %s", name, body)
		}
	}
}

func TestChangeReviewOn_NoToolHoldsAnOwnerDecision(t *testing.T) {
	for name, tool := range staticTools(t, true) {
		words := append(projectToolSchemaPropertyNames(tool.InputSchema), name)
		for _, word := range words {
			for _, owned := range []string{"accept", "reject", "restore", "checkpoint", "reviewenabled", "review_enabled", "proposal_id", "grant"} {
				if strings.Contains(strings.ToLower(word), owned) {
					t.Errorf("tool %s offers %q", name, word)
				}
			}
		}
	}
}

func withoutSource(t *testing.T, name string, schema any) any {
	t.Helper()
	object, ok := schema.(map[string]any)
	if !ok {
		t.Fatalf("%s input schema = %v", name, schema)
	}
	properties, ok := object["properties"].(map[string]any)
	if !ok || properties["source"] == nil {
		t.Fatalf("%s takes no source: %v", name, object)
	}
	trimmed, out := maps.Clone(properties), maps.Clone(object)
	delete(trimmed, "source")
	out["properties"] = trimmed
	return out
}
