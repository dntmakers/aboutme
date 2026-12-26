package evidence

import (
	"context"
	"fmt"
	"net/http"
	"strings"
	"time"

	"danny.vn/aboutme/deploy/vn/pull/internal/approval"
	"danny.vn/aboutme/deploy/vn/pull/internal/protocol"
)

type unmetered struct{}

func (unmetered) take(context.Context) error             { return nil }
func (unmetered) block(context.Context, time.Time) error { return nil }

type Inspector struct {
	policy protocol.Policy
	now    func() time.Time
	github github
}

type InspectorOptions struct {
	Policy         protocol.Policy
	Now            func() time.Time
	HTTP           *http.Client
	API, Downloads string
}

func NewInspector(o InspectorOptions) *Inspector {
	if o.HTTP == nil {
		o.HTTP = direct()
	}
	return &Inspector{policy: o.Policy, now: o.Now, github: github{
		client: o.HTTP, api: or(o.API, defaultAPI), downloads: or(o.Downloads, defaultDownloads),
		repository: o.Policy.RepositoryID, budget: unmetered{}, now: o.Now,
	}}
}

func (i *Inspector) Inspect(ctx context.Context, tag protocol.Tag, run protocol.ID) (string, error) {
	if tag.Validate() != nil || run.Validate() != nil {
		return "", refused("the tag or run is malformed")
	}
	response, _, err := i.github.read(ctx, "/releases/tags/"+string(tag), nil)
	if err != nil {
		return "", err
	}
	found, err := usableRelease(response, tag)
	if err != nil {
		return "", err
	}
	raw, err := i.github.named(ctx, found, fmt.Sprintf("deploy-%d-1.json", run))
	if err != nil {
		return "", err
	}
	request, err := protocol.Decode[protocol.Request](raw)
	if err != nil {
		return "", refused("the request: %s", err)
	}
	if err = i.bound(request, found, run); err != nil {
		return "", err
	}
	comment, err := approval.Comment(request)
	if err != nil {
		return "", err
	}
	return describe(request, raw, comment), nil
}

func (i *Inspector) bound(r protocol.Request, found release, run protocol.ID) error {
	if _, err := approval.For(i.policy, r); err != nil {
		return err
	}
	created, createdErr := r.CreatedAt.Instant()
	expires, expiresErr := r.ExpiresAt.Instant()
	now := i.now()
	switch {
	case r.Authorization.RunID != run:
		return refused("the request names another run")
	case r.Release.Tag != found.Tag || r.Release.ReleaseID != found.ID:
		return refused("the request names another release")
	case r.Mode != protocol.ModeDeploy:
		return refused("GitHub may only deploy")
	case createdErr != nil || expiresErr != nil || created.After(now) || !now.Before(expires):
		return refused("the request is expired or comes from the future")
	}
	return nil
}

func describe(r protocol.Request, raw []byte, comment string) string {
	var out strings.Builder
	line := func(name string, value any) { fmt.Fprintf(&out, "%-18s %v\n", name, value) }
	line("mode", r.Mode)
	line("tag", r.Release.Tag)
	line("release source", r.Release.SourceCommit)
	line("coordinator", r.Coordinator.Commit)
	for _, image := range []protocol.Image{r.Images.Server, r.Images.Web, r.Images.Caddy} {
		line("image", image.Repository)
		line("  index", image.IndexDigest)
		line("  amd64", image.AMD64Digest)
		line("  arm64", image.ARM64Digest)
	}
	line("observer", r.Observer.Action)
	if o := r.Observer.Image; o != nil {
		line("  tag", o.Tag)
		line("  source", o.SourceCommit)
		line("  amd64", o.Digest)
	}
	line("expected state", r.ExpectedState)
	line("expires", r.ExpiresAt)
	line("request", escaped(raw))
	line("request hash", protocol.HashBytes(raw))
	line("comment", comment)
	return out.String()
}

func escaped(raw []byte) string {
	var out strings.Builder
	for _, r := range string(raw) {
		if r < ' ' || r > '~' {
			fmt.Fprintf(&out, "\\u{%x}", r)
			continue
		}
		out.WriteRune(r)
	}
	return out.String()
}
