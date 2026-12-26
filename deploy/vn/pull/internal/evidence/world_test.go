package evidence

import (
	"context"
	"crypto/sha256"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"sync"
	"testing"
	"time"

	observer "danny.vn/aboutme/deploy/observer/evidence"

	"danny.vn/aboutme/deploy/vn/pull/internal/approval"
	"danny.vn/aboutme/deploy/vn/pull/internal/delivery"
	"danny.vn/aboutme/deploy/vn/pull/internal/protocol"
	"danny.vn/aboutme/deploy/vn/pull/internal/state"
	"danny.vn/aboutme/deploy/vn/pull/internal/state/statetest"
)

const (
	approvalRun    = protocol.ID(41314873657)
	publicationRun = protocol.ID(48195037019)
	apiRoot        = "/repositories/1318874703"
	stopped        = "cancelled" //nolint:misspell // GitHub spells it this way
)

type object = map[string]any

type page struct {
	body    any
	raw     string
	status  int
	header  func(http.Header)
	onServe func()
}

type world struct {
	t       *testing.T
	mu      sync.Mutex
	now     time.Time
	policy  protocol.Policy
	remote  remote
	pages   map[string]*page
	request protocol.Request
	images  *fakeImages
	files   *statetest.Disk
	dir     string
	synced  func() (bool, error)
	asked   []string
	source  *Source
	server  *httptest.Server
}

func id(v protocol.ID) *protocol.ID { return &v }

func sum(text string) protocol.Hash {
	return protocol.Hash(fmt.Sprintf("sha256:%x", sha256.Sum256([]byte(text))))
}

func recorded(t *testing.T, name string) any {
	t.Helper()
	raw, err := os.ReadFile(filepath.Join("testdata", "github", name))
	if err != nil {
		t.Fatal(err)
	}
	if !strings.HasSuffix(name, ".json") {
		return string(raw)
	}
	decoder := json.NewDecoder(strings.NewReader(string(raw)))
	decoder.UseNumber()
	var value any
	if err := decoder.Decode(&value); err != nil {
		t.Fatal(err)
	}
	return value
}

func asObject(t *testing.T, v any) object {
	t.Helper()
	o, ok := v.(object)
	if !ok {
		t.Fatalf("not an object: %T", v)
	}
	return o
}

func asList(t *testing.T, v any) []any {
	t.Helper()
	l, ok := v.([]any)
	if !ok {
		t.Fatalf("not a list: %T", v)
	}
	return l
}

func newWorld(t *testing.T, r remote) *world {
	t.Helper()
	w := &world{
		t: t, now: time.Date(2026, 12, 26, 3, 0, 0, 0, time.UTC), remote: r, files: statetest.New(state.DefaultPaths()),
		dir: filepath.Join(t.TempDir(), "source.git"), synced: func() (bool, error) { return true, nil },
		policy: protocol.Policy{
			Schema: 1, RepositoryID: 1318874703, CIWorkflowID: id(401), ReleaseWorkflowID: id(402), ApprovalWorkflowID: id(403),
			EnvironmentID: id(405), MaintainerIDs: []protocol.ID{1001},
			Floor: &protocol.Floor{Tag: "v1.2.0"}, DeniedCommits: []protocol.SHA{},
		},
	}
	w.images = newImages(r)
	w.record()
	w.request = w.newRequest()
	w.approve()
	w.server = httptest.NewServer(http.HandlerFunc(w.serve))
	t.Cleanup(w.server.Close)
	w.open()
	return w
}

func (w *world) open() {
	w.t.Helper()
	source, err := New(Options{
		Policy: w.policy, Signers: w.remote.signers, Files: w.files, Now: w.clock,
		ClockSynced: func(context.Context) (bool, error) { return w.synced() },
		HTTP:        w.server.Client(), API: w.server.URL, Downloads: w.server.URL, Repository: w.dir, Remote: w.remote.url,
		Registry: w.images.open,
	})
	if err != nil {
		w.t.Fatal(err)
	}
	w.source = source
}

func (w *world) clock() time.Time {
	w.mu.Lock()
	defer w.mu.Unlock()
	return w.now
}

func (w *world) advance(d time.Duration) {
	w.mu.Lock()
	defer w.mu.Unlock()
	w.now = w.now.Add(d)
}

func (w *world) requests() []string {
	w.mu.Lock()
	defer w.mu.Unlock()
	return slices.Clone(w.asked)
}

func (w *world) serve(rw http.ResponseWriter, r *http.Request) {
	path, api := strings.CutPrefix(r.URL.Path, apiRoot)
	key := path
	if sha := r.URL.Query().Get("head_sha"); sha != "" {
		key += "?" + sha
	}
	w.mu.Lock()
	if api {
		w.asked = append(w.asked, key)
	}
	p, now := w.pages[key], w.now
	w.mu.Unlock()
	rw.Header().Set("Date", now.UTC().Format(http.TimeFormat))
	rw.Header().Set("Cache-Control", "public, max-age=60, s-maxage=60")
	if p == nil {
		rw.WriteHeader(http.StatusNotFound)
		return
	}
	if p.onServe != nil {
		p.onServe()
	}
	if p.header != nil {
		p.header(rw.Header())
	}
	raw := p.raw
	if raw == "" {
		encoded, err := json.Marshal(p.body)
		if err != nil {
			w.t.Error(err)
		}
		raw = string(encoded)
	}
	if p.status != 0 {
		rw.WriteHeader(p.status)
	}
	if _, err := rw.Write([]byte(raw)); err != nil {
		w.t.Log(err)
	}
}

func runKey() string     { return runPath(approvalRun) }
func historyKey() string { return runKey() + "/approvals" }
func jobsKey() string    { return runKey() + "/attempts/1/jobs" }
func releaseKey() string { return "/releases/tags/" + string(releaseTag) }
func pubJobsKey() string { return runPath(publicationRun) + "/attempts/1/jobs" }
func digestsKey() string {
	return "/" + protocol.Repository + "/releases/download/" + string(releaseTag) + "/" + digestsAsset
}

func (w *world) ciKey(sha protocol.SHA) string { return "/actions/workflows/401/runs?" + string(sha) }
func (w *world) pubKey() string {
	return "/actions/workflows/402/runs?" + string(w.remote.source)
}

func (w *world) record() {
	t := w.t
	run := asObject(t, recorded(t, "run.json"))
	run["workflow_id"], run["head_sha"], run["run_attempt"], run["conclusion"] = 403, w.remote.main, 1, "success"
	jobs := asObject(t, recorded(t, "run-jobs.json"))
	for _, j := range asList(t, jobs["jobs"]) {
		asObject(t, j)["head_sha"] = w.remote.main
	}
	found := asObject(t, recorded(t, "release.json"))
	found["tag_name"] = releaseTag
	list := w.images.digestList()
	for _, a := range asList(t, found["assets"]) {
		if asset := asObject(t, a); asset["name"] == digestsAsset {
			asset["digest"] = sum(list)
		}
	}
	published := asObject(t, recorded(t, "publication-runs.json"))
	entry := asObject(t, asList(t, published["workflow_runs"])[0])
	entry["workflow_id"], entry["head_sha"], entry["head_branch"] = 402, w.remote.source, releaseTag
	built := asObject(t, recorded(t, "publication-jobs.json"))
	names := strings.NewReplacer("Release observer (amd64)", observerJob, "Release images (", "Build ", "Release index (", "Index ", ", ", " ", ")", "")
	for _, j := range asList(t, built["jobs"]) {
		job := asObject(t, j)
		name, ok := job["name"].(string)
		if !ok {
			t.Fatal("job name")
		}
		job["name"], job["head_sha"] = names.Replace(name), w.remote.source
	}
	w.pages = map[string]*page{
		runKey(): {body: run}, historyKey(): {body: recorded(t, "approvals.json")}, jobsKey(): {body: jobs},
		releaseKey(): {body: found}, w.pubKey(): {body: published}, pubJobsKey(): {body: built},
		digestsKey(): {raw: list},
	}
	for _, sha := range []protocol.SHA{w.remote.main, w.remote.source} {
		ci := asObject(t, recorded(t, "ci-runs.json"))
		run := asObject(t, asList(t, ci["workflow_runs"])[0])
		run["workflow_id"], run["head_sha"] = 401, sha
		w.pages[w.ciKey(sha)] = &page{body: ci}
	}
}

func (w *world) newRequest() protocol.Request {
	hash := func(files ...string) string { return string(sum(strings.Join(files, ""))) }
	files := sourceFiles()
	bundle := sum(`[{"group":"root","mode":"0644","owner":"root","path":"/etc/example.conf","sha256":"` + hash(files["deploy/vn/host/etc/example.conf"]) + `"},` +
		`{"group":"root","mode":"0755","owner":"root","path":"/usr/local/lib/example/tool.sh","sha256":"` + hash(files["deploy/vn/scripts/tool.sh"]) + `"}]`)
	manifest := sum(`[{"path":"apps/server/migrations/00001_init.sql","sha256":"` + hash("-- one\n") + `"},` +
		`{"path":"apps/server/migrations/00012_next.sql","sha256":"` + hash("-- twelve\n") + `"}]`)
	return protocol.Request{
		Schema: 1, RepositoryID: 1318874703, Repository: protocol.Repository, Target: protocol.Target,
		Epoch: "11111111-1111-4111-8111-111111111111", Generation: 1, ExpectedState: sum("state"), Mode: protocol.ModeDeploy,
		Release: protocol.Release{Tag: releaseTag, TagObject: w.remote.tagObject, SourceCommit: w.remote.source, ReleaseID: 474513093},
		Images:  w.images.expected(),
		Observer: protocol.Observer{Action: protocol.ObserverReplace, Image: &protocol.ObserverState{
			Tag: releaseTag, SourceCommit: w.remote.source, Digest: w.images.observerDigest(),
		}},
		Coordinator: protocol.Coordinator{
			Commit: w.remote.main, BundleHash: bundle, ControlVersion: 7,
			PolicyHash:    sum(`{"allowed_signers":"` + hash("example\n") + `","policy":"` + hash(policyJSON) + `"}`),
			ToolchainHash: sum(files["deploy/vn/ansible/requirements.lock"]),
		},
		Compatibility: protocol.Compatibility{MigrationManifest: manifest, SupportedDocumentVersions: []uint64{1, 2}},
		Publication:   &protocol.Publication{WorkflowID: 402, RunID: publicationRun, Attempt: 1, DigestsAssetHash: sum(w.images.digestList())},
		Authorization: protocol.Authorization{Kind: protocol.AuthorizationGitHub, WorkflowID: 403, RunID: approvalRun, Attempt: 1, EnvironmentID: 405},
		CreatedAt:     "2026-12-26T02:00:00Z", ExpiresAt: "2026-12-27T02:00:00Z", Nonce: sum("nonce"),
	}
}

func (w *world) approve() {
	w.t.Helper()
	comment, err := approval.Comment(w.request)
	if err != nil {
		w.t.Fatal(err)
	}
	asObject(w.t, asList(w.t, w.pages[historyKey()].body)[0])["comment"] = comment
}

func (w *world) overSSH() {
	w.request.Authorization = protocol.Authorization{Kind: protocol.AuthorizationSSH}
}

func (w *world) legacy() {
	w.overSSH()
	w.policy.Floor = &protocol.Floor{Tag: "v2.0.0"}
	w.request.Publication = nil
	w.open()
}

func (w *world) evidence() (delivery.Evidence, error) {
	if w.request.Authorization.Kind == protocol.AuthorizationGitHub {
		if _, err := w.source.ForRequest(w.t.Context(), w.request); err == nil || !strings.Contains(err.Error(), "less than a minute old") {
			return delivery.Evidence{}, errors.Join(errors.New("first observation"), err)
		}
		w.advance(61 * time.Second)
	}
	return w.source.ForRequest(w.t.Context(), w.request)
}

func (w *world) refuses(want error, reason string) {
	w.t.Helper()
	e, err := w.evidence()
	if !errors.Is(err, want) || !strings.Contains(err.Error(), reason) {
		w.t.Fatalf("error = %v, want %v because %q", err, want, reason)
	}
	if e.Release.Tag != "" {
		w.t.Errorf("a refusal carries evidence: %+v", e)
	}
	if _, found := w.files.Get(filepath.Join(DefaultDir, proofName)); found {
		w.t.Error("a refusal left a proof")
	}
}

type fakeImage struct {
	repository string
	manifests  map[string][]byte
	blobs      map[string][]byte
	attested   map[string]observer.Attestations
	fail       map[string]error
}

type fakeImages struct {
	all     map[observer.Image]*fakeImage
	digests map[string]protocol.Hash
	denied  map[observer.Image]error
	remote  remote
}

func (f *fakeImages) open(_ context.Context, image observer.Image) (Registry, error) {
	if err := f.denied[image]; err != nil {
		return nil, err
	}
	i, ok := f.all[image]
	if !ok {
		return nil, fmt.Errorf("denied %s", image.Repository())
	}
	return i, nil
}

func (i *fakeImage) Manifest(_ context.Context, reference string) ([]byte, string, error) {
	if err := i.fail["manifest "+reference]; err != nil {
		return nil, "", err
	}
	body, ok := i.manifests[reference]
	if !ok {
		return nil, "", observer.ErrAbsent
	}
	return body, string(protocol.HashBytes(body)), nil
}

func (i *fakeImage) Blob(_ context.Context, digest string) ([]byte, error) {
	if body, ok := i.blobs[digest]; ok {
		return body, i.fail["blob"]
	}
	return nil, observer.ErrAbsent
}

func (i *fakeImage) Attestations(_ context.Context, digest string) (observer.Attestations, error) {
	if err := i.fail["bundles "+digest]; err != nil {
		return observer.Attestations{}, err
	}
	return i.attested[digest], nil
}

func (i *fakeImage) single(name, arch string) string {
	config := fmt.Sprintf(`{"architecture":%q,"os":"linux","example":%q}`, arch, name)
	i.blobs[string(sum(config))] = []byte(config)
	manifest := fmt.Sprintf(`{"schemaVersion":2,"mediaType":%q,"config":{"mediaType":"application/vnd.docker.container.image.v1+json","size":1,"digest":%q},"layers":[]}`,
		dockerManifest, sum(config))
	i.manifests[string(sum(manifest))] = []byte(manifest)
	return string(sum(manifest))
}

func (i *fakeImage) index(arm, amd string) string {
	child := `{"mediaType":%q,"digest":%q,"size":1,"platform":{"architecture":%q,"os":"linux"}}`
	raw := fmt.Sprintf(`{"schemaVersion":2,"mediaType":%q,"manifests":[`+child+`,`+child+`]}`, dockerIndex, dockerManifest, arm, arm64, dockerManifest, amd, amd64)
	i.manifests[string(releaseTag)] = []byte(raw)
	return string(sum(raw))
}

func newImages(r remote) *fakeImages {
	f := &fakeImages{all: map[observer.Image]*fakeImage{}, digests: map[string]protocol.Hash{}, denied: map[observer.Image]error{}, remote: r}
	signed := []observer.Attestation{{Tag: string(releaseTag), Commit: string(r.source), RunID: uint64(publicationRun), Attempt: 1}}
	for _, name := range append(components(), "observer") {
		image := observer.Image{Owner: "dntmakers", Component: name}
		i := &fakeImage{repository: image.Repository(), manifests: map[string][]byte{}, blobs: map[string][]byte{}, attested: map[string]observer.Attestations{}, fail: map[string]error{}}
		f.all[image] = i
		amd := i.single(name, amd64)
		i.attested[amd] = observer.Attestations{Provenance: signed, SBOM: signed}
		f.digests[name+" amd64"] = protocol.Hash(amd)
		if name == "observer" {
			i.manifests[string(releaseTag)+"-amd64"] = i.manifests[amd]
			continue
		}
		arm := i.single(name, arm64)
		i.attested[arm] = observer.Attestations{Provenance: signed, SBOM: signed}
		index := i.index(arm, amd)
		i.attested[index] = observer.Attestations{Provenance: signed}
		f.digests[name+" arm64"], f.digests[name+" index"] = protocol.Hash(arm), protocol.Hash(index)
	}
	return f
}

func (f *fakeImages) image(name string) *fakeImage {
	return f.all[observer.Image{Owner: "dntmakers", Component: name}]
}

func (f *fakeImages) observerDigest() protocol.Hash { return f.digests["observer amd64"] }

func (f *fakeImages) expected() protocol.Images {
	one := func(name string) protocol.Image {
		return protocol.Image{
			Repository: "ghcr.io/dntmakers/aboutme-" + name, IndexDigest: f.digests[name+" index"],
			AMD64Digest: f.digests[name+" amd64"], ARM64Digest: f.digests[name+" arm64"],
		}
	}
	return protocol.Images{Server: one("server"), Web: one("web"), Caddy: one("caddy")}
}

func (f *fakeImages) digestList() string {
	var out strings.Builder
	for _, name := range components() {
		for _, kind := range [][2]string{{"index", indexed}, {"arm64", "linux/arm64"}, {"amd64", "linux/amd64"}} {
			fmt.Fprintf(&out, "ghcr.io/dntmakers/aboutme-%s@%s %s\n", name, f.digests[name+" "+kind[0]], kind[1])
		}
	}
	fmt.Fprintf(&out, "ghcr.io/dntmakers/aboutme-observer@%s linux/amd64\n", f.observerDigest())
	return out.String()
}
