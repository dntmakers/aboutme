package converge

import (
	"context"
	"errors"
	"net"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"testing"

	"danny.vn/aboutme/deploy/vn/pull/internal/protocol"
)

type fixture struct {
	t         *testing.T
	c         Converger
	managed   protocol.Managed
	request   Request
	calls     []Command
	ids       map[string]string
	recap     string
	head      string
	names     string
	links     []net.Interface
	pullErr   error
	duringRun func()
}

const converged = "/etc/sysctl.d/90-aboutme.conf"

func newFixture(t *testing.T) *fixture {
	t.Helper()
	root := t.TempDir()
	lock := []byte("ansible-core==2.21.7\n")
	f := &fixture{
		t: t, ids: map[string]string{}, recap: unchangedRecap, head: string(testCommit),
		names: "aboutme-prod\naboutme-prod.example\n",
		links: []net.Interface{{Name: "lo", Flags: net.FlagLoopback}},
		managed: protocol.Managed{Schema: protocol.SchemaVersion, Files: []protocol.ManagedFile{
			{Source: "host/etc/sysctl.d/90-aboutme.conf", Path: converged, Owner: "root", Group: "root", Mode: "0644", Converge: true},
			{Source: "scripts/fence.sh", Path: "/usr/local/lib/aboutme/fence.sh", Owner: "root", Group: "root", Mode: "0755"},
		}},
	}
	f.c = Converger{
		Paths: Paths{
			Source: filepath.Join(root, "source.git"), Checkout: filepath.Join(root, "checkout"),
			Toolchains: filepath.Join(root, "ansible"), Config: filepath.Join(root, "ansible.cfg"),
			Home: root, Installed: filepath.Join(root, "installed"),
		},
		Exec:       f.run,
		Interfaces: func() ([]net.Interface, error) { return f.links, nil },
		Owner:      func(FileState) (string, string, error) { return "root", "root", nil },
	}
	hash := protocol.HashBytes(lock)
	dir := f.c.toolchain().Dir(hash)
	f.write(filepath.Join(dir, lockName), lock)
	f.write(filepath.Join(dir, completeName), nil)
	f.write(f.installed(converged), []byte(f.sources()["host/etc/sysctl.d/90-aboutme.conf"]))
	f.request = Request{Commit: testCommit, BundleHash: f.bundleHash(), ToolchainHash: hash}
	return f
}

func (f *fixture) sources() map[string]string {
	return map[string]string{
		"host/etc/sysctl.d/90-aboutme.conf": "vm.swappiness = 100\n",
		"scripts/fence.sh":                  "#!/bin/sh\n",
	}
}

func (f *fixture) installed(path string) string { return filepath.Join(f.c.Paths.Installed, path) }

func (f *fixture) write(path string, data []byte) {
	f.t.Helper()
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		f.t.Fatal(err)
	}
	if err := os.WriteFile(path, data, 0o644); err != nil {
		f.t.Fatal(err)
	}
}

func (f *fixture) bundleHash() protocol.Hash {
	f.t.Helper()
	bundle := protocol.Bundle{}
	for _, m := range f.managed.Files {
		bundle = append(bundle, protocol.BundleEntry{
			Group: m.Group, Mode: m.Mode, Owner: m.Owner, Path: m.Path,
			SHA256: protocol.HashBytes([]byte(f.sources()[m.Source])),
		})
	}
	hash, err := protocol.HashOf(bundle)
	if err != nil {
		f.t.Fatal(err)
	}
	return hash
}

func (f *fixture) run(_ context.Context, cmd Command) ([]byte, error) {
	f.calls = append(f.calls, cmd)
	switch base := filepath.Base(cmd.Path); {
	case base == "python3":
		return []byte(f.names), nil
	case base == "git" && slices.Contains(cmd.Args, "show"):
		return protocol.Encode(f.managed)
	case base == "git":
		return []byte(f.head + "\n"), nil
	case base == "systemctl":
		unit := cmd.Args[len(cmd.Args)-1]
		return []byte(f.ids[unit] + "\n"), nil
	case base == "ansible-pull":
		if _, err := os.Stat(f.c.Paths.Checkout); !errors.Is(err, os.ErrNotExist) {
			f.t.Errorf("checkout exists before ansible-pull: %v", err)
		}
		for source, content := range f.sources() {
			f.write(filepath.Join(f.c.Paths.Checkout, "deploy", "vn", source), []byte(content))
		}
		if f.duringRun != nil {
			f.duringRun()
		}
		return playOutput(f.recap), f.pullErr
	default:
		f.t.Errorf("unexpected command %s", cmd.Path)
		return nil, errors.New("unexpected")
	}
}

func (f *fixture) pulled() bool {
	return slices.ContainsFunc(f.calls, func(c Command) bool { return filepath.Base(c.Path) == "ansible-pull" })
}

func changedRecap(n int) string {
	return strings.Replace(unchangedRecap, "changed=0", "changed="+strconv.Itoa(n), 1)
}
