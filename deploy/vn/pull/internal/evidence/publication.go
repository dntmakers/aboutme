package evidence

import (
	"context"
	"regexp"
	"strings"

	"danny.vn/aboutme/deploy/vn/pull/internal/approval"
	"danny.vn/aboutme/deploy/vn/pull/internal/protocol"
)

const (
	digestsAsset = "digests.txt"
	observerJob  = "Build observer amd64"
	indexed      = "linux/arm64,linux/amd64"
	arm64        = "arm64"
	amd64        = "amd64"
)

var digestLine = regexp.MustCompile(`\Aghcr\.io/(dannyota|dntmakers)/aboutme-(server|web|caddy|observer)@(sha256:[0-9a-f]{64}) (linux/arm64,linux/amd64|linux/arm64|linux/amd64)\z`)

func components() []string { return []string{"server", "web", "caddy"} }

func requiredJobs() []string {
	names := []string{"Release eligibility", "Publish release"}
	for _, component := range components() {
		names = append(names, "Index "+component)
		for _, arch := range []string{arm64, amd64} {
			names = append(names, "Build "+component+" "+arch)
		}
	}
	return names
}

type release struct {
	ID         protocol.ID  `json:"id"`
	Tag        protocol.Tag `json:"tag_name"`
	Draft      *bool        `json:"draft"`
	Prerelease *bool        `json:"prerelease"`
	Published  string       `json:"published_at"`
	Assets     []struct {
		Name   string `json:"name"`
		State  string `json:"state"`
		Digest string `json:"digest"`
	} `json:"assets"`
}

func (r *round) release(ctx context.Context, tag protocol.Tag) (release, error) {
	resp, err := r.get(ctx, "/releases/tags/"+string(tag), nil)
	if err != nil {
		return release{}, err
	}
	return usableRelease(resp, tag)
}

func usableRelease(resp approval.Response, tag protocol.Tag) (release, error) {
	found, err := approval.Decode[release](resp)
	if err != nil {
		return release{}, err
	}
	switch {
	case found.ID.Validate() != nil, found.Tag != tag, found.Draft == nil, found.Prerelease == nil:
		return release{}, refused("the GitHub release has no usable identity")
	case *found.Draft, *found.Prerelease, found.Published == "":
		return release{}, refused("the GitHub release is not published")
	}
	return found, nil
}

func (r *round) newest(ctx context.Context, workflow protocol.ID, branch string, commit protocol.SHA) (*approval.Run, error) {
	query := fullPage()
	query.Set("event", "push")
	query.Set("branch", branch)
	query.Set("head_sha", string(commit))
	resp, err := r.get(ctx, runsPath(workflow), query)
	if err != nil {
		return nil, err
	}
	runs, err := approval.DecodeRuns(resp)
	if err != nil {
		return nil, err
	}
	var newest *approval.Run
	for _, run := range runs {
		same := run.WorkflowID == workflow && run.Event == "push" && run.HeadBranch == branch &&
			run.HeadSHA == commit && run.From(r.source.policy.RepositoryID)
		if same && (newest == nil || run.ID > newest.ID) {
			newest = &run
		}
	}
	return newest, nil
}

func (r *round) ci(ctx context.Context, commits ...protocol.SHA) error {
	for _, commit := range commits {
		run, err := r.newest(ctx, *r.source.policy.CIWorkflowID, "main", commit)
		if err != nil {
			return err
		}
		switch {
		case run == nil:
			return unavailable("no CI run on main for "+string(commit), nil)
		case !run.Completed():
			return unavailable("CI has not finished on "+string(commit), nil)
		case !run.Succeeded():
			return refused("CI did not succeed on %s", commit)
		}
	}
	return nil
}

type published struct {
	publication protocol.Publication
	digests     digests
	observer    bool
}

func (r *round) publication(ctx context.Context, found release, commit protocol.SHA, owner string) (published, error) {
	workflow := *r.source.policy.ReleaseWorkflowID
	run, err := r.newest(ctx, workflow, string(found.Tag), commit)
	if err != nil {
		return published{}, err
	}
	switch {
	case run == nil:
		return published{}, refused("no publication run for %s", found.Tag)
	case run.Attempt != 1:
		return published{}, refused("the publication was run again")
	case !run.Completed():
		return published{}, unavailable("the publication has not finished", nil)
	}
	resp, err := r.get(ctx, runPath(run.ID)+"/attempts/1/jobs", fullPage())
	if err != nil {
		return published{}, err
	}
	jobs, err := approval.DecodeJobs(resp, run.ID, commit)
	if err != nil {
		return published{}, err
	}
	observer, err := judge(run.Conclusion, jobs)
	if err != nil {
		return published{}, err
	}
	raw, err := r.source.github.named(ctx, found, digestsAsset)
	if err != nil {
		return published{}, err
	}
	list, err := parseDigests(raw, owner)
	if err != nil {
		return published{}, err
	}
	return published{
		publication: protocol.Publication{WorkflowID: workflow, RunID: run.ID, Attempt: 1, DigestsAssetHash: protocol.HashBytes(raw)},
		digests:     list,
		observer:    observer,
	}, nil
}

func judge(conclusion string, jobs []approval.Job) (observer bool, err error) {
	for _, name := range requiredJobs() {
		if !approval.OneSucceeded(jobs, name) {
			return false, refused("the job %s did not succeed exactly once", name)
		}
	}
	observers, failed := 0, false
	for _, job := range jobs {
		if job.Name != observerJob {
			if !job.Succeeded() {
				return false, refused("the job %s did not succeed", job.Name)
			}
			continue
		}
		observers++
		observer = job.Succeeded()
		failed = job.Status == "completed" && job.Conclusion == "failure"
	}
	fits := conclusion == "success" && (observers == 0 || observer) || conclusion == "failure" && failed
	if observers > 1 || !fits {
		return false, refused("the publication result is not explained by its jobs")
	}
	return observer, nil
}

func (g github) named(ctx context.Context, found release, name string) ([]byte, error) {
	assets, digest := 0, ""
	for _, asset := range found.Assets {
		if asset.Name != name {
			continue
		}
		assets++
		digest = asset.Digest
		if asset.State != "uploaded" {
			return nil, refused("%s is not uploaded", name)
		}
	}
	if assets != 1 {
		return nil, refused("the release has no single %s", name)
	}
	raw, err := g.asset(ctx, found.Tag, name)
	if err != nil {
		return nil, err
	}
	if digest != "" && digest != string(protocol.HashBytes(raw)) {
		return nil, refused("%s differs from the digest that GitHub lists", name)
	}
	return raw, nil
}

type imageKey struct{ component, platform string }

type digests map[imageKey]protocol.Hash

func parseDigests(raw []byte, owner string) (digests, error) {
	text, ended := strings.CutSuffix(string(raw), "\n")
	if !ended {
		return nil, refused("%s is malformed", digestsAsset)
	}
	out := digests{}
	for line := range strings.SplitSeq(text, "\n") {
		m := digestLine.FindStringSubmatch(line)
		if m == nil || m[1] != owner {
			return nil, refused("%s has an unexpected line", digestsAsset)
		}
		key := imageKey{m[2], m[4]}
		if _, repeated := out[key]; repeated || m[2] == "observer" && m[4] != "linux/amd64" {
			return nil, refused("%s has an unexpected entry", digestsAsset)
		}
		out[key] = protocol.Hash(m[3])
	}
	for _, component := range components() {
		for _, platform := range []string{indexed, "linux/arm64", "linux/amd64"} {
			if out[imageKey{component, platform}] == "" {
				return nil, refused("%s lacks an entry for %s", digestsAsset, component)
			}
		}
	}
	return out, nil
}

func (d digests) image(component, repository string) protocol.Image {
	return protocol.Image{
		Repository: repository, IndexDigest: d[imageKey{component, indexed}],
		AMD64Digest: d[imageKey{component, "linux/amd64"}], ARM64Digest: d[imageKey{component, "linux/arm64"}],
	}
}
