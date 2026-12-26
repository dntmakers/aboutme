package converge

import (
	"cmp"
	"context"
	"errors"
	"fmt"
	"net"
	"os"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"

	"danny.vn/aboutme/deploy/vn/pull/internal/protocol"
)

var (
	ErrNetwork     = errors.New("converge: an interface other than loopback exists")
	ErrHostName    = errors.New("converge: host name is not plain")
	ErrToolchain   = errors.New("converge: toolchain is not complete")
	ErrManifest    = errors.New("converge: managed manifest is unusable")
	ErrPlaybook    = errors.New("converge: ansible-pull failed")
	ErrRecap       = errors.New("converge: no clean recap for localhost")
	ErrCheckout    = errors.New("converge: checkout is not the admitted one")
	ErrDrift       = errors.New("converge: a change is predicted")
	ErrHostChanged = errors.New("converge: a converged file differs")
	ErrRestarted   = errors.New("converge: a service was restarted")
)

const (
	searchPath = "/usr/sbin:/usr/bin:/sbin:/bin"
	playbook   = "deploy/vn/ansible/site.yml"
	manifest   = "deploy/vn/ansible/managed.json"
)

var plainNamePattern = regexp.MustCompile(`^[A-Za-z0-9][A-Za-z0-9.-]*$`)

type Paths struct {
	Source, Checkout, Toolchains, Config, Home, Installed string
}

func DefaultPaths(controlDir string) Paths {
	const state = "/var/lib/aboutme-deploy"
	return Paths{
		Source: state + "/source.git", Checkout: state + "/checkout",
		Toolchains: "/opt/aboutme/ansible", Config: filepath.Join(controlDir, "ansible.cfg"),
		Home: state, Installed: "/",
	}
}

type Request struct {
	Commit        protocol.SHA
	BundleHash    protocol.Hash
	ToolchainHash protocol.Hash
	Apply         bool
}

type Report struct{ Changed int }

type Converger struct {
	Paths      Paths
	Exec       Runner
	Interfaces func() ([]net.Interface, error)
	Owner      func(FileState) (string, string, error)
}

func (c Converger) toolchain() Toolchain {
	return Toolchain{Root: c.Paths.Toolchains, Home: c.Paths.Home, Run: c.Exec}
}

func (c Converger) Run(ctx context.Context, r Request) (Report, error) {
	if err := cmp.Or(r.Commit.Validate(), r.BundleHash.Validate(), r.ToolchainHash.Validate()); err != nil {
		return Report{}, fmt.Errorf("converge: request: %w", err)
	}
	tool, err := c.admit(ctx, r.ToolchainHash)
	if err != nil {
		return Report{}, err
	}
	files, err := c.convergedFiles(ctx, r.Commit)
	if err != nil {
		return Report{}, err
	}
	before, err := c.observe(ctx, files)
	if err != nil {
		return Report{}, err
	}
	changed, err := c.pull(ctx, tool, r)
	if err != nil {
		return Report{}, err
	}
	report := Report{Changed: changed}
	if err = c.proveCheckout(ctx, r); err != nil {
		return report, err
	}
	after, err := c.observe(ctx, files)
	if err != nil {
		return report, err
	}
	if err = before.sameServices(after); err != nil {
		return report, err
	}
	if r.Apply {
		return report, c.proveApplied(files, after)
	}
	if err = before.sameFiles(after); err != nil {
		return report, err
	}
	if changed != 0 {
		return report, ErrDrift
	}
	return report, nil
}

func (c Converger) admit(ctx context.Context, lock protocol.Hash) (string, error) {
	interfaces, err := c.Interfaces()
	if err != nil {
		return "", fmt.Errorf("converge: list interfaces: %w", err)
	}
	for _, i := range interfaces {
		if i.Flags&net.FlagLoopback == 0 {
			return "", ErrNetwork
		}
	}
	tool := c.toolchain()
	if err := tool.Ready(lock); err != nil {
		return "", err
	}
	dir := tool.Dir(lock)
	return dir, c.plainHostNames(ctx, dir)
}

func (c Converger) plainHostNames(ctx context.Context, tool string) error {
	out, err := c.Exec(ctx, Command{
		Path: filepath.Join(tool, "bin", "python3"),
		Args: []string{"-I", "-c", "import platform, socket\nprint(platform.node())\nprint(socket.getfqdn())"},
		Env:  baseEnvironment(c.Paths.Home),
	})
	if err != nil {
		return fmt.Errorf("converge: read host names: %w", err)
	}
	names := strings.Split(strings.TrimSuffix(string(out), "\n"), "\n")
	if len(names) != 2 || !plainName(names[0]) || !plainName(names[1]) {
		return ErrHostName
	}
	return nil
}

func plainName(name string) bool { return plainNamePattern.MatchString(name) }

func pullArguments(p Paths, commit protocol.SHA, apply bool) []string {
	args := []string{
		"--full", "-U", "file://" + p.Source, "-C", string(commit),
		"-d", p.Checkout, "-i", "localhost,",
	}
	if !apply {
		args = append(args, "--check")
	}
	return append(args, playbook)
}

func (c Converger) pull(ctx context.Context, tool string, r Request) (int, error) {
	if !filepath.IsAbs(c.Paths.Checkout) || filepath.Base(c.Paths.Checkout) != "checkout" {
		return 0, fmt.Errorf("%w: checkout path %q", ErrCheckout, c.Paths.Checkout)
	}
	if err := os.RemoveAll(c.Paths.Checkout); err != nil {
		return 0, fmt.Errorf("converge: remove checkout: %w", err)
	}
	out, err := c.Exec(ctx, Command{
		Path: filepath.Join(tool, "bin", "ansible-pull"),
		Args: pullArguments(c.Paths, r.Commit, r.Apply),
		Env:  append(baseEnvironment(c.Paths.Home), append(gitEnvironment(), "ANSIBLE_CONFIG="+c.Paths.Config)...),
	})
	if err != nil {
		return 0, fmt.Errorf("%w: %w", ErrPlaybook, err)
	}
	changed, err := parseRecap(out)
	if err != nil {
		return 0, fmt.Errorf("%w:\n%s", err, report(out))
	}
	return changed, nil
}

func baseEnvironment(home string) []string {
	return []string{"PATH=" + searchPath, "LANG=C.UTF-8", "HOME=" + home}
}

func gitEnvironment() []string {
	return []string{"GIT_CONFIG_NOSYSTEM=1", "GIT_CONFIG_GLOBAL=/dev/null"}
}

var recapLine = regexp.MustCompile(`^localhost +: ok=\d+ +changed=(\d+) +unreachable=(\d+) +failed=(\d+)( +[a-z]+=\d+)* *$`)

func parseRecap(out []byte) (int, error) {
	lines := strings.Split(string(out), "\n")
	start := -1
	for i, line := range lines {
		if !strings.HasPrefix(line, "PLAY RECAP ") {
			continue
		}
		if start >= 0 {
			return 0, ErrRecap
		}
		start = i + 1
	}
	if start < 0 {
		return 0, ErrRecap
	}
	var hosts []string
	for _, line := range lines[start:] {
		if strings.TrimSpace(line) == "" {
			break
		}
		hosts = append(hosts, line)
	}
	if len(hosts) != 1 {
		return 0, ErrRecap
	}
	match := recapLine.FindStringSubmatch(hosts[0])
	if match == nil || match[2] != "0" || match[3] != "0" {
		return 0, ErrRecap
	}
	changed, err := strconv.Atoi(match[1])
	if err != nil {
		return 0, ErrRecap
	}
	return changed, nil
}
