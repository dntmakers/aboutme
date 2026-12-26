package admission_test

import (
	"bytes"
	"context"
	"encoding/json/jsontext"
	"encoding/json/v2"
	"fmt"
	"io"
	"math/rand/v2"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"sync"
	"testing"
	"time"

	"danny.vn/aboutme/deploy/vn/pull/control"
	"danny.vn/aboutme/deploy/vn/pull/internal/admission"
	"danny.vn/aboutme/deploy/vn/pull/internal/delivery"
	"danny.vn/aboutme/deploy/vn/pull/internal/protocol"
	"danny.vn/aboutme/deploy/vn/pull/internal/state"
	"danny.vn/aboutme/deploy/vn/pull/internal/state/statetest"
)

const (
	timer     = "aboutme-pull.timer"
	deploy    = "aboutme-deploy.service"
	reconcile = "aboutme-deploy-reconcile.service"
	converge  = "aboutme-converge.service"
)

type tracedFiles struct {
	state.Files
	trace   *[]string
	written func(path string)
	stuck   string
}

func (f tracedFiles) SyncDir(dir string) error {
	if dir == f.stuck {
		return io.ErrUnexpectedEOF
	}
	return f.Files.SyncDir(dir)
}

type tracedLock struct {
	io.Closer
	name  string
	trace *[]string
}

func (l tracedLock) Close() error {
	*l.trace = append(*l.trace, "unlock "+l.name)
	return l.Closer.Close()
}

func (f tracedFiles) Lock(ctx context.Context, path string, wait time.Duration) (io.Closer, error) {
	lock, err := f.Files.Lock(ctx, path, wait)
	if err != nil {
		return nil, err
	}
	name := map[string]string{bundleLock(): "bundle", deliveryLock(): "delivery", fenceLock(): "fence"}[path]
	*f.trace = append(*f.trace, "lock "+name)
	return tracedLock{lock, name, f.trace}, nil
}

func (f tracedFiles) Rename(from, to string) error {
	if err := f.Files.Rename(from, to); err != nil {
		return err
	}
	*f.trace = append(*f.trace, "write "+filepath.Base(to))
	if f.written != nil {
		f.written(to)
	}
	return nil
}

type fakeHost struct {
	measured   admission.Measured
	inputs     protocol.Baseline
	marker     bool
	active     map[string]bool
	units      map[string]protocol.QuiescenceUnit
	enabled    map[string]bool
	failEnable map[string]bool
	onMeasure  func()
	onVersions func()
	live       protocol.Versions
	liveErr    error
	err        error
	trace      *[]string
}

func (h *fakeHost) Measure(context.Context) (admission.Measured, error) {
	if h.onMeasure != nil {
		h.onMeasure()
	}
	return h.measured, h.err
}

func (h *fakeHost) Inputs(context.Context) (protocol.Baseline, error) { return h.inputs, h.err }

func (h *fakeHost) Marker(context.Context) (bool, error) { return h.marker, h.err }

func (h *fakeHost) Unit(_ context.Context, name string) (protocol.QuiescenceUnit, error) {
	if unit, ok := h.units[name]; ok {
		return unit, h.err
	}
	if h.active[name] {
		return protocol.QuiescenceUnit{Unit: name, ActiveState: "active"}, h.err
	}
	return protocol.QuiescenceUnit{Unit: name, ActiveState: "inactive"}, h.err
}

func (h *fakeHost) Versions(context.Context) (protocol.Versions, error) {
	*h.trace = append(*h.trace, "read database")
	if h.onVersions != nil {
		h.onVersions()
	}
	return h.live, h.liveErr
}

func (h *fakeHost) SetEnabled(_ context.Context, unit string, enabled bool) error {
	if h.failEnable[unit] {
		return io.ErrUnexpectedEOF
	}
	*h.trace = append(*h.trace, fmt.Sprintf("enable %s %t", unit, enabled))
	h.enabled[unit] = enabled
	return nil
}

type fakeEvidence struct {
	admission.RefusingSource
	evidence delivery.Evidence
	err      error
	calls    int
	known    map[protocol.SHA]protocol.Versions
}

func (e *fakeEvidence) Known(ctx context.Context, source protocol.SHA) (protocol.Versions, error) {
	if known, ok := e.known[source]; ok {
		return known, nil
	}
	return e.RefusingSource.Known(ctx, source)
}

func (e *fakeEvidence) ForRequest(context.Context, protocol.Request) (delivery.Evidence, error) {
	e.calls++
	return e.evidence, e.err
}

type fakeSessions struct {
	x     *fixture
	edit  func(*protocol.Attendance)
	err   error
	trace *[]string
}

func (s *fakeSessions) ForRequest(_ context.Context, request protocol.Hash) (protocol.Attendance, error) {
	*s.trace = append(*s.trace, "read session")
	a := protocol.Attendance{
		SessionID: "00000005-0000-4000-8000-000000000005", Epoch: s.x.request.Epoch, Generation: s.x.request.Generation,
		RequestHash: request, EgressIPv4: "8.8.4.4", EgressChecked: true,
		CreatedAt: protocol.NewTime(s.x.now.Add(-2 * time.Minute)), AdmitUntil: protocol.NewTime(s.x.now.Add(8 * time.Minute)),
	}
	if s.edit != nil {
		s.edit(&a)
	}
	return a, s.err
}

type fixture struct {
	t        *testing.T
	disk     *statetest.Disk
	files    *tracedFiles
	trace    *[]string
	host     *fakeHost
	evidence *fakeEvidence
	sessions *fakeSessions
	policy   protocol.Policy
	now      time.Time
	state    protocol.DeliveryState
	request  protocol.Request
	random   io.Reader
	seeded   []byte
	first    string
}

func paths() state.Paths   { return state.DefaultPaths() }
func bundleLock() string   { return filepath.Join(paths().Data, "host-operations", ".bundle.lock") }
func deliveryLock() string { return filepath.Join(paths().Data, "deployments", ".lock") }
func fenceLock() string    { return filepath.Join(filepath.Dir(paths().Fence), "fence.lock") }

func journalPath(id protocol.UUID, name string) string {
	return filepath.Join(paths().Data, "deployments", string(id), name)
}

func baselinePath(epoch protocol.UUID, n uint64) string {
	return filepath.Join(paths().Data, "deployment-config", string(epoch), fmt.Sprintf("%d.json", n))
}

var examples = sync.OnceValues(func() (map[string]jsontext.Value, error) {
	raw, err := os.ReadFile(filepath.Join("..", "protocol", "testdata", "examples.json"))
	if err != nil {
		return nil, err
	}
	var all map[string]jsontext.Value
	err = json.Unmarshal(raw, &all)
	return all, err
})

func example[T any](t *testing.T, name string) T {
	t.Helper()
	all, err := examples()
	must(t, err)
	value, err := protocol.DecodeEmbedded[T](all[name])
	must(t, err)
	return value
}

func newFixture(t *testing.T) *fixture {
	t.Helper()
	trace := &[]string{}
	disk := statetest.New(paths())
	s := example[protocol.DeliveryState](t, "DeliveryState")
	s.Owner, s.Completion, s.ConfigChange = nil, nil, nil
	s.Expectation.Installed.ConfigRevision = 3
	s.Expectation.Installed.AppliedConfigRevision = 3
	i := s.Expectation.Installed
	x := &fixture{
		t: t, disk: disk, trace: trace, state: s,
		files:  &tracedFiles{Files: disk, trace: trace},
		policy: example[protocol.Policy](t, "Policy"),
		now:    time.Date(2026, 12, 25, 2, 0, 0, 0, time.UTC),
		random: rand.NewChaCha8([32]byte{1}),
		host: &fakeHost{
			measured: admission.Measured{
				Candidate: measuredCandidate(i), Applied: true, ReleaseJSON: releaseJSON(i),
				TrackedFloor: "v0.10.0", ClockSynced: true, Quiet: true, Consistent: true,
			},
			inputs: example[protocol.Baseline](t, "Baseline"),
			live:   protocol.Versions{Migrations: []protocol.ID{1, 2, 4}, Documents: []protocol.ID{1, 3}},
			active: map[string]bool{}, units: map[string]protocol.QuiescenceUnit{}, enabled: map[string]bool{}, failEnable: map[string]bool{}, trace: trace,
		},
	}
	x.request = x.sshRequest()
	x.evidence = &fakeEvidence{evidence: x.evidenceFor(x.request)}
	x.sessions = &fakeSessions{x: x, trace: trace}
	return x
}

func measuredCandidate(i protocol.Installed) protocol.Candidate {
	c := protocol.Candidate{
		Release: protocol.Release{Tag: i.Release.Tag}, Server: i.Server, Web: i.Web, Caddy: i.Caddy,
		Maintenance: protocol.ObserverState{Tag: i.Maintenance.Tag, Digest: i.Maintenance.Digest},
		BundleHash:  i.BundleHash, PolicyHash: i.PolicyHash, ToolchainHash: i.ToolchainHash, MinimumTag: i.MinimumTag,
	}
	if i.Observer != nil {
		c.Observer = &protocol.ObserverState{Digest: i.Observer.Digest}
	}
	return c
}

func releaseJSON(i protocol.Installed) []byte {
	image := func(name string, digest protocol.Hash) string {
		return "ghcr.io/dntmakers/aboutme-" + name + "@" + string(digest)
	}
	return fmt.Appendf(nil, `{
  "release_tag": %q,
  "release_number": 9009,
  "server_image": %q,
  "web_image": %q,
  "caddy_image": %q,
  "maintenance_image": %q,
  "maintenance_tag": %q,
  "maintenance_number": 9009
}
`, i.Release.Tag, image("server", i.Server), image("web", i.Web), image("caddy", i.Caddy),
		image("caddy", i.Maintenance.Digest), i.Maintenance.Tag)
}

func (x *fixture) sshRequest() protocol.Request {
	x.t.Helper()
	version, err := control.Version()
	must(x.t, err)
	r := example[protocol.Request](x.t, "Request")
	r.Authorization = protocol.Authorization{Kind: protocol.AuthorizationSSH}
	r.Coordinator.ControlVersion = version
	r.CreatedAt = protocol.NewTime(x.now.Add(-time.Minute))
	r.ExpiresAt = protocol.NewTime(x.now.Add(24*time.Hour - time.Minute))
	x.bind(&r)
	return r
}

func (x *fixture) bind(r *protocol.Request) {
	x.t.Helper()
	hash, err := protocol.HashOf(x.state.Expectation)
	must(x.t, err)
	r.Epoch = x.state.Expectation.Epoch
	r.Generation = protocol.ID(x.state.Expectation.Generation + 1)
	r.ExpectedState = hash
}

func (x *fixture) evidenceFor(r protocol.Request) delivery.Evidence {
	floor := protocol.Tag("v0.9.8")
	return delivery.Evidence{
		Release: r.Release, Images: r.Images, Observer: r.Observer, BundleHash: r.Coordinator.BundleHash,
		BundleCommit: r.Coordinator.Commit,
		SchemaFloor:  &floor, MigrationManifest: r.Compatibility.MigrationManifest,
		Known: protocol.Versions{Migrations: []protocol.ID{1, 2, 4}, Documents: []protocol.ID{1, 2, 3}}, OldestRead: x.now.Add(-30 * time.Second),
		Publication: r.Publication, RollbackEvidence: r.Compatibility.RollbackEvidenceHash,
	}
}

func (x *fixture) rebind() {
	x.t.Helper()
	x.bind(&x.request)
	x.evidence.evidence = x.evidenceFor(x.request)
}

func (x *fixture) installedRequest(mode protocol.Mode) {
	x.t.Helper()
	i := x.state.Expectation.Installed
	x.request.Mode = mode
	x.request.Release = i.Release
	x.request.Images.Server.AMD64Digest = i.Server
	x.request.Images.Web.AMD64Digest = i.Web
	x.request.Images.Caddy.AMD64Digest = i.Caddy
	x.request.Observer = protocol.Observer{Action: protocol.ObserverKeep, Image: i.Observer}
	x.request.Publication = nil
	x.rebind()
}

const operationFields = `"operation_id": "aaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaA", "operation_kind": "account_delete",
  "operation_tag": "v0.9.9",   "operation_started_at": "2026-12-25T01:00:00Z", "operation_checked_at": "2026-12-25T01:00:01Z"`

func (x *fixture) putFence(members ...string) {
	x.t.Helper()
	all := append([]string{`"minimum_release": 9008`, `"minimum_tag": "v0.9.8"`, `"notice_authority": {"version":1,  "state":"adopted"}`}, members...)
	x.seeded = []byte("{\n  " + strings.Join(all, ",\n  ") + "\n}\n")
	x.disk.Put(paths().Fence, x.seeded, 0o644)
}

func (x *fixture) seed(members ...string) *fixture {
	x.t.Helper()
	x.putFence(append(members, `"delivery": `+string(encode(x.t, x.state)))...)
	e := x.state.Expectation
	x.disk.Put(baselinePath(e.Epoch, e.Installed.ConfigRevision), encode(x.t, example[protocol.Baseline](x.t, "Baseline")), 0o600)
	return x
}

func (x *fixture) own() protocol.Journal {
	x.t.Helper()
	b := protocol.Binding{
		DeploymentID: "00000002-0000-4000-8000-000000000002", Generation: x.request.Generation, RequestHash: hashOf(x.t, x.request),
	}
	x.state.Owner = &b
	x.state.Expectation.Generation = uint64(b.Generation)
	return delivery.NewJournal(
		x.request, b, x.state.Expectation.Installed,
		delivery.Claims(x.request).Installs(x.policy, x.request.Mode, x.state.Expectation.Installed), protocol.NewTime(x.now),
	)
}

func (x *fixture) ownerOperation(kind string) string {
	x.t.Helper()
	token, err := protocol.Token(*x.state.Owner)
	must(x.t, err)
	return fmt.Sprintf(`"operation_id": %q, "operation_kind": %q, "operation_tag": "v0.10.0",
  "operation_started_at": "2026-12-25T01:00:00Z", "operation_checked_at": "2026-12-25T01:00:00Z"`, token, kind)
}

func (x *fixture) putJournal(j protocol.Journal) {
	x.t.Helper()
	x.disk.Put(journalPath(j.Binding.DeploymentID, "journal.json"), encode(x.t, j), 0o600)
}

func (x *fixture) deps() admission.Deps {
	clock := func() time.Time { return x.now }
	return admission.Deps{
		Store: state.Open(x.files, paths(), clock), Evidence: x.evidence, Sessions: x.sessions, Host: x.host,
		Policy: x.policy, Now: clock, Random: x.random,
	}
}

func (x *fixture) fence() state.Fence {
	x.t.Helper()
	f, err := state.Open(x.disk, paths(), time.Now).Fence(x.t.Context())
	must(x.t, err)
	return f
}

func (x *fixture) fenceBytes() []byte {
	x.t.Helper()
	raw, ok := x.disk.Get(paths().Fence)
	if !ok {
		x.t.Fatal("no fence")
	}
	return raw
}

func (x *fixture) admin(c protocol.AdminCommand) (protocol.Reply, int) {
	x.t.Helper()
	return x.adminBytes(encode(x.t, c))
}

func (x *fixture) adminBytes(raw []byte) (protocol.Reply, int) {
	x.t.Helper()
	line, exit := admission.Handle(x.t.Context(), x.deps(), raw)
	reply, err := protocol.Decode[protocol.Reply](line)
	must(x.t, err)
	return reply, exit
}

func (x *fixture) wantConfigResult(reply protocol.Reply, exit int) protocol.ConfigResult {
	x.t.Helper()
	if exit != 0 || !reply.OK {
		x.t.Fatalf("exit %d, reply %+v", exit, reply)
	}
	result, err := protocol.Decode[protocol.ConfigResult](reply.Result)
	must(x.t, err)
	f := x.fence()
	if hashOf(x.t, f.Delivery.Expectation) != hashOf(x.t, result.Expectation) {
		x.t.Errorf("reply expectation %+v differs from the fence", result.Expectation)
	}
	return result
}

func (x *fixture) wantUntouched() {
	x.t.Helper()
	if got := x.writes(); len(got) != 0 {
		x.t.Errorf("writes = %v, want none", got)
	}
	if !bytes.Equal(x.fenceBytes(), x.seeded) {
		x.t.Errorf("fence changed:\n%s", x.fenceBytes())
	}
	if len(x.host.enabled) != 0 {
		x.t.Errorf("units changed: %v", x.host.enabled)
	}
}

func (x *fixture) writes() []string { return x.traced("write ") }

func (x *fixture) locks() []string { return x.traced("lock ") }

func (x *fixture) traced(prefix string) []string {
	var out []string
	for _, event := range *x.trace {
		if name, ok := strings.CutPrefix(event, prefix); ok {
			out = append(out, name)
		}
	}
	return out
}

func (x *fixture) wantOrder(events ...string) {
	x.t.Helper()
	rest := *x.trace
	for _, event := range events {
		i := slices.Index(rest, event)
		if i < 0 {
			x.t.Fatalf("no %q in order %v; trace %v", event, events, *x.trace)
		}
		rest = rest[i+1:]
	}
}

func (x *fixture) wantLocks(want ...string) {
	x.t.Helper()
	if got := slices.Compact(x.locks()); !slices.Equal(got, want) {
		x.t.Errorf("locks = %v, want %v", got, want)
	}
	held := map[string]bool{}
	for _, event := range *x.trace {
		verb, name, _ := strings.Cut(event, " ")
		switch verb {
		case "lock":
			held[name] = true
		case "unlock":
			if name == "bundle" && (held["delivery"] || held["fence"]) || name == "delivery" && held["fence"] {
				x.t.Errorf("%s released early: %v", name, *x.trace)
			}
			held[name] = false
		}
	}
}

func encode(t *testing.T, v any) []byte {
	t.Helper()
	raw, err := protocol.Encode(v)
	must(t, err)
	return raw
}

func hashOf(t *testing.T, v any) protocol.Hash {
	t.Helper()
	hash, err := protocol.HashOf(v)
	must(t, err)
	return hash
}

func must(t *testing.T, err error) {
	t.Helper()
	if err != nil {
		t.Fatal(err)
	}
}

func wantCode(t *testing.T, err error, code protocol.ErrorCode) {
	t.Helper()
	if err == nil || admission.Code(err) != code {
		t.Fatalf("error = %v, want %s", err, code)
	}
}

func put[T any](v T) *T { return &v }

func digest(c string) protocol.Hash { return protocol.Hash("sha256:" + strings.Repeat(c, 64)) }
