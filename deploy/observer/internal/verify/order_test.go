package verify

import (
	"context"
	"fmt"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"danny.vn/aboutme/deploy/observer/internal/registry"
)

const (
	pairDigest = "sha256:255879385afd5cdf6659b2a234344afb53edcacee7591d220373a9fa16277b50"
	pairCommit = "399ae5bb7f59dc4a41fb665a72b7a26876de2d88"
	pairDir    = "../../testdata/registry/observer-v0.10.5-amd64"
)

func recordedPair(t *testing.T, repo string) map[string]response {
	t.Helper()
	read := func(name string) string {
		b, err := os.ReadFile(filepath.Join(pairDir, name))
		if err != nil {
			t.Fatal(err)
		}
		return string(b)
	}
	path := "/v2/" + repo
	out := map[string]response{path + "/manifests/" + strings.Replace(pairDigest, ":", "-", 1): {200, read("index.json")}}
	for _, kind := range []string{"provenance", "sbom"} {
		manifest, bundle := read(kind+"-manifest.json"), read(kind+"-bundle.json")
		out[path+"/manifests/"+registry.Digest([]byte(manifest))] = response{200, manifest}
		out[path+"/blobs/"+registry.Digest([]byte(bundle))] = response{200, bundle}
	}
	return out
}

func moving(t *testing.T, f *fakeGitHub) (*Verifier, func(time.Duration)) {
	t.Helper()
	v := newVerifier(t, f.server(t), nil)
	now := fixedNow
	v.opts.Now = func() time.Time { return now }
	return v, func(d time.Duration) { now = now.Add(d) }
}

func TestCheck_ReadsTheRegistryFirst(t *testing.T) {
	f := &fakeGitHub{registry: recordedPair(t, "dntmakers/aboutme-server"), tokens: publishedDntmakers()}
	ev := newVerifier(t, f.server(t), nil).Check(context.Background(), pairDigest)
	if ev.Provenance.Status != Verified || ev.Provenance.Version != "v0.10.5" || ev.Provenance.Commit != pairCommit || ev.SBOM.Status != Verified {
		t.Fatalf("evidence = %+v", ev)
	}
	if n := f.apiCalls.Load(); n != 0 {
		t.Errorf("%d API requests, want none", n)
	}
}

func TestCheck_AsksTheAPIOnlyAfterBothNamespacesAnswer(t *testing.T) {
	for name, tc := range map[string]struct {
		tokens map[string]response
		calls  int64
		status Status
	}{
		"both answer without a bundle": {publishedDntmakers(), 2, NotFound},
		"one namespace is unreadable":  {map[string]response{"dntmakers": {http.StatusUnauthorized, deniedToken}}, 2, NotFound},
		"one namespace fails":          {map[string]response{"dntmakers": {http.StatusBadGateway, ``}}, 0, Unchecked},
		"the other namespace fails":    {map[string]response{"dannyota": {http.StatusTooManyRequests, ``}}, 0, Unchecked},
	} {
		t.Run(name, func(t *testing.T) {
			f := &fakeGitHub{tokens: tc.tokens}
			ev := newVerifier(t, f.server(t), nil).Check(context.Background(), recordedDigest)
			if ev.Provenance.Status != tc.status || ev.SBOM.Status != tc.status || f.apiCalls.Load() != tc.calls {
				t.Errorf("evidence = %+v after %d API requests, want %s after %d", ev, f.apiCalls.Load(), tc.status, tc.calls)
			}
		})
	}
}

func TestCheck_AnAttestationWithoutABundleIsNotAnAbsence(t *testing.T) {
	for name, body := range map[string]string{
		"only a link":  `{"attestations":[{"repository_id":1318874703,"bundle_url":"https://example.invalid/x","initiator":"user"}]}`,
		"null bundle":  `{"attestations":[{"bundle":null}]}`,
		"no list":      `{}`,
		"null list":    `{"attestations":null}`,
		"not complete": `{"attestations":[`,
	} {
		t.Run(name, func(t *testing.T) {
			f := &fakeGitHub{api: map[string]response{"provenance": {200, body}, "spdx": {200, body}}}
			ev := newVerifier(t, f.server(t), nil).Check(context.Background(), recordedDigest)
			if ev.Provenance.Status != Unchecked || ev.SBOM.Status != Unchecked {
				t.Errorf("evidence = %+v, want unchecked", ev)
			}
		})
	}
}

func TestCheck_SendsAtMostTwelveAPIRequestsInARollingHour(t *testing.T) {
	f := &fakeGitHub{}
	v, advance := moving(t, f)
	digest := func(i int) string { return fmt.Sprintf("sha256:%064x", i) }
	for i := range 6 {
		if ev := v.Check(context.Background(), digest(i)); ev.SBOM.Status != NotFound {
			t.Fatalf("digest %d: %+v", i, ev)
		}
		advance(time.Minute)
	}
	if ev := v.Check(context.Background(), digest(6)); ev.Provenance.Status != Unchecked || f.apiCalls.Load() != 12 {
		t.Fatalf("a spent budget still answered: %+v after %d", ev, f.apiCalls.Load())
	}
	advance(53*time.Minute + 59*time.Second)
	if ev := v.Check(context.Background(), digest(7)); ev.Provenance.Status != Unchecked || f.apiCalls.Load() != 12 {
		t.Fatalf("the hour ended early: %+v after %d", ev, f.apiCalls.Load())
	}
	advance(time.Second)
	if ev := v.Check(context.Background(), digest(8)); ev.Provenance.Status != NotFound || f.apiCalls.Load() != 14 {
		t.Fatalf("the oldest requests did not expire: %+v after %d", ev, f.apiCalls.Load())
	}
	if ev := v.Check(context.Background(), digest(9)); ev.Provenance.Status != Unchecked || f.apiCalls.Load() != 14 {
		t.Fatalf("the whole hour was forgiven at once: %+v after %d", ev, f.apiCalls.Load())
	}
}

func TestCheck_WaitsTenMinutesBeforeRetryingAnUncheckedDigest(t *testing.T) {
	f := &fakeGitHub{tokens: map[string]response{"dannyota": {http.StatusBadGateway, ``}}}
	v, advance := moving(t, f)
	v.Check(context.Background(), recordedDigest)
	calls := f.calls.Load()
	for range 10 {
		advance(59 * time.Second)
		if ev := v.Check(context.Background(), recordedDigest); ev.Provenance.Status != Unchecked || f.calls.Load() != calls {
			t.Fatalf("retried early: %+v after %d requests", ev, f.calls.Load())
		}
	}
	if v.Check(context.Background(), otherDigest); f.calls.Load() == calls {
		t.Fatal("another digest waited too")
	}
	f.tokens = nil
	f.registry = registryBundle("dannyota/aboutme-server", recordedBundle(t))
	advance(10 * time.Second)
	if ev := v.Check(context.Background(), recordedDigest); ev.Provenance.Status != Verified {
		t.Fatalf("not retried after ten minutes: %+v", ev)
	}
}

func TestCheck_KeepsTheFinishedHalfWhileTheOtherWaits(t *testing.T) {
	f := &fakeGitHub{
		api:      map[string]response{"spdx": {500, `{}`}},
		registry: registryBundle("dannyota/aboutme-server", recordedBundle(t)),
	}
	v, advance := moving(t, f)
	for range 3 {
		ev := v.Check(context.Background(), recordedDigest)
		if ev.Provenance.Status != Verified || ev.SBOM.Status != Unchecked {
			t.Fatalf("evidence = %+v", ev)
		}
		advance(time.Minute)
	}
	if n := f.apiCalls.Load(); n != 1 {
		t.Errorf("%d API requests, want 1", n)
	}
	advance(10 * time.Minute)
	f.api = nil
	if ev := v.Check(context.Background(), recordedDigest); ev.Provenance.Status != Verified || ev.SBOM.Status != NotFound {
		t.Errorf("evidence = %+v", ev)
	}
}
