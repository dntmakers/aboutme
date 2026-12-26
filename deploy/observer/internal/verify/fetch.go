package verify

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/url"

	"danny.vn/aboutme/deploy/observer/internal/registry"
	"danny.vn/aboutme/deploy/observer/internal/source"
)

type checkBundle func(raw []byte, predicate string) (Signed, error)

type reading struct {
	signed   Signed
	verified bool
	found    bool
	err      error
}

func (r *reading) add(raws [][]byte, predicate string, check checkBundle) {
	for _, raw := range raws {
		r.found = true
		if signed, err := check(raw, predicate); err == nil && !r.verified {
			r.signed, r.verified = signed, true
		}
	}
}

func (r *reading) answered() bool { return r.err == nil }

func (r *reading) result() result {
	switch {
	case r.verified:
		return result{status: Verified, signed: r.signed}
	case r.err != nil:
		return result{status: Unchecked}
	case r.found:
		return result{status: Invalid}
	default:
		return result{status: NotFound}
	}
}

func registryRepositories() []string {
	var out []string
	for _, owner := range source.Owners() {
		for _, name := range []string{"aboutme-server", "aboutme-web", "aboutme-caddy"} {
			out = append(out, owner+"/"+name)
		}
	}
	return out
}

func (v *Verifier) readRegistry(ctx context.Context, digest string, predicates []string, check checkBundle) map[string]*reading {
	out := map[string]*reading{}
	for _, predicate := range predicates {
		out[predicate] = &reading{}
	}
	for _, name := range registryRepositories() {
		var open []string
		for _, predicate := range predicates {
			if !out[predicate].verified {
				open = append(open, predicate)
			}
		}
		if len(open) == 0 {
			break
		}
		bundles, err := v.repositoryBundles(ctx, name, digest, open)
		for _, predicate := range open {
			r := out[predicate]
			r.add(bundles[predicate], predicate, check)
			if r.err == nil {
				r.err = err
			}
		}
	}
	return out
}

func (v *Verifier) repositoryBundles(ctx context.Context, name, digest string, predicates []string) (map[string][][]byte, error) {
	repository, err := v.registry.Repository(ctx, name)
	if errors.Is(err, registry.ErrDenied) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return repository.Bundles(ctx, digest, predicates...)
}

func (v *Verifier) readAPI(ctx context.Context, digest, predicate string, check checkBundle) *reading {
	r := &reading{}
	if !v.budget.take(v.opts.Now()) {
		r.err = errors.New("github api: hourly budget spent")
		return r
	}
	bundles, err := v.fetchAPI(ctx, digest, predicate)
	r.add(bundles, predicate, check)
	r.err = err
	return r
}

func apiFilter(predicate string) string {
	if predicate == SPDXPredicate {
		return "spdx"
	}
	return "provenance"
}

func (v *Verifier) fetchAPI(ctx context.Context, digest, predicate string) ([][]byte, error) {
	u := fmt.Sprintf("%s/repositories/%s/attestations/%s?predicate_type=%s&per_page=30",
		v.opts.GitHubAPI, source.RepositoryID, url.PathEscape(digest), url.QueryEscape(apiFilter(predicate)))
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, u, nil)
	if err != nil {
		return nil, err
	}
	req.Header.Set("Accept", "application/vnd.github+json")
	// Version 2026-03-10 drops the inline bundle from attestation lists (GitHub REST breaking changes).
	req.Header.Set("X-GitHub-Api-Version", "2022-11-28")
	body, status, err := registry.Read(v.opts.HTTPClient, req)
	if err != nil {
		return nil, err
	}
	switch status {
	case http.StatusOK:
	case http.StatusNotFound:
		return nil, nil
	default:
		return nil, fmt.Errorf("github api: status %d", status)
	}
	var resp struct {
		Attestations *[]struct {
			Bundle json.RawMessage `json:"bundle"`
		} `json:"attestations"`
	}
	if err := json.Unmarshal(body, &resp); err != nil {
		return nil, fmt.Errorf("github api: %w", err)
	}
	if resp.Attestations == nil {
		return nil, errors.New("github api: no attestation list")
	}
	var out [][]byte
	for _, a := range *resp.Attestations {
		if len(a.Bundle) == 0 || string(a.Bundle) == "null" {
			return nil, errors.New("github api: an attestation has no bundle")
		}
		out = append(out, a.Bundle)
	}
	return out, nil
}
