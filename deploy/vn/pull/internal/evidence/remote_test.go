package evidence

import (
	"context"
	"fmt"
	"log"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"danny.vn/aboutme/deploy/vn/pull/internal/protocol"
)

const (
	releaseTag  = protocol.Tag("v1.2.3")
	managedJSON = `{"files":[{"converge":true,"group":"root","mode":"0644","owner":"root","path":"/etc/example.conf","source":"host/etc/example.conf"},` +
		`{"converge":false,"group":"root","mode":"0755","owner":"root","path":"/usr/local/lib/example/tool.sh","source":"scripts/tool.sh"}],"schema":1}`
	policyJSON = `{"approval_workflow_id":403,"ci_workflow_id":401,"denied_commits":[],"environment_id":405,"floor":null,"maintainer_ids":[1001],"release_workflow_id":402,"repository_id":1318874703,"schema":1}`
	ownerSH    = "# shellcheck shell=bash disable=SC2034\nowner=dntmakers\nname=aboutme\n"
)

type keys struct{ enrolled, other string }

type remote struct {
	dir, url     string
	source, main protocol.SHA
	tagObject    protocol.SHA
	signers      []byte
	key          keys
}

func sourceFiles() map[string]string {
	return map[string]string{
		"deploy/vn/ansible/managed.json":         managedJSON,
		"deploy/vn/ansible/requirements.lock":    "example==1.0 --hash=sha256:00\n",
		"deploy/vn/host/etc/example.conf":        "example = 1\n",
		"deploy/vn/scripts/tool.sh":              "#!/bin/sh\ntrue\n",
		"deploy/vn/pull/control/policy.json":     policyJSON,
		"deploy/vn/pull/control/allowed_signers": "example\n",
		"deploy/vn/pull/control/versions.json":   `[{"source_hash":"sha256:` + strings.Repeat("1", 64) + `","version":4},{"source_hash":"sha256:` + strings.Repeat("2", 64) + `","version":7}]`,
		"apps/server/migrations/00001_init.sql":  "-- one\n",
		"apps/server/migrations/00012_next.sql":  "-- twelve\n",
		"apps/server/migrations/migrations.go":   "package migrations\n",
		"apps/server/migrations/schema-floor":    "v1.1.0\n",
		"packages/schema/released-versions.json": `{"$comment":"example","currentVersion":2,"acceptedVersions":[2,1]}`,
		"scripts/lib/repository.sh":              ownerSH,
	}
}

type change struct {
	files     map[string]string
	remove    []string
	links     map[string]string
	mainFiles map[string]string
	signWith  string
	unsigned  bool
	detached  bool
	light     bool
}

func tool(dir, name string, args ...string) (string, error) {
	cmd := exec.CommandContext(context.Background(), name, args...)
	cmd.Dir = dir
	cmd.Env = []string{
		"PATH=" + os.Getenv("PATH"), "HOME=" + dir, "GIT_CONFIG_NOSYSTEM=1", "GIT_CONFIG_GLOBAL=/dev/null",
		"GIT_AUTHOR_NAME=Example", "GIT_AUTHOR_EMAIL=example@example.invalid", "GIT_AUTHOR_DATE=1766000000 +0000",
		"GIT_COMMITTER_NAME=Example", "GIT_COMMITTER_EMAIL=example@example.invalid", "GIT_COMMITTER_DATE=1766000000 +0000",
	}
	out, err := cmd.CombinedOutput()
	if err != nil {
		return "", fmt.Errorf("%s %v: %w: %s", name, args, err, out)
	}
	return strings.TrimSpace(string(out)), nil
}

func newKeys(dir string) (keys, []byte, error) {
	k := keys{enrolled: filepath.Join(dir, "enrolled"), other: filepath.Join(dir, "other")}
	for _, path := range []string{k.enrolled, k.other} {
		if _, err := tool(dir, "ssh-keygen", "-q", "-t", "ed25519", "-N", "", "-C", "", "-f", path); err != nil {
			return k, nil, err
		}
	}
	public, err := os.ReadFile(k.enrolled + ".pub")
	if err != nil {
		return k, nil, err
	}
	return k, []byte(`owner namespaces="git" ` + strings.TrimSpace(string(public)) + "\n"), nil
}

func buildRemote(dir string, k keys, signers []byte, c change) (remote, error) {
	r := remote{dir: dir, url: "file://" + dir, signers: signers, key: k}
	files := sourceFiles()
	for name, content := range c.files {
		files[name] = content
	}
	for _, name := range c.remove {
		delete(files, name)
	}
	put := func(files map[string]string) error {
		for name, content := range files {
			path := filepath.Join(dir, name)
			if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
				return err
			}
			mode := os.FileMode(0o644)
			if strings.HasSuffix(name, "tool.sh") {
				mode = 0o755
			}
			if err := os.WriteFile(path, []byte(content), mode); err != nil {
				return err
			}
		}
		return nil
	}
	if err := put(files); err != nil {
		return r, err
	}
	for name, target := range c.links {
		path := filepath.Join(dir, name)
		if err := os.Remove(path); err != nil && !os.IsNotExist(err) {
			return r, err
		}
		if err := os.Symlink(target, path); err != nil {
			return r, err
		}
	}
	key := c.signWith
	if key == "" {
		key = k.enrolled
	}
	sign := []string{"-c", "gpg.format=ssh", "-c", "user.signingkey=" + key + ".pub"}
	commit := append(append([]string{}, sign...), "commit", "--quiet", "--allow-empty", "-m", "main")
	if !c.unsigned {
		commit = append(commit, "-S")
	}
	tag := []string{"tag", "-a", "-m", "release", string(releaseTag)}
	if c.light {
		tag = []string{"tag", string(releaseTag)}
	}
	steps := [][]string{
		{"init", "--quiet", "--initial-branch=main"},
		{"add", "--all"},
		{"commit", "--quiet", "-m", "release source"},
		tag,
	}
	if c.detached {
		steps = append(steps, []string{"checkout", "--quiet", "--orphan", "rewritten"}, []string{"branch", "-D", "main"}, []string{"branch", "-m", "main"})
	}
	for _, args := range steps {
		if _, err := tool(dir, "git", args...); err != nil {
			return r, err
		}
	}
	if err := put(c.mainFiles); err != nil {
		return r, err
	}
	for _, args := range [][]string{{"add", "--all"}, commit} {
		if _, err := tool(dir, "git", args...); err != nil {
			return r, err
		}
	}
	for into, name := range map[*protocol.SHA]string{&r.source: string(releaseTag) + "^{commit}", &r.tagObject: string(releaseTag), &r.main: "main"} {
		sha, err := tool(dir, "git", "rev-parse", name)
		if err != nil {
			return r, err
		}
		*into = protocol.SHA(sha)
	}
	return r, nil
}

var shared remote

func TestMain(m *testing.M) {
	dir, err := os.MkdirTemp("", "evidence")
	if err != nil {
		log.Fatal(err)
	}
	k, signers, err := newKeys(dir)
	if err == nil {
		repo := filepath.Join(dir, "repository")
		if err = os.Mkdir(repo, 0o755); err == nil {
			shared, err = buildRemote(repo, k, signers, change{})
		}
	}
	if err != nil {
		log.Fatal(err)
	}
	code := m.Run()
	if err := os.RemoveAll(dir); err != nil {
		log.Fatal(err)
	}
	os.Exit(code)
}

func newRemote(t *testing.T, c change) remote {
	t.Helper()
	r, err := buildRemote(t.TempDir(), shared.key, shared.signers, c)
	if err != nil {
		t.Fatal(err)
	}
	return r
}
