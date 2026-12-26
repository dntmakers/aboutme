package evidence

import (
	"bytes"
	"cmp"
	"context"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strings"
	"syscall"
	"time"

	"danny.vn/aboutme/deploy/vn/pull/internal/protocol"
)

const (
	defaultRemote = "https://github.com/" + protocol.Repository + ".git"
	mainRef       = "refs/aboutme/main"
	tagRefs       = "refs/aboutme/tags/"
	objectLimit   = 8 << 20
	gitStop       = 5 * time.Second
	gitConfig     = "[core]\n\trepositoryformatversion = 0\n\tfilemode = true\n\tbare = true\n"
)

var (
	errTooLarge = errors.New("git output is too large")
	treeEntry   = regexp.MustCompile(`\A([0-7]{6}) (blob|tree|commit) ([0-9a-f]{40})\t([^\x00]+)\z`)
)

type repository struct {
	program string
	dir     string
	remote  string
}

type limited struct {
	bytes.Buffer
	left int
}

func (l *limited) Write(p []byte) (int, error) {
	if len(p) > l.left {
		return 0, errTooLarge
	}
	l.left -= len(p)
	return l.Buffer.Write(p)
}

func (r repository) scheme() string {
	scheme, _, _ := strings.Cut(r.remote, "://")
	return scheme
}

func (r repository) command(ctx context.Context, args ...string) *exec.Cmd {
	fixed := []string{
		"--git-dir=" + r.dir, "--no-replace-objects", "--literal-pathspecs", "--no-pager",
		"-c", "core.hooksPath=/dev/null", "-c", "core.fsmonitor=false", "-c", "core.askPass=",
		"-c", "credential.helper=", "-c", "http.followRedirects=false", "-c", "http.proxy=", "-c", "http.sslVerify=true",
		"-c", "protocol.allow=never", "-c", "protocol." + r.scheme() + ".allow=always",
		"-c", "submodule.recurse=false", "-c", "fetch.recurseSubmodules=false",
		"-c", "gc.auto=0", "-c", "maintenance.auto=false", "-c", "fetch.unpackLimit=1", "-c", "core.fsync=all",
	}
	cmd := exec.CommandContext(ctx, r.program, append(fixed, args...)...) //nolint:gosec // a fixed program with checked arguments and no shell
	cmd.Dir = "/"
	cmd.WaitDelay = gitStop
	cmd.Cancel = func() error { return cmd.Process.Signal(syscall.SIGTERM) }
	cmd.Env = []string{
		"PATH=" + os.Getenv("PATH"), "LANG=C", "LC_ALL=C", "HOME=/nonexistent", "XDG_CONFIG_HOME=/nonexistent",
		"GIT_CONFIG_NOSYSTEM=1", "GIT_CONFIG_SYSTEM=/dev/null", "GIT_CONFIG_GLOBAL=/dev/null", "GIT_ATTR_NOSYSTEM=1",
		"GIT_ALLOW_PROTOCOL=" + r.scheme(), "GIT_PROTOCOL_FROM_USER=0", "GIT_TERMINAL_PROMPT=0",
		"GIT_NO_REPLACE_OBJECTS=1", "GIT_NO_LAZY_FETCH=1", "GIT_GRAFT_FILE=/dev/null", "GIT_DEFAULT_REF_FORMAT=files",
	}
	return cmd
}

func (r repository) git(ctx context.Context, args ...string) ([]byte, error) {
	out, errOut := &limited{left: objectLimit}, &limited{left: objectLimit}
	cmd := r.command(ctx, args...)
	cmd.Stdout, cmd.Stderr = out, errOut
	if err := cmd.Run(); err != nil {
		return nil, fmt.Errorf("git %s: %w", args[0], err)
	}
	return out.Bytes(), nil
}

func (r repository) prepare(ctx context.Context) error {
	if _, err := os.Lstat(filepath.Join(r.dir, "HEAD")); errors.Is(err, fs.ErrNotExist) {
		if err := os.MkdirAll(r.dir, privateDir); err != nil {
			return err
		}
		if _, err := r.git(ctx, "init", "--quiet", "--bare", "--template=", "--object-format=sha1", "--initial-branch=main"); err != nil {
			return err
		}
	}
	return r.resetConfig()
}

func (r repository) resetConfig() error {
	path := filepath.Join(r.dir, "config")
	info, err := os.Lstat(path)
	if err != nil && !errors.Is(err, fs.ErrNotExist) {
		return err
	}
	if err == nil && info.Mode().IsRegular() {
		current, readErr := os.ReadFile(path) //nolint:gosec // a fixed name in the program's own directory
		if readErr != nil {
			return readErr
		}
		if string(current) == gitConfig {
			return nil
		}
	}
	temp, err := os.CreateTemp(r.dir, "config-")
	if err != nil {
		return err
	}
	_, err = temp.WriteString(gitConfig)
	if closeErr := temp.Close(); err == nil {
		err = closeErr
	}
	if err == nil {
		err = os.Rename(temp.Name(), path)
	}
	if err != nil {
		return errors.Join(err, os.Remove(temp.Name()))
	}
	return nil
}

func (r repository) dropLocks(names ...string) error {
	for _, name := range names {
		if err := os.Remove(filepath.Join(r.dir, name+".lock")); err != nil && !errors.Is(err, fs.ErrNotExist) {
			return err
		}
	}
	return nil
}

type refs struct{ main, tagObject, source protocol.SHA }

func (r repository) fetch(ctx context.Context, tag protocol.Tag) (refs, error) {
	if err := tag.Validate(); err != nil {
		return refs{}, refused("the tag is malformed")
	}
	if err := cmp.Or(r.prepare(ctx), r.dropLocks("packed-refs", "shallow", mainRef, tagRefs+string(tag))); err != nil {
		return refs{}, unavailable("source repository", err)
	}
	_, err := r.git(ctx, "fetch", "--quiet", "--no-tags", "--no-recurse-submodules", "--no-write-fetch-head", "--force", "--", r.remote,
		"+refs/heads/main:"+mainRef, "+refs/tags/"+string(tag)+":"+tagRefs+string(tag))
	if err != nil {
		return refs{}, unavailable("source repository", err)
	}
	var out refs
	for _, want := range []struct {
		into *protocol.SHA
		name string
	}{{&out.main, mainRef}, {&out.tagObject, tagRefs + string(tag)}, {&out.source, tagRefs + string(tag) + "^{commit}"}} {
		if *want.into, err = r.resolve(ctx, want.name); err != nil {
			return refs{}, err
		}
	}
	return out, nil
}

func (r repository) resolve(ctx context.Context, name string) (protocol.SHA, error) {
	raw, err := r.git(ctx, "rev-parse", "--verify", "--quiet", "--end-of-options", name)
	if err != nil {
		return "", refused("%s does not name a commit", name)
	}
	sha := protocol.SHA(strings.TrimSuffix(string(raw), "\n"))
	if sha.Validate() != nil {
		return "", refused("%s does not name a commit", name)
	}
	return sha, nil
}

func (r repository) ancestor(ctx context.Context, older, newer protocol.SHA) error {
	_, err := r.git(ctx, "merge-base", "--is-ancestor", string(older), string(newer))
	var exit *exec.ExitError
	if errors.As(err, &exit) && exit.ExitCode() == 1 {
		return refused("the release source is not on main")
	}
	if err != nil {
		return unavailable("source repository", err)
	}
	return nil
}

func (r repository) has(ctx context.Context, commit protocol.SHA) error {
	if commit.Validate() != nil {
		return refused("the source commit is malformed")
	}
	raw, err := r.git(ctx, "cat-file", "-t", string(commit))
	if err != nil {
		return unavailable("the source commit is not in the local repository", err)
	}
	if string(raw) != "commit\n" {
		return refused("the source is not a commit")
	}
	return nil
}

type entry struct{ mode, kind, id, path string }

func (e entry) regular() bool { return e.kind == "blob" && (e.mode == "100644" || e.mode == "100755") }

func (r repository) list(ctx context.Context, commit protocol.SHA, path string) ([]entry, error) {
	raw, err := r.git(ctx, "ls-tree", "-z", "--full-tree", string(commit), "--", path)
	if err != nil {
		return nil, unavailable("source repository", err)
	}
	var out []entry
	for line := range strings.SplitSeq(strings.TrimSuffix(string(raw), "\x00"), "\x00") {
		if line == "" {
			continue
		}
		m := treeEntry.FindStringSubmatch(line)
		if m == nil {
			return nil, refused("unexpected tree entry below %s", path)
		}
		out = append(out, entry{mode: m[1], kind: m[2], id: m[3], path: m[4]})
	}
	return out, nil
}

func (r repository) optional(ctx context.Context, commit protocol.SHA, path string) ([]byte, bool, error) {
	entries, err := r.list(ctx, commit, path)
	if err != nil || len(entries) == 0 {
		return nil, false, err
	}
	if len(entries) != 1 || entries[0].path != path || !entries[0].regular() {
		return nil, false, refused("%s is not a regular file", path)
	}
	raw, err := r.blob(ctx, entries[0])
	return raw, true, err
}

func (r repository) file(ctx context.Context, commit protocol.SHA, path string) ([]byte, error) {
	raw, found, err := r.optional(ctx, commit, path)
	if err == nil && !found {
		return nil, refused("%s is missing at its commit", path)
	}
	return raw, err
}

func (r repository) blob(ctx context.Context, e entry) ([]byte, error) {
	raw, err := r.git(ctx, "cat-file", "blob", e.id)
	if err != nil {
		return nil, unavailable("source repository", err)
	}
	return raw, nil
}
