package evidence

import (
	"context"
	"errors"
	"io/fs"
	"net/http"
	"net/url"
	"path/filepath"
	"slices"
	"time"

	observer "danny.vn/aboutme/deploy/observer/evidence"

	"danny.vn/aboutme/deploy/vn/pull/internal/admission"
	"danny.vn/aboutme/deploy/vn/pull/internal/approval"
	"danny.vn/aboutme/deploy/vn/pull/internal/delivery"
	"danny.vn/aboutme/deploy/vn/pull/internal/protocol"
	"danny.vn/aboutme/deploy/vn/pull/internal/state"
)

const (
	DefaultDir = "/var/lib/aboutme-deploy"

	defaultAPI       = "https://api.github.com"
	defaultDownloads = "https://github.com"
	approvalReads    = 3
)

var _ admission.EvidenceSource = (*Source)(nil)

type Options struct {
	Policy      protocol.Policy
	Signers     []byte
	Files       state.Files
	Dir         string
	Now         func() time.Time
	ClockSynced func(context.Context) (bool, error)

	HTTP       *http.Client
	API        string
	Downloads  string
	Git        string
	Repository string
	Remote     string
	Registry   OpenRegistry
}

type Source struct {
	policy      protocol.Policy
	signers     []byte
	records     records
	budget      budget
	now         func() time.Time
	clockSynced func(context.Context) (bool, error)
	github      github
	repository  repository
	registry    OpenRegistry
}

func direct() *http.Client {
	return &http.Client{
		Timeout: requestTime,
		Transport: &http.Transport{
			TLSHandshakeTimeout: requestTime, ResponseHeaderTimeout: requestTime, ForceAttemptHTTP2: true, MaxIdleConns: 4,
		},
	}
}

func or(value, fallback string) string {
	if value == "" {
		return fallback
	}
	return value
}

func New(o Options) (*Source, error) {
	if o.HTTP == nil {
		o.HTTP = direct()
	}
	dir := or(o.Dir, DefaultDir)
	if o.Registry == nil {
		client, err := observer.New(observer.Options{HTTPClient: o.HTTP, TUFCacheDir: filepath.Join(dir, "tuf")})
		if err != nil {
			return nil, err
		}
		o.Registry = func(ctx context.Context, image observer.Image) (Registry, error) {
			return client.Repository(ctx, image)
		}
	}
	kept := records{files: o.Files, dir: dir}
	spending := budget{records: kept, now: o.Now}
	return &Source{
		policy: o.Policy, signers: o.Signers, records: kept, budget: spending, now: o.Now, clockSynced: o.ClockSynced, registry: o.Registry,
		repository: repository{
			program: or(o.Git, "git"), dir: or(o.Repository, filepath.Join(dir, "source.git")), remote: or(o.Remote, defaultRemote),
		},
		github: github{
			client: o.HTTP, api: or(o.API, defaultAPI), downloads: or(o.Downloads, defaultDownloads),
			repository: o.Policy.RepositoryID, budget: spending, now: o.Now,
		},
	}, nil
}

func (s *Source) Known(ctx context.Context, source protocol.SHA) (protocol.Versions, error) {
	if err := s.repository.resetConfig(); err != nil {
		return protocol.Versions{}, unavailable("source repository", err)
	}
	if err := s.repository.has(ctx, source); err != nil {
		return protocol.Versions{}, err
	}
	_, migrations, err := s.repository.migrations(ctx, source)
	if err != nil {
		return protocol.Versions{}, err
	}
	return s.repository.versions(ctx, source, migrations)
}

func (s *Source) ForRequest(ctx context.Context, request protocol.Request) (delivery.Evidence, error) {
	if request.Validate() != nil || request.RepositoryID != s.policy.RepositoryID {
		return delivery.Evidence{}, refused("the request is not valid for this repository")
	}
	return s.collect(ctx, order{tag: request.Release.Tag, mode: request.Mode, request: &request})
}

func (s *Source) ForRelease(ctx context.Context, tag protocol.Tag, mode protocol.Mode) (delivery.Evidence, error) {
	if tag.Validate() != nil || mode == protocol.ModeActivate {
		return delivery.Evidence{}, refused("a proposal needs a release to deploy or roll back to")
	}
	return s.collect(ctx, order{tag: tag, mode: mode})
}

type order struct {
	tag     protocol.Tag
	mode    protocol.Mode
	request *protocol.Request
}

func (o order) github() bool {
	return o.request != nil && o.request.Authorization.Kind == protocol.AuthorizationGitHub
}

type round struct {
	source *Source
	reads  []Read
}

func (r *round) get(ctx context.Context, path string, query url.Values) (approval.Response, error) {
	response, read, err := r.source.github.read(ctx, path, query)
	if err != nil {
		return approval.Response{}, err
	}
	r.reads = append(r.reads, read)
	return response, nil
}

func (r *round) approved(ctx context.Context, want approval.Want, first approval.Observation) error {
	path := runPath(want.Run)
	run, err := r.get(ctx, path, nil)
	if err != nil {
		return err
	}
	history, err := r.get(ctx, path+"/approvals", nil)
	if err != nil {
		return err
	}
	jobs, err := r.get(ctx, path+"/attempts/1/jobs", fullPage())
	if err != nil {
		return err
	}
	return want.Check(run, history, jobs, first)
}

func (s *Source) permitted(o order) error {
	modern := delivery.Modern(s.policy, o.tag)
	switch {
	case o.github() && (o.mode != protocol.ModeDeploy || !modern):
		return refused("GitHub may only deploy releases from the automatic floor on")
	case o.mode == protocol.ModeRollback:
		return refused("no reviewed compatibility record for a rollback")
	case s.policy.CIWorkflowID == nil || modern && s.policy.ReleaseWorkflowID == nil:
		return refused("the policy names no CI or publication workflow")
	case o.request != nil && (o.request.Publication != nil) != modern:
		return refused("the publication does not fit the release")
	}
	return nil
}

func (s *Source) synchronized(ctx context.Context) error {
	if s.clockSynced == nil {
		return unavailable("the clock state is unknown", nil)
	}
	synced, err := s.clockSynced(ctx)
	if err != nil || !synced {
		return unavailable("the clock is not synchronized", err)
	}
	return nil
}

func (s *Source) observed(ctx context.Context, want approval.Want) (approval.Observation, error) {
	if err := s.records.open(); err != nil {
		return approval.Observation{}, unavailable("first observation", err)
	}
	first, err := load[approval.Observation](s.records, observationName)
	if err != nil && !errors.Is(err, fs.ErrNotExist) && !state.Damaged(err) {
		return approval.Observation{}, unavailable("first observation", err)
	}
	if err == nil && first.Usable(want.Run, s.now()) {
		return first, first.Ready(s.now())
	}
	r := round{source: s}
	response, err := r.get(ctx, runPath(want.Run), nil)
	if err != nil {
		return approval.Observation{}, err
	}
	if first, err = want.Observe(response, s.now()); err != nil {
		return approval.Observation{}, err
	}
	if err := s.records.save(observationName, first); err != nil {
		return approval.Observation{}, unavailable("first observation", err)
	}
	return first, first.Ready(s.now())
}

type gathered struct {
	order  order
	refs   refs
	commit []protocol.SHA
	want   approval.Want
	first  approval.Observation
}

func (s *Source) collect(ctx context.Context, o order) (delivery.Evidence, error) {
	g := gathered{order: o}
	if err := s.permitted(o); err != nil {
		return delivery.Evidence{}, err
	}
	if err := s.synchronized(ctx); err != nil {
		return delivery.Evidence{}, err
	}
	if o.github() {
		var err error
		if g.want, err = approval.For(s.policy, *o.request); err != nil {
			return delivery.Evidence{}, err
		}
		if g.first, err = s.observed(ctx, g.want); err != nil {
			return delivery.Evidence{}, err
		}
	}
	if err := s.budget.require(ctx, s.requests(o)); err != nil {
		return delivery.Evidence{}, err
	}
	e, err := s.gather(ctx, &g)
	if err != nil {
		return delivery.Evidence{}, err
	}
	if o.request != nil && !describes(*o.request, e) {
		return delivery.Evidence{}, refused("the request differs from the verified release")
	}
	if err := s.revalidate(ctx, g, &e); err != nil {
		return delivery.Evidence{}, err
	}
	return e, nil
}

func (s *Source) requests(o order) int {
	first, last := 1+2, 2
	if delivery.Modern(s.policy, o.tag) {
		first += 2
	}
	if o.github() {
		first, last = first+approvalReads, last+approvalReads
	}
	return first + last
}

func (s *Source) gather(ctx context.Context, g *gathered) (delivery.Evidence, error) {
	coordinator, facts, err := s.sources(ctx, g)
	if err != nil {
		return delivery.Evidence{}, err
	}
	r := round{source: s}
	if g.order.github() {
		if err = r.approved(ctx, g.want, g.first); err != nil {
			return delivery.Evidence{}, err
		}
	}
	found, err := r.release(ctx, g.order.tag)
	if err != nil {
		return delivery.Evidence{}, err
	}
	if err = r.ci(ctx, g.commit...); err != nil {
		return delivery.Evidence{}, err
	}
	e := delivery.Evidence{
		Release:      protocol.Release{Tag: g.order.tag, TagObject: g.refs.tagObject, SourceCommit: g.refs.source, ReleaseID: found.ID},
		BundleCommit: coordinator.Commit, BundleHash: coordinator.BundleHash,
		SchemaFloor: facts.schemaFloor, MigrationManifest: facts.manifest, Known: facts.known,
	}
	from := origin{tag: g.order.tag, commit: g.refs.source}
	var p published
	if delivery.Modern(s.policy, g.order.tag) {
		if p, err = r.publication(ctx, found, g.refs.source, facts.owner); err != nil {
			return delivery.Evidence{}, err
		}
		from.run, e.Publication = &p.publication, &p.publication
	}
	if e.Images, err = s.images(ctx, facts.owner, from, p.digests); err != nil {
		return delivery.Evidence{}, err
	}
	e.Observer, err = s.keepOrReplace(ctx, g.order, facts.owner, from, p)
	return e, err
}

func (s *Source) fetch(ctx context.Context, tag protocol.Tag) (refs, error) {
	lock, err := s.records.files.Lock(ctx, filepath.Join(s.records.dir, sourceLock), lockWait)
	if err != nil {
		return refs{}, unavailable("source repository", err)
	}
	found, err := s.repository.fetch(ctx, tag)
	if closeErr := lock.Close(); closeErr != nil && err == nil {
		return refs{}, unavailable("source repository", closeErr)
	}
	return found, err
}

func (s *Source) sources(ctx context.Context, g *gathered) (protocol.Coordinator, sourceFacts, error) {
	fail := func(err error) (protocol.Coordinator, sourceFacts, error) {
		return protocol.Coordinator{}, sourceFacts{}, err
	}
	var err error
	if g.refs, err = s.fetch(ctx, g.order.tag); err != nil {
		return fail(err)
	}
	if g.order.request != nil && g.order.request.Coordinator.Commit != g.refs.main {
		return fail(refused("the coordinator is not the current main"))
	}
	if slices.Contains(s.policy.DeniedCommits, g.refs.source) {
		return fail(refused("the policy denies the release source"))
	}
	if err = s.repository.signedBy(ctx, g.refs.main, s.signers); err != nil {
		return fail(err)
	}
	if err = s.repository.ancestor(ctx, g.refs.source, g.refs.main); err != nil {
		return fail(err)
	}
	coordinator, err := s.repository.coordinator(ctx, g.refs.main)
	if err != nil {
		return fail(err)
	}
	if g.order.request != nil && g.order.request.Coordinator != coordinator {
		return fail(refused("the request differs from the coordinator commit"))
	}
	facts, err := s.repository.facts(ctx, g.refs.source)
	if err != nil {
		return fail(err)
	}
	g.commit = []protocol.SHA{g.refs.main}
	if g.refs.source != g.refs.main {
		g.commit = append(g.commit, g.refs.source)
	}
	return coordinator, facts, nil
}

func (s *Source) keepOrReplace(ctx context.Context, o order, owner string, from origin, p published) (protocol.Observer, error) {
	keep := protocol.Observer{Action: protocol.ObserverKeep}
	if o.request != nil {
		keep.Image = o.request.Observer.Image
	}
	if o.mode == protocol.ModeActivate {
		return keep, nil
	}
	image, err := s.observer(ctx, owner, from, p)
	if err != nil || image == nil {
		return keep, err
	}
	return protocol.Observer{Action: protocol.ObserverReplace, Image: image}, nil
}

func (s *Source) revalidate(ctx context.Context, g gathered, e *delivery.Evidence) error {
	if err := s.synchronized(ctx); err != nil {
		return err
	}
	e.OldestRead = s.now()
	r := round{source: s}
	current, err := s.fetch(ctx, g.order.tag)
	if err != nil {
		return err
	}
	if current != g.refs {
		return refused("main or the release tag moved")
	}
	if g.order.github() {
		if err = r.approved(ctx, g.want, g.first); err != nil {
			return err
		}
	}
	if err = r.ci(ctx, g.commit...); err != nil {
		return err
	}
	proof := Proof{Schema: protocol.SchemaVersion, Tag: g.order.tag, Reads: r.reads}
	if g.order.request != nil {
		hash, err := protocol.HashOf(*g.order.request)
		if err != nil {
			return refused("the request is not valid")
		}
		proof.RequestHash = &hash
	}
	if err := s.records.save(proofName, proof); err != nil {
		return unavailable("proof", err)
	}
	return nil
}

func describes(r protocol.Request, e delivery.Evidence) bool {
	documents := slices.Sorted(slices.Values(r.Compatibility.SupportedDocumentVersions))
	known := slices.EqualFunc(e.Known.Documents, documents, func(a protocol.ID, b uint64) bool { return uint64(a) == b })
	return r.Release == e.Release && r.Images == e.Images && known &&
		r.Observer.Action == e.Observer.Action && samePointee(r.Observer.Image, e.Observer.Image) &&
		samePointee(r.Publication, e.Publication) &&
		r.Compatibility.MigrationManifest == e.MigrationManifest
}

func samePointee[T comparable](a, b *T) bool {
	if a == nil || b == nil {
		return a == b
	}
	return *a == *b
}
