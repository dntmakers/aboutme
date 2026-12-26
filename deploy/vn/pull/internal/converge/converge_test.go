package converge

import (
	"errors"
	"net"
	"os"
	"path/filepath"
	"slices"
	"testing"
	"time"

	"danny.vn/aboutme/deploy/vn/pull/internal/protocol"
)

func TestRun_ProvesAnUnchangedCheck(t *testing.T) {
	f := newFixture(t)
	f.write(filepath.Join(f.c.Paths.Checkout, "stale"), nil)
	for range 2 {
		report, err := f.c.Run(t.Context(), f.request)
		if err != nil || report.Changed != 0 {
			t.Fatalf("Run = %+v, %v", report, err)
		}
	}
	i := slices.IndexFunc(f.calls, func(c Command) bool { return filepath.Base(c.Path) == "ansible-pull" })
	pull := f.calls[i]
	if want := filepath.Join(f.c.toolchain().Dir(f.request.ToolchainHash), "bin", "ansible-pull"); pull.Path != want {
		t.Errorf("path = %s, want %s", pull.Path, want)
	}
	if !slices.Contains(pull.Args, "--check") {
		t.Errorf("arguments = %q", pull.Args)
	}
	for _, want := range []string{
		"ANSIBLE_CONFIG=" + f.c.Paths.Config, "GIT_CONFIG_GLOBAL=/dev/null", "GIT_CONFIG_NOSYSTEM=1",
		"HOME=" + f.c.Paths.Home, "LANG=C.UTF-8", "PATH=" + searchPath,
	} {
		if !slices.Contains(pull.Env, want) {
			t.Errorf("environment lacks %s: %q", want, pull.Env)
		}
	}
	if len(pull.Env) != 6 {
		t.Errorf("environment = %q", pull.Env)
	}
}

func TestRun_RefusesBeforeAnsibleStarts(t *testing.T) {
	for _, tc := range []struct {
		name     string
		sabotage func(*fixture)
		want     error
	}{
		{"another interface", func(f *fixture) { f.links = append(f.links, net.Interface{Name: "eth0"}) }, ErrNetwork},
		{"short commit", func(f *fixture) { f.request.Commit = "0123abc" }, protocol.ErrInvalid},
		{"uppercase commit", func(f *fixture) { f.request.Commit = "0123456789ABCDEF0123456789abcdef01234567" }, protocol.ErrInvalid},
		{"host name", func(f *fixture) { f.names = "a\"; b\nhost\n" }, ErrHostName},
		{"full name", func(f *fixture) { f.names = "host\n-x\n" }, ErrHostName},
		{"one name", func(f *fixture) { f.names = "host\n" }, ErrHostName},
		{"no complete mark", func(f *fixture) {
			dir := f.c.toolchain().Dir(f.request.ToolchainHash)
			if err := os.Remove(filepath.Join(dir, completeName)); err != nil {
				f.t.Fatal(err)
			}
		}, ErrToolchain},
		{"other toolchain", func(f *fixture) { f.request.ToolchainHash = protocol.HashBytes([]byte("x")) }, ErrToolchain},
		{"edited lock", func(f *fixture) {
			f.write(filepath.Join(f.c.toolchain().Dir(f.request.ToolchainHash), lockName), []byte("x"))
		}, ErrToolchain},
	} {
		t.Run(tc.name, func(t *testing.T) {
			f := newFixture(t)
			tc.sabotage(f)
			if _, err := f.c.Run(t.Context(), f.request); !errors.Is(err, tc.want) {
				t.Errorf("error = %v, want %v", err, tc.want)
			}
			if f.pulled() {
				t.Error("ansible-pull ran")
			}
		})
	}
}

func TestRun_Fails(t *testing.T) {
	rewrite := func(f *fixture) {
		f.write(f.installed(converged)+".new", []byte(f.sources()["host/etc/sysctl.d/90-aboutme.conf"]))
		if err := os.Rename(f.installed(converged)+".new", f.installed(converged)); err != nil {
			f.t.Fatal(err)
		}
	}
	for _, tc := range []struct {
		name   string
		during func(*fixture)
		setup  func(*fixture)
		want   error
	}{
		{"playbook error", nil, func(f *fixture) { f.pullErr = errors.New("exit status 2") }, ErrPlaybook},
		{"bad recap", nil, func(f *fixture) { f.recap = "nothing" }, ErrRecap},
		{"predicted change", nil, func(f *fixture) { f.recap = changedRecap(1) }, ErrDrift},
		{"other commit", nil, func(f *fixture) { f.head = "ffffffffffffffffffffffffffffffffffffffff" }, ErrCheckout},
		{"other bundle", nil, func(f *fixture) { f.request.BundleHash = protocol.HashBytes(nil) }, ErrCheckout},
		{"content", func(f *fixture) { f.write(f.installed(converged), []byte("x\n")) }, nil, ErrHostChanged},
		{"mode", func(f *fixture) {
			if err := os.Chmod(f.installed(converged), 0o600); err != nil {
				f.t.Fatal(err)
			}
		}, nil, ErrHostChanged},
		{"inode", rewrite, nil, ErrHostChanged},
		{"modification time", func(f *fixture) {
			at := time.Date(2020, 1, 1, 0, 0, 0, 0, time.UTC)
			if err := os.Chtimes(f.installed(converged), at, at); err != nil {
				f.t.Fatal(err)
			}
		}, nil, ErrHostChanged},
		{"removed", func(f *fixture) {
			if err := os.Remove(f.installed(converged)); err != nil {
				f.t.Fatal(err)
			}
		}, nil, ErrHostChanged},
		{"PostgreSQL restarted", func(f *fixture) { f.ids["postgresql@18-main.service"] = "b" }, nil, ErrRestarted},
		{"CrowdSec restarted", func(f *fixture) { f.ids["crowdsec.service"] = "b" }, nil, ErrRestarted},
		{"journald restarted", func(f *fixture) { f.ids["systemd-journald.service"] = "b" }, nil, ErrRestarted},
		{"maintenance restarted", func(f *fixture) { f.ids["aboutme-maintenance.service"] = "b" }, nil, ErrRestarted},
	} {
		t.Run(tc.name, func(t *testing.T) {
			f := newFixture(t)
			if tc.setup != nil {
				tc.setup(f)
			}
			if tc.during != nil {
				f.duringRun = func() { tc.during(f) }
			}
			if _, err := f.c.Run(t.Context(), f.request); !errors.Is(err, tc.want) {
				t.Errorf("error = %v, want %v", err, tc.want)
			}
		})
	}
}

func TestRun_AppliesAndVerifiesTheFiles(t *testing.T) {
	f := newFixture(t)
	f.request.Apply = true
	f.recap = changedRecap(1)
	f.write(f.installed(converged), []byte("drifted\n"))
	f.duringRun = func() {
		f.write(f.installed(converged), []byte(f.sources()["host/etc/sysctl.d/90-aboutme.conf"]))
	}
	report, err := f.c.Run(t.Context(), f.request)
	if err != nil || report.Changed != 1 {
		t.Fatalf("Run = %+v, %v", report, err)
	}
	for _, c := range f.calls {
		if slices.Contains(c.Args, "--check") {
			t.Errorf("apply used check mode: %q", c.Args)
		}
	}
	f.duringRun = func() { f.write(f.installed(converged), []byte("still wrong\n")) }
	if _, err = f.c.Run(t.Context(), f.request); !errors.Is(err, ErrHostChanged) {
		t.Errorf("error = %v, want ErrHostChanged", err)
	}
}
