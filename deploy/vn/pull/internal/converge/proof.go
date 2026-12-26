package converge

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"

	"danny.vn/aboutme/deploy/vn/pull/internal/protocol"
)

const fileLimit = 1 << 20

func watchedUnits() []string {
	return []string{"postgresql@18-main.service", "crowdsec.service", "systemd-journald.service", "aboutme-maintenance.service"}
}

type FileState struct {
	Exists     bool
	Content    protocol.Hash
	Mode       os.FileMode
	UID, GID   uint32
	Inode      uint64
	ModifiedAt int64
}

type observation struct {
	files    []FileState
	services []string
}

func (c Converger) observe(ctx context.Context, files []protocol.ManagedFile) (observation, error) {
	var seen observation
	for _, f := range files {
		state, err := readState(filepath.Join(c.Paths.Installed, f.Path))
		if err != nil {
			return observation{}, fmt.Errorf("converge: read %s: %w", f.Path, err)
		}
		seen.files = append(seen.files, state)
	}
	for _, unit := range watchedUnits() {
		out, err := c.Exec(ctx, Command{
			Path: "/usr/bin/systemctl",
			Args: []string{"show", "--property=InvocationID", "--value", unit},
			Env:  baseEnvironment(c.Paths.Home),
		})
		if err != nil {
			return observation{}, fmt.Errorf("converge: read %s: %w", unit, err)
		}
		seen.services = append(seen.services, strings.TrimSpace(string(out)))
	}
	return seen, nil
}

func (o observation) sameFiles(after observation) error {
	if !slices.Equal(o.files, after.files) {
		return ErrHostChanged
	}
	return nil
}

func (o observation) sameServices(after observation) error {
	if !slices.Equal(o.services, after.services) {
		return ErrRestarted
	}
	return nil
}

func (c Converger) proveApplied(files []protocol.ManagedFile, after observation) error {
	for i, f := range files {
		source, err := c.checkoutHash(f.Source)
		if err != nil {
			return err
		}
		state := after.files[i]
		if !state.Exists || state.Content != source || fmt.Sprintf("%04o", state.Mode.Perm()) != string(f.Mode) {
			return fmt.Errorf("%w: %s", ErrHostChanged, f.Path)
		}
		owner, group, err := c.Owner(state)
		if err != nil {
			return fmt.Errorf("converge: owner of %s: %w", f.Path, err)
		}
		if owner != f.Owner || group != f.Group {
			return fmt.Errorf("%w: %s", ErrHostChanged, f.Path)
		}
	}
	return nil
}

func (c Converger) convergedFiles(ctx context.Context, commit protocol.SHA) ([]protocol.ManagedFile, error) {
	managed, err := c.managedAt(ctx, commit)
	if err != nil {
		return nil, err
	}
	files := slices.DeleteFunc(managed.Files, func(f protocol.ManagedFile) bool { return !f.Converge })
	if len(files) == 0 {
		return nil, fmt.Errorf("%w: nothing converges", ErrManifest)
	}
	return files, nil
}

func (c Converger) managedAt(ctx context.Context, commit protocol.SHA) (protocol.Managed, error) {
	raw, err := c.git(ctx, "--git-dir="+c.Paths.Source, "show", string(commit)+":"+manifest)
	if err != nil {
		return protocol.Managed{}, fmt.Errorf("%w: %w", ErrManifest, err)
	}
	managed, err := protocol.Decode[protocol.Managed](raw)
	if err != nil {
		return protocol.Managed{}, fmt.Errorf("%w: %w", ErrManifest, err)
	}
	return managed, nil
}

func (c Converger) git(ctx context.Context, args ...string) ([]byte, error) {
	return c.Exec(ctx, Command{
		Path: "/usr/bin/git", Args: args, Env: append(baseEnvironment(c.Paths.Home), gitEnvironment()...),
	})
}

func (c Converger) proveCheckout(ctx context.Context, r Request) error {
	head, err := c.git(ctx, "--git-dir="+filepath.Join(c.Paths.Checkout, ".git"), "rev-parse", "HEAD")
	if err != nil {
		return fmt.Errorf("%w: %w", ErrCheckout, err)
	}
	if strings.TrimSpace(string(head)) != string(r.Commit) {
		return fmt.Errorf("%w: commit", ErrCheckout)
	}
	managed, err := c.managedAt(ctx, r.Commit)
	if err != nil {
		return err
	}
	bundle := make(protocol.Bundle, 0, len(managed.Files))
	for _, f := range managed.Files {
		hash, hashErr := c.checkoutHash(f.Source)
		if hashErr != nil {
			return hashErr
		}
		bundle = append(bundle, protocol.BundleEntry{Group: f.Group, Mode: f.Mode, Owner: f.Owner, Path: f.Path, SHA256: hash})
	}
	got, err := protocol.HashOf(bundle)
	if err != nil {
		return fmt.Errorf("%w: %w", ErrCheckout, err)
	}
	if got != r.BundleHash {
		return fmt.Errorf("%w: bundle", ErrCheckout)
	}
	return nil
}

func (c Converger) checkoutHash(source string) (protocol.Hash, error) {
	state, err := readState(filepath.Join(c.Paths.Checkout, "deploy", "vn", filepath.FromSlash(source)))
	if err != nil {
		return "", fmt.Errorf("%w: %s: %w", ErrCheckout, source, err)
	}
	if !state.Exists {
		return "", fmt.Errorf("%w: %s is missing", ErrCheckout, source)
	}
	return state.Content, nil
}
