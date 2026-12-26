package evidence

import (
	"errors"
	"fmt"
	"strings"
	"testing"

	observer "danny.vn/aboutme/deploy/observer/evidence"

	"danny.vn/aboutme/deploy/vn/pull/internal/admission"
	"danny.vn/aboutme/deploy/vn/pull/internal/protocol"
)

func (w *world) reindex(name, raw string) {
	w.images.image(name).manifests[string(releaseTag)] = []byte(raw)
	old := string(w.images.digests[name+" index"])
	w.images.digests[name+" index"] = sum(raw)
	i := w.images.image(name)
	i.attested[string(sum(raw))] = i.attested[old]
	w.republish()
}

func (w *world) republish() {
	list := w.images.digestList()
	w.pages[digestsKey()].raw = list
	for _, a := range asList(w.t, w.object(releaseKey())["assets"]) {
		asObject(w.t, a)["digest"] = nil
	}
	w.request.Images = w.images.expected()
	if w.request.Publication != nil {
		w.request.Publication.DigestsAssetHash = sum(list)
	}
	if w.request.Authorization.Kind == protocol.AuthorizationGitHub {
		w.approve()
	}
}

func (w *world) index(name string) string {
	return string(w.images.image(name).manifests[string(releaseTag)])
}

func TestForRequest_RefusesAnotherIndexLayout(t *testing.T) {
	t.Parallel()
	alter := func(change func(w *world, raw string) string) func(*world) {
		return func(w *world) { w.reindex("web", change(w, w.index("web"))) }
	}
	child := func(raw string) string {
		_, rest, _ := strings.Cut(raw, `"manifests":[`)
		first, _, _ := strings.Cut(rest, `},{`)
		return first + "}"
	}
	for _, r := range []refusal{
		{"third image", alter(func(_ *world, raw string) string { return strings.Replace(raw, "[", "["+child(raw)+",", 1) }), admission.ErrRefused, "exactly two images"},
		{"one image", alter(func(_ *world, raw string) string { return strings.Replace(raw, child(raw)+",", "", 1) }), admission.ErrRefused, "exactly two images"},
		{"no amd64", alter(func(_ *world, raw string) string { return strings.Replace(raw, `"amd64"`, `"arm64"`, 1) }), admission.ErrRefused, "does not list arm64 and amd64"},
		{"another system", alter(func(_ *world, raw string) string { return strings.Replace(raw, `"linux"`, `"windows"`, 1) }), admission.ErrRefused, "unexpected image"},
		{"swapped platforms", alter(func(_ *world, raw string) string {
			return strings.NewReplacer(`"amd64"`, `"arm64"`, `"arm64"`, `"amd64"`).Replace(raw)
		}), admission.ErrRefused, "built for another platform"},
		{"not an index", alter(func(_ *world, raw string) string { return strings.Replace(raw, dockerIndex, dockerManifest, 1) }), admission.ErrRefused, "not an image index"},
		{"truncated", alter(func(_ *world, raw string) string { return raw[:len(raw)-1] }), admission.ErrRefused, "not an image index"},
		{"no index", func(w *world) { delete(w.images.image("web").manifests, string(releaseTag)) }, admission.ErrRefused, "has no v1.2.3"},
		{"moved tag", func(w *world) {
			i := w.images.image("web")
			i.manifests[string(releaseTag)] = []byte(w.index("server"))
		}, admission.ErrUnavailable, "aboutme-web"},
		{"listed image is missing", func(w *world) {
			delete(w.images.image("web").manifests, string(w.images.digests["web arm64"]))
		}, admission.ErrUnavailable, "aboutme-web"},
		{"registry error", func(w *world) {
			w.images.image("caddy").fail["manifest "+string(releaseTag)] = errors.New("status 500")
		}, admission.ErrUnavailable, "aboutme-caddy"},
	} {
		r.check(t)
	}
}

func TestForRequest_ReadsThePlatformFromTheConfiguration(t *testing.T) {
	t.Parallel()
	w := newWorld(t, shared)
	i := w.images.image("server")
	wrong := i.single("disguised", arm64)
	i.attested[wrong] = i.attested[string(w.images.digests["server amd64"])]
	w.reindex("server", strings.Replace(w.index("server"), string(w.images.digests["server amd64"]), wrong, 1))
	w.images.digests["server amd64"] = protocol.Hash(wrong)
	w.republish()
	w.refuses(admission.ErrRefused, "built for another platform")
}

func TestForRequest_RefusesTheAttestations(t *testing.T) {
	t.Parallel()
	good := func(w *world) observer.Attestation {
		return observer.Attestation{Tag: string(releaseTag), Commit: string(w.remote.source), RunID: uint64(publicationRun), Attempt: 1}
	}
	kinds := []struct {
		name, reason string
		of           func(*observer.Attestations) *[]observer.Attestation
	}{
		{"build record", "no build record", func(a *observer.Attestations) *[]observer.Attestation { return &a.Provenance }},
		{"parts list", "no signed parts list", func(a *observer.Attestations) *[]observer.Attestation { return &a.SBOM }},
	}
	for _, component := range components() {
		for _, platform := range []string{"index", arm64, amd64} {
			for _, kind := range kinds {
				if platform == "index" && kind.name == "parts list" {
					continue
				}
				cases := map[string]func(*observer.Attestation){
					"missing":        nil,
					"another tag":    func(a *observer.Attestation) { a.Tag = "v1.2.2" },
					"another commit": func(a *observer.Attestation) { a.Commit = strings.Repeat("a", 40) },
				}
				if kind.name == "build record" {
					cases["another run"] = func(a *observer.Attestation) { a.RunID++ }
					cases["another attempt"] = func(a *observer.Attestation) { a.Attempt = 2 }
				}
				for name, alter := range cases {
					refusal{fmt.Sprintf("%s %s %s: %s", component, platform, kind.name, name), func(w *world) {
						i, digest := w.images.image(component), string(w.images.digests[component+" "+platform])
						found := i.attested[digest]
						list := kind.of(&found)
						*list = nil
						if alter != nil {
							a := good(w)
							alter(&a)
							*list = []observer.Attestation{a}
						}
						i.attested[digest] = found
					}, admission.ErrRefused, kind.reason}.check(t)
				}
			}
			refusal{component + " " + platform + " invalid", func(w *world) {
				w.images.image(component).fail["bundles "+string(w.images.digests[component+" "+platform])] = observer.ErrInvalid
			}, admission.ErrRefused, "does not verify"}.check(t)
			refusal{component + " " + platform + " unreadable", func(w *world) {
				w.images.image(component).fail["bundles "+string(w.images.digests[component+" "+platform])] = errors.New("status 503")
			}, admission.ErrUnavailable, "aboutme-" + component}.check(t)
		}
	}
}

func TestForRequest_AcceptsAnotherSignedRecordBesideTheRightOne(t *testing.T) {
	t.Parallel()
	w := newWorld(t, shared)
	i, digest := w.images.image("web"), string(w.images.digests["web amd64"])
	found := i.attested[digest]
	older := observer.Attestation{Tag: "v1.2.2", Commit: strings.Repeat("a", 40), RunID: 7, Attempt: 1}
	i.attested[digest] = observer.Attestations{Provenance: append([]observer.Attestation{older}, found.Provenance...), SBOM: found.SBOM}
	if _, err := w.evidence(); err != nil {
		t.Error(err)
	}
}

func TestForRequest_LegacyEvidence(t *testing.T) {
	t.Parallel()
	only := func(w *world, component, platform string, a observer.Attestations) {
		w.images.image(component).attested[string(w.images.digests[component+" "+platform])] = a
	}
	strip := func(w *world) {
		w.legacy()
		for _, component := range components() {
			signed := w.images.image(component).attested[string(w.images.digests[component+" amd64"])].Provenance
			only(w, component, "index", observer.Attestations{})
			only(w, component, arm64, observer.Attestations{})
			only(w, component, amd64, observer.Attestations{Provenance: signed})
		}
		w.images.image("observer").attested[string(w.images.observerDigest())] = observer.Attestations{Provenance: w.images.image("web").attested[string(w.images.digests["web amd64"])].Provenance}
	}
	t.Run("needs only amd64 build records", func(t *testing.T) {
		w := newWorld(t, shared)
		strip(w)
		delete(w.pages, pubJobsKey())
		delete(w.pages, w.pubKey())
		delete(w.pages, digestsKey())
		e, err := w.evidence()
		if err != nil {
			t.Fatal(err)
		}
		if e.Publication != nil || e.Images != w.request.Images || *e.Observer.Image != *w.request.Observer.Image {
			t.Errorf("evidence = %+v", e)
		}
	})
	wrong := []observer.Attestation{{Tag: "v1.2.2", Commit: strings.Repeat("a", 40), RunID: 1, Attempt: 1}}
	for _, r := range []refusal{
		{"no amd64 build record", func(w *world) { only(w, "caddy", amd64, observer.Attestations{}) }, admission.ErrRefused, "no build record"},
		{"wrong index build record", func(w *world) { only(w, "caddy", "index", observer.Attestations{Provenance: wrong}) }, admission.ErrRefused, "no build record"},
		{"wrong arm64 build record", func(w *world) { only(w, "caddy", arm64, observer.Attestations{Provenance: wrong}) }, admission.ErrRefused, "no build record"},
		{"wrong parts list", func(w *world) { only(w, "caddy", arm64, observer.Attestations{SBOM: wrong}) }, admission.ErrRefused, "no signed parts list"},
		{"invalid optional record", func(w *world) {
			w.images.image("caddy").fail["bundles "+string(w.images.digests["caddy index"])] = observer.ErrInvalid
		}, admission.ErrRefused, "does not verify"},
		{"unreadable optional record", func(w *world) {
			w.images.image("caddy").fail["bundles "+string(w.images.digests["caddy index"])] = errors.New("status 500")
		}, admission.ErrUnavailable, "aboutme-caddy"},
		{"release is a draft", set(releaseKey(), "draft", true), admission.ErrRefused, "not published"},
		{"CI failed", func(w *world) { w.first(w.ciKey(w.remote.source), "workflow_runs")["conclusion"] = "failure" }, admission.ErrRefused, "CI did not succeed"},
		{"another platform", func(w *world) {
			w.reindex("web", strings.Replace(w.index("web"), `"linux"`, `"windows"`, 1))
		}, admission.ErrRefused, "unexpected image"},
		{"claims a publication", func(w *world) {
			w.request.Publication = &protocol.Publication{WorkflowID: 402, RunID: publicationRun, Attempt: 1, DigestsAssetHash: sum("x")}
		}, admission.ErrRefused, "publication does not fit"},
	} {
		t.Run(r.name, func(t *testing.T) {
			t.Parallel()
			w := newWorld(t, shared)
			strip(w)
			r.alter(w)
			w.refuses(r.want, r.reason)
		})
	}
	t.Run("not from the floor on", func(t *testing.T) {
		w := newWorld(t, shared)
		strip(w)
		w.policy.Floor = &protocol.Floor{Tag: releaseTag}
		w.open()
		w.refuses(admission.ErrRefused, "publication does not fit")
	})
}

func TestForRequest_Activation(t *testing.T) {
	t.Parallel()
	w := newWorld(t, shared)
	w.overSSH()
	installed := protocol.ObserverState{Tag: "v1.2.2", SourceCommit: w.remote.main, Digest: sum("installed")}
	w.request.Mode, w.request.Observer = protocol.ModeActivate, protocol.Observer{Action: protocol.ObserverKeep, Image: &installed}
	w.images.denied[observer.Image{Owner: "dntmakers", Component: "observer"}] = errors.New("must not be read")
	e, err := w.evidence()
	if err != nil {
		t.Fatal(err)
	}
	if e.Observer.Action != protocol.ObserverKeep || *e.Observer.Image != installed {
		t.Errorf("observer = %+v", e.Observer)
	}
	w.request.Images.Web.AMD64Digest = sum("another")
	mustRemove(w, DefaultDir+"/"+proofName)
	w.refuses(admission.ErrRefused, "differs from the verified release")
}

func TestForRequest_RefusesARollbackWithoutAReviewedRecord(t *testing.T) {
	t.Parallel()
	w := newWorld(t, shared)
	w.overSSH()
	hash := sum("record")
	w.request.Mode, w.request.Compatibility.RollbackEvidenceHash = protocol.ModeRollback, &hash
	w.refuses(admission.ErrRefused, "no reviewed compatibility record")
	if n := len(w.requests()); n != 0 {
		t.Errorf("%d requests", n)
	}
}
