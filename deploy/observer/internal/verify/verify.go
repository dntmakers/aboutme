package verify

import (
	"context"
	"encoding/hex"
	"errors"
	"log/slog"
	"net/http"
	"slices"
	"strings"
	"time"

	"github.com/sigstore/sigstore-go/pkg/root"

	"danny.vn/aboutme/deploy/observer/internal/registry"
)

type Options struct {
	HTTPClient      *http.Client
	Cache           Cache
	Now             func() time.Time
	TUFCacheDir     string
	GitHubAPI       string
	Registry        string
	TrustedMaterial root.TrustedMaterial
}

type Verifier struct {
	opts     Options
	registry *registry.Client
	trust    *TrustRoot
	budget   budget
	waits    waits
}

func New(_ context.Context, opts Options) (*Verifier, error) {
	if opts.Cache == nil {
		return nil, errors.New("verify: a cache is required")
	}
	if opts.HTTPClient == nil {
		opts.HTTPClient = &http.Client{Timeout: 10 * time.Second}
	}
	if opts.Now == nil {
		opts.Now = time.Now
	}
	if opts.GitHubAPI == "" {
		opts.GitHubAPI = "https://api.github.com"
	}
	opts.GitHubAPI = strings.TrimRight(opts.GitHubAPI, "/")
	return &Verifier{
		opts:     opts,
		registry: registry.New(opts.HTTPClient, opts.Registry),
		trust:    NewTrustRoot(opts.TUFCacheDir, opts.TrustedMaterial),
		waits:    waits{},
	}, nil
}

func (v *Verifier) Check(ctx context.Context, digest string) Evidence {
	ev := Evidence{Digest: digest, Provenance: Provenance{Status: Unchecked}, SBOM: SBOM{Status: Unchecked}}
	if !registry.ValidDigest(digest) {
		return ev
	}
	now := v.opts.Now().UTC()
	missing := v.cached(ctx, &ev, now)
	if len(missing) == 0 || v.waits.until(digest, now) {
		return ev
	}
	results := v.results(ctx, digest, missing)
	if r, ok := results[ProvenancePredicate]; ok {
		ev.Provenance = provenance(r, now)
	}
	if r, ok := results[SPDXPredicate]; ok {
		ev.SBOM = sbom(r, now)
	}
	if ev.Provenance.Status == Unchecked || ev.SBOM.Status == Unchecked {
		v.waits.set(digest, now)
	}
	if ev.Provenance.Status != Unchecked || ev.SBOM.Status != Unchecked {
		if err := v.opts.Cache.Put(ctx, ev); err != nil {
			slog.Warn("verification cache write failed", "digest", digest)
		}
	}
	return ev
}

func (v *Verifier) cached(ctx context.Context, ev *Evidence, now time.Time) []string {
	missing := []string{ProvenancePredicate, SPDXPredicate}
	drop := func(predicate string) {
		missing = slices.DeleteFunc(missing, func(p string) bool { return p == predicate })
	}
	cached, found, err := v.opts.Cache.Get(ctx, ev.Digest)
	if err != nil || !found || cached.Digest != ev.Digest {
		return missing
	}
	if fresh(cached.Provenance.Status, cached.Provenance.CheckedAt, now) {
		ev.Provenance = cached.Provenance
		drop(ProvenancePredicate)
	}
	if fresh(cached.SBOM.Status, cached.SBOM.CheckedAt, now) {
		ev.SBOM = cached.SBOM
		drop(SPDXPredicate)
	}
	return missing
}

func fresh(status Status, checkedAt, now time.Time) bool {
	switch status {
	case Verified, NotFound, Invalid:
	default:
		return false
	}
	age := now.Sub(checkedAt)
	return age >= 0 && age < CacheTTL
}

type result struct {
	status Status
	signed Signed
}

func (v *Verifier) results(ctx context.Context, digest string, predicates []string) map[string]result {
	out := map[string]result{}
	trusted, err := v.trust.Material()
	if err != nil {
		return out
	}
	sum, err := hex.DecodeString(strings.TrimPrefix(digest, "sha256:"))
	if err != nil {
		return out
	}
	check := func(raw []byte, predicate string) (Signed, error) { return Bundle(trusted, raw, sum, predicate) }
	read := v.readRegistry(ctx, digest, predicates, check)
	for _, predicate := range predicates {
		r := read[predicate]
		if r.answered() && !r.found {
			r = v.readAPI(ctx, digest, predicate, check)
		}
		out[predicate] = r.result()
	}
	return out
}

func provenance(r result, now time.Time) Provenance {
	p := Provenance{Status: r.status}
	if r.status != Unchecked {
		p.CheckedAt = now
	}
	if r.status == Verified {
		p.Subjects = r.signed.Subjects
		p.Version = r.signed.Version
		p.Commit = r.signed.Commit
		p.SignerWorkflow = r.signed.Signer
		p.LogIndex = r.signed.LogIndex
		p.BuildURL = r.signed.BuildURL
	}
	return p
}

func sbom(r result, now time.Time) SBOM {
	s := SBOM{Status: r.status}
	if r.status != Unchecked {
		s.CheckedAt = now
	}
	if r.status == Verified {
		s.Subjects = r.signed.Subjects
	}
	return s
}
