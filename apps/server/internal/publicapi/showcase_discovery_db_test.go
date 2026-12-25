package publicapi

import (
	"bytes"
	"context"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"

	schema "danny.vn/aboutme/packages/schema/gen/go"

	"danny.vn/aboutme/apps/server/internal/directrender"
	"danny.vn/aboutme/apps/server/internal/publiccache"
	"danny.vn/aboutme/apps/server/internal/publicresume"
	"danny.vn/aboutme/apps/server/internal/publicstate"
	"danny.vn/aboutme/apps/server/internal/renderjob"
	"danny.vn/aboutme/apps/server/internal/resume/docmigrate"
	"danny.vn/aboutme/apps/server/internal/showcase"
	"danny.vn/aboutme/apps/server/internal/store"
	"danny.vn/aboutme/apps/server/internal/testutil"
)

func TestListedResumeWithDiscoveryOffKeepsNoindexOnPageAndCard(t *testing.T) {
	ctx, cancel := context.WithTimeout(t.Context(), 60*time.Second)
	t.Cleanup(cancel)
	dsn, _ := testutil.NewMigratedTestDatabase(t)
	pool, err := pgxpool.New(ctx, dsn)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(pool.Close)

	const slug = "listed-not-indexed"
	resumeID := insertLiveResumeWithDiscoveryOff(ctx, t, pool, slug)

	queries := store.New(pool)
	coordinator, err := publicstate.NewCoordinator(publicstate.CoordinatorConfig{DiscoveryGeneration: 1})
	if err != nil {
		t.Fatal(err)
	}
	reader, err := publicresume.NewReader(publicresume.ReaderDependencies{
		Store: queries, Projector: docmigrate.NewIdentityProjector(), Coordinator: coordinator, Origin: mustPublicOrigin(t),
	})
	if err != nil {
		t.Fatal(err)
	}
	listing, err := showcase.New(showcase.Dependencies{
		DB: pool, Reader: reader, Projector: docmigrate.NewIdentityProjector(), Now: time.Now,
	})
	if err != nil {
		t.Fatal(err)
	}
	tx, err := pool.Begin(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if err = listing.PublishTx(ctx, store.New(tx), showcase.PublishChange{ResumeID: resumeID, Enabled: true}); err != nil {
		t.Fatalf("PublishTx() error = %v", err)
	}
	if err = tx.Commit(ctx); err != nil {
		t.Fatal(err)
	}
	page, err := listing.List(ctx, showcase.Filter{Page: 1})
	if err != nil {
		t.Fatal(err)
	}
	if len(page.Items) != 1 || page.Items[0].Slug != slug {
		t.Fatalf("listing = %+v, want only %s", page.Items, slug)
	}

	cache, err := publiccache.New(4, time.Minute, time.Now)
	if err != nil {
		t.Fatal(err)
	}
	renderOrigin, err := directrender.ParseRenderOrigin("http://127.0.0.1:20030", "development")
	if err != nil {
		t.Fatal(err)
	}
	html := validHTMLIn("en", "Ada", "https://aboutme.example/"+slug, "1", "")
	renderer := directrender.New(renderOrigin, &http.Client{Transport: htmlRoundTrip(func(*http.Request) (*http.Response, error) {
		return &http.Response{StatusCode: http.StatusOK, Header: http.Header{"Content-Type": {"text/html; charset=utf-8"}},
			Body: io.NopCloser(bytes.NewBufferString(html))}, nil
	})})
	htmlHandler, err := NewHTMLHandler(HTMLDependencies{Reader: reader, Cache: cache, Renderer: renderer,
		PublicOrigin: mustPublicOrigin(t), AppDigest: "sha256:app", RendererDigest: "sha256:renderer"})
	if err != nil {
		t.Fatal(err)
	}
	queue := artifactQueueFunc(func(context.Context, renderjob.Request) (renderjob.Result, error) {
		t.Fatal("the share-image render queue ran while stored cards are on")
		return renderjob.Result{}, nil
	})
	artifacts, err := newArtifactHandlers(ArtifactDependencies{PublicOrigin: mustPublicOrigin(t),
		Reader: reader, Cache: cache, Queue: queue, AppDigest: "sha256:app", RendererDigest: "sha256:renderer",
		Clock: time.Now, Cards: &fakeCards{version: cardVersion},
	})
	if err != nil {
		t.Fatal(err)
	}

	for _, test := range []struct {
		name    string
		handler http.Handler
		path    string
	}{
		{"page", htmlHandler, "/" + slug},
		{"card", artifacts.card, "/api/v1/public/resumes/" + slug + "/og/" + cardVersion + ".png"},
		{"card alias", artifacts.png, "/api/v1/public/resumes/" + slug + "/og.png"},
	} {
		request := httptest.NewRequestWithContext(ctx, http.MethodGet, test.path, nil)
		request.RemoteAddr = "192.0.2.60:1234"
		response := httptest.NewRecorder()
		test.handler.ServeHTTP(response, request)
		if response.Code != http.StatusOK {
			t.Fatalf("%s = %d %q", test.name, response.Code, response.Body)
		}
		if got := response.Header().Get("X-Robots-Tag"); got != noindex {
			t.Errorf("%s X-Robots-Tag = %q, want %q", test.name, got, noindex)
		}
	}
}

func insertLiveResumeWithDiscoveryOff(ctx context.Context, t *testing.T, pool *pgxpool.Pool, slug string) uuid.UUID {
	t.Helper()
	name := "Ada"
	encode := func(value any) []byte {
		encoded, err := json.Marshal(value)
		if err != nil {
			t.Fatal(err)
		}
		return encoded
	}
	var userID, resumeID uuid.UUID
	if err := pool.QueryRow(ctx, `INSERT INTO users (email, name) VALUES ($1, 'Showcase Test') RETURNING id`,
		uuid.NewString()+"@example.com").Scan(&userID); err != nil {
		t.Fatalf("insert user: %v", err)
	}
	if err := pool.QueryRow(ctx, `
		INSERT INTO resumes (user_id, title, slug, live, seo_geo_enabled, schema_version, lng, personal_details, content, customization)
		VALUES ($1, 'Showcase', $2, true, false, $3, 'en', $4, $5, $6) RETURNING id`,
		userID, slug, docmigrate.CurrentVersion,
		encode(schema.PersonalDetails{FullName: &name}),
		encode(map[string]schema.Section{}),
		encode(schema.Customization{
			Colors: schema.Colors{Primary: "#1d4ed8", Text: "#111111", Background: "#ffffff"},
			Layout: schema.Layout{Columns: 1, Sections: schema.Sections{Main: []string{}, Sidebar: []string{}}},
		}),
	).Scan(&resumeID); err != nil {
		t.Fatalf("insert resume: %v", err)
	}
	return resumeID
}
