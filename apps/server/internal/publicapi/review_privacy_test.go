package publicapi

import (
	"context"
	"crypto/sha256"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/google/uuid"

	"danny.vn/aboutme/apps/server/internal/auth"
	"danny.vn/aboutme/apps/server/internal/previewcard"
	"danny.vn/aboutme/apps/server/internal/publicformat"
	"danny.vn/aboutme/apps/server/internal/publicresume"
	"danny.vn/aboutme/apps/server/internal/publicstate"
	"danny.vn/aboutme/apps/server/internal/renderjob"
	"danny.vn/aboutme/apps/server/internal/resume/docmigrate"
	"danny.vn/aboutme/apps/server/internal/store"
	"danny.vn/aboutme/apps/server/internal/testutil"
)

type inputCards struct{}

func (inputCards) Version(snapshot publicresume.Snapshot) (string, error) {
	return previewcard.VersionOf(snapshot)
}

func (inputCards) Stored(context.Context, uuid.UUID) (previewcard.StoredCard, bool, error) {
	return previewcard.StoredCard{}, false, nil
}

func (inputCards) Build(_ context.Context, snapshot publicresume.Snapshot, _ renderjob.Priority) ([]byte, error) {
	card, err := previewcard.FromSnapshot(snapshot)
	if err != nil {
		return nil, err
	}
	return json.Marshal(card)
}

type publicViews struct {
	reader *publicresume.Reader
	slug   string
	card   string
	page   string
}

func newPublicViews(t *testing.T, pool *store.Pool, slug string) publicViews {
	t.Helper()
	public, err := store.New(pool).GetPublicState(t.Context())
	if err != nil {
		t.Fatal(err)
	}
	coordinator, err := publicstate.NewCoordinator(publicstate.CoordinatorConfig{DiscoveryGeneration: public.DiscoveryGeneration})
	if err != nil {
		t.Fatal(err)
	}
	origin := mustPublicOrigin(t)
	reader, err := publicresume.NewReader(publicresume.ReaderDependencies{
		Store: store.New(pool), Projector: docmigrate.NewIdentityProjector(), Coordinator: coordinator, Origin: origin,
	})
	if err != nil {
		t.Fatal(err)
	}
	snapshot, lease, err := reader.ReadResume(t.Context(), slug, publicstate.RepresentationHTML)
	if err != nil {
		t.Fatal(err)
	}
	lease.Release()
	jsonLD, err := publicformat.JSONLD(snapshot.Public, origin, snapshot.DiscoveryEnabled)
	if err != nil {
		t.Fatal(err)
	}
	card, err := previewcard.VersionOf(snapshot)
	if err != nil {
		t.Fatal(err)
	}
	page := validHTMLIn("en", "Ada", "https://aboutme.example/"+slug, snapshot.Public.Revision, string(jsonLD.Script))
	return publicViews{reader: reader, slug: slug, card: card, page: withReviewBar(page, reviewBar(slug, "Feedback"))}
}

func (v publicViews) serve(t *testing.T, cookie *http.Cookie) map[string]string {
	t.Helper()
	sent := ""
	html, err := NewHTMLHandler(HTMLDependencies{
		Reader: v.reader, Cache: newLeaseTestCache(t), Renderer: leaseTestRenderer(t, func(body []byte) string { sent = string(body); return v.page }),
		PublicOrigin: mustPublicOrigin(t), AppDigest: "sha256:app", RendererDigest: "sha256:renderer",
	})
	if err != nil {
		t.Fatal(err)
	}
	markdown, err := NewMarkdownHandler(MarkdownDependencies{Reader: v.reader, Cache: newLeaseTestCache(t), AppDigest: "sha256:app"})
	if err != nil {
		t.Fatal(err)
	}
	queue := artifactQueueFunc(func(ctx context.Context, request renderjob.Request) (renderjob.Result, error) {
		snapshot, prepareErr := request.Prepare(ctx)
		if prepareErr != nil {
			return renderjob.Result{}, prepareErr
		}
		body := append([]byte("%PDF-1.7\n"), snapshot.Payload...)
		return renderjob.Result{Bytes: body, Digest: sha256.Sum256(body), Revision: snapshot.Revision}, nil
	})
	artifacts, err := newArtifactHandlers(ArtifactDependencies{
		Reader: v.reader, Cache: newLeaseTestCache(t), Queue: queue, PublicOrigin: mustPublicOrigin(t),
		AppDigest: "sha256:app", RendererDigest: "sha256:renderer", Clock: time.Now, Cards: inputCards{},
	})
	if err != nil {
		t.Fatal(err)
	}
	data := (&Service{}).newJSONHandler(v.reader, newLeaseTestCache(t), "sha256:app", nil, time.Now)
	api := "/api/v1/public/resumes/" + v.slug
	views := map[string]string{}
	for path, handler := range map[string]http.Handler{
		"/" + v.slug: html, "/" + v.slug + ".md": markdown, api: data, api + "/pdf": artifacts.pdf, api + "/og/" + v.card + ".png": artifacts.card,
	} {
		request := httptest.NewRequestWithContext(t.Context(), http.MethodGet, path, nil)
		request.RemoteAddr = "192.0.2.30:1234"
		if cookie != nil {
			request.AddCookie(cookie)
		}
		recorder := httptest.NewRecorder()
		handler.ServeHTTP(recorder, request)
		if recorder.Code != http.StatusOK {
			t.Fatalf("GET %s = %d %s", path, recorder.Code, recorder.Body.String())
		}
		views[path] = dumpPublicResponse(t, recorder)
	}
	views["render request"] = sent
	return views
}

func requireSameViews(t *testing.T, name string, got, want map[string]string) {
	t.Helper()
	for path, body := range want {
		if got[path] != body {
			t.Errorf("%s changed %s from %s to %s", name, path, body, got[path])
		}
	}
}

func TestPublicViews_SameForEveryVisitorAndAnyNumberOfReviews(t *testing.T) {
	pool, err := store.NewPool(t.Context(), testutil.RequireMigratedTestDatabaseURL(t))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { pool.Close(context.Background()) })
	owner, resumeID, slug := insertReviewedResume(t.Context(), t, pool)
	views := newPublicViews(t, pool, slug)
	want := views.serve(t, nil)

	var writer uuid.UUID
	for range 50 {
		writer = insertReviewUser(t.Context(), t, pool)
		if _, err = pool.Exec(t.Context(), `WITH review AS (
			INSERT INTO resume_reviews (resume_id, reviewer_id, reviewer_name, slug_seen, created_at, updated_at)
			VALUES ($1, $2, 'Typed name', $3, now(), now()) RETURNING id
		) INSERT INTO resume_review_comments (review_id, position, body) SELECT id, 0, 'A private comment' FROM review`, resumeID, writer, slug); err != nil {
			t.Fatal(err)
		}
	}
	requireSameViews(t, "fifty reviews", views.serve(t, nil), want)
	if _, err = pool.Exec(t.Context(), `INSERT INTO review_removals (id, resume_id, reviewer_id, reviewer_name, removed_by, created_at, removed_at)
		VALUES (uuidv7(), $1, $2, 'Typed name', 'writer', now(), now())`, resumeID, writer); err != nil {
		t.Fatal(err)
	}
	requireSameViews(t, "a removed review", views.serve(t, nil), want)

	blocked := insertReviewUser(t.Context(), t, pool)
	if _, err = pool.Exec(t.Context(), `INSERT INTO review_blocks (owner_id, blocked_id, blocked_name, created_at) VALUES ($1, $2, 'Blocked', now())`, owner, blocked); err != nil {
		t.Fatal(err)
	}
	sessions := auth.NewSessionManagerWithPool(pool)
	for name, account := range map[string]uuid.UUID{"the owner": owner, "a writer": writer, "a blocked account": blocked} {
		token, _, err := sessions.Issue(t.Context(), account, "", "127.0.0.1")
		if err != nil {
			t.Fatal(err)
		}
		requireSameViews(t, name, views.serve(t, &http.Cookie{Name: "__Host-session", Value: token}), want)
	}
}
