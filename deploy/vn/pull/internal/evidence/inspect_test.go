package evidence

import (
	"errors"
	"fmt"
	"strings"
	"testing"

	"danny.vn/aboutme/deploy/vn/pull/internal/admission"
	"danny.vn/aboutme/deploy/vn/pull/internal/approval"
	"danny.vn/aboutme/deploy/vn/pull/internal/protocol"
)

func (w *world) publishRequest() {
	w.t.Helper()
	raw, err := protocol.Encode(w.request)
	if err != nil {
		w.t.Fatal(err)
	}
	w.publishRaw(string(raw))
}

func (w *world) publishRaw(raw string) {
	name := fmt.Sprintf("deploy-%d-1.json", approvalRun)
	found := w.object(releaseKey())
	kept := []any{}
	for _, a := range asList(w.t, found["assets"]) {
		if asObject(w.t, a)["name"] != name {
			kept = append(kept, a)
		}
	}
	found["assets"] = append(kept, object{"name": name, "state": "uploaded", "digest": sum(raw)})
	w.pages[strings.TrimSuffix(digestsKey(), digestsAsset)+name] = &page{raw: raw}
}

func (w *world) inspect(tag protocol.Tag, run protocol.ID) (string, error) {
	i := NewInspector(InspectorOptions{Policy: w.policy, Now: w.clock, HTTP: w.server.Client(), API: w.server.URL, Downloads: w.server.URL})
	return i.Inspect(w.t.Context(), tag, run)
}

func TestInspect_ShowsWhatTheApproverMustCompare(t *testing.T) {
	t.Parallel()
	w := newWorld(t, shared)
	w.publishRequest()
	report, err := w.inspect(releaseTag, approvalRun)
	if err != nil {
		t.Fatal(err)
	}
	comment, err := approval.Comment(w.request)
	if err != nil {
		t.Fatal(err)
	}
	r := w.request
	want := []string{comment, string(r.Release.SourceCommit), string(r.Coordinator.Commit), string(r.ExpectedState), string(r.ExpiresAt), string(r.Observer.Image.Digest), `"nonce":`, "mode               deploy"}
	for _, image := range []protocol.Image{r.Images.Server, r.Images.Web, r.Images.Caddy} {
		want = append(want, string(image.IndexDigest), string(image.AMD64Digest), string(image.ARM64Digest))
	}
	for _, text := range want {
		if !strings.Contains(report, text) {
			t.Errorf("the report lacks %s", text)
		}
	}
	if n := len(w.requests()); n != 1 {
		t.Errorf("%d requests, want 1", n)
	}
}

func TestInspect_RefusesAMismatch(t *testing.T) {
	t.Parallel()
	for _, tc := range []struct {
		name   string
		alter  func(*world)
		tag    protocol.Tag
		run    protocol.ID
		reason string
	}{
		{"no asset for the run", nil, releaseTag, 7, "no single deploy-7-1.json"},
		{"unknown tag", nil, "v1.2.4", approvalRun, "GitHub has no"},
		{"malformed tag", nil, "main", approvalRun, "malformed"},
		{"request for another tag", func(w *world) { w.request.Release.Tag = "v1.2.4"; w.publishRequest() }, releaseTag, approvalRun, "another release"},
		{"request for another release ID", func(w *world) { w.request.Release.ReleaseID = 5; w.publishRequest() }, releaseTag, approvalRun, "another release"},
		{"request for another run", func(w *world) { w.request.Authorization.RunID = 5; w.publishRequest() }, releaseTag, approvalRun, "another run"},
		{"request for another environment", func(w *world) { w.request.Authorization.EnvironmentID = 5; w.publishRequest() }, releaseTag, approvalRun, "another workflow, environment"},
		{"SSH request", func(w *world) { w.overSSH(); w.publishRequest() }, releaseTag, approvalRun, "no GitHub authorization"},
		{"activation", func(w *world) { w.request.Mode = protocol.ModeActivate; w.publishRequest() }, releaseTag, approvalRun, "only deploy"},
		{"expired", func(w *world) {
			w.request.CreatedAt, w.request.ExpiresAt = "2026-12-25T02:00:00Z", "2026-12-26T02:00:00Z"
			w.publishRequest()
		}, releaseTag, approvalRun, "expired"},
		{"not canonical", func(w *world) {
			raw, err := protocol.Encode(w.request)
			if err != nil {
				w.t.Fatal(err)
			}
			w.publishRaw(string(raw) + "\n")
		}, releaseTag, approvalRun, "not canonical"},
		{"replaced asset", func(w *world) {
			for _, a := range asList(w.t, w.object(releaseKey())["assets"]) {
				asObject(w.t, a)["digest"] = sum("before")
			}
		}, releaseTag, approvalRun, "differs from the digest"},
		{"policy without approval", func(w *world) { w.policy.EnvironmentID = nil }, releaseTag, approvalRun, "enrolls no approval"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			w := newWorld(t, shared)
			w.publishRequest()
			if tc.alter != nil {
				tc.alter(w)
			}
			report, err := w.inspect(tc.tag, tc.run)
			if !errors.Is(err, admission.ErrRefused) || !strings.Contains(err.Error(), tc.reason) || report != "" {
				t.Errorf("report %q, error = %v, want %q", report, err, tc.reason)
			}
		})
	}
}

func TestEscaped_LeavesNoHiddenText(t *testing.T) {
	t.Parallel()
	if got := escaped([]byte("a\u202eb\n\x1b[2J\u00e9")); got != `a\u{202e}b\u{a}\u{1b}[2J\u{e9}` {
		t.Errorf("escaped() = %q", got)
	}
}
