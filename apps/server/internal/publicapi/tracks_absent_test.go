package publicapi

import (
	"bytes"
	"context"
	"errors"
	"io"
	"io/fs"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"danny.vn/aboutme/apps/server/internal/directrender"
	"danny.vn/aboutme/apps/server/internal/publiccache"
	"danny.vn/aboutme/apps/server/internal/publicresume"
	"danny.vn/aboutme/apps/server/internal/publicstate"
	"danny.vn/aboutme/apps/server/internal/resume/docmigrate"
	"danny.vn/aboutme/apps/server/internal/showcase"
	"danny.vn/aboutme/apps/server/internal/store"
	"danny.vn/aboutme/apps/server/internal/testutil"
	"danny.vn/aboutme/apps/server/internal/track"
)

func TestTracks_NoPublicPackageOrQueryReadsThem(t *testing.T) {
	queries, err := filepath.Glob("../../sql/*.sql")
	if err != nil || len(queries) == 0 {
		t.Fatalf("no query files: %v", err)
	}
	for _, path := range queries {
		raw, readErr := os.ReadFile(path)
		if readErr != nil {
			t.Fatal(readErr)
		}
		if filepath.Base(path) != "tracks.sql" && bytes.Contains(raw, []byte("track_entries")) {
			t.Errorf("%s reads track_entries", path)
		}
		if filepath.Base(path) == "tracks.sql" && (bytes.Contains(raw, []byte("resumes")) || bytes.Contains(raw, []byte("public_state"))) {
			t.Errorf("%s touches a public table", path)
		}
	}
	for _, name := range []string{"publicapi", "publicresume", "publicformat", "showcase", "previewcard", "realtime", "realtimeapi"} {
		walkErr := filepath.WalkDir("../"+name, func(path string, entry fs.DirEntry, walkErr error) error {
			if walkErr != nil || entry.IsDir() || !strings.HasSuffix(path, ".go") || strings.HasSuffix(path, "_test.go") {
				return walkErr
			}
			raw, readErr := os.ReadFile(path)
			if readErr != nil {
				return readErr
			}
			for _, forbidden := range []string{`internal/track"`, "TrackEntr", "AccountExportTracks"} {
				if bytes.Contains(raw, []byte(forbidden)) {
					t.Errorf("%s uses %s", path, forbidden)
				}
			}
			return nil
		})
		if walkErr != nil {
			t.Fatal(walkErr)
		}
	}
}

type capturedRenders struct {
	mu     sync.Mutex
	bodies [][]byte
}

func (c *capturedRenders) RoundTrip(r *http.Request) (*http.Response, error) {
	body, err := io.ReadAll(r.Body)
	if err != nil {
		return nil, err
	}
	c.mu.Lock()
	defer c.mu.Unlock()
	c.bodies = append(c.bodies, body)
	return nil, errors.New("the renderer is not running")
}

func TestTracks_NoPublicRepresentationCarriesAnEntry(t *testing.T) {
	ctx := t.Context()
	pool, err := store.NewPool(ctx, testutil.RequireMigratedTestDatabaseURL(t))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { pool.Close(context.Background()) })
	q := store.New(pool)

	var userID, resumeID uuid.UUID
	if err = pool.QueryRow(ctx, `INSERT INTO users (email, name) VALUES ($1, 'Track absence') RETURNING id`,
		uuid.NewString()+"@example.test").Scan(&userID); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		if _, cleanupErr := pool.Exec(context.Background(), `DELETE FROM users WHERE id = $1`, userID); cleanupErr != nil {
			t.Error(cleanupErr)
		}
	})
	slug := "track-absent-" + uuid.NewString()[:8]
	if err = pool.QueryRow(ctx, `
		INSERT INTO resumes (user_id, title, slug, live, seo_geo_enabled, schema_version, lng, personal_details, content, customization)
		VALUES ($1, 'Resume', $2, true, true, $3, 'en', '{"fullName":"Ada"}', '{}',
			'{"colors":{"primary":"#1d4ed8","text":"#111111","background":"#ffffff"},"layout":{"columns":1,"sections":{"main":[],"sidebar":[]}}}')
		RETURNING id`, userID, slug, docmigrate.CurrentVersion).Scan(&resumeID); err != nil {
		t.Fatal(err)
	}

	const sentinel = "track-sentinel-9f3c"
	if _, err = track.NewStore().CreateTx(ctx, q, userID, track.Content{
		Date: "2026-01-01", Kind: "work", Title: sentinel, Body: sentinel, Technologies: []string{sentinel},
		Links: []track.Link{{URL: "https://example.test/" + sentinel, Label: sentinel}},
	}, track.WriterOwner, time.Now()); err != nil {
		t.Fatal(err)
	}

	origin := mustPublicOrigin(t)
	state, err := q.GetPublicState(ctx)
	if err != nil && !errors.Is(err, pgx.ErrNoRows) {
		t.Fatal(err)
	}
	coordinator, err := publicstate.NewCoordinator(publicstate.CoordinatorConfig{DiscoveryGeneration: max(state.DiscoveryGeneration, 1)})
	if err != nil {
		t.Fatal(err)
	}
	projector := docmigrate.NewIdentityProjector()
	reader, err := publicresume.NewReader(publicresume.ReaderDependencies{Store: q, Projector: projector, Coordinator: coordinator, Origin: origin})
	if err != nil {
		t.Fatal(err)
	}
	listing, err := showcase.New(showcase.Dependencies{DB: pool, Reader: reader, Projector: projector})
	if err != nil {
		t.Fatal(err)
	}
	cache, err := publiccache.New(16, time.Minute, time.Now)
	if err != nil {
		t.Fatal(err)
	}
	renderOrigin, err := directrender.ParseRenderOrigin("http://127.0.0.1:20030", "development")
	if err != nil {
		t.Fatal(err)
	}
	renders := &capturedRenders{}
	eligible, err := q.ListEligiblePublicSlugs(ctx)
	if err != nil {
		t.Fatal(err)
	}
	service, err := NewService(ServiceDependencies{
		Reader: reader, Cache: cache, Coordinator: coordinator, PublicOrigin: origin, AppDigest: "sha256:app", RendererDigest: "sha256:renderer",
		DiscoveryStore: &formatDiscoveryStore{snapshots: []formatDiscoverySnapshot{{generation: max(state.DiscoveryGeneration, 1), slugs: eligible}}},
		Renderer:       directrender.New(renderOrigin, &http.Client{Transport: renders}), Showcase: listing,
	})
	if err != nil {
		t.Fatal(err)
	}

	for _, test := range []struct {
		path string
		ok   bool
	}{
		{"/api/v1/public/resumes/" + slug, true},
		{"/" + slug + ".md", true},
		{"/sitemap.xml", true},
		{"/llms.txt", true},
		{"/robots.txt", true},
		{showcasePath, true},
		{"/" + slug, false},
		{"/" + slug + "/projects", false},
	} {
		w := httptest.NewRecorder()
		service.ServeHTTP(w, httptest.NewRequestWithContext(ctx, http.MethodGet, test.path, nil))
		if test.ok && w.Code != http.StatusOK {
			t.Errorf("%s status = %d", test.path, w.Code)
		}
		if strings.Contains(w.Body.String(), sentinel) {
			t.Errorf("%s carries a track entry", test.path)
		}
	}
	if len(renders.bodies) == 0 {
		t.Fatal("no render request was captured")
	}
	for _, body := range renders.bodies {
		if bytes.Contains(body, []byte(sentinel)) {
			t.Error("a render request carries a track entry")
		}
	}

	var revision int64
	if err = pool.QueryRow(ctx, `SELECT revision FROM resumes WHERE id = $1`, resumeID).Scan(&revision); err != nil || revision != 1 {
		t.Fatalf("a track write moved the resume revision: %d, %v", revision, err)
	}
}
