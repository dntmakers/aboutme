package resumeapi

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/google/uuid"

	"danny.vn/aboutme/apps/server/internal/auth"
	"danny.vn/aboutme/apps/server/internal/resume"
	"danny.vn/aboutme/apps/server/internal/resume/docmigrate"
	"danny.vn/aboutme/apps/server/internal/store"
)

type conditionalReader struct {
	resumeBoundary
	row resume.Resume
}

func (r conditionalReader) Get(context.Context, uuid.UUID, uuid.UUID) (resume.Resume, error) {
	return r.row, nil
}

func (r conditionalReader) List(context.Context, uuid.UUID) ([]resume.Resume, error) {
	return []resume.Resume{r.row}, nil
}

func TestGetResumeAnswersNotModifiedForTheCurrentRevision(t *testing.T) {
	userID := uuid.MustParse("10000000-0000-4000-8000-000000000001")
	row := resume.Resume{ID: uuid.MustParse("20000000-0000-4000-8000-000000000001"), UserID: userID, Revision: 7, Doc: loadMinimalDocument(t)}
	service := &Service{resumes: conditionalReader{row: row}, projector: docmigrate.NewIdentityProjector()}

	cases := []struct {
		name   string
		values []string
		status int
	}{
		{name: "unconditional", status: http.StatusOK},
		{name: "current revision", values: []string{`"r7"`}, status: http.StatusNotModified},
		{name: "older revision", values: []string{`"r6"`}, status: http.StatusOK},
		{name: "weak tag", values: []string{`W/"r7"`}, status: http.StatusBadRequest},
		{name: "list", values: []string{`"r6", "r7"`}, status: http.StatusBadRequest},
		{name: "repeated", values: []string{`"r7"`, `"r7"`}, status: http.StatusBadRequest},
		{name: "any", values: []string{"*"}, status: http.StatusBadRequest},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			request := httptest.NewRequestWithContext(t.Context(), http.MethodGet, apiResumePath+"/"+row.ID.String(), http.NoBody)
			request.SetPathValue("id", row.ID.String())
			request = request.WithContext(auth.ContextWithSession(request.Context(), store.Session{UserID: userID}))
			for _, value := range tc.values {
				request.Header.Add("If-None-Match", value)
			}
			recorder := httptest.NewRecorder()

			service.handleGetResume(recorder, request)

			if recorder.Code != tc.status {
				t.Fatalf("status = %d, want %d: %s", recorder.Code, tc.status, recorder.Body)
			}
			if tc.status == http.StatusBadRequest {
				return
			}
			if got := recorder.Header().Get("ETag"); got != `"r7"` {
				t.Fatalf("ETag = %q", got)
			}
			if tc.status == http.StatusNotModified && (recorder.Body.Len() != 0 || recorder.Header().Get("Content-Type") != "") {
				t.Fatalf("304 carried a body or type: %q %q", recorder.Body, recorder.Header().Get("Content-Type"))
			}
		})
	}
}
