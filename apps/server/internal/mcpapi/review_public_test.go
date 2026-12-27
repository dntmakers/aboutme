package mcpapi

import (
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"danny.vn/aboutme/apps/server/internal/directrender"
	"danny.vn/aboutme/apps/server/internal/publicapi"
	"danny.vn/aboutme/apps/server/internal/publiccache"
	"danny.vn/aboutme/apps/server/internal/publicresume"
	"danny.vn/aboutme/apps/server/internal/publicstate"
	"danny.vn/aboutme/apps/server/internal/resume/docmigrate"
)

type recordedRenders struct{ requests []string }

func (r *recordedRenders) RoundTrip(request *http.Request) (*http.Response, error) {
	body, err := io.ReadAll(request.Body)
	if err != nil {
		return nil, err
	}
	r.requests = append(r.requests, string(body))
	return nil, errors.New("this test records what the renderer is asked for")
}

func (w *reviewWorld) publicService(t *testing.T, renders *recordedRenders) http.Handler {
	t.Helper()
	state, err := w.h.q.GetPublicState(t.Context())
	if err != nil {
		t.Fatal(err)
	}
	coordinator, err := publicstate.NewCoordinator(publicstate.CoordinatorConfig{DiscoveryGeneration: state.DiscoveryGeneration})
	if err != nil {
		t.Fatal(err)
	}
	origin, err := publicresume.ParsePublicOrigin("https://aboutme.example", "production")
	if err != nil {
		t.Fatal(err)
	}
	reader, err := publicresume.NewReader(publicresume.ReaderDependencies{
		Store: w.h.q, Projector: docmigrate.NewIdentityProjector(), Coordinator: coordinator, Media: w.media, Origin: origin, Evidence: true,
	})
	if err != nil {
		t.Fatal(err)
	}
	cache, err := publiccache.New(8, time.Minute, time.Now)
	if err != nil {
		t.Fatal(err)
	}
	renderOrigin, err := directrender.ParseRenderOrigin("http://127.0.0.1:20030", "test")
	if err != nil {
		t.Fatal(err)
	}
	service, err := publicapi.NewService(publicapi.ServiceDependencies{
		Reader: reader, DiscoveryStore: w.h.q, Coordinator: coordinator, Cache: cache,
		Renderer: directrender.New(renderOrigin, &http.Client{Transport: renders}), PublicOrigin: origin,
		AppDigest: "sha256:app", RendererDigest: "sha256:renderer", Clock: time.Now,
	})
	if err != nil {
		t.Fatal(err)
	}
	return service
}

func (w *reviewWorld) representations(t *testing.T) string {
	t.Helper()
	stored := w.storedResume(t)
	if !stored.Live || stored.Slug == nil {
		return "not published"
	}
	renders := &recordedRenders{}
	service, slug := w.publicService(t, renders), *stored.Slug
	read := func(path string) *httptest.ResponseRecorder {
		request := httptest.NewRequestWithContext(t.Context(), http.MethodGet, path, nil)
		request.RemoteAddr = "192.0.2.40:1234"
		response := httptest.NewRecorder()
		service.ServeHTTP(response, request)
		return response
	}
	var out strings.Builder
	for _, path := range []string{
		"/" + slug + ".md", "/api/v1/public/resumes/" + slug, "/api/v1/public/resumes/" + slug + "/photo", "/sitemap.xml", "/llms.txt",
	} {
		response := read(path)
		if response.Code != http.StatusOK || response.Body.Len() == 0 {
			t.Fatalf("%s = %d %s", path, response.Code, response.Body)
		}
		if strings.HasSuffix(path, ".xml") || strings.HasSuffix(path, ".txt") {
			if !strings.Contains(response.Body.String(), slug) {
				t.Fatalf("%s does not list the resume", path)
			}
		}
		fmt.Fprintf(&out, "%s\t%s\t%x\n", path, response.Header().Get("ETag"), response.Body.Bytes())
	}
	linkHidden := false
	for _, section := range stored.Doc.Content {
		for _, entry := range section.ProjectEntries {
			linkHidden = linkHidden || entry.ID == w.linkedEntry && entry.IsHidden != nil && *entry.IsHidden
		}
	}
	for _, path := range []string{"/" + slug, "/" + slug + "/projects", "/" + slug + "/projects/" + w.atlas.Slug} {
		asked := len(renders.requests)
		response := read(path)
		if linkHidden && path != "/"+slug {
			if response.Code != http.StatusNotFound || len(renders.requests) != asked {
				t.Fatalf("%s = %d for a hidden project, want 404", path, response.Code)
			}
			out.WriteString(path + "\thidden\n")
			continue
		}
		if len(renders.requests) != asked+1 {
			t.Fatalf("%s = %d without a render request", path, response.Code)
		}
		out.WriteString(path + "\t" + renders.requests[asked] + "\n")
	}
	return out.String()
}

func TestPublicRepresentationsSeeAnOwnersChange(t *testing.T) {
	w := newReviewWorld(t)
	before := strings.Split(w.representations(t), "\n")
	w.exec(t, `UPDATE projects SET document = jsonb_set(document, '{text,en,name}', '"Changed by the owner"'), revision = revision + 1 WHERE id = $1`, w.atlas.ID)
	w.ownerSaves(t, `UPDATE resumes SET personal_details = jsonb_set(personal_details, '{headline}', '"Changed by the owner"') WHERE id = $1`)
	after := strings.Split(w.representations(t), "\n")
	changed := map[string]bool{}
	for i := range before {
		path, _, _ := strings.Cut(before[i], "\t")
		changed[path] = before[i] != after[i]
	}
	slug := *w.resume.Slug
	for _, path := range []string{"/" + slug, "/" + slug + ".md", "/api/v1/public/resumes/" + slug, "/" + slug + "/projects", "/" + slug + "/projects/" + w.atlas.Slug} {
		if !changed[path] {
			t.Errorf("%s hides an owner's change from this comparison", path)
		}
	}
}
