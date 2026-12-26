package evidence

import (
	"context"
	"encoding/hex"
	"errors"
	"fmt"
	"net/http"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"time"

	"github.com/sigstore/sigstore-go/pkg/root"

	"danny.vn/aboutme/deploy/observer/internal/registry"
	"danny.vn/aboutme/deploy/observer/internal/source"
	"danny.vn/aboutme/deploy/observer/internal/verify"
)

var (
	ErrAbsent  = errors.New("evidence: not in the registry")
	ErrInvalid = errors.New("evidence: a bundle does not verify")

	runRE = regexp.MustCompile(`/actions/runs/([0-9]{1,16})/attempts/([0-9]{1,4})\z`)
)

type Image struct{ Owner, Component string }

func (i Image) name() string { return i.Owner + "/aboutme-" + i.Component }

func (i Image) Repository() string { return "ghcr.io/" + i.name() }

func (i Image) valid() error {
	if !source.Valid(i.Owner) || !slices.Contains([]string{"server", "web", "caddy", "observer"}, i.Component) {
		return fmt.Errorf("evidence: %q is not a release image", i.name())
	}
	return nil
}

type Attestation struct {
	Tag     string
	Commit  string
	RunID   uint64
	Attempt uint64
}

type Options struct {
	HTTPClient  *http.Client
	Registry    string
	TUFCacheDir string
	TrustedRoot []byte
}

type Client struct {
	registry *registry.Client
	trust    *verify.TrustRoot
}

func New(opts Options) (*Client, error) {
	if opts.HTTPClient == nil {
		opts.HTTPClient = &http.Client{Timeout: 10 * time.Second}
	}
	var fixed root.TrustedMaterial
	if opts.TrustedRoot != nil {
		material, err := root.NewTrustedRootFromJSON(opts.TrustedRoot)
		if err != nil {
			return nil, fmt.Errorf("evidence: trusted root: %w", err)
		}
		fixed = material
	}
	return &Client{
		registry: registry.New(opts.HTTPClient, opts.Registry),
		trust:    verify.NewTrustRoot(opts.TUFCacheDir, fixed),
	}, nil
}

func (c *Client) Repository(ctx context.Context, image Image) (*Repository, error) {
	if err := image.valid(); err != nil {
		return nil, err
	}
	repository, err := c.registry.Repository(ctx, image.name())
	if err != nil {
		return nil, fmt.Errorf("evidence: %s: %w", image.name(), err)
	}
	return &Repository{image: image, registry: repository, trust: c.trust}, nil
}

type Repository struct {
	image    Image
	registry *registry.Repository
	trust    *verify.TrustRoot
}

func (r *Repository) Manifest(ctx context.Context, reference string) (body []byte, digest string, err error) {
	body, err = r.registry.Manifest(ctx, reference)
	if err != nil {
		return nil, "", r.failed(err)
	}
	return body, registry.Digest(body), nil
}

func (r *Repository) Blob(ctx context.Context, digest string) ([]byte, error) {
	body, err := r.registry.Blob(ctx, digest)
	if err != nil {
		return nil, r.failed(err)
	}
	return body, nil
}

func (r *Repository) failed(err error) error {
	if errors.Is(err, registry.ErrAbsent) {
		return fmt.Errorf("%w: %s", ErrAbsent, r.image.name())
	}
	return fmt.Errorf("evidence: %s: %w", r.image.name(), err)
}

type Attestations struct{ Provenance, SBOM []Attestation }

func (r *Repository) Attestations(ctx context.Context, digest string) (Attestations, error) {
	bundles, err := r.registry.Bundles(ctx, digest, verify.ProvenancePredicate, verify.SPDXPredicate)
	if err != nil {
		return Attestations{}, fmt.Errorf("evidence: %s: %w", r.image.name(), err)
	}
	var out Attestations
	if out.Provenance, err = r.verified(digest, verify.ProvenancePredicate, bundles); err != nil {
		return Attestations{}, err
	}
	if out.SBOM, err = r.verified(digest, verify.SPDXPredicate, bundles); err != nil {
		return Attestations{}, err
	}
	return out, nil
}

func (r *Repository) verified(digest, predicate string, bundles map[string][][]byte) ([]Attestation, error) {
	if len(bundles[predicate]) == 0 {
		return nil, nil
	}
	trusted, err := r.trust.Material()
	if err != nil {
		return nil, fmt.Errorf("evidence: %w", err)
	}
	sum, err := hex.DecodeString(strings.TrimPrefix(digest, "sha256:"))
	if err != nil {
		return nil, fmt.Errorf("evidence: digest: %w", err)
	}
	var out []Attestation
	for _, raw := range bundles[predicate] {
		signed, err := verify.Bundle(trusted, raw, sum, predicate)
		if err != nil {
			return nil, fmt.Errorf("%w: %s: %w", ErrInvalid, r.image.name(), err)
		}
		attestation, err := r.attestation(signed)
		if err != nil {
			return nil, err
		}
		out = append(out, attestation)
	}
	return out, nil
}

func (r *Repository) attestation(signed verify.Signed) (Attestation, error) {
	run := runRE.FindStringSubmatch(signed.BuildURL)
	if run == nil || signed.Owner != r.image.Owner || !slices.Contains(signed.Subjects, r.image.Repository()) {
		return Attestation{}, fmt.Errorf("%w: %s: another owner, image or run", ErrInvalid, r.image.name())
	}
	id, idErr := strconv.ParseUint(run[1], 10, 64)
	attempt, attemptErr := strconv.ParseUint(run[2], 10, 64)
	if err := errors.Join(idErr, attemptErr); err != nil {
		return Attestation{}, fmt.Errorf("%w: %w", ErrInvalid, err)
	}
	return Attestation{Tag: signed.Version, Commit: signed.Commit, RunID: id, Attempt: attempt}, nil
}
