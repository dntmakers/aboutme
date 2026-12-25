package publicapi

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/google/uuid"

	schema "danny.vn/aboutme/packages/schema/gen/go"

	"danny.vn/aboutme/apps/server/internal/publicformat"
	"danny.vn/aboutme/apps/server/internal/publicresume"
	"danny.vn/aboutme/apps/server/internal/publicstate"
	"danny.vn/aboutme/apps/server/internal/resume/docmigrate"
	"danny.vn/aboutme/apps/server/internal/store"
)

func reviewBar(slug, label string) string {
	return `<span class="public-actions"><a class="public-review" href="/app/review/` + slug + `">` + label + `</a></span>`
}

func withReviewBar(page, bar string) string {
	return replaceOnce(page, `</a></div>`, `</a>`+bar+`</div>`)
}

func reviewReader(t *testing.T, live, signInToView bool, enabled *bool) *publicresume.Reader {
	t.Helper()
	slug, lng := "ada", "en"
	reader, err := publicresume.NewReader(publicresume.ReaderDependencies{
		Store: formatReadStore{row: store.Resume{
			ID: formatResumeID, Slug: &slug, Live: live, Revision: 1, Lng: &lng, SchemaVersion: int32(schema.CurrentVersion),
			PersonalDetails: []byte(`{"fullName":"Ada"}`), Content: []byte(`{}`), Customization: []byte(`{}`),
			SignInToView: signInToView, FeedbackEnabled: store.NullableBool(enabled),
		}},
		Projector: docmigrate.NewIdentityProjector(), Coordinator: newLeaseTestCoordinator(t), Origin: mustPublicOrigin(t),
	})
	if err != nil {
		t.Fatal(err)
	}
	return reader
}

func TestReviewLink_ShowsOnlyWhileOpen(t *testing.T) {
	yes, no := true, false
	for _, tc := range []struct {
		name         string
		signInToView bool
		enabled      *bool
		open         bool
	}{
		{"never chosen", false, nil, false},
		{"turned off", false, &no, false},
		{"turned on", false, &yes, true},
		{"never chosen behind sign in", true, nil, false},
		{"turned off behind sign in", true, &no, false},
		{"turned on behind sign in", true, &yes, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			reader := reviewReader(t, true, tc.signInToView, tc.enabled)
			snapshot, lease, err := reader.ReadResume(t.Context(), "ada", publicstate.RepresentationHTML)
			if err != nil {
				t.Fatal(err)
			}
			lease.Release()
			response, err := NewPublicJSON(snapshot.Public, snapshot.ProjectLinks, snapshot.FeedbackOpen)
			if err != nil {
				t.Fatal(err)
			}
			var envelope struct {
				Data struct {
					FeedbackOpen *bool `json:"feedbackOpen"`
				} `json:"data"`
			}
			if err = json.Unmarshal(response.Body, &envelope); err != nil || envelope.Data.FeedbackOpen == nil || *envelope.Data.FeedbackOpen != tc.open {
				t.Fatalf("public JSON = %s error = %v, want feedbackOpen %v", response.Body, err, tc.open)
			}
			if tc.signInToView {
				return
			}
			sent := ""
			page := validHTMLIn("en", "Ada", "https://aboutme.example/ada", "1", "")
			if tc.open {
				page = withReviewBar(page, reviewBar("ada", "Feedback"))
			}
			status := serveReviewPage(t, reader, func(body []byte) string { sent = string(body); return page })
			if status != http.StatusOK || strings.Contains(sent, `"reviewUrl":"/app/review/ada"`) != tc.open || strings.Contains(sent, "reviewUrl") != tc.open {
				t.Fatalf("page = %d after request %s, want 200 and a review address only while open", status, sent)
			}
		})
	}
	if _, lease, err := reviewReader(t, false, false, &yes).ReadResume(t.Context(), "ada", publicstate.RepresentationHTML); err == nil {
		lease.Release()
		t.Fatal("a private resume was served")
	}
}

func serveReviewPage(t *testing.T, reader *publicresume.Reader, page func([]byte) string) int {
	t.Helper()
	handler, err := NewHTMLHandler(HTMLDependencies{
		Reader: reader, Cache: newLeaseTestCache(t), Renderer: leaseTestRenderer(t, page), PublicOrigin: mustPublicOrigin(t),
		AppDigest: "sha256:app", RendererDigest: "sha256:renderer",
	})
	if err != nil {
		t.Fatal(err)
	}
	recorder := httptest.NewRecorder()
	handler.ServeHTTP(recorder, newLeaseTestRequest("/ada"))
	return recorder.Code
}

func TestReviewLink_ValidatorTakesExactlyOneExactLink(t *testing.T) {
	for _, language := range []struct{ lng, label, other, projects string }{
		{"en", "Feedback", "Góp ý", "Projects"}, {"vi", "Góp ý", "Feedback", "Dự án"}, {"vi-VN", "Góp ý", "Feedback", "Dự án"},
	} {
		public := publicresume.PublicResume{Slug: "ada", Revision: "1", Lng: language.lng, Document: publicresume.PublicResumeDocument{
			PersonalDetails: publicresume.PublicPersonalDetails{FullName: "Ada"}}}
		origin := mustPublicOrigin(t)
		closed := withEntryPoints(expectedPublicPage(public, nil, nil), "ada", nil, origin)
		open := closed
		open.ReviewURL = reviewPath("ada")
		plain := strings.Replace(validHTMLIn(language.lng, "Ada", "https://aboutme.example/ada", "1", ""), "Built with aboutme.vn", creditText(language.lng), 1)
		plain = strings.Replace(plain, "<title>Ada — Resume</title>", "<title>"+open.Title+"</title>", 1)
		bar := reviewBar("ada", language.label)
		link := strings.TrimSuffix(strings.TrimPrefix(bar, `<span class="public-actions">`), `</span>`)
		valid := withReviewBar(plain, bar)
		jsonLD, err := publicformat.JSONLD(public, origin, false)
		if err != nil {
			t.Fatal(err)
		}
		reject := func(page publicPage, html string) string {
			return publicHTMLRejectionForPage([]byte(html), public, page, origin, jsonLD, false)
		}
		if rule := reject(open, valid); rule != "" {
			t.Fatalf("%s: a valid page is rejected by %q", language.lng, rule)
		}
		if rule := reject(closed, plain); rule != "" {
			t.Fatalf("%s: a closed page without the link is rejected by %q", language.lng, rule)
		}
		if rule := reject(closed, valid); rule != "review_link" {
			t.Errorf("%s: a link while closed gave %q", language.lng, rule)
		}
		for name, html := range map[string]string{
			"missing":            plain,
			"second":             withReviewBar(plain, strings.Replace(bar, link, link+link, 1)),
			"outside the bar":    strings.Replace(plain, "body</main>", link+"</main>", 1),
			"inside the article": strings.Replace(plain, "body</main>", "<article>"+bar+"</article></main>", 1),
			"after projects":     withReviewBar(plain, strings.Replace(bar, link, "<b></b>"+link, 1)),
			"absolute address":   strings.Replace(valid, `href="/app/review/ada"`, `href="https://aboutme.example/app/review/ada"`, 1),
			"another resume":     strings.Replace(valid, `href="/app/review/ada"`, `href="/app/review/eve"`, 1),
			"extra attribute":    strings.Replace(valid, `<a class="public-review"`, `<a target="_blank" class="public-review"`, 1),
			"extra class":        strings.Replace(valid, `class="public-review"`, `class="public-review seen"`, 1),
			"no class":           strings.Replace(valid, `class="public-review"`, `id="review"`, 1),
			"other language":     strings.Replace(valid, ">"+language.label+"<", ">"+language.other+"<", 1),
			"a count":            strings.Replace(valid, ">"+language.label+"<", ">"+language.label+" 3<", 1),
			"nested element":     strings.Replace(valid, ">"+language.label+"<", "><b>"+language.label+"</b><", 1),
		} {
			want := "review_link"
			if name == "no class" {
				want = "anchor_scheme"
			}
			if rule := reject(open, html); rule != want {
				t.Errorf("%s: %s gave %q, want %q", language.lng, name, rule, want)
			}
		}
	}
}

func TestPublicHTML_NeitherReadsNorForwardsACookie(t *testing.T) {
	yes := true
	page := withReviewBar(validHTMLIn("en", "Ada", "https://aboutme.example/ada", "1", ""), reviewBar("ada", "Feedback"))
	var want string
	for _, cookie := range []string{"", "owner-session", "writer-session", "blocked-session"} {
		sent := ""
		handler, err := NewHTMLHandler(HTMLDependencies{
			Reader: reviewReader(t, true, false, &yes), Cache: newLeaseTestCache(t),
			Renderer:     leaseTestRenderer(t, func(body []byte) string { sent = string(body); return page }),
			PublicOrigin: mustPublicOrigin(t), AppDigest: "sha256:app", RendererDigest: "sha256:renderer",
		})
		if err != nil {
			t.Fatal(err)
		}
		request := newLeaseTestRequest("/ada")
		if cookie != "" {
			request.AddCookie(&http.Cookie{Name: "__Host-session", Value: cookie})
		}
		recorder := httptest.NewRecorder()
		handler.ServeHTTP(recorder, request)
		got := dumpPublicResponse(t, recorder) + sent
		if recorder.Code != http.StatusOK || strings.Contains(sent, cookie) && cookie != "" {
			t.Fatalf("page with cookie %q = %d, render request %s", cookie, recorder.Code, sent)
		}
		if want == "" {
			want = got
		}
		if got != want {
			t.Fatalf("page with cookie %q = %s, want the page without one %s", cookie, got, want)
		}
	}
}

func dumpPublicResponse(t *testing.T, recorder *httptest.ResponseRecorder) string {
	t.Helper()
	header, err := json.Marshal(recorder.Header())
	if err != nil {
		t.Fatal(err)
	}
	return string(header) + recorder.Body.String()
}

func insertReviewedResume(ctx context.Context, t *testing.T, pool *store.Pool) (owner, resumeID uuid.UUID, slug string) {
	t.Helper()
	slug = "review-" + uuid.NewString()[:8]
	owner = insertReviewUser(ctx, t, pool)
	if err := pool.QueryRow(ctx, `
		INSERT INTO resumes (user_id, title, slug, live, seo_geo_enabled, schema_version, lng, personal_details, content, customization, feedback_enabled)
		VALUES ($1, 'Reviewed', $2, true, true, $3, 'en', '{"fullName":"Ada"}', '{}', '{}', true) RETURNING id`,
		owner, slug, docmigrate.CurrentVersion).Scan(&resumeID); err != nil {
		t.Fatal(err)
	}
	return owner, resumeID, slug
}

func insertReviewUser(ctx context.Context, t *testing.T, pool *store.Pool) uuid.UUID {
	t.Helper()
	var id uuid.UUID
	if err := pool.QueryRow(ctx, `INSERT INTO users (email, name) VALUES ($1, 'Account') RETURNING id`, uuid.NewString()+"@example.com").Scan(&id); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		if _, err := pool.Exec(context.WithoutCancel(ctx), `DELETE FROM users WHERE id = $1`, id); err != nil {
			t.Error(err)
		}
	})
	return id
}
