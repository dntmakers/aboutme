package registry

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"regexp"
	"strings"
)

const (
	BundleMediaType = "application/vnd.dev.sigstore.bundle.v0.3+json"

	defaultBase = "https://ghcr.io"
	maxBody     = 4 << 20
	accepted    = "application/vnd.oci.image.index.v1+json, application/vnd.oci.image.manifest.v1+json, " +
		"application/vnd.docker.distribution.manifest.list.v2+json, application/vnd.docker.distribution.manifest.v2+json"
)

var (
	ErrDenied = errors.New("registry: anonymous access refused")
	ErrAbsent = errors.New("registry: not found")

	digestRE = regexp.MustCompile(`\Asha256:[0-9a-f]{64}\z`)
)

func ValidDigest(digest string) bool { return digestRE.MatchString(digest) }

func Digest(body []byte) string {
	sum := sha256.Sum256(body)
	return "sha256:" + hex.EncodeToString(sum[:])
}

type Client struct {
	http *http.Client
	base string
}

func New(hc *http.Client, base string) *Client {
	if base == "" {
		base = defaultBase
	}
	return &Client{http: hc, base: strings.TrimRight(base, "/")}
}

type Repository struct {
	client *Client
	name   string
	token  string
}

func (c *Client) Repository(ctx context.Context, name string) (*Repository, error) {
	service := c.base
	if u, err := url.Parse(c.base); err == nil && u.Host != "" {
		service = u.Host
	}
	query := url.Values{"scope": {"repository:" + name + ":pull"}, "service": {service}}
	body, status, err := c.get(ctx, c.base+"/token?"+query.Encode(), nil)
	if err != nil {
		return nil, err
	}
	switch status {
	case http.StatusOK:
	// ghcr.io refuses an anonymous token for a package that does not exist or is private (GHCR token endpoint).
	case http.StatusUnauthorized, http.StatusForbidden:
		return nil, ErrDenied
	default:
		return nil, fmt.Errorf("registry token: status %d", status)
	}
	var tok struct {
		Token string `json:"token"`
	}
	if err := json.Unmarshal(body, &tok); err != nil || tok.Token == "" {
		return nil, errors.New("registry token: no token")
	}
	return &Repository{client: c, name: name, token: tok.Token}, nil
}

func (r *Repository) Manifest(ctx context.Context, reference string) ([]byte, error) {
	body, err := r.read(ctx, "manifests", reference, accepted)
	if err != nil {
		return nil, fmt.Errorf("registry manifest: %w", err)
	}
	return body, nil
}

func (r *Repository) Blob(ctx context.Context, digest string) ([]byte, error) {
	if !ValidDigest(digest) {
		return nil, errors.New("registry blob: malformed digest")
	}
	body, err := r.read(ctx, "blobs", digest, "")
	if err != nil {
		return nil, fmt.Errorf("registry blob: %w", err)
	}
	return body, nil
}

func (r *Repository) Bundles(ctx context.Context, digest string, predicates ...string) (map[string][][]byte, error) {
	if !ValidDigest(digest) {
		return nil, errors.New("registry bundles: malformed digest")
	}
	// ghcr.io answers 404 to the referrers API, so clients read the referrers tag (OCI distribution specification).
	body, err := r.Manifest(ctx, strings.Replace(digest, ":", "-", 1))
	if errors.Is(err, ErrAbsent) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	var index struct {
		Manifests []struct {
			Digest       string            `json:"digest"`
			ArtifactType string            `json:"artifactType"`
			Annotations  map[string]string `json:"annotations"`
		} `json:"manifests"`
	}
	if err := json.Unmarshal(body, &index); err != nil {
		return nil, fmt.Errorf("registry index: %w", err)
	}
	out := map[string][][]byte{}
	for _, predicate := range predicates {
		for _, m := range index.Manifests {
			if m.ArtifactType != BundleMediaType || m.Annotations["dev.sigstore.bundle.predicateType"] != predicate {
				continue
			}
			raw, err := r.bundle(ctx, m.Digest)
			if err != nil {
				return nil, err
			}
			out[predicate] = append(out[predicate], raw)
		}
	}
	return out, nil
}

func (r *Repository) bundle(ctx context.Context, digest string) ([]byte, error) {
	if !ValidDigest(digest) {
		return nil, errors.New("registry index: malformed manifest digest")
	}
	body, err := r.Manifest(ctx, digest)
	if err != nil {
		return nil, listed(err)
	}
	var manifest struct {
		Layers []struct {
			MediaType string `json:"mediaType"`
			Digest    string `json:"digest"`
		} `json:"layers"`
	}
	if err := json.Unmarshal(body, &manifest); err != nil {
		return nil, fmt.Errorf("registry manifest: %w", err)
	}
	for _, l := range manifest.Layers {
		if l.MediaType == BundleMediaType && ValidDigest(l.Digest) {
			blob, err := r.Blob(ctx, l.Digest)
			return blob, listed(err)
		}
	}
	return nil, errors.New("registry manifest: no bundle layer")
}

func listed(err error) error {
	if errors.Is(err, ErrAbsent) {
		return errors.New("registry index: a listed bundle is missing")
	}
	return err
}

func (r *Repository) read(ctx context.Context, kind, reference, accept string) ([]byte, error) {
	headers := map[string]string{"Authorization": "Bearer " + r.token}
	if accept != "" {
		headers["Accept"] = accept
	}
	u := fmt.Sprintf("%s/v2/%s/%s/%s", r.client.base, r.name, kind, url.PathEscape(reference))
	body, status, err := r.client.get(ctx, u, headers)
	if err != nil {
		return nil, err
	}
	switch status {
	case http.StatusOK:
	case http.StatusNotFound:
		return nil, ErrAbsent
	default:
		return nil, fmt.Errorf("status %d", status)
	}
	if ValidDigest(reference) && Digest(body) != reference {
		return nil, errors.New("content does not match its digest")
	}
	return body, nil
}

func (c *Client) get(ctx context.Context, u string, headers map[string]string) ([]byte, int, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, u, nil)
	if err != nil {
		return nil, 0, err
	}
	for k, val := range headers {
		req.Header.Set(k, val)
	}
	return Read(c.http, req)
}

func Read(client *http.Client, req *http.Request) ([]byte, int, error) {
	resp, err := client.Do(req) //nolint:gosec // the callers build every URL from constants and checked digests
	if err != nil {
		return nil, 0, err
	}
	defer func() { _ = resp.Body.Close() }() //nolint:errcheck // a read-only body
	body, err := io.ReadAll(io.LimitReader(resp.Body, maxBody+1))
	if err != nil {
		return nil, 0, err
	}
	if len(body) > maxBody {
		return nil, 0, errors.New("response too large")
	}
	return body, resp.StatusCode, nil
}
