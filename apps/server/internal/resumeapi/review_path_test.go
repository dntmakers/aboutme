package resumeapi

import (
	"context"
	"crypto/sha256"
	"encoding/json"
	"errors"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"slices"
	"strings"
	"testing"

	"github.com/google/uuid"

	"danny.vn/aboutme/apps/server/internal/media"
	"danny.vn/aboutme/apps/server/internal/resume"
	"danny.vn/aboutme/apps/server/internal/resume/docmigrate"
	"danny.vn/aboutme/apps/server/internal/store"
)

type fixedResumes struct {
	resumeBoundary
	row resume.Resume
	err error
}

func (f fixedResumes) Get(context.Context, uuid.UUID, uuid.UUID) (resume.Resume, error) {
	return f.row, f.err
}

func (f fixedResumes) List(context.Context, uuid.UUID) ([]resume.Resume, error) {
	return []resume.Resume{f.row}, f.err
}

func (fixedResumes) EnqueueMediaDeletionTx(context.Context, *store.Queries, uuid.UUID, string) error {
	return errors.New("unexpected media deletion")
}

type untouchedMedia struct{ media.Backend }

func reviewPathAgent(t *testing.T) AgentPrincipal {
	t.Helper()
	agent, err := NewAgentPrincipal(uuid.New(), uuid.New(), uuid.New(), sha256.Sum256([]byte("token")))
	if err != nil {
		t.Fatal(err)
	}
	return agent
}

func reviewPathService(events *[]string, row resume.Resume, enabled bool) *Service {
	service := New(nil, nil, docmigrate.NewIdentityProjector(), untouchedMedia{}, Options{
		Logger: slog.New(slog.NewTextHandler(io.Discard, nil)), ChangeReviewEnabled: enabled,
	})
	service.resumes = fixedResumes{row: row}
	service.idempotency = &orderedIdempotency{events: events, executeResult: resume.ExecuteResult{
		Outcome: resume.CommitCommitted, Response: resume.StoredResponse{Status: http.StatusOK, Body: []byte(`{}`)},
	}}
	return service
}

func reviewedRow() resume.Resume {
	return resume.Resume{ID: uuid.New(), Revision: 7, Live: true, ReviewEnabled: true}
}

func existingResumeCalls(t *testing.T, row resume.Resume) map[AgentOperation]AgentCall {
	t.Helper()
	entry := uuid.NewString()
	inputs := map[AgentOperation]AgentCall{
		AgentDeleteResume:          {},
		AgentUpdateResumeMetadata:  {Payload: json.RawMessage(`{"title":"Renamed"}`)},
		AgentUpsertEntry:           {SectionKey: "work", EntryID: entry, Payload: json.RawMessage(`{"entry":{"id":"` + entry + `","jobTitle":"Engineer"}}`)},
		AgentDeleteEntry:           {SectionKey: "work", EntryID: entry},
		AgentUpdateSection:         {SectionKey: "work", Payload: json.RawMessage(`{"displayName":"Work"}`)},
		AgentUpdateStructure:       {Payload: json.RawMessage(`{"commands":[{"op":"reorderColumn","column":"main","keys":["work"]}]}`)},
		AgentUpdatePersonalDetails: {Payload: json.RawMessage(`{"headline":"New"}`)},
		AgentUpdateCustomization:   {Payload: json.RawMessage(`{"deltas":[{"op":"set","path":"pageFormat","value":"letter"}]}`)},
		AgentUploadPhoto:           {File: []byte("not an image")},
		AgentUpdatePhotoCrop:       {Payload: json.RawMessage(`{"crop":null}`)},
		AgentDeletePhoto:           {},
		AgentLinkProject:           {Payload: json.RawMessage(`{"projectId":"` + uuid.NewString() + `"}`)},
		AgentRefreshProjectEntry:   {EntryID: entry},
	}
	calls := map[AgentOperation]AgentCall{}
	for operation, route := range agentRoutes {
		if route.method != http.MethodGet && !route.existing && operation != AgentCreateResume {
			t.Fatalf("%s writes without naming a resume", operation)
		}
		if !route.existing {
			continue
		}
		call, ok := inputs[operation]
		if !ok {
			t.Fatalf("%s writes an existing resume and has no review case", operation)
		}
		call.Operation, call.ResumeID, call.Revision, call.IdempotencyKey = operation, row.ID.String(), "7", uuid.NewString()
		calls[operation] = call
	}
	return calls
}

func TestEveryAgentWriteDeclaresItsReviewPolicy(t *testing.T) {
	refused := []AgentOperation{AgentDeleteResume, AgentUploadPhoto}
	row := reviewedRow()
	for operation, call := range existingResumeCalls(t, row) {
		t.Run(string(operation), func(t *testing.T) {
			var events []string
			response := reviewPathService(&events, row, true).ExecuteAgent(t.Context(), reviewPathAgent(t), call)
			if slices.Contains(refused, operation) {
				if response.Status != http.StatusConflict || !strings.Contains(string(response.Body), `"owner_review_required"`) ||
					!slices.Equal(events, []string{"inspect"}) {
					t.Fatalf("refused write = %d %s after %v", response.Status, response.Body, events)
				}
				return
			}
			if response.Status != http.StatusOK || !slices.Equal(events, []string{"inspect", "execute"}) {
				t.Fatalf("proposing write = %d %s after %v", response.Status, response.Body, events)
			}
		})
	}
}

func reviewPathRequest(t *testing.T, agent AgentPrincipal, revision string) *http.Request {
	t.Helper()
	r := httptest.NewRequestWithContext(contextWithAgentPrincipal(t.Context(), agent), http.MethodPost, "/", nil)
	r.Header.Set("Idempotency-Key", uuid.NewString())
	if revision != "" {
		r.Header.Set("If-Match", `"r`+revision+`"`)
	}
	return r
}

func TestAgentWriteWithoutAPolicyFailsClosed(t *testing.T) {
	row := reviewedRow()
	unreviewed, private := row, row
	unreviewed.ReviewEnabled, private.Live = false, false
	for _, tc := range []struct {
		name     string
		row      resume.Resume
		revision string
		enabled  bool
		policy   reviewPolicy
		status   int
	}{
		{"no policy under review", row, "7", true, reviewUnset, http.StatusConflict},
		{"proposing without a revision", row, "", true, reviewProposes, http.StatusConflict},
		{"refusing", row, "7", true, reviewRefuses, http.StatusConflict},
		{"no policy with the setting off", unreviewed, "7", true, reviewUnset, http.StatusNoContent},
		{"no policy on a private resume", private, "7", true, reviewUnset, http.StatusNoContent},
		{"no policy with the flag off", row, "7", false, reviewUnset, http.StatusNoContent},
		{"another revision keeps its own answer", row, "6", true, reviewRefuses, http.StatusNoContent},
	} {
		t.Run(tc.name, func(t *testing.T) {
			var events []string
			service := reviewPathService(&events, tc.row, tc.enabled)
			service.idempotency = &orderedIdempotency{events: &events, executeResult: resume.ExecuteResult{
				Outcome: resume.CommitCommitted, Response: resume.StoredResponse{Status: http.StatusNoContent},
			}}
			spec := orderedMutationSpec(&events)
			spec.CanonicalTargets = func(boundedInput) ([]string, error) { return []string{"resume_id", row.ID.String()}, nil }
			spec.RequireMatch, spec.Review = tc.revision != "", tc.policy
			w := httptest.NewRecorder()
			service.executeMutation(w, reviewPathRequest(t, reviewPathAgent(t), tc.revision), spec)
			if w.Code != tc.status {
				t.Fatalf("status = %d %s after %v", w.Code, w.Body, events)
			}
			if tc.status == http.StatusConflict && (slices.Contains(events, "prepare") || !strings.Contains(w.Body.String(), "owner_review_required")) {
				t.Fatalf("refusal = %s after %v", w.Body, events)
			}
		})
	}
}

func TestReplayComesBeforeTheReviewPath(t *testing.T) {
	var events []string
	row := reviewedRow()
	service := reviewPathService(&events, row, true)
	service.idempotency = &orderedIdempotency{
		events: &events, inspectReplay: true,
		inspectResponse: resume.StoredResponse{Status: http.StatusOK, Body: []byte(`{"data":"first"}`)},
	}
	response := service.ExecuteAgent(t.Context(), reviewPathAgent(t), existingResumeCalls(t, row)[AgentDeleteResume])
	if response.Status != http.StatusOK || string(response.Body) != `{"data":"first"}` {
		t.Fatalf("replay = %d %s", response.Status, response.Body)
	}
}

func TestProposingWriterNeverSaves(t *testing.T) {
	row := reviewedRow()
	row.UserID = uuid.New()
	writer := &proposingWriter{current: row}
	if writer.Persists() || writer.RequireSaved(row, 7) != nil || writer.RequireSaved(row, 6) == nil {
		t.Fatal("the proposing writer reports a save")
	}
	if _, err := writer.GetTx(t.Context(), nil, uuid.New(), row.ID); err == nil {
		t.Fatal("the proposing writer returned another account's resume")
	}
	if _, err := writer.SaveMetadataAndDocumentTx(t.Context(), (*store.Queries)(nil), row.UserID, row.ID, "x", nil, row.Doc, 6, resume.CheckpointWrite{}); err == nil || writer.written {
		t.Fatal("the proposing writer accepted another revision")
	}
}
