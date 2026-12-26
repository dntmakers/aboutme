package evidence

import (
	"context"
	"encoding/json/v2"
	"errors"

	observer "danny.vn/aboutme/deploy/observer/evidence"

	"danny.vn/aboutme/deploy/vn/pull/internal/protocol"
)

const (
	ociIndex       = "application/vnd.oci.image.index.v1+json"
	ociManifest    = "application/vnd.oci.image.manifest.v1+json"
	dockerIndex    = "application/vnd.docker.distribution.manifest.list.v2+json"
	dockerManifest = "application/vnd.docker.distribution.manifest.v2+json"
)

type Registry interface {
	Manifest(ctx context.Context, reference string) (body []byte, digest string, err error)
	Blob(ctx context.Context, digest string) ([]byte, error)
	Attestations(ctx context.Context, digest string) (observer.Attestations, error)
}

type OpenRegistry func(ctx context.Context, image observer.Image) (Registry, error)

type origin struct {
	tag    protocol.Tag
	commit protocol.SHA
	run    *protocol.Publication
}

type image struct {
	registry Registry
	name     observer.Image
	origin   origin
}

func (s *Source) open(ctx context.Context, owner, component string, from origin) (image, error) {
	name := observer.Image{Owner: owner, Component: component}
	registry, err := s.registry(ctx, name)
	if err != nil {
		return image{}, unavailable(name.Repository(), err)
	}
	return image{registry: registry, name: name, origin: from}, nil
}

func (i image) failed(err error) error {
	if errors.Is(err, observer.ErrInvalid) {
		return refused("%s: %s", i.name.Repository(), err)
	}
	return unavailable(i.name.Repository(), err)
}

func (i image) manifest(ctx context.Context, reference string) ([]byte, protocol.Hash, error) {
	body, digest, err := i.registry.Manifest(ctx, reference)
	if errors.Is(err, observer.ErrAbsent) {
		return nil, "", err
	}
	if err != nil {
		return nil, "", i.failed(err)
	}
	return body, protocol.Hash(digest), nil
}

type platform struct {
	OS           string `json:"os"`
	Architecture string `json:"architecture"`
}

type indexManifest struct {
	SchemaVersion int    `json:"schemaVersion"`
	MediaType     string `json:"mediaType"`
	Manifests     []struct {
		MediaType string        `json:"mediaType"`
		Digest    protocol.Hash `json:"digest"`
		Platform  platform      `json:"platform"`
	} `json:"manifests"`
}

func (i image) index(ctx context.Context) (protocol.Image, error) {
	out := protocol.Image{Repository: i.name.Repository()}
	raw, digest, err := i.manifest(ctx, string(i.origin.tag))
	if errors.Is(err, observer.ErrAbsent) {
		return out, refused("%s has no %s", out.Repository, i.origin.tag)
	}
	if err != nil {
		return out, err
	}
	out.IndexDigest = digest
	var index indexManifest
	if json.Unmarshal(raw, &index) != nil || index.SchemaVersion != 2 || index.MediaType != ociIndex && index.MediaType != dockerIndex {
		return out, refused("%s is not an image index", out.Repository)
	}
	if len(index.Manifests) != 2 {
		return out, refused("%s does not list exactly two images", out.Repository)
	}
	for _, child := range index.Manifests {
		if child.Digest.Validate() != nil || child.Platform.OS != "linux" {
			return out, refused("%s lists an unexpected image", out.Repository)
		}
		switch child.Platform.Architecture {
		case arm64:
			out.ARM64Digest = child.Digest
		case amd64:
			out.AMD64Digest = child.Digest
		}
	}
	if out.ARM64Digest == "" || out.AMD64Digest == "" {
		return out, refused("%s does not list arm64 and amd64", out.Repository)
	}
	for arch, child := range map[string]protocol.Hash{arm64: out.ARM64Digest, amd64: out.AMD64Digest} {
		body, _, err := i.manifest(ctx, string(child))
		if err != nil {
			return out, i.listed(err)
		}
		if err := i.single(ctx, body, arch); err != nil {
			return out, err
		}
	}
	return out, nil
}

func (i image) listed(err error) error {
	if errors.Is(err, observer.ErrAbsent) {
		return unavailable(i.name.Repository(), err)
	}
	return err
}

func (i image) single(ctx context.Context, raw []byte, arch string) error {
	var manifest struct {
		SchemaVersion int    `json:"schemaVersion"`
		MediaType     string `json:"mediaType"`
		Config        struct {
			Digest protocol.Hash `json:"digest"`
		} `json:"config"`
		Manifests []any `json:"manifests"`
	}
	if json.Unmarshal(raw, &manifest) != nil || manifest.SchemaVersion != 2 || manifest.Manifests != nil ||
		manifest.MediaType != ociManifest && manifest.MediaType != dockerManifest || manifest.Config.Digest.Validate() != nil {
		return refused("%s: %s is not a single image", i.name.Repository(), arch)
	}
	body, err := i.registry.Blob(ctx, string(manifest.Config.Digest))
	if err != nil {
		return i.failed(err)
	}
	var config platform
	if json.Unmarshal(body, &config) != nil || config != (platform{OS: "linux", Architecture: arch}) {
		return refused("%s: the %s image was built for another platform", i.name.Repository(), arch)
	}
	return nil
}

type demand struct {
	digest           protocol.Hash
	provenance, sbom bool
}

func (i image) attested(ctx context.Context, d demand) error {
	found, err := i.registry.Attestations(ctx, string(d.digest))
	if err != nil {
		return i.failed(err)
	}
	if !i.origin.signed(found.Provenance, d.provenance, i.origin.run) {
		return refused("%s: %s has no build record from this release", i.name.Repository(), d.digest)
	}
	if !i.origin.signed(found.SBOM, d.sbom, nil) {
		return refused("%s: %s has no signed parts list from this release", i.name.Repository(), d.digest)
	}
	return nil
}

func (o origin) signed(found []observer.Attestation, required bool, run *protocol.Publication) bool {
	if len(found) == 0 {
		return !required
	}
	for _, a := range found {
		same := a.Tag == string(o.tag) && a.Commit == string(o.commit)
		if same && (run == nil || a.RunID == uint64(run.RunID) && a.Attempt == run.Attempt) {
			return true
		}
	}
	return false
}

func (s *Source) images(ctx context.Context, owner string, from origin, listed digests) (protocol.Images, error) {
	var out protocol.Images
	modern := from.run != nil
	for component, into := range map[string]*protocol.Image{"server": &out.Server, "web": &out.Web, "caddy": &out.Caddy} {
		i, err := s.open(ctx, owner, component, from)
		if err != nil {
			return out, err
		}
		if *into, err = i.index(ctx); err != nil {
			return out, err
		}
		if modern && *into != listed.image(component, into.Repository) {
			return out, refused("%s differs from %s", into.Repository, digestsAsset)
		}
		for _, d := range []demand{
			{into.IndexDigest, modern, false},
			{into.AMD64Digest, true, modern},
			{into.ARM64Digest, modern, modern},
		} {
			if err := i.attested(ctx, d); err != nil {
				return out, err
			}
		}
	}
	return out, nil
}

func (s *Source) observer(ctx context.Context, owner string, from origin, p published) (*protocol.ObserverState, error) {
	entry, modern := p.digests[imageKey{"observer", "linux/amd64"}], from.run != nil
	i, err := s.open(ctx, owner, "observer", from)
	if err != nil {
		return nil, err
	}
	raw, digest, err := i.manifest(ctx, string(from.tag)+"-"+amd64)
	if errors.Is(err, observer.ErrAbsent) {
		if entry != "" || p.observer {
			return nil, refused("the published observer image is missing")
		}
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	if modern && (!p.observer || entry != digest) {
		return nil, refused("the observer image does not come from a finished publication")
	}
	if err := i.single(ctx, raw, amd64); err != nil {
		return nil, err
	}
	if err := i.attested(ctx, demand{digest, true, modern}); err != nil {
		return nil, err
	}
	return &protocol.ObserverState{Tag: from.tag, SourceCommit: from.commit, Digest: digest}, nil
}
