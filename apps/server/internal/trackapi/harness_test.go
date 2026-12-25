package trackapi

import (
	"context"
	"encoding/base64"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/google/uuid"

	"danny.vn/aboutme/apps/server/internal/auth"
	"danny.vn/aboutme/apps/server/internal/project"
	"danny.vn/aboutme/apps/server/internal/resume"
	"danny.vn/aboutme/apps/server/internal/store"
	"danny.vn/aboutme/apps/server/internal/testutil"
	"danny.vn/aboutme/apps/server/internal/track"
)

const origin = "https://track-api.example.test"

const entryBody = `{"date":"2026-01-02","kind":"learning","title":"Indexes","body":"b-trees","technologies":["Go"],"links":[{"url":"https://example.test/a"}]}`

type account struct {
	user    store.User
	session store.Session
	token   string
}

type harness struct {
	pool *store.Pool
	q    *store.Queries
	svc  *Service
	mux  *http.ServeMux
	account
}

func newHarness(t *testing.T) *harness {
	t.Helper()
	pool, err := store.NewPool(t.Context(), testutil.RequireMigratedTestDatabaseURL(t))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { pool.Close(context.Background()) })
	q := store.New(pool)
	pass := func(h http.Handler) http.Handler { return h }
	sessions := auth.NewSessionManager(q)
	svc := New(pool, resume.NewIdempotencyStore(pool), Options{Sessions: sessions, PublicOrigin: origin, ReadLimit: pass, WriteLimit: pass})
	mux := http.NewServeMux()
	svc.RegisterRoutes(mux)
	h := &harness{pool: pool, q: q, svc: svc, mux: mux}
	h.account = h.newAccount(t)
	return h
}

func (h *harness) newAccount(t *testing.T) account {
	t.Helper()
	user, err := h.q.CreateUser(t.Context(), store.CreateUserParams{Email: uuid.NewString() + "@example.test", Name: "Track API test"})
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		if _, cleanupErr := h.pool.Exec(context.Background(), "DELETE FROM users WHERE id=$1", user.ID); cleanupErr != nil {
			t.Error(cleanupErr)
		}
	})
	token, session, err := auth.NewSessionManager(h.q).Issue(t.Context(), user.ID, "", "127.0.0.1")
	if err != nil {
		t.Fatal(err)
	}
	return account{user: user, session: session, token: token}
}

func (h *harness) httpRequest(t *testing.T, as account, method, path, body, key, match string) *http.Request {
	t.Helper()
	r := httptest.NewRequestWithContext(t.Context(), method, path, strings.NewReader(body))
	r.RemoteAddr = "127.0.0.1:3000"
	if as.token != "" {
		r.AddCookie(&http.Cookie{Name: "__Host-session", Value: as.token})
		r.Header.Set(auth.CSRFHeaderName, base64.RawURLEncoding.EncodeToString(as.session.CSRFSecret))
	}
	r.Header.Set("Origin", origin)
	if body != "" {
		r.Header.Set("Content-Type", "application/json")
	}
	if key != "" {
		r.Header.Set("Idempotency-Key", key)
	}
	if match != "" {
		r.Header.Set("If-Match", match)
	}
	return r
}

func (h *harness) serve(r *http.Request) *httptest.ResponseRecorder {
	rec := httptest.NewRecorder()
	h.mux.ServeHTTP(rec, r)
	return rec
}

func (h *harness) request(t *testing.T, method, path, body, key, match string) *httptest.ResponseRecorder {
	t.Helper()
	return h.serve(h.httpRequest(t, h.account, method, path, body, key, match))
}

func (h *harness) create(t *testing.T, body string) track.Entry {
	t.Helper()
	r := h.request(t, http.MethodPost, tracksPath, body, uuid.NewString(), "")
	if r.Code != http.StatusCreated {
		t.Fatalf("create status=%d body=%s", r.Code, r.Body.String())
	}
	return entryOf(t, r)
}

func (h *harness) project(t *testing.T, owner uuid.UUID, slug string) project.Project {
	t.Helper()
	document := project.Document{DefaultLanguage: "en", Text: map[string]project.Text{"en": {Name: "Atlas"}}}
	created, err := project.NewStore().CreateTx(t.Context(), h.q, owner, slug, document, h.svc.now(), nil)
	if err != nil {
		t.Fatal(err)
	}
	return created
}

func entryOf(t *testing.T, r *httptest.ResponseRecorder) track.Entry {
	t.Helper()
	var envelope struct {
		Data track.Entry `json:"data"`
	}
	if err := json.Unmarshal(r.Body.Bytes(), &envelope); err != nil || envelope.Data.ID == uuid.Nil {
		t.Fatalf("entry output=%s error=%v", r.Body.String(), err)
	}
	return envelope.Data
}

func assertCode(t *testing.T, r *httptest.ResponseRecorder, status int, code string) {
	t.Helper()
	var envelope struct {
		Error struct {
			Code string `json:"code"`
		} `json:"error"`
	}
	if err := json.Unmarshal(r.Body.Bytes(), &envelope); err != nil {
		t.Fatalf("status=%d body=%s: %v", r.Code, r.Body.String(), err)
	}
	if r.Code != status || envelope.Error.Code != code {
		t.Fatalf("status=%d code=%s want %d %s", r.Code, envelope.Error.Code, status, code)
	}
}

func withProject(body string, id uuid.UUID) string {
	return strings.TrimSuffix(body, "}") + `,"projectId":"` + id.String() + `"}`
}
