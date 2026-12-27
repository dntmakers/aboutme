package realtimeapi

import (
	"bufio"
	"context"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/google/uuid"

	"danny.vn/aboutme/apps/server/internal/auth"
	"danny.vn/aboutme/apps/server/internal/publicstate"
	"danny.vn/aboutme/apps/server/internal/realtime"
	"danny.vn/aboutme/apps/server/internal/store"
	"danny.vn/aboutme/apps/server/internal/testutil"
)

type nativeStreamFixture struct {
	server *httptest.Server
	hub    *realtime.Hub
	pool   *store.Pool
	q      *store.Queries
	userID uuid.UUID
}

func newNativeStreamFixture(t *testing.T) nativeStreamFixture {
	t.Helper()
	pool, err := store.NewPool(t.Context(), testutil.RequireMigratedTestDatabaseURL(t))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { pool.Close(context.Background()) })
	q := store.New(pool)
	user, err := q.CreateUser(t.Context(), store.CreateUserParams{Email: uuid.NewString() + "@example.com", Name: "Native stream"})
	if err != nil {
		t.Fatal(err)
	}
	hub, err := realtime.NewHub(realtime.Config{AdmitFD: func() bool { return true }})
	if err != nil {
		t.Fatal(err)
	}
	hub.SetAvailable(true)
	t.Cleanup(hub.Close)
	coordinator, err := publicstate.NewCoordinator(publicstate.CoordinatorConfig{DiscoveryGeneration: 1})
	if err != nil {
		t.Fatal(err)
	}
	sessions := auth.NewSessionManagerWithPool(pool)
	sessions.SetNativeAccess(true)
	service, err := New(Dependencies{Hub: hub, Store: q, Sessions: sessions, Coordinator: coordinator})
	if err != nil {
		t.Fatal(err)
	}
	mux := http.NewServeMux()
	service.RegisterRoutes(mux)
	server := httptest.NewServer(mux)
	t.Cleanup(server.Close)
	return nativeStreamFixture{server: server, hub: hub, pool: pool, q: q, userID: user.ID}
}

func (f nativeStreamFixture) open(t *testing.T, token string) *bufio.Reader {
	t.Helper()
	ctx, cancel := context.WithTimeout(t.Context(), 15*time.Second)
	t.Cleanup(cancel)
	request, err := http.NewRequestWithContext(ctx, http.MethodGet, f.server.URL+"/api/v1/events", nil)
	if err != nil {
		t.Fatal(err)
	}
	request.Header.Set("Authorization", "Bearer "+token)
	response, err := f.server.Client().Do(request)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		if closeErr := response.Body.Close(); closeErr != nil {
			t.Errorf("close native stream: %v", closeErr)
		}
	})
	if response.StatusCode != http.StatusOK || len(response.Header.Values("Set-Cookie")) != 0 {
		t.Fatalf("native stream = %d %v", response.StatusCode, response.Header)
	}
	reader := bufio.NewReader(response.Body)
	if frame := readFrame(t, reader); frame != "event: heartbeat\ndata: {\"version\":1}\n\n" {
		t.Fatalf("first frame = %q", frame)
	}
	return reader
}

func TestNativeStream_ClosesWhenItsAccessTokenExpires(t *testing.T) {
	f := newNativeStreamFixture(t)
	const remaining = 2 * time.Second
	session := testutil.IssueNativeSession(t, f.q, f.userID, time.Now().Add(remaining-testutil.NativeAccessLifetime))
	started := time.Now()
	reader := f.open(t, session.AccessToken)
	if _, err := reader.ReadByte(); !errors.Is(err, io.EOF) {
		t.Fatalf("stream after the token expired: %v, want EOF", err)
	}
	if elapsed := time.Since(started); elapsed > remaining+3*time.Second {
		t.Fatalf("stream outlived its token by %v", elapsed-remaining)
	}
}

func TestNativeStream_EndsAtTheNextFrameAfterRevocation(t *testing.T) {
	f := newNativeStreamFixture(t)
	session := testutil.IssueNativeSession(t, f.q, f.userID, time.Now())
	reader := f.open(t, session.AccessToken)
	resumeID := uuid.New()
	f.hub.Publish(realtime.Change{AccountID: f.userID, ResumeID: resumeID, Revision: 2})
	readFrame(t, reader)
	if _, err := f.pool.Exec(t.Context(), `UPDATE sessions SET revoked_at = now() WHERE id = $1`, session.ID); err != nil {
		t.Fatal(err)
	}
	f.hub.Publish(realtime.Change{AccountID: f.userID, ResumeID: resumeID, Revision: 3})
	if _, err := reader.ReadByte(); !errors.Is(err, io.EOF) {
		t.Fatalf("stream after revocation: %v, want EOF", err)
	}
}
