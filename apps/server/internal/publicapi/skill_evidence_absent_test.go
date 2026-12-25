package publicapi

import (
	"bytes"
	"context"
	"encoding/json"
	"go/parser"
	"go/token"
	"maps"
	"net/http"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/google/uuid"

	schema "danny.vn/aboutme/packages/schema/gen/go"

	"danny.vn/aboutme/apps/server/internal/publiccache"
	"danny.vn/aboutme/apps/server/internal/publicformat"
	"danny.vn/aboutme/apps/server/internal/publicresume"
	"danny.vn/aboutme/apps/server/internal/publicstate"
	"danny.vn/aboutme/apps/server/internal/resume"
	"danny.vn/aboutme/apps/server/internal/resume/docmigrate"
	"danny.vn/aboutme/apps/server/internal/store"
	"danny.vn/aboutme/apps/server/internal/testutil"
)

func TestPublicRepresentations_CarryNoSkillEvidence(t *testing.T) {
	requireNoSkillEvidenceImport(t)
	ctx := t.Context()
	pool, err := store.NewPool(ctx, testutil.RequireMigratedTestDatabaseURL(t))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { pool.Close(context.Background()) })
	q := store.New(pool)
	user, err := q.CreateUser(ctx, store.CreateUserParams{Email: uuid.NewString() + "@example.test", Name: "Skill absence test"})
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		if _, cleanupErr := pool.Exec(context.Background(), "DELETE FROM users WHERE id=$1", user.ID); cleanupErr != nil {
			t.Error(cleanupErr)
		}
	})
	exec := func(query string, args ...any) {
		t.Helper()
		if _, execErr := pool.Exec(ctx, query, args...); execErr != nil {
			t.Fatal(execErr)
		}
	}
	seedProject := func(slug, technology string) uuid.UUID {
		t.Helper()
		document, marshalErr := json.Marshal(map[string]any{
			"defaultLanguage": "en", "technologies": []string{technology},
			"text": map[string]any{"en": map[string]any{"name": slug}},
		})
		if marshalErr != nil {
			t.Fatal(marshalErr)
		}
		var id uuid.UUID
		if scanErr := pool.QueryRow(ctx, `INSERT INTO projects (user_id, slug, document, created_at, updated_at)
			VALUES ($1, $2, $3, now(), now()) RETURNING id`, user.ID, slug, document).Scan(&id); scanErr != nil {
			t.Fatal(scanErr)
		}
		return id
	}

	linked := seedProject("linked-project", "COBOL").String()
	var doc schema.Resume
	if err = json.Unmarshal([]byte(`{"schemaVersion":6,"personalDetails":{"fullName":"Ada","details":[]},"content":{},`+
		`"customization":{"font":{"family":"inter","baseSizePx":14},"colors":{"primary":"#1a1a1a","text":"#1a1a1a","background":"#ffffff"},`+
		`"spacing":{"sectionGap":16,"entryGap":8,"lineHeight":1.4},"heading":{"style":"normal","showRule":false},`+
		`"layout":{"columns":1,"sections":{"main":[],"sidebar":[]}},"sectionDisplay":{"skill":{"style":"text"},"language":{"style":"text"}},`+
		`"pageFormat":"a4","dateFormat":"MM/YYYY"}}`), &doc); err != nil {
		t.Fatal(err)
	}
	skillName, title := "Kafka", "Linked"
	doc.Content["skills"] = schema.NewSkillSection(nil, nil, []schema.SkillEntry{{ID: uuid.NewString(), Name: &skillName}})
	doc.Content["projects"] = schema.NewProjectSection(nil, nil, []schema.ProjectEntry{{ID: uuid.NewString(), Title: &title, ProjectID: &linked}})
	doc.Customization.Layout.Sections.Main = []string{"skills", "projects"}
	created, err := resume.NewStore(pool, docmigrate.NewIdentityProjector()).Create(ctx, user.ID, "public", doc)
	if err != nil {
		t.Fatal(err)
	}
	slug := "s-" + uuid.NewString()[:13]
	exec(`UPDATE resumes SET slug = $2, live = true, seo_geo_enabled = true, revision = revision + 1 WHERE id = $1`, created.ID, slug)

	without := publicRepresentations(t, q, slug)
	matching := seedProject("unlinked-match", "Apache Kafka")
	exec(`INSERT INTO github_connections (user_id, github_user_id, login, connected_at, generation, binding)
		VALUES ($1, $2, 'octocat', now(), 1, 1)`, user.ID, int64(uuid.New().ID())+1)
	exec(`INSERT INTO project_evidence (project_id, position, kind, repository_id, item_id, url,
		repository_name, title, item_date, checked_at, checked_binding, rule_met)
		VALUES ($1, 0, 'repository', 101, 101, 'https://github.com/octocat/hello', 'octocat/hello', 'octocat/hello', now(), now(), 1, true)`, matching)
	with := publicRepresentations(t, q, slug)

	for _, name := range slices.Sorted(maps.Keys(without)) {
		if len(without[name]) == 0 || !bytes.Equal(without[name], with[name]) {
			t.Errorf("%s differs or is empty with matching library data:\n%s\n%s", name, without[name], with[name])
		}
	}
	if len(with) != len(without) {
		t.Fatalf("representations = %d and %d", len(without), len(with))
	}
}

func publicRepresentations(t *testing.T, q *store.Queries, slug string) map[string][]byte {
	t.Helper()
	state, err := q.GetPublicState(t.Context())
	if err != nil {
		t.Fatal(err)
	}
	coordinator, err := publicstate.NewCoordinator(publicstate.CoordinatorConfig{DiscoveryGeneration: state.DiscoveryGeneration})
	if err != nil {
		t.Fatal(err)
	}
	reader, err := publicresume.NewReader(publicresume.ReaderDependencies{
		Store: q, Projector: docmigrate.NewIdentityProjector(), Coordinator: coordinator, Origin: mustPublicOrigin(t), Evidence: true,
	})
	if err != nil {
		t.Fatal(err)
	}
	cache, err := publiccache.New(4, time.Minute, time.Now)
	if err != nil {
		t.Fatal(err)
	}
	snapshot, lease, err := reader.ReadResume(t.Context(), slug, publicstate.RepresentationHTML)
	if err != nil {
		t.Fatal(err)
	}
	lease.Release()
	jsonLD, err := publicformat.JSONLD(snapshot.Public, mustPublicOrigin(t), true)
	if err != nil {
		t.Fatal(err)
	}
	svc := newPublicServiceForReader(t, reader, coordinator, cache)
	out := map[string][]byte{
		"public json": servePublic(t, svc, "/api/v1/public/resumes/"+slug),
		"markdown":    servePublic(t, svc, "/"+slug+".md"),
		"json-ld":     jsonLD.JSON,
	}
	renderer, client := newFakeProjectRenderer(t)
	handlers := newProjectHandlersWithCache(t, reader, client, cache)
	for _, path := range []string{"/" + slug + "/projects", "/" + slug + "/projects/linked-project"} {
		response := handlers.serve(http.MethodGet, path)
		out["status "+path] = []byte(strconv.Itoa(response.Code))
	}
	page := handlers.serve(http.MethodGet, "/"+slug+"/projects/unlinked-match")
	out["unlinked project page"] = []byte(strconv.Itoa(page.Code))
	handlers.resume.ServeHTTP(discardResponse{}, mustRequest(t, "/"+slug))
	renderer.mu.Lock()
	defer renderer.mu.Unlock()
	for mode, envelope := range renderer.envelopes {
		out["render "+mode] = bytes.Clone(envelope)
	}
	return out
}

type discardResponse struct{}

func (discardResponse) Header() http.Header         { return http.Header{} }
func (discardResponse) Write(b []byte) (int, error) { return len(b), nil }
func (discardResponse) WriteHeader(int)             {}

func mustRequest(t *testing.T, path string) *http.Request {
	t.Helper()
	request, err := http.NewRequestWithContext(t.Context(), http.MethodGet, path, nil)
	if err != nil {
		t.Fatal(err)
	}
	return request
}

func requireNoSkillEvidenceImport(t *testing.T) {
	t.Helper()
	const module = "danny.vn/aboutme/apps/server/"
	root, err := filepath.Abs("../..")
	if err != nil {
		t.Fatal(err)
	}
	seen := map[string]bool{}
	pending := []string{module + "internal/publicapi", module + "internal/publicresume", module + "internal/directrender"}
	for len(pending) > 0 {
		pkg := pending[0]
		pending = pending[1:]
		if seen[pkg] {
			continue
		}
		seen[pkg] = true
		if strings.HasPrefix(pkg, module+"internal/skillevidence") {
			t.Fatalf("a public package reaches %s", pkg)
		}
		dir := filepath.Join(root, strings.TrimPrefix(pkg, module))
		entries, err := os.ReadDir(dir)
		if err != nil {
			t.Fatalf("read %s: %v", dir, err)
		}
		for _, entry := range entries {
			if entry.IsDir() || !strings.HasSuffix(entry.Name(), ".go") || strings.HasSuffix(entry.Name(), "_test.go") {
				continue
			}
			file, err := parser.ParseFile(token.NewFileSet(), filepath.Join(dir, entry.Name()), nil, parser.ImportsOnly)
			if err != nil {
				t.Fatal(err)
			}
			for _, spec := range file.Imports {
				path, err := strconv.Unquote(spec.Path.Value)
				if err != nil {
					t.Fatal(err)
				}
				if strings.HasPrefix(path, module) {
					pending = append(pending, path)
				}
			}
		}
	}
}
