package skillevidenceapi

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/google/uuid"

	schema "danny.vn/aboutme/packages/schema/gen/go"

	"danny.vn/aboutme/apps/server/internal/auth"
	"danny.vn/aboutme/apps/server/internal/resume"
	"danny.vn/aboutme/apps/server/internal/resume/docmigrate"
	"danny.vn/aboutme/apps/server/internal/resumeapi"
	"danny.vn/aboutme/apps/server/internal/skillevidence"
	"danny.vn/aboutme/apps/server/internal/store"
	"danny.vn/aboutme/apps/server/internal/testutil"
)

type evidenceOn bool

func (e evidenceOn) Enabled() bool { return bool(e) }

type account struct {
	user  store.User
	token string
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
	sessions := auth.NewSessionManager(q)
	projector := docmigrate.NewIdentityProjector()
	resumes := resumeapi.New(resume.NewStore(pool, projector), resume.NewIdempotencyStore(pool), projector, nil, resumeapi.Options{
		SessionManager: sessions,
	})
	aliases, err := skillevidence.LoadAliases()
	if err != nil {
		t.Fatal(err)
	}
	svc := New(pool, Options{
		Sessions: sessions, ReadLimit: resumes.ReadAdmission(), Documents: resumes, Evidence: evidenceOn(true), Aliases: aliases,
	})
	mux := http.NewServeMux()
	svc.RegisterRoutes(mux)
	h := &harness{pool: pool, q: q, svc: svc, mux: mux}
	h.account = h.newAccount(t)
	return h
}

func (h *harness) newAccount(t *testing.T) account {
	t.Helper()
	user, err := h.q.CreateUser(t.Context(), store.CreateUserParams{Email: uuid.NewString() + "@example.test", Name: "Skill evidence test"})
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		if _, cleanupErr := h.pool.Exec(context.Background(), "DELETE FROM users WHERE id=$1", user.ID); cleanupErr != nil {
			t.Error(cleanupErr)
		}
	})
	token, _, err := auth.NewSessionManager(h.q).Issue(t.Context(), user.ID, "", "127.0.0.1")
	if err != nil {
		t.Fatal(err)
	}
	return account{user: user, token: token}
}

func (h *harness) seedResume(t *testing.T, owner uuid.UUID, names ...string) uuid.UUID {
	t.Helper()
	var doc schema.Resume
	if err := json.Unmarshal([]byte(`{"schemaVersion":6,"personalDetails":{"fullName":"Ada","details":[]},"content":{},`+
		`"customization":{"font":{"family":"inter","baseSizePx":14},"colors":{"primary":"#1a1a1a","text":"#1a1a1a","background":"#ffffff"},`+
		`"spacing":{"sectionGap":16,"entryGap":8,"lineHeight":1.4},"heading":{"style":"normal","showRule":false},`+
		`"layout":{"columns":1,"sections":{"main":[],"sidebar":[]}},"sectionDisplay":{"skill":{"style":"text"},"language":{"style":"text"}},`+
		`"pageFormat":"a4","dateFormat":"MM/YYYY"}}`), &doc); err != nil {
		t.Fatal(err)
	}
	entries := make([]schema.SkillEntry, len(names))
	for i := range names {
		entries[i] = schema.SkillEntry{ID: uuid.NewString(), Name: &names[i]}
	}
	doc.Content["skills"] = schema.NewSkillSection(nil, nil, entries)
	doc.Customization.Layout.Sections.Main = []string{"skills"}
	created, err := resume.NewStore(h.pool, docmigrate.NewIdentityProjector()).Create(t.Context(), owner, "Backend", doc)
	if err != nil {
		t.Fatalf("seed resume: %v", err)
	}
	return created.ID
}

func (h *harness) seedProject(t *testing.T, owner uuid.UUID, technology string) uuid.UUID {
	t.Helper()
	document, err := json.Marshal(map[string]any{
		"defaultLanguage": "en", "technologies": []string{technology},
		"text": map[string]any{"en": map[string]any{"name": "Payments API"}},
	})
	if err != nil {
		t.Fatal(err)
	}
	var id uuid.UUID
	if err = h.pool.QueryRow(t.Context(), `INSERT INTO projects (user_id, slug, document, created_at, updated_at)
		VALUES ($1, $2, $3, now(), now()) RETURNING id`, owner, "p-"+uuid.NewString()[:13], document).Scan(&id); err != nil {
		t.Fatalf("seed project: %v", err)
	}
	return id
}

func (h *harness) seedConfirmedEvidence(t *testing.T, owner, project uuid.UUID) {
	t.Helper()
	githubUser := int64(uuid.New().ID()) + 1
	if _, err := h.pool.Exec(t.Context(), `INSERT INTO github_connections (user_id, github_user_id, login, connected_at, generation, binding)
		VALUES ($1, $2, 'octocat', now(), 1, 1)`, owner, githubUser); err != nil {
		t.Fatalf("seed connection: %v", err)
	}
	if _, err := h.pool.Exec(t.Context(), `INSERT INTO project_evidence (project_id, position, kind, repository_id, item_id, url,
		repository_name, title, item_date, checked_at, checked_binding, rule_met)
		VALUES ($1, 0, 'repository', 101, 101, 'https://github.com/octocat/hello', 'octocat/hello', 'octocat/hello', now(), now(), 1, true)`, project); err != nil {
		t.Fatalf("seed evidence: %v", err)
	}
}

func (h *harness) send(t *testing.T, method, target, body, token string) *httptest.ResponseRecorder {
	t.Helper()
	r := httptest.NewRequestWithContext(t.Context(), method, target, strings.NewReader(body))
	r.RemoteAddr = "127.0.0.1:3000"
	if token != "" {
		r.AddCookie(&http.Cookie{Name: "__Host-session", Value: token})
	}
	recorder := httptest.NewRecorder()
	h.mux.ServeHTTP(recorder, r)
	return recorder
}

func decodeView(t *testing.T, body []byte) skillevidence.View {
	t.Helper()
	var envelope struct {
		Data skillevidence.View `json:"data"`
	}
	if err := json.Unmarshal(body, &envelope); err != nil {
		t.Fatalf("decode %s: %v", body, err)
	}
	return envelope.Data
}
