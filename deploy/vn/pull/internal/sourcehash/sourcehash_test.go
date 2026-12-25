package sourcehash

import (
	"archive/zip"
	"bytes"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"danny.vn/aboutme/deploy/vn/pull/internal/protocol"
)

func write(t *testing.T, root, name, content string) {
	t.Helper()
	path := filepath.Join(root, filepath.FromSlash(name))
	if err := os.MkdirAll(filepath.Dir(path), 0o750); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte(content), 0o600); err != nil {
		t.Fatal(err)
	}
}

func publish(t *testing.T, proxy, module, version string) {
	t.Helper()
	gomod := "module " + module + "\n\ngo 1.27\n"
	var archive bytes.Buffer
	z := zip.NewWriter(&archive)
	name := module[strings.LastIndex(module, "/")+1:]
	for file, content := range map[string]string{"go.mod": gomod, name + ".go": "package " + name + "\n\nconst V = 1\n"} {
		w, err := z.Create(module + "@" + version + "/" + file)
		if err != nil {
			t.Fatal(err)
		}
		if _, err := w.Write([]byte(content)); err != nil {
			t.Fatal(err)
		}
	}
	if err := z.Close(); err != nil {
		t.Fatal(err)
	}
	dir := module + "/@v/" + version
	write(t, proxy, dir+".info", `{"Version":"`+version+`"}`)
	write(t, proxy, dir+".mod", gomod)
	write(t, proxy, dir+".zip", archive.String())
}

func offline(t *testing.T) {
	t.Helper()
	proxy := t.TempDir()
	for _, version := range []string{"v1.0.0", "v1.1.0"} {
		publish(t, proxy, "example.test/used", version)
		publish(t, proxy, "example.test/unused", version)
	}
	t.Setenv("GOPROXY", "file://"+filepath.ToSlash(proxy))
	t.Setenv("GOMODCACHE", t.TempDir())
	t.Setenv("GOSUMDB", "off")
	t.Setenv("GOFLAGS", "-modcacherw")
	t.Setenv("GOTOOLCHAIN", "local")
	t.Setenv("GOWORK", "off")
}

func require(t *testing.T, root, used, unused string) {
	t.Helper()
	write(t, root, "go.mod", "module example.test/root\n\ngo 1.27\n\nrequire (\n\texample.test/unused "+unused+"\n\texample.test/used "+used+"\n)\n")
	cmd := exec.CommandContext(t.Context(), "go", "mod", "tidy")
	cmd.Dir = root
	if out, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("go mod tidy: %v: %s", err, out)
	}
}

func module(t *testing.T, root, directives string) {
	t.Helper()
	write(t, root, "go.mod", "module example.test/root\n\n"+directives+"\nrequire (\n\texample.test/unused v1.1.0\n\texample.test/used v1.1.0\n)\n")
}

const (
	command  = "deploy/vn/pull/cmd/aboutme-deploy/main.go"
	library  = "deploy/vn/pull/internal/lib/"
	versions = "deploy/vn/pull/control/versions.json"
)

func fixture(t *testing.T) string {
	t.Helper()
	root := t.TempDir()
	write(t, root, command, "package main\n\nimport (\n\t_ \"example.test/root/deploy/vn/pull/control\"\n\t_ \"example.test/root/deploy/vn/pull/internal/lib\"\n)\n\nfunc main() {}\n")
	write(t, root, library+"lib.go", "package lib\n\nimport (\n\t_ \"embed\"\n\n\t\"example.test/used\"\n)\n\n//go:embed data.txt\nvar Data string\n\nconst V = used.V\n")
	write(t, root, library+"data.txt", "one")
	write(t, root, library+"lib_amd64.s", "")
	write(t, root, "deploy/vn/pull/control/control.go", "package control\n\nimport _ \"embed\"\n\n//go:embed versions.json\nvar Versions string\n")
	write(t, root, versions, "[]")
	write(t, root, "deploy/observer/o.go", "package observer\n\nimport \"example.test/unused\"\n\nconst V = unused.V\n")
	require(t, root, "v1.0.0", "v1.0.0")
	return root
}

func hashOf(t *testing.T, root string) protocol.Hash {
	t.Helper()
	got, err := Hash(t.Context(), root)
	if err != nil {
		t.Fatal(err)
	}
	if err := got.Validate(); err != nil {
		t.Fatalf("Hash() = %q: %v", got, err)
	}
	return got
}

func TestHash_IgnoresTheCheckoutPath(t *testing.T) {
	offline(t)
	if a, b := hashOf(t, fixture(t)), hashOf(t, fixture(t)); a != b {
		t.Errorf("hashes differ between checkouts: %s and %s", a, b)
	}
}

func TestHash_FollowsOnlyWhatIsBuiltAndShipped(t *testing.T) {
	offline(t)
	root := fixture(t)
	last := hashOf(t, root)
	for _, step := range []struct {
		name    string
		changes bool
		apply   func()
	}{
		{"unused module version", false, func() { require(t, root, "v1.0.0", "v1.1.0") }},
		{"unrelated package", false, func() { write(t, root, "deploy/observer/more.go", "package observer\n") }},
		{"test file", false, func() { write(t, root, library+"lib_test.go", "package lib\n") }},
		{"version list", false, func() { write(t, root, versions, "[ ]") }},
		{"go file", true, func() { write(t, root, library+"other.go", "package lib\n") }},
		{"embedded file", true, func() { write(t, root, library+"data.txt", "two") }},
		{"assembly file", true, func() { write(t, root, library+"lib_amd64.s", "\n") }},
		{"used module version", true, func() { require(t, root, "v1.1.0", "v1.1.0") }},
		{"installer", true, func() { write(t, root, "deploy/vn/pull/install-control.sh", "true\n") }},
		{"unit", true, func() { write(t, root, "deploy/vn/pull/units/a.service", "[Unit]\n") }},
		{"changed unit", true, func() { write(t, root, "deploy/vn/pull/units/a.service", "[Service]\n") }},
		{"ansible configuration", true, func() { write(t, root, "deploy/vn/ansible/ansible.cfg", "[defaults]\n") }},
		{"second command", true, func() {
			write(t, root, "deploy/vn/pull/cmd/aboutme-deploy-check/main.go", "package main\n\nfunc main() {}\n")
		}},
		{"language version", true, func() { module(t, root, "go 1.27.1\n") }},
		{"default debug settings", true, func() { module(t, root, "go 1.27.1\n\ngodebug default=go1.26\n") }},
		{"default profile", true, func() { write(t, root, "deploy/vn/pull/cmd/aboutme-deploy/default.pgo", "one") }},
		{"changed profile", true, func() { write(t, root, "deploy/vn/pull/cmd/aboutme-deploy/default.pgo", "two") }},
	} {
		t.Run(step.name, func(t *testing.T) {
			step.apply()
			got := hashOf(t, root)
			if (got != last) != step.changes {
				t.Errorf("hash changed = %t, want %t", got != last, step.changes)
			}
			last = got
		})
	}
}

func TestHash_RequiresTheHostCommand(t *testing.T) {
	offline(t)
	root := fixture(t)
	if err := os.Remove(filepath.Join(root, filepath.FromSlash(command))); err != nil {
		t.Fatal(err)
	}
	if _, err := Hash(t.Context(), root); err == nil {
		t.Error("Hash() accepted a tree without the host command")
	}
}
