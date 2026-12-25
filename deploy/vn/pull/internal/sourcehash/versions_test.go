package sourcehash

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"danny.vn/aboutme/deploy/vn/pull/internal/protocol"
)

func list(t *testing.T, entries ...protocol.ControlVersion) []byte {
	t.Helper()
	raw, err := protocol.Encode(append(protocol.ControlVersions{}, entries...))
	if err != nil {
		t.Fatal(err)
	}
	return raw
}

type tree struct {
	t    *testing.T
	root string
}

func repo(t *testing.T) tree {
	t.Helper()
	offline(t)
	r := tree{t: t, root: fixture(t)}
	r.git("init", "-q", "-b", "main")
	r.git("config", "user.email", "test@example.invalid")
	r.git("config", "user.name", "control version test")
	r.git("config", "commit.gpgsign", "false")
	r.git("config", "tag.gpgsign", "false")
	return r
}

func (r tree) git(args ...string) string {
	r.t.Helper()
	cmd := exec.CommandContext(r.t.Context(), "git", append([]string{"-C", r.root}, args...)...) //nolint:gosec // test arguments
	out, err := cmd.CombinedOutput()
	if err != nil {
		r.t.Fatalf("git %v: %v: %s", args, err, out)
	}
	return strings.TrimSpace(string(out))
}

func (r tree) commit() string {
	r.t.Helper()
	r.git("add", "-A")
	r.git("commit", "-qm", "test: change", "--allow-empty")
	return r.git("rev-parse", "HEAD")
}

func (r tree) source(text string) protocol.Hash {
	r.t.Helper()
	write(r.t, r.root, library+"data.txt", text)
	return hashOf(r.t, r.root)
}

func (r tree) list(entries ...protocol.ControlVersion) {
	r.t.Helper()
	write(r.t, r.root, versions, string(list(r.t, entries...)))
}

func (r tree) accepts(base string) {
	r.t.Helper()
	if _, err := Check(r.t.Context(), r.root, base); err != nil {
		r.t.Fatalf("Check(%s): %v", base, err)
	}
}

func (r tree) refuses(base string) {
	r.t.Helper()
	if _, err := Check(r.t.Context(), r.root, base); err == nil || !strings.Contains(err.Error(), "changes or removes") {
		r.t.Fatalf("Check(%s) = %v, want a refused rewrite", base, err)
	}
}

func entry(version protocol.ID, hash protocol.Hash) protocol.ControlVersion {
	return protocol.ControlVersion{Version: version, SourceHash: hash}
}

func TestCheck_PushOnMainKeepsRefusingARewrite(t *testing.T) {
	for _, released := range []bool{false, true} {
		t.Run(fmt.Sprintf("released %t", released), func(t *testing.T) {
			r := repo(t)
			first := entry(1, r.source("one"))
			r.list(first)
			listed := r.commit()
			if released {
				r.git("tag", "v0.1.0")
			}
			rewritten := entry(1, r.source("two"))
			r.list(rewritten)
			bad := r.commit()
			r.refuses(listed)
			later := r.commit()
			r.refuses(bad)
			r.refuses("HEAD")
			r.list(first, entry(2, rewritten.SourceHash))
			r.accepts(later)
			r.commit()
			r.accepts("HEAD")
		})
	}
}

func TestCheck_ScheduledRunJudgesTheHeadCommitByItsHistory(t *testing.T) {
	r := repo(t)
	first := entry(1, r.source("one"))
	r.list(first)
	r.commit()
	r.accepts("HEAD")
	r.list(entry(1, r.source("two")))
	r.commit()
	r.refuses("HEAD")
}

func TestCheck_ABadEntryIsRepairedOnlyByAppending(t *testing.T) {
	r := repo(t)
	first := entry(1, r.source("one"))
	r.list(first)
	r.commit()
	wrong := entry(2, protocol.HashBytes([]byte("wrong")))
	r.source("two")
	r.list(first, wrong)
	r.commit()
	right := r.source("three")
	r.list(first, wrong)
	fixed := r.commit()
	r.list(first, entry(2, right))
	r.refuses(fixed)
	r.list(first, wrong, entry(3, right))
	r.accepts(fixed)
	write(t, r.root, versions, "[] ")
	unreadable := r.commit()
	r.list(first, entry(2, right))
	r.refuses(unreadable)
	r.list(first, wrong, entry(3, right))
	r.accepts(unreadable)
}

func TestCheck_PullRequestAndDispatchCompareWithMain(t *testing.T) {
	r := repo(t)
	first := entry(1, r.source("one"))
	r.list(first)
	fork := r.commit()
	r.git("switch", "-q", "-c", "work")
	r.list(first, entry(2, r.source("two")))
	r.commit()
	r.list(first, entry(2, r.source("three")))
	r.commit()
	r.git("switch", "-q", "main")
	write(t, r.root, "note", "moved")
	main := r.commit()
	r.git("switch", "-q", "work")
	r.accepts(fork)
	r.accepts(main)
	r.list(entry(1, r.source("four")))
	r.commit()
	r.refuses(fork)
	r.refuses(main)
}

func TestCheck_ComparesWithTheNewestReleaseThatHoldsTheList(t *testing.T) {
	r := repo(t)
	r.git("tag", "-f", "v0.11.0", r.commit())
	r.git("rm", "-q", "--cached", versions)
	r.git("commit", "-qm", "test: a release without the list")
	r.git("tag", "-f", "v0.11.0")
	old := entry(1, r.source("one"))
	r.list(old)
	r.commit()
	r.git("tag", "v0.9.0")
	r.git("branch", "side")
	newer := entry(2, r.source("two"))
	r.list(old, newer)
	r.commit()
	r.git("tag", "v0.10.0")
	r.git("switch", "-q", "side")
	base := r.commit()
	r.refuses(base)
}

func TestCheck_RefusesBadInput(t *testing.T) {
	r := repo(t)
	hash := r.source("one")
	r.list(entry(1, hash))
	base := r.commit()
	for name, content := range map[string]string{
		"noncanonical": "[]\n",
		"descending":   `[{"source_hash":"` + string(hash) + `","version":2},{"source_hash":"` + string(hash) + `","version":1}]`,
	} {
		write(t, r.root, versions, content)
		if _, err := Check(t.Context(), r.root, base); err == nil {
			t.Errorf("accepted a %s list", name)
		}
	}
	r.list(entry(1, hash))
	if _, err := Check(t.Context(), r.root, "no-such-commit"); err == nil {
		t.Error("accepted a base that is not a commit")
	}
	r.source("two")
	if _, err := Check(t.Context(), r.root, base); err == nil {
		t.Error("accepted changed source without an entry")
	}
}

func TestCheck_RequiresAnEntryOnceTheInstallerShips(t *testing.T) {
	r := repo(t)
	r.list()
	base := r.commit()
	r.accepts(base)
	write(t, r.root, "deploy/vn/pull/install-control.sh", "true\n")
	if _, err := Check(t.Context(), r.root, base); err == nil {
		t.Error("Check() accepted an empty list beside the installer")
	}
}

func TestRepository_LastEntryMatchesTheSource(t *testing.T) {
	root, err := filepath.Abs("../../../../..")
	if err != nil {
		t.Fatal(err)
	}
	head, err := os.ReadFile(filepath.Join(root, filepath.FromSlash(versions)))
	if err != nil {
		t.Fatal(err)
	}
	entries, err := protocol.Decode[protocol.ControlVersions](head)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := matches(t.Context(), root, entries); err != nil {
		t.Error(err)
	}
}
