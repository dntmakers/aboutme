package sourcehash

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"os/exec"
	"slices"
	"strings"

	"danny.vn/aboutme/deploy/vn/pull/internal/protocol"
)

type repository struct{ root string }

func (r repository) command(ctx context.Context, args ...string) *exec.Cmd {
	return exec.CommandContext(ctx, "git", append([]string{"-C", r.root}, args...)...) //nolint:gosec // the arguments are refs and object IDs, never a shell line
}

func (r repository) output(ctx context.Context, args ...string) (string, error) {
	cmd := r.command(ctx, args...)
	var stderr bytes.Buffer
	cmd.Stderr = &stderr
	out, err := cmd.Output()
	if err != nil {
		return "", fmt.Errorf("git %s: %w: %s", args[0], err, strings.TrimSpace(stderr.String()))
	}
	return strings.TrimSpace(string(out)), nil
}

func (r repository) resolve(ctx context.Context, ref string) (string, error) {
	return r.output(ctx, "rev-parse", "--verify", "--end-of-options", ref+"^{commit}")
}

func (r repository) file(ctx context.Context, ref string) ([]byte, bool, error) {
	entry, err := r.output(ctx, "ls-tree", "--name-only", ref, "--", versionsPath)
	if err != nil || entry == "" {
		return nil, false, err
	}
	raw, err := r.command(ctx, "show", ref+":"+versionsPath).Output()
	if err != nil {
		return nil, false, fmt.Errorf("git show: %w", err)
	}
	return raw, true, nil
}

func history(ctx context.Context, root, base string, working []byte) (protocol.ControlVersions, error) {
	r := repository{root}
	shallow, err := r.output(ctx, "rev-parse", "--is-shallow-repository")
	if err != nil {
		return nil, err
	}
	if shallow != "false" {
		return nil, errors.New("this clone is shallow and the comparison needs full history and tags; run git fetch --unshallow --tags")
	}
	from, err := r.resolve(ctx, base)
	if err != nil {
		return nil, fmt.Errorf("base is not a commit; fetch it and pass it again: %w", err)
	}
	if from, err = r.before(ctx, from, working); err != nil {
		return nil, err
	}
	tag, accepted, err := r.released(ctx)
	if err != nil || from == "" {
		return accepted, err
	}
	args := []string{"rev-list", "--first-parent", "--reverse", from}
	if tag != "" {
		args = append(args, "^"+tag)
	}
	commits, err := r.output(ctx, append(args, "--", versionsPath)...)
	if err != nil {
		return nil, err
	}
	for _, commit := range strings.Fields(commits) {
		raw, found, err := r.file(ctx, commit)
		if err != nil {
			return nil, err
		}
		if !found {
			continue
		}
		list, err := protocol.Decode[protocol.ControlVersions](raw)
		if err != nil || !extends(list, accepted) {
			continue
		}
		accepted = list
	}
	return accepted, nil
}

func (r repository) before(ctx context.Context, base string, working []byte) (string, error) {
	head, err := r.resolve(ctx, "HEAD")
	if err != nil || base != head {
		return base, err
	}
	committed, found, err := r.file(ctx, head)
	if err != nil || !found || !bytes.Equal(committed, working) {
		return base, err
	}
	parents, err := r.output(ctx, "rev-list", "--parents", "--max-count=1", head)
	if fields := strings.Fields(parents); len(fields) > 1 {
		return fields[1], err
	}
	return "", err
}

func (r repository) released(ctx context.Context) (string, protocol.ControlVersions, error) {
	names, err := r.output(ctx, "tag", "--list", "v*")
	if err != nil {
		return "", nil, err
	}
	var tags []protocol.Tag
	for _, name := range strings.Fields(names) {
		if tag := protocol.Tag(name); tag.Validate() == nil {
			tags = append(tags, tag)
		}
	}
	slices.SortFunc(tags, func(a, b protocol.Tag) int { return b.Compare(a) })
	for _, tag := range tags {
		ref := "refs/tags/" + string(tag)
		raw, found, err := r.file(ctx, ref)
		if err != nil {
			return "", nil, err
		}
		if !found {
			continue
		}
		list, err := protocol.Decode[protocol.ControlVersions](raw)
		if err != nil {
			return "", nil, fmt.Errorf("versions.json of release %s is unreadable; restore the reader of that list, because a release tag never changes: %w", tag, err)
		}
		return ref, list, nil
	}
	return "", nil, nil
}
