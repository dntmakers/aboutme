package converge

import (
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"danny.vn/aboutme/deploy/vn/pull/internal/protocol"
)

const vnRoot = "../../.."

func TestManifest_IsCanonicalAndMarksTheFiveStaticFiles(t *testing.T) {
	raw, err := os.ReadFile(filepath.Join(vnRoot, "ansible", "managed.json"))
	if err != nil {
		t.Fatal(err)
	}
	managed, err := protocol.Decode[protocol.Managed](raw)
	if err != nil {
		t.Fatal(err)
	}
	var converged []string
	for _, f := range managed.Files {
		info, err := os.Stat(filepath.Join(vnRoot, filepath.FromSlash(f.Source)))
		if err != nil || !info.Mode().IsRegular() {
			t.Errorf("%s: source is not a regular file: %v", f.Source, err)
		}
		if f.Converge {
			converged = append(converged, f.Path)
		}
	}
	want := []string{
		"/etc/apt/apt.conf.d/52aboutme-unattended-upgrades",
		"/etc/sysctl.d/90-aboutme.conf",
		"/etc/systemd/journald.conf.d/90-aboutme.conf",
		"/etc/systemd/zram-generator.conf",
		"/etc/tmpfiles.d/aboutme.conf",
	}
	if !slices.Equal(converged, want) {
		t.Errorf("converged = %q, want %q", converged, want)
	}
}

func TestConfig_LeavesNoSettingEmpty(t *testing.T) {
	raw, err := os.ReadFile(filepath.Join(vnRoot, "ansible", "ansible.cfg"))
	if err != nil {
		t.Fatal(err)
	}
	for _, line := range strings.Split(strings.TrimSpace(string(raw)), "\n") {
		if line == "" || strings.HasPrefix(line, "[") {
			continue
		}
		if _, value, ok := strings.Cut(line, "="); !ok || strings.TrimSpace(value) == "" {
			t.Errorf("%q has no value; Ansible loads an empty list entry as a plugin name", line)
		}
	}
}

func TestLock_PinsEveryRequirementByHash(t *testing.T) {
	for _, name := range []string{"requirements.lock", "requirements-lint.lock"} {
		raw, err := os.ReadFile(filepath.Join(vnRoot, "ansible", name))
		if err != nil {
			t.Fatal(err)
		}
		entries := strings.Split(strings.TrimSpace(strings.ReplaceAll(string(raw), " \\\n", " ")), "\n")
		core := false
		for _, entry := range entries {
			fields := strings.Fields(entry)
			if len(fields) < 2 || !strings.Contains(fields[0], "==") || !strings.HasPrefix(fields[1], "--hash=sha256:") {
				t.Errorf("%s: unpinned entry %q", name, entry)
				continue
			}
			core = core || fields[0] == "ansible-core==2.21.7"
		}
		if !core {
			t.Errorf("%s: ansible-core 2.21.7 is missing", name)
		}
	}
}
