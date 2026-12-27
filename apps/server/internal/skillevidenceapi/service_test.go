package skillevidenceapi

import (
	"bytes"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"reflect"
	"strings"
	"testing"

	"github.com/google/uuid"

	"danny.vn/aboutme/apps/server/internal/resumeapi"
	"danny.vn/aboutme/apps/server/internal/skillevidence"
)

func TestRead_ServesTheOwnersView(t *testing.T) {
	h := newHarness(t)
	first := h.seedResume(t, h.user.ID, "PostgreSQL", "Kafka")
	second := h.seedResume(t, h.user.ID, "Go")
	project := h.seedProject(t, h.user.ID, "Postgres 16")
	h.seedConfirmedEvidence(t, h.user.ID, project)

	read := h.send(t, http.MethodGet, Path, "", h.token)
	if read.Code != http.StatusOK || read.Header().Get("Cache-Control") != "no-store, no-transform" || read.Header().Get("ETag") != "" {
		t.Fatalf("read = %d %v %s", read.Code, read.Header(), read.Body.String())
	}
	view := decodeView(t, read.Body.Bytes())
	var states []string
	for _, s := range view.Skills {
		states = append(states, s.Key+"="+string(s.Evidence))
	}
	want := []string{"postgresql=github", "kafka=none", "go=none"}
	if !reflect.DeepEqual(states, want) || len(view.Resumes) != 2 || view.ProjectCount != 1 || !view.EvidenceAvailable ||
		len(view.Projects) != 1 || view.Projects[0].ConfirmedEvidence != 1 {
		t.Fatalf("view = %+v, want states %q", view, want)
	}
	if again := h.send(t, http.MethodGet, Path, "", h.token); !bytes.Equal(again.Body.Bytes(), read.Body.Bytes()) {
		t.Fatal("equal stored data gave different bytes")
	}
	filtered := decodeView(t, h.send(t, http.MethodGet, Path+"?resumeId="+second.String(), "", h.token).Body.Bytes())
	if len(filtered.Resumes) != 1 || filtered.Resumes[0].ID != second || len(filtered.Skills) != 1 || filtered.Skills[0].Key != "go" ||
		len(filtered.Projects) != 0 || filtered.ProjectCount != 1 {
		t.Fatalf("filtered view of %s (not %s) = %+v", second, first, filtered)
	}
	h.svc.evidence = evidenceOn(false)
	off := decodeView(t, h.send(t, http.MethodGet, Path, "", h.token).Body.Bytes())
	if off.EvidenceAvailable || off.Skills[0].Evidence != skillevidence.StateProject || off.Projects[0].ConfirmedEvidence != 0 {
		t.Fatalf("view with evidence off = %+v", off)
	}
}

func TestRead_RefusesEveryOtherCaller(t *testing.T) {
	h := newHarness(t)
	own := h.seedResume(t, h.user.ID, "Go")
	h.seedProject(t, h.user.ID, "Go")
	other := h.newAccount(t)
	foreign := h.seedResume(t, other.user.ID, "Rust")

	bearer := httptest.NewRequestWithContext(t.Context(), http.MethodGet, Path, nil)
	bearer.Header.Set("Authorization", "Bearer "+h.token)
	recorder := httptest.NewRecorder()
	h.mux.ServeHTTP(recorder, bearer)
	requireError(t, recorder, http.StatusUnauthorized, "session_required")
	requireError(t, h.send(t, http.MethodGet, Path, "", ""), http.StatusUnauthorized, "session_required")

	missing := h.send(t, http.MethodGet, Path+"?resumeId="+uuid.NewString(), "", h.token)
	requireError(t, missing, http.StatusNotFound, "resume_not_found")
	refused := h.send(t, http.MethodGet, Path+"?resumeId="+foreign.String(), "", h.token)
	requireError(t, refused, http.StatusNotFound, "resume_not_found")
	if refused.Body.String() != missing.Body.String() {
		t.Fatalf("foreign %s differs from missing %s", refused.Body.String(), missing.Body.String())
	}
	mine := decodeView(t, h.send(t, http.MethodGet, Path, "", other.token).Body.Bytes())
	if len(mine.Resumes) != 1 || mine.Resumes[0].ID != foreign || mine.ProjectCount != 0 || len(mine.Projects) != 0 ||
		len(mine.Skills) != 1 || mine.Skills[0].Key != "rust" {
		t.Fatalf("other account view = %+v", mine)
	}

	for _, query := range []string{
		"resumeId=", "resumeId=nope", "resumeId=" + strings.ReplaceAll(own.String(), "-", ""),
		"resumeId=urn:uuid:" + own.String(), "resumeId=" + own.String() + "&resumeId=" + own.String(),
		"resumeid=" + own.String(), "limit=1", "resumeId=" + own.String() + "&x=1", "resumeId=%zz", "a;b",
	} {
		requireError(t, h.send(t, http.MethodGet, Path+"?"+query, "", h.token), http.StatusBadRequest, "request_invalid")
	}
	requireError(t, h.send(t, http.MethodGet, Path, "{}", h.token), http.StatusBadRequest, "request_invalid")

	for _, method := range []string{http.MethodPost, http.MethodPut, http.MethodPatch, http.MethodDelete, http.MethodOptions} {
		response := h.send(t, method, Path, "", h.token)
		requireError(t, response, http.StatusMethodNotAllowed, "method_not_allowed")
		if response.Header().Get("Allow") != "GET, HEAD" {
			t.Fatalf("%s Allow = %q", method, response.Header().Get("Allow"))
		}
	}
	if head := h.send(t, http.MethodHead, Path, "", h.token); head.Code != http.StatusOK {
		t.Fatalf("HEAD = %d", head.Code)
	}
}

func TestRead_WritesNothing(t *testing.T) {
	h := newHarness(t)
	resumeID := h.seedResume(t, h.user.ID, "Go")
	h.seedConfirmedEvidence(t, h.user.ID, h.seedProject(t, h.user.ID, "Go"))
	before := h.ownedRows(t)
	for _, target := range []string{Path, Path + "?resumeId=" + resumeID.String()} {
		if read := h.send(t, http.MethodGet, target, "", h.token); read.Code != http.StatusOK {
			t.Fatalf("GET %s = %d %s", target, read.Code, read.Body.String())
		}
	}
	if after := h.ownedRows(t); after != before {
		t.Fatalf("rows changed: before %s after %s", before, after)
	}
	migrations, err := os.ReadDir("../../migrations")
	if err != nil {
		t.Fatal(err)
	}
	for _, migration := range migrations {
		if strings.Contains(migration.Name(), "skill") {
			t.Fatalf("migration %s stores skill data", migration.Name())
		}
	}
}

func (h *harness) ownedRows(t *testing.T) string {
	t.Helper()
	rows, err := h.pool.Query(t.Context(), `SELECT table_name::text FROM information_schema.columns
		WHERE table_schema = 'public' AND column_name = 'user_id' ORDER BY table_name`)
	if err != nil {
		t.Fatal(err)
	}
	var tables []string
	for rows.Next() {
		var name string
		if err = rows.Scan(&name); err != nil {
			t.Fatal(err)
		}
		tables = append(tables, name)
	}
	if err = rows.Err(); err != nil || len(tables) == 0 {
		t.Fatalf("list owned tables: %v %v", tables, err)
	}
	var out strings.Builder
	for _, table := range tables {
		var count int
		if err = h.pool.QueryRow(t.Context(), fmt.Sprintf("SELECT count(*) FROM %q WHERE user_id = $1", table), h.user.ID).Scan(&count); err != nil {
			t.Fatal(err)
		}
		fmt.Fprintf(&out, "%s=%d ", table, count)
	}
	var revisions string
	if err = h.pool.QueryRow(t.Context(), `SELECT concat(
		(SELECT string_agg(xmin::text, ',' ORDER BY id) FROM resumes WHERE user_id = $1), '|',
		(SELECT string_agg(xmin::text, ',' ORDER BY id) FROM projects WHERE user_id = $1))`, h.user.ID).Scan(&revisions); err != nil {
		t.Fatal(err)
	}
	return out.String() + revisions
}

func TestExecuteAgent_ReturnsTheRouteData(t *testing.T) {
	h := newHarness(t)
	resumeID := h.seedResume(t, h.user.ID, "Go")
	h.seedProject(t, h.user.ID, "Golang")
	principal, err := resumeapi.NewAgentPrincipal(h.user.ID, uuid.New(), uuid.New(), [32]byte{1})
	if err != nil {
		t.Fatal(err)
	}
	route := h.send(t, http.MethodGet, Path+"?resumeId="+resumeID.String(), "", h.token)
	got := h.svc.ExecuteAgent(t.Context(), principal, resumeID.String())
	if got.Status != http.StatusOK || !bytes.Equal(got.Body, route.Body.Bytes()) {
		t.Fatalf("agent = %d %s, route = %s", got.Status, got.Body, route.Body.String())
	}
	for _, tc := range []struct {
		name      string
		principal resumeapi.AgentPrincipal
		resumeID  string
		status    int
		code      string
	}{
		{"no principal", resumeapi.AgentPrincipal{}, resumeID.String(), http.StatusServiceUnavailable, "agent_access_unavailable"},
		{"no resume id", principal, "", http.StatusBadRequest, "request_invalid"},
		{"not a uuid", principal, "latest", http.StatusBadRequest, "request_invalid"},
		{"missing resume", principal, uuid.NewString(), http.StatusNotFound, "resume_not_found"},
	} {
		response := h.svc.ExecuteAgent(t.Context(), tc.principal, tc.resumeID)
		if response.Status != tc.status || errorCode(t, response.Body) != tc.code {
			t.Fatalf("%s = %d %s, want %d %s", tc.name, response.Status, response.Body, tc.status, tc.code)
		}
	}
}

func errorCode(t *testing.T, body []byte) string {
	t.Helper()
	var envelope struct {
		Error struct {
			Code string `json:"code"`
		} `json:"error"`
	}
	if err := json.Unmarshal(body, &envelope); err != nil {
		t.Fatalf("decode %s: %v", body, err)
	}
	return envelope.Error.Code
}

func requireError(t *testing.T, response *httptest.ResponseRecorder, status int, code string) {
	t.Helper()
	if response.Code != status || errorCode(t, response.Body.Bytes()) != code {
		t.Fatalf("response = %d %s, want %d %s", response.Code, response.Body.String(), status, code)
	}
	if got := response.Header().Get("Cache-Control"); got != "no-store, no-transform" {
		t.Fatalf("Cache-Control = %q", got)
	}
}
