package mcpapi

import (
	"context"
	"net/http"
	"slices"
	"testing"

	"danny.vn/aboutme/apps/server/internal/projectapi"
	"danny.vn/aboutme/apps/server/internal/resumeapi"
	"danny.vn/aboutme/apps/server/internal/trackapi"
)

const (
	staticAllScopes = "resumes:read resumes:write projects:read projects:write tracks:read tracks:write"
	staticResumeID  = "018f5b6a-9a3e-7c21-8b1e-000000000010"
	staticProjectID = "018f5b6a-9a3e-7c21-8b1e-000000000020"
	staticEntryID   = "018f5b6a-9a3e-7c21-8b1e-000000000030"
	staticTrackID   = "018f5b6a-9a3e-7c21-8b1e-000000000050"
	staticKey       = "018f5b6a-9a3e-7c21-8b1e-000000000040"
	staticKeyed     = `"idempotency_key":"` + staticKey + `",`
	staticResume    = `"resume_id":"` + staticResumeID + `"`
	staticWrite     = staticKeyed + staticResume + `,"revision":"7"`
	staticProject   = `"project_id":"` + staticProjectID + `"`
	staticEdit      = staticKeyed + staticProject + `,"revision":"3"`
	staticDocument  = `{"defaultLanguage":"en","text":{"en":{"name":"Atlas"}}}`
	staticSummary   = `"id":"` + staticResumeID + `","revision":"7","title":"Backend","lng":"en","live":true,` +
		`"signInToView":false,"reviewEnabled":true,"pendingChangeCount":4,"showcase":null`
	staticStored  = `{` + staticSummary + `,"document":{"schemaVersion":6,"personalDetails":{"fullName":"An","headline":"Stored"},"content":{}}}`
	staticLibrary = `{"id":"` + staticProjectID + `","slug":"atlas","revision":"3","document":` + staticDocument + `,"linkedResumeIds":[]}`
	staticTrack   = `{"id":"` + staticTrackID + `","date":"2026-01-02","kind":"learning","title":"Indexes","body":"","technologies":["Go"],` +
		`"links":[],"projectId":null,"createdBy":"agent","updatedBy":"agent","revision":"1"}`
	staticTrackEdit = staticKeyed + `"entry_id":"` + staticTrackID + `","revision":"1"`
	staticNewTrack  = `"entry":{"date":"2026-01-02","kind":"learning","title":"Indexes"}`
	staticChanged   = `"changedResumes":[{"id":"` + staticResumeID + `","revision":"8"}]`
)

func staticToolArguments() map[string]string {
	return map[string]string{
		"list_resumes":              `{}`,
		"get_resume":                `{` + staticResume + `}`,
		"get_photo":                 `{` + staticResume + `}`,
		"list_projects":             `{}`,
		"get_project":               `{` + staticProject + `}`,
		"get_guide":                 `{"guide":"compare_job_post","language":"en"}`,
		"get_resume_for_comparison": `{` + staticResume + `}`,
		"get_skill_evidence":        `{` + staticResume + `}`,
		"list_track_entries":        `{}`,
		"get_track_entry":           `{"entry_id":"` + staticTrackID + `"}`,
		"list_proposals":            `{}`,
		"create_resume":             `{` + staticKeyed + `"title":"New"}`,
		"create_project":            `{` + staticKeyed + `"document":` + staticDocument + `}`,
		"create_track_entry":        `{` + staticKeyed + staticNewTrack + `}`,
		"update_track_entry":        `{` + staticTrackEdit + `,` + staticNewTrack + `}`,
		"delete_track_entry":        `{` + staticTrackEdit + `}`,
		"link_project":              `{` + staticWrite + `,` + staticProject + `}`,
		"delete_resume":             `{` + staticWrite + `}`,
		"update_resume_metadata":    `{` + staticWrite + `,"title":"Renamed"}`,
		"upsert_entry":              `{` + staticWrite + `,"section_key":"work","entry":{"id":"` + staticEntryID + `"}}`,
		"delete_entry":              `{` + staticWrite + `,"section_key":"work","entry_id":"` + staticEntryID + `"}`,
		"update_section":            `{` + staticWrite + `,"section_key":"work","display_name":"Work"}`,
		"update_structure":          `{` + staticWrite + `,"commands":[]}`,
		"update_personal_details":   `{` + staticWrite + `,"personal_details":{"headline":"New"}}`,
		"update_customization":      `{` + staticWrite + `,"deltas":[]}`,
		"upload_photo":              `{` + staticWrite + `,"data_base64":"AAAA"}`,
		"update_photo_crop":         `{` + staticWrite + `,"crop":null}`,
		"delete_photo":              `{` + staticWrite + `}`,
		"update_project":            `{` + staticEdit + `,"slug":"atlas","document":` + staticDocument + `}`,
		"delete_project":            `{` + staticEdit + `}`,
		"refresh_project_entry":     `{` + staticWrite + `,"entry_id":"` + staticEntryID + `"}`,
	}
}

type cannedResumes map[resumeapi.AgentOperation]string

func (c cannedResumes) ExecuteAgent(_ context.Context, _ resumeapi.AgentPrincipal, call resumeapi.AgentCall) resumeapi.AgentResponse {
	response := resumeapi.AgentResponse{Status: http.StatusOK, Header: make(http.Header)}
	if body, ok := c[call.Operation]; ok {
		response.Body = []byte(body)
		return response
	}
	switch call.Operation {
	case resumeapi.AgentListResumes:
		response.Body = []byte(`{"data":[{` + staticSummary + `}]}`)
	case resumeapi.AgentGetPhoto:
		response.Header.Set("Content-Type", "image/png")
		response.Body = []byte("photo")
	case resumeapi.AgentDeleteResume:
		response.Status = http.StatusNoContent
	default:
		response.Body = []byte(`{"data":` + staticStored + `}`)
	}
	return response
}

type cannedProjects map[projectapi.AgentOperation]string

func (c cannedProjects) ExecuteAgent(_ context.Context, _ resumeapi.AgentPrincipal, call projectapi.AgentCall) resumeapi.AgentResponse {
	if body, ok := c[call.Operation]; ok {
		return resumeapi.AgentResponse{Status: http.StatusOK, Header: make(http.Header), Body: []byte(body)}
	}
	body := staticLibrary
	switch call.Operation {
	case projectapi.AgentListProjects:
		body = `{"projects":[` + staticLibrary + `]}`
	case projectapi.AgentUpdateProject:
		body = `{"project":` + staticLibrary + `,` + staticChanged + `}`
	case projectapi.AgentDeleteProject:
		body = `{` + staticChanged + `}`
	default:
	}
	return resumeapi.AgentResponse{Status: http.StatusOK, Header: make(http.Header), Body: []byte(`{"data":` + body + `}`)}
}

type cannedTracks struct{}

func (cannedTracks) ExecuteAgent(_ context.Context, _ resumeapi.AgentPrincipal, call trackapi.AgentCall) resumeapi.AgentResponse {
	response := resumeapi.AgentResponse{Status: http.StatusOK, Header: make(http.Header), Body: []byte(`{"data":` + staticTrack + `}`)}
	switch call.Operation {
	case trackapi.AgentListEntries:
		response.Body = []byte(`{"data":{"entries":[` + staticTrack + `],"nextCursor":null,"total":1,"technologies":["Go"]}}`)
	case trackapi.AgentCreateEntry:
		response.Status = http.StatusCreated
	case trackapi.AgentDeleteEntry:
		response.Status, response.Body = http.StatusNoContent, nil
	default:
	}
	return response
}

func staticAnswer(t *testing.T, handler http.Handler, raw, method, params string) string {
	t.Helper()
	body := `{"jsonrpc":"2.0","id":1,"method":"` + method + `","params":` + params + `}`
	served := startMCPExchange(t, handler, raw, mcpExchange{version: "2025-06-18", body: body})
	<-served.done
	if served.recorder.Code != http.StatusOK {
		t.Fatalf("%s %s = %d %s", method, params, served.recorder.Code, served.recorder.Body)
	}
	return served.recorder.Body.String()
}

func staticToolNames(without ...string) []string {
	var names []string
	for name := range staticToolArguments() {
		if !slices.Contains(without, name) {
			names = append(names, name)
		}
	}
	slices.Sort(names)
	return names
}
