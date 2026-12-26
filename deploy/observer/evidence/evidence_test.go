package evidence

import (
	"errors"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"danny.vn/aboutme/deploy/observer/internal/registry"
)

const (
	digest  = "sha256:255879385afd5cdf6659b2a234344afb53edcacee7591d220373a9fa16277b50"
	commit  = "399ae5bb7f59dc4a41fb665a72b7a26876de2d88"
	fixture = "../testdata/registry/observer-v0.10.5-amd64"
)

func read(t *testing.T, path string) []byte {
	t.Helper()
	b, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	return b
}

func recorded(t *testing.T, name string) map[string][]byte {
	t.Helper()
	files := map[string][]byte{"/v2/" + name + "/manifests/" + strings.Replace(digest, ":", "-", 1): read(t, filepath.Join(fixture, "index.json"))}
	for _, kind := range []string{"provenance", "sbom"} {
		manifest, bundle := read(t, filepath.Join(fixture, kind+"-manifest.json")), read(t, filepath.Join(fixture, kind+"-bundle.json"))
		files["/v2/"+name+"/manifests/"+registry.Digest(manifest)] = manifest
		files["/v2/"+name+"/blobs/"+registry.Digest(bundle)] = bundle
	}
	return files
}

func open(t *testing.T, image Image, files map[string][]byte, status map[string]int) *Repository {
	t.Helper()
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		body, ok := files[r.URL.Path]
		if r.URL.Path == "/token" {
			body, ok = []byte(`{"token":"anonymous"}`), true
		}
		switch code := status[r.URL.Path]; {
		case code != 0:
			w.WriteHeader(code)
		case !ok:
			w.WriteHeader(http.StatusNotFound)
		default:
			_, _ = w.Write(body) //nolint:errcheck // test server
		}
	}))
	t.Cleanup(srv.Close)
	c, err := New(Options{HTTPClient: srv.Client(), Registry: srv.URL, TrustedRoot: read(t, "../testdata/verify/trusted_root.json")})
	if err != nil {
		t.Fatal(err)
	}
	r, err := c.Repository(t.Context(), image)
	if err != nil {
		t.Fatal(err)
	}
	return r
}

func TestAttestations_NameTheTagCommitAndRunOfBothKinds(t *testing.T) {
	r := open(t, Image{"dntmakers", "observer"}, recorded(t, "dntmakers/aboutme-observer"), nil)
	got, err := r.Attestations(t.Context(), digest)
	if err != nil {
		t.Fatal(err)
	}
	want := Attestation{Tag: "v0.10.5", Commit: commit, RunID: 48195037019, Attempt: 1}
	if len(got.Provenance) != 1 || got.Provenance[0] != want || len(got.SBOM) != 1 || got.SBOM[0] != want {
		t.Errorf("attestations = %+v, want %+v for both", got, want)
	}
}

func TestAttestations_RefuseAnotherImageOrOwner(t *testing.T) {
	for _, image := range []Image{{"dntmakers", "server"}, {"dannyota", "observer"}} {
		r := open(t, image, recorded(t, image.name()), nil)
		if got, err := r.Attestations(t.Context(), digest); !errors.Is(err, ErrInvalid) {
			t.Errorf("%s: %+v, %v", image.name(), got, err)
		}
	}
}

func TestAttestations_RefuseABundleThatDoesNotVerify(t *testing.T) {
	name := "dntmakers/aboutme-observer"
	files := recorded(t, name)
	other := "sha256:" + strings.Repeat("0", 64)
	files["/v2/"+name+"/manifests/"+strings.Replace(other, ":", "-", 1)] = read(t, filepath.Join(fixture, "index.json"))
	if _, err := open(t, Image{"dntmakers", "observer"}, files, nil).Attestations(t.Context(), other); !errors.Is(err, ErrInvalid) {
		t.Errorf("a bundle for another digest: %v", err)
	}
}

func TestAttestations_OnlyAMissingIndexIsAnAbsence(t *testing.T) {
	name := "dntmakers/aboutme-observer"
	image := Image{"dntmakers", "observer"}
	got, err := open(t, image, nil, nil).Attestations(t.Context(), digest)
	if err != nil || got.Provenance != nil || got.SBOM != nil {
		t.Errorf("confirmed absence: %+v, %v", got, err)
	}
	for path := range recorded(t, name) {
		if _, err := open(t, image, recorded(t, name), map[string]int{path: http.StatusServiceUnavailable}).Attestations(t.Context(), digest); err == nil || errors.Is(err, ErrInvalid) {
			t.Errorf("%s fails: %v", path, err)
		}
		if strings.Contains(path, "/sha256-") {
			continue
		}
		files := recorded(t, name)
		delete(files, path)
		if _, err := open(t, image, files, nil).Attestations(t.Context(), digest); err == nil || errors.Is(err, ErrAbsent) {
			t.Errorf("%s is listed but missing: %v", path, err)
		}
	}
}

func TestManifest_ChecksItsDigestAndReportsAbsence(t *testing.T) {
	name := "/v2/dntmakers/aboutme-web/manifests/"
	body := []byte(`{"schemaVersion":2}`)
	files := map[string][]byte{name + "v1.2.3": body, name + registry.Digest(body): body, name + digest: body}
	r := open(t, Image{"dntmakers", "web"}, files, nil)
	if _, got, err := r.Manifest(t.Context(), "v1.2.3"); err != nil || got != registry.Digest(body) {
		t.Errorf("by tag: %s, %v", got, err)
	}
	if _, _, err := r.Manifest(t.Context(), digest); err == nil || errors.Is(err, ErrAbsent) {
		t.Errorf("altered content: %v", err)
	}
	if _, _, err := r.Manifest(t.Context(), "v9.9.9"); !errors.Is(err, ErrAbsent) {
		t.Errorf("missing tag: %v", err)
	}
	if _, err := r.Blob(t.Context(), "sha256:short"); err == nil {
		t.Error("a malformed blob digest was read")
	}
}

func TestRepository_AcceptsOnlyReleaseImages(t *testing.T) {
	c, err := New(Options{TrustedRoot: read(t, "../testdata/verify/trusted_root.json")})
	if err != nil {
		t.Fatal(err)
	}
	for _, image := range []Image{{"someone", "server"}, {"dntmakers", "ci-tools"}, {"dntmakers", "../server"}, {}} {
		if _, err := c.Repository(t.Context(), image); err == nil {
			t.Errorf("%+v was accepted", image)
		}
	}
}
