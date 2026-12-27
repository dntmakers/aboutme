package sharedreviewapi

import (
	"context"
	"encoding/base64"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/google/uuid"

	schema "danny.vn/aboutme/packages/schema/gen/go"

	"danny.vn/aboutme/apps/server/internal/auth"
	"danny.vn/aboutme/apps/server/internal/resume"
	"danny.vn/aboutme/apps/server/internal/resume/docmigrate"
	"danny.vn/aboutme/apps/server/internal/sharedreview"
	"danny.vn/aboutme/apps/server/internal/store"
	"danny.vn/aboutme/apps/server/internal/testutil"
)

const origin = "https://review-api.example.test"

const reviewedDocument = `{"schemaVersion":6,"personalDetails":{"fullName":"Ada","details":[]},` +
	`"content":{"projects":{"sectionType":"project","entries":[{"id":"6f0d8f5e-6d0b-4b8e-9b55-2f7c2a0c9e11","title":"Shown"}]}},` +
	`"customization":{"font":{"family":"inter","baseSizePx":14},"colors":{"primary":"#1a1a1a","text":"#1a1a1a","background":"#ffffff"},` +
	`"spacing":{"sectionGap":16,"entryGap":8,"lineHeight":1.4},"heading":{"style":"normal","showRule":false},` +
	`"layout":{"columns":1,"sections":{"main":["projects"],"sidebar":[]}},"sectionDisplay":{"skill":{"style":"text"},"language":{"style":"text"}},` +
	`"pageFormat":"a4","dateFormat":"MM/YYYY"}}`

const saveBody = `{"reviewerName":"Typed name","comments":[` +
	`{"anchor":{"sectionKey":"projects","entryId":"6f0d8f5e-6d0b-4b8e-9b55-2f7c2a0c9e11"},"body":"Add a result"},{"anchor":null,"body":"Reads well"}]}`

type account struct {
	user    store.User
	session store.Session
	token   string
}

type fixture struct {
	pool     *store.Pool
	q        *store.Queries
	sessions *auth.SessionManager
	mux      *http.ServeMux
}

type reviewedResume struct {
	id   uuid.UUID
	slug string
}

func pass(next http.Handler) http.Handler { return next }

func newTestService(t *testing.T, pool *store.Pool, sessions *auth.SessionManager) *Service {
	t.Helper()
	reviews, err := sharedreview.New(pool, docmigrate.NewIdentityProjector(), nil)
	if err != nil {
		t.Fatal(err)
	}
	service, err := New(Dependencies{Reviews: reviews, Sessions: sessions, PublicOrigin: origin, ReadLimit: pass, WriteLimit: pass})
	if err != nil {
		t.Fatal(err)
	}
	return service
}

func newFixture(t *testing.T) *fixture {
	t.Helper()
	pool, err := store.NewPool(t.Context(), testutil.RequireMigratedTestDatabaseURL(t))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { pool.Close(context.Background()) })
	sessions := auth.NewSessionManagerWithPool(pool)
	f := &fixture{pool: pool, q: store.New(pool), sessions: sessions, mux: http.NewServeMux()}
	newTestService(t, pool, sessions).RegisterRoutes(f.mux)
	return f
}

func (f *fixture) account(t *testing.T) account {
	t.Helper()
	user, err := f.q.CreateUser(t.Context(), store.CreateUserParams{Email: uuid.NewString() + "@example.test", Name: "Account " + uuid.NewString()})
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		if _, deleteErr := f.pool.Exec(context.Background(), "DELETE FROM users WHERE id = $1", user.ID); deleteErr != nil {
			t.Error(deleteErr)
		}
	})
	token, session, err := f.sessions.Issue(t.Context(), user.ID, "", "127.0.0.1")
	if err != nil {
		t.Fatal(err)
	}
	return account{user: user, session: session, token: token}
}

func (f *fixture) resume(t *testing.T, owner account) reviewedResume {
	t.Helper()
	var doc schema.Resume
	if err := json.Unmarshal([]byte(reviewedDocument), &doc); err != nil {
		t.Fatal(err)
	}
	created, err := resume.NewStore(f.pool, docmigrate.NewIdentityProjector()).Create(t.Context(), owner.user.ID, "Reviewed", doc)
	if err != nil {
		t.Fatal(err)
	}
	slug := "review-" + uuid.NewString()[:8]
	f.exec(t, "UPDATE resumes SET slug = $2, live = true, feedback_enabled = true WHERE id = $1", created.ID, slug)
	return reviewedResume{id: created.ID, slug: slug}
}

func (f *fixture) exec(t *testing.T, query string, args ...any) {
	t.Helper()
	if _, err := f.pool.Exec(t.Context(), query, args...); err != nil {
		t.Fatalf("%s: %v", query, err)
	}
}

type call struct {
	method string
	path   string
	body   string
	header map[string]string
}

func newRequest(t *testing.T, c call, as *account) *http.Request {
	t.Helper()
	request := httptest.NewRequestWithContext(t.Context(), c.method, c.path, strings.NewReader(c.body))
	request.RemoteAddr = "127.0.0.1:3000"
	if c.body != "" {
		request.Header.Set("Content-Type", "application/json")
	}
	if as != nil {
		request.AddCookie(&http.Cookie{Name: "__Host-session", Value: as.token})
		request.Header.Set("Origin", origin)
		request.Header.Set(auth.CSRFHeaderName, base64.RawURLEncoding.EncodeToString(as.session.CSRFSecret))
	}
	for name, value := range c.header {
		request.Header.Set(name, value)
	}
	return request
}

func (f *fixture) do(t *testing.T, c call, as *account) *httptest.ResponseRecorder {
	t.Helper()
	recorder := httptest.NewRecorder()
	f.mux.ServeHTTP(recorder, newRequest(t, c, as))
	return recorder
}

func targetPath(slug string) string { return "/api/v1/review-targets/" + slug }

func saveCall(slug string) call {
	return call{method: http.MethodPut, path: targetPath(slug), body: saveBody, header: map[string]string{"If-None-Match": "*"}}
}

func (f *fixture) save(t *testing.T, slug string, as account) WrittenJSON {
	t.Helper()
	recorder := f.do(t, saveCall(slug), &as)
	if recorder.Code != http.StatusOK {
		t.Fatalf("save = %d %s", recorder.Code, recorder.Body.String())
	}
	var envelope struct {
		Data WrittenJSON `json:"data"`
	}
	if err := json.Unmarshal(recorder.Body.Bytes(), &envelope); err != nil {
		t.Fatal(err)
	}
	return envelope.Data
}

func errorCode(t *testing.T, recorder *httptest.ResponseRecorder) string {
	t.Helper()
	var envelope struct {
		Error struct {
			Code string `json:"code"`
		} `json:"error"`
	}
	if err := json.Unmarshal(recorder.Body.Bytes(), &envelope); err != nil {
		t.Fatalf("decode %q: %v", recorder.Body.String(), err)
	}
	return envelope.Error.Code
}

func dump(t *testing.T, recorder *httptest.ResponseRecorder) string {
	t.Helper()
	header, err := json.Marshal(recorder.Header())
	if err != nil {
		t.Fatal(err)
	}
	return http.StatusText(recorder.Code) + string(header) + recorder.Body.String()
}

func (f *fixture) seedFull(t *testing.T, resumeID uuid.UUID) {
	t.Helper()
	for range sharedreview.MaxPerResume {
		writer := f.account(t)
		f.exec(t, `INSERT INTO resume_reviews (resume_id, reviewer_id, reviewer_name, slug_seen, created_at, updated_at)
			VALUES ($1, $2, 'Seeded', 'seeded-slug', $3, $3)`, resumeID, writer.user.ID, time.Now().Add(-time.Hour))
	}
}
