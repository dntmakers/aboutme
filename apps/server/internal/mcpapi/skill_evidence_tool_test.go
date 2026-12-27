package mcpapi

import (
	"bytes"
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"

	"github.com/google/uuid"
	"github.com/modelcontextprotocol/go-sdk/mcp"

	schema "danny.vn/aboutme/packages/schema/gen/go"

	"danny.vn/aboutme/apps/server/internal/auth"
	"danny.vn/aboutme/apps/server/internal/project"
	"danny.vn/aboutme/apps/server/internal/resume"
	"danny.vn/aboutme/apps/server/internal/resume/docmigrate"
	"danny.vn/aboutme/apps/server/internal/resumeapi"
	"danny.vn/aboutme/apps/server/internal/skillevidence"
	"danny.vn/aboutme/apps/server/internal/skillevidenceapi"
)

const staticSkillEvidence = `{"aliasVersion":1,"skills":[{"key":"go","name":"Go","evidence":"none"}],"projects":[]}`

type recordingSkillEvidence struct {
	mu      sync.Mutex
	resumes []string
}

func (e *recordingSkillEvidence) ExecuteAgent(_ context.Context, _ resumeapi.AgentPrincipal,
	resumeID string,
) resumeapi.AgentResponse {
	e.mu.Lock()
	defer e.mu.Unlock()
	e.resumes = append(e.resumes, resumeID)
	return resumeapi.AgentResponse{Status: http.StatusOK, Header: make(http.Header), Body: []byte(`{"data":` + staticSkillEvidence + `}` + "\n")}
}

func (e *recordingSkillEvidence) snapshotResumes() []string {
	e.mu.Lock()
	defer e.mu.Unlock()
	return append([]string(nil), e.resumes...)
}

func connectSkillMCP(t *testing.T, scopes string, skills SkillEvidenceExecutor) *mcp.ClientSession {
	t.Helper()
	handler, raw := newStaticMCPHandlerWith(t, scopes, &recordingAgentExecutor{}, skills)
	server := httptest.NewServer(handler)
	t.Cleanup(server.Close)
	return connectMCPClient(t, server.URL, raw, "")
}

func skillEvidenceText(t *testing.T, session *mcp.ClientSession, resumeID string) string {
	t.Helper()
	result, err := session.CallTool(context.Background(), &mcp.CallToolParams{
		Name: "get_skill_evidence", Arguments: map[string]any{"resume_id": resumeID},
	})
	if err != nil || result.IsError || len(result.Content) != 1 {
		t.Fatalf("get_skill_evidence = %#v, tool error = %q, error = %v", result, toolErrorText(result), err)
	}
	content, ok := result.Content[0].(*mcp.TextContent)
	if !ok {
		t.Fatalf("content = %T", result.Content[0])
	}
	return content.Text
}

func TestSkillEvidenceTool_ScopesInputAndResult(t *testing.T) {
	t.Run("needs both read scopes", func(t *testing.T) {
		for _, scopes := range []string{"resumes:read", "projects:read"} {
			skills := &recordingSkillEvidence{}
			session := connectSkillMCP(t, scopes, skills)
			requireProjectToolError(t, session, "get_skill_evidence", map[string]any{"resume_id": uuid.NewString()}, "scope_denied")
			if calls := skills.snapshotResumes(); len(calls) != 0 {
				t.Fatalf("%q reached the view: %v", scopes, calls)
			}
		}
	})

	t.Run("takes one resume id", func(t *testing.T) {
		skills := &recordingSkillEvidence{}
		session := connectSkillMCP(t, "resumes:read projects:read", skills)
		input := toolInputSchema(t, session, "get_skill_evidence")
		properties, ok := input["properties"].(map[string]any)
		if !ok || len(properties) != 1 || properties["resume_id"] == nil || input["additionalProperties"] != false {
			t.Fatalf("input schema = %#v", input)
		}
		for name, arguments := range map[string]map[string]any{
			"long id":        {"resume_id": strings.Repeat("a", 1000)},
			"not a uuid":     {"resume_id": strings.Repeat("a", 36)},
			"extra property": {"resume_id": uuid.NewString(), "job_post": "text"},
			"no id":          {},
		} {
			t.Run(name, func(t *testing.T) {
				requireProjectToolError(t, session, "get_skill_evidence", arguments, "validation_failed")
			})
		}
		if calls := skills.snapshotResumes(); len(calls) != 0 {
			t.Fatalf("a refused input reached the view: %v", calls)
		}
		id := uuid.NewString()
		if got := skillEvidenceText(t, session, id); got != `{"skill_evidence":`+staticSkillEvidence+`}` {
			t.Fatalf("result = %s", got)
		}
		if calls := skills.snapshotResumes(); len(calls) != 1 || calls[0] != id {
			t.Fatalf("calls = %v, want %s", calls, id)
		}
	})

	t.Run("equals the REST data of one owned resume", func(t *testing.T) {
		w := newProjectToolWorld(t, projectToolAllScopes)
		resumeID := createSkillResume(t, w, w.h.user.ID, "Go", "C++ <&>", "Kafka")
		createSkillProject(t, w, w.h.user.ID)
		foreign := createSkillResume(t, w, w.other, "Rust")

		got := skillEvidenceText(t, w.session, resumeID.String())
		rest := restSkillEvidence(t, w, resumeID)
		data, ok := strings.CutPrefix(strings.TrimSpace(rest), `{"data":`)
		if !ok || got != `{"skill_evidence":`+strings.TrimSuffix(data, "}")+`}` {
			t.Fatalf("tool = %s\nREST = %s", got, rest)
		}
		if !strings.Contains(got, `"evidence":"project"`) || !strings.Contains(got, `"evidence":"none"`) {
			t.Fatalf("view holds no matched and unmatched skill: %s", got)
		}

		for _, id := range []uuid.UUID{foreign, uuid.New()} {
			requireProjectToolError(t, w.session, "get_skill_evidence", map[string]any{"resume_id": id.String()}, "not_found")
		}
	})
}

func createSkillResume(t *testing.T, w *projectToolWorld, owner uuid.UUID, names ...string) uuid.UUID {
	t.Helper()
	doc := projectToolResumeDocument(t)
	entries := make([]schema.SkillEntry, len(names))
	for i := range names {
		entries[i] = schema.SkillEntry{ID: uuid.NewString(), Name: &names[i]}
	}
	doc.Content["skills"] = schema.NewSkillSection(nil, nil, entries)
	doc.Customization.Layout.Sections.Main = append(doc.Customization.Layout.Sections.Main, "skills")
	created, err := resume.NewStore(w.h.pool, docmigrate.NewIdentityProjector()).Create(context.Background(), owner, "Skills", doc)
	if err != nil {
		t.Fatalf("create skill resume: %v", err)
	}
	return created.ID
}

func createSkillProject(t *testing.T, w *projectToolWorld, owner uuid.UUID) {
	t.Helper()
	document := projectToolProjectDocument("Gateway")
	document.Technologies = []string{"Golang"}
	if _, err := project.NewStore().CreateTx(context.Background(), w.h.q, owner, "gateway", document, w.h.clock.Now(), nil); err != nil {
		t.Fatalf("create skill project: %v", err)
	}
}

func restSkillEvidence(t *testing.T, w *projectToolWorld, resumeID uuid.UUID) string {
	t.Helper()
	sessions := auth.NewSessionManager(w.h.q)
	projector := docmigrate.NewIdentityProjector()
	resumes := resumeapi.New(resume.NewStore(w.h.pool, projector), resume.NewIdempotencyStore(w.h.pool), projector, nil,
		resumeapi.Options{SessionManager: sessions})
	aliases, err := skillevidence.LoadAliases()
	if err != nil {
		t.Fatalf("LoadAliases: %v", err)
	}
	mux := http.NewServeMux()
	skillevidenceapi.New(w.h.pool, skillevidenceapi.Options{
		Sessions: sessions, ReadLimit: resumes.ReadAdmission(), Documents: resumes, Evidence: projectToolEvidence{}, Aliases: aliases,
	}).RegisterRoutes(mux)
	token, _, err := sessions.Issue(context.Background(), w.h.user.ID, "", "127.0.0.1")
	if err != nil {
		t.Fatalf("Issue session: %v", err)
	}
	request := httptest.NewRequestWithContext(context.Background(), http.MethodGet,
		skillevidenceapi.Path+"?resumeId="+resumeID.String(), nil)
	request.RemoteAddr = "127.0.0.1:3000"
	request.AddCookie(&http.Cookie{Name: "__Host-session", Value: token})
	recorder := httptest.NewRecorder()
	mux.ServeHTTP(recorder, request)
	if recorder.Code != http.StatusOK {
		t.Fatalf("REST read = %d %s", recorder.Code, recorder.Body.String())
	}
	return string(bytes.TrimSpace(recorder.Body.Bytes()))
}
