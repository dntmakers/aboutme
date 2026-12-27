package app

import (
	"bytes"
	"context"
	"encoding/base64"
	"fmt"
	"io"
	"maps"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"strings"
	"testing"
	"time"

	"github.com/google/uuid"
	"gopkg.in/yaml.v3"

	"danny.vn/aboutme/apps/server/internal/auth"
	"danny.vn/aboutme/apps/server/internal/config"
	"danny.vn/aboutme/apps/server/internal/directrender"
	"danny.vn/aboutme/apps/server/internal/printrender"
	"danny.vn/aboutme/apps/server/internal/publiccache"
	"danny.vn/aboutme/apps/server/internal/realtime"
	"danny.vn/aboutme/apps/server/internal/resume/docmigrate"
	"danny.vn/aboutme/apps/server/internal/store"
	"danny.vn/aboutme/apps/server/internal/testutil"
)

const nativeRouterOrigin = "https://native.example.test"

type nativeRouter struct {
	handler  http.Handler
	pool     *store.Pool
	q        *store.Queries
	sessions *auth.SessionManager
	hub      *realtime.Hub
	requests int
}

func nativeRouterConfig(t *testing.T, dsn string) config.Config {
	t.Helper()
	values := map[string]string{
		"DATABASE_URL": dsn, "PUBLIC_ORIGIN": nativeRouterOrigin, "ENV": "dev",
		"PUBLIC_RENDER_ORIGIN": "http://127.0.0.1:20030", "APP_BUILD_DIGEST": "sha256:app", "PUBLIC_RENDERER_BUILD_DIGEST": "sha256:renderer",
		"MEDIA_BACKEND": "fs", "MEDIA_FS_DIR": t.TempDir(),
		"PASSWORD_RATE_HMAC_KEY": base64.RawURLEncoding.EncodeToString(bytes.Repeat([]byte{1}, 32)), "TOTP_ACTIVE_KEY": testTOTPActiveKey, "VIEW_PASS_KEY": testTOTPActiveKey,
		"AUTH_EMAIL_ACTIVE_KEY_ID": "k1", "AUTH_EMAIL_ACTIVE_KEY": testTOTPActiveKey, "AUTH_EMAIL_MODE": "smtp",
		"SES_FROM_ADDRESS": "noreply@example.com", "SMTP_HOST": "smtp.example.com", "SMTP_PORT": "2465", "SMTP_TLS": "implicit",
		"SMTP_USERNAME": "smtp-user", "SMTP_PASSWORD": "smtp-password-value",
		"PASSKEY_ENROLLMENT_ENABLED": "true", "TOTP_ENROLLMENT_ENABLED": "true", "MCP_ENABLED": "true",
		"PROVIDER_LOGIN_ENABLED": "github", "GITHUB_CLIENT_ID": "client", "GITHUB_CLIENT_SECRET": "client-secret-value",
		"GITHUB_EVIDENCE_CLIENT_ID": "evidence", "GITHUB_EVIDENCE_CLIENT_SECRET": "evidence-secret-value",
		"NATIVE_APP_ENABLED": "true", "NATIVE_APP_IOS_APP_ID": "ABCDE12345.vn.aboutme.app",
	}
	cfg, err := config.Load(func(name string) string { return values[name] })
	if err != nil {
		t.Fatalf("config.Load() error = %v", err)
	}
	return cfg
}

func newNativeRouter(t *testing.T) *nativeRouter {
	t.Helper()
	dsn, _ := testutil.NewMigratedTestDatabase(t)
	ctx, logger := t.Context(), discardLogger()
	cfg := nativeRouterConfig(t, dsn)
	must := func(err error) {
		t.Helper()
		if err != nil {
			t.Fatal(err)
		}
	}
	pool, err := store.NewPool(ctx, dsn)
	must(err)
	t.Cleanup(func() { pool.Close(context.Background()) })
	q := store.New(pool)
	coordinator, err := NewPublicState(ctx, q)
	must(err)
	runtime, err := ParsePublicRuntime(cfg.PublicOrigin, cfg.PublicRenderOrigin, cfg.Env, cfg.AppBuildDigest, cfg.PublicRendererBuildDigest)
	must(err)
	providers, err := auth.NewService(logger, cfg, pool)
	must(err)
	passwords, err := NewPasswordAuth(ctx, logger, cfg, pool, q)
	must(err)
	blobs, err := NewMedia(ctx, cfg)
	must(err)
	projector := docmigrate.NewIdentityProjector()
	reader, err := NewReader(q, projector, coordinator, blobs, runtime, cfg.GitHubEvidence)
	must(err)
	showcase, err := NewShowcase(pool, reader, projector, logger)
	must(err)
	cache, err := publiccache.New(128, time.Minute, time.Now)
	must(err)
	renderer := directrender.New(runtime.RenderOrigin, nil)
	_, printQueue, err := NewPrint("test", printrender.Config{}, nil)
	must(err)
	sessions := auth.NewSessionManagerWithPool(pool)
	sessions.SetNativeAccess(cfg.NativeApp.Enabled)
	account, err := NewAccount(AccountDependencies{
		Config: cfg, Pool: pool, Sessions: sessions, Coordinator: coordinator, Media: blobs, Projector: projector, Logger: logger,
	})
	must(err)
	providers.SetAccountDeleteHandler(account.DeleteHandler())
	evidence, err := NewGitHubEvidence(cfg, logger, pool, sessions)
	must(err)
	hub, err := realtime.NewHub(realtime.Config{AdmitFD: func() bool { return true }})
	must(err)
	hub.SetAvailable(true)
	t.Cleanup(hub.Close)
	viewPassKey, err := DecodeViewPassKey(cfg)
	must(err)
	streams, err := NewStreams(cfg, hub, q, sessions, coordinator, viewPassKey)
	must(err)
	views, err := NewViewCounts(cfg, logger, q, sessions, viewPassKey)
	must(err)
	public, err := NewPublic(PublicDependencies{
		Config: cfg, Runtime: runtime, Logger: logger, Reader: reader, Queries: q, Coordinator: coordinator, Cache: cache,
		Renderer: renderer, Streams: streams, PrintQueue: printQueue, Views: views.Counter, Showcase: showcase, ViewPassKey: viewPassKey,
	})
	must(err)
	resumes := NewResumes(ResumeDependencies{
		Config: cfg, Pool: pool, Projector: projector, Media: blobs, Logger: logger, Sessions: sessions,
		Coordinator: coordinator, PrintQueue: printQueue, Showcase: showcase, Origin: runtime.PublicOrigin,
	})
	evidence.SetLibrary(resumes)
	projects := NewProjects(ProjectDependencies{Config: cfg, Pool: pool, Sessions: sessions, Resumes: resumes, Evidence: evidence})
	skillEvidence, err := NewSkillEvidence(SkillEvidenceDependencies{Pool: pool, Sessions: sessions, Resumes: resumes, Evidence: evidence})
	must(err)
	tracks := NewTracks(TrackDependencies{Config: cfg, Pool: pool, Sessions: sessions, Resumes: resumes})
	reviews, err := NewSharedReviews(SharedReviewDependencies{
		Config: cfg, Pool: pool, Projector: projector, Logger: logger, Sessions: sessions, Resumes: resumes,
	})
	must(err)
	agents, err := NewAgents(ctx, cfg, pool, q, resumes, projects, skillEvidence, tracks, sessions)
	must(err)
	secondFactor, err := NewSecondFactor(logger, cfg, pool, evidence)
	must(err)
	handler := NewRouter(RouterDependencies{
		Config: cfg, Logger: logger, Public: public, Providers: providers, Account: account, Resumes: resumes, Projects: projects,
		Readiness: NewReadiness(ReadinessDependencies{
			Coordinator: coordinator, PingDatabase: pool.Ping, Renderer: renderer, PrintQueue: printQueue, PublicOrigin: runtime.PublicOrigin,
		}),
		Passwords: passwords.Service, Agents: agents, SecondFactor: secondFactor.RegisterRoutes,
		Streams: streams, Views: views.Service, Evidence: evidence.RegisterRoutes, SkillEvidence: skillEvidence, Tracks: tracks, Reviews: reviews,
	})
	return &nativeRouter{handler: handler, pool: pool, q: q, sessions: sessions, hub: hub}
}

func (n *nativeRouter) newUser(t *testing.T) uuid.UUID {
	t.Helper()
	user, err := n.q.CreateUser(t.Context(), store.CreateUserParams{Email: uuid.NewString() + "@example.test", Name: "Native owner"})
	if err != nil {
		t.Fatal(err)
	}
	return user.ID
}

func (n *nativeRouter) newNativeSession(t *testing.T) (uuid.UUID, testutil.NativeSession) {
	t.Helper()
	userID := n.newUser(t)
	return userID, testutil.IssueNativeSession(t, n.q, userID, time.Now())
}

func (n *nativeRouter) do(t *testing.T, method, path, body string, header http.Header) *httptest.ResponseRecorder {
	t.Helper()
	var reader io.Reader
	if body != "" {
		reader = strings.NewReader(body)
	}
	r := httptest.NewRequestWithContext(t.Context(), method, path, reader)
	if body != "" {
		r.Header.Set("Content-Type", "application/json")
	}
	maps.Copy(r.Header, header)
	n.requests++
	r.RemoteAddr = fmt.Sprintf("10.0.%d.%d:3000", n.requests/250, n.requests%250+1)
	rec := httptest.NewRecorder()
	n.handler.ServeHTTP(rec, r)
	return rec
}

func bearerHeader(token string) http.Header {
	return http.Header{"Authorization": {"Bearer " + token}}
}

func (n *nativeRouter) cookieHeader(t *testing.T, userID uuid.UUID) http.Header {
	t.Helper()
	raw, sess, err := n.sessions.Issue(t.Context(), userID, "browser/1.0", "127.0.0.1")
	if err != nil {
		t.Fatal(err)
	}
	return http.Header{
		"Cookie": {"__Host-session=" + raw}, "Origin": {nativeRouterOrigin},
		http.CanonicalHeaderKey(auth.CSRFHeaderName): {base64.RawURLEncoding.EncodeToString(sess.CSRFSecret)},
	}
}

type contractOperation struct {
	ID       string                `yaml:"operationId"`
	Security []map[string][]string `yaml:"security"`
	Servers  []struct {
		URL string `yaml:"url"`
	} `yaml:"servers"`
	Method string `yaml:"-"`
	Path   string `yaml:"-"`
}

func (o contractOperation) accepts(scheme string) bool {
	for _, alternative := range o.Security {
		if _, listed := alternative[scheme]; listed {
			return true
		}
	}
	return false
}

func (o contractOperation) url() string {
	replaced := strings.NewReplacer(
		"{slug}", "missing-resume", "{sectionKey}", "work", "{version}", "v1",
		"{id}", uuid.NewString(), "{entryId}", uuid.NewString(), "{checkpointId}", uuid.NewString(),
		"{grantId}", uuid.NewString(), "{identityId}", uuid.NewString(), "{evidenceId}", uuid.NewString(), "{proposalId}", uuid.NewString(),
	).Replace(o.Path)
	if o.ID == "getNativeAuthorization" {
		replaced += "?" + url.Values{
			"client_id": {auth.NativeClientID}, "redirect_uri": {nativeRouterOrigin + auth.NativeCallbackPath}, "response_type": {"code"},
			"code_challenge": {strings.Repeat("A", 43)}, "code_challenge_method": {"S256"}, "state": {strings.Repeat("A", 43)},
			"platform": {"ios"}, "purpose": {"sign_in"},
		}.Encode()
	}
	if len(o.Servers) != 0 {
		return replaced
	}
	return "/api/v1" + replaced
}

func contractOperations(t *testing.T) []contractOperation {
	t.Helper()
	raw, err := os.ReadFile("../../../../docs/api/openapi.yaml")
	if err != nil {
		t.Fatal(err)
	}
	var contract struct {
		Paths map[string]map[string]yaml.Node `yaml:"paths"`
	}
	if err = yaml.Unmarshal(raw, &contract); err != nil {
		t.Fatal(err)
	}
	var operations []contractOperation
	for path, item := range contract.Paths {
		for _, method := range []string{"get", "head", "post", "put", "patch", "delete"} {
			node, present := item[method]
			if !present {
				continue
			}
			var operation contractOperation
			if err = node.Decode(&operation); err != nil {
				t.Fatalf("%s %s: %v", method, path, err)
			}
			if shared, present := item["servers"]; present && len(operation.Servers) == 0 {
				if err = shared.Decode(&operation.Servers); err != nil {
					t.Fatalf("%s servers: %v", path, err)
				}
			}
			operation.Method, operation.Path = strings.ToUpper(method), path
			operations = append(operations, operation)
		}
	}
	if len(operations) < 100 {
		t.Fatalf("contract lists %d operations, want at least 100", len(operations))
	}
	return operations
}
