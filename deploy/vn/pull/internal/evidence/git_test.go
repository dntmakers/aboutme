package evidence

import (
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"danny.vn/aboutme/deploy/vn/pull/internal/admission"
	"danny.vn/aboutme/deploy/vn/pull/internal/protocol"
)

func TestForRequest_RefusesTheCoordinatorSignature(t *testing.T) {
	t.Parallel()
	for _, tc := range []struct {
		name   string
		change change
		reason string
	}{
		{"unsigned", change{unsigned: true}, "no signature"},
		{"key that is not enrolled", change{signWith: shared.key.other}, "the signing key is not enrolled"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			w := newWorld(t, newRemote(t, tc.change))
			w.refuses(admission.ErrRefused, tc.reason)
		})
	}
	t.Run("changed after signing", func(t *testing.T) {
		r := newRemote(t, change{})
		raw, err := tool(r.dir, "git", "cat-file", "commit", "main")
		if err != nil {
			t.Fatal(err)
		}
		path := filepath.Join(t.TempDir(), "commit")
		if err = os.WriteFile(path, []byte(strings.Replace(raw, "\n\nmain", "\n\nother", 1)+"\n"), 0o600); err != nil {
			t.Fatal(err)
		}
		forged, err := tool(r.dir, "git", "hash-object", "-t", "commit", "-w", path)
		if err != nil {
			t.Fatal(err)
		}
		if _, err := tool(r.dir, "git", "update-ref", "refs/heads/main", forged); err != nil {
			t.Fatal(err)
		}
		r.main = protocol.SHA(forged)
		newWorld(t, r).refuses(admission.ErrRefused, "the signature is wrong")
	})
	t.Run("signers file is damaged", func(t *testing.T) {
		w := newWorld(t, shared)
		w.remote.signers = []byte("owner ssh-ed25519 AAAA\n")
		w.open()
		w.refuses(admission.ErrRefused, "allowed signers are malformed")
	})
}

func TestSignature_AgreesWithGit(t *testing.T) {
	t.Parallel()
	file := filepath.Join(t.TempDir(), "signers")
	if err := os.WriteFile(file, shared.signers, 0o600); err != nil {
		t.Fatal(err)
	}
	for name, tc := range map[string]struct {
		change change
		good   bool
	}{
		"enrolled":     {change{}, true},
		"not enrolled": {change{signWith: shared.key.other}, false},
		"unsigned":     {change{unsigned: true}, false},
	} {
		t.Run(name, func(t *testing.T) {
			r := newRemote(t, tc.change)
			_, gitErr := tool(r.dir, "git", "-c", "gpg.ssh.allowedSignersFile="+file, "verify-commit", "main")
			ours := repository{program: "git", dir: filepath.Join(r.dir, ".git"), remote: r.url}.signedBy(t.Context(), r.main, shared.signers)
			if (gitErr == nil) != tc.good || (ours == nil) != tc.good {
				t.Errorf("git says %v, the verifier says %v, want good = %t", gitErr, ours, tc.good)
			}
		})
	}
}

func TestSplitSignature_RefusesUnusualHeaders(t *testing.T) {
	t.Parallel()
	signature := "gpgsig " + armorBegin + "\n AAAA\n " + armorEnd + "\n"
	for name, commit := range map[string]string{
		"two signatures":    "tree 1\n" + signature + signature + "\nmessage\n",
		"SHA-256 signature": "tree 1\n" + signature + "gpgsig-sha256 x\n\nmessage\n",
		"no message":        "tree 1\n" + signature,
		"none":              "tree 1\n\nmessage\n\n" + signature,
	} {
		if _, _, err := splitSignature([]byte(commit)); err == nil {
			t.Errorf("%s: accepted", name)
		}
	}
	payload, armored, err := splitSignature([]byte("tree 1\nmergetag object 2\n type commit\n" + signature + "encoding x\n\nmessage\n\ngpgsig y\n"))
	if err != nil || string(payload) != "tree 1\nmergetag object 2\n type commit\nencoding x\n\nmessage\n\ngpgsig y\n" || armored != armorBegin+"\nAAAA\n"+armorEnd {
		t.Errorf("payload %q, signature %q, %v", payload, armored, err)
	}
	for _, armored := range []string{"-----BEGIN PGP SIGNATURE-----\nAAAA\n-----END PGP SIGNATURE-----", armorBegin + "\nU1NIU0lH\n" + armorEnd, armorBegin + "\n!\n" + armorEnd} {
		if verifySignature(nil, nil, armored) == nil {
			t.Errorf("accepted %q", armored)
		}
	}
}

func TestVerifySignature_RefusesAnotherNamespace(t *testing.T) {
	t.Parallel()
	dir := t.TempDir()
	file := filepath.Join(dir, "message")
	if err := os.WriteFile(file, []byte("message"), 0o600); err != nil {
		t.Fatal(err)
	}
	keys, err := enrolledKeys(shared.signers)
	if err != nil {
		t.Fatal(err)
	}
	for namespace, good := range map[string]bool{"git": true, "file": false} {
		if _, err := tool(dir, "ssh-keygen", "-q", "-Y", "sign", "-f", shared.key.enrolled, "-n", namespace, file); err != nil {
			t.Fatal(err)
		}
		armored, err := os.ReadFile(file + ".sig")
		if err != nil {
			t.Fatal(err)
		}
		if err := os.Remove(file + ".sig"); err != nil {
			t.Fatal(err)
		}
		if err := verifySignature(keys, []byte("message"), string(armored)); (err == nil) != good {
			t.Errorf("%s: %v", namespace, err)
		}
		if err := verifySignature(keys, []byte("massage"), string(armored)); err == nil {
			t.Errorf("%s: another message was accepted", namespace)
		}
	}
}

func TestEnrolledKeys_RefusesOtherForms(t *testing.T) {
	t.Parallel()
	line := string(shared.signers)
	for name, file := range map[string]string{
		"empty": "", "no namespace": strings.Replace(line, `namespaces="git" `, "", 1), "another namespace": strings.Replace(line, `"git"`, `"file"`, 1),
		"certificate authority": strings.Replace(line, "namespaces", "cert-authority namespaces", 1), "comment": "# note\n" + line,
		"another type": strings.Replace(line, "ssh-ed25519", "ssh-rsa", 1), "extra field": strings.Replace(line, "\n", " x\n", 1), "blank line": line + "\n",
	} {
		if _, err := enrolledKeys([]byte(file)); err == nil {
			t.Errorf("%s: accepted", name)
		}
	}
	if keys, err := enrolledKeys([]byte(line + line)); err != nil || len(keys) != 2 {
		t.Errorf("two signers: %d, %v", len(keys), err)
	}
}

func TestForRequest_RefusesTheSource(t *testing.T) {
	t.Parallel()
	document := "packages/schema/released-versions.json"
	put := func(name, content string) change { return change{files: map[string]string{name: content}} }
	for _, tc := range []struct {
		name   string
		change change
		alter  func(*world)
		reason string
	}{
		{"submodules on main", change{mainFiles: map[string]string{".gitmodules": "[submodule \"x\"]\n\tpath = x\n\turl = https://example.invalid/x\n"}}, nil, "has .gitmodules"},
		{"source is not on main", change{detached: true}, nil, "not on main"},
		{"coordinator is not main", change{}, func(w *world) { w.request.Coordinator.Commit = w.remote.source }, "not the current main"},
		{"denied source", change{}, func(w *world) { w.policy.DeniedCommits = []protocol.SHA{w.remote.source}; w.open() }, "denies the release source"},
		{"another tag object", change{}, func(w *world) { w.request.Release.TagObject = w.remote.source }, "differs from the verified release"},
		{"another source", change{}, func(w *world) { w.request.Release.SourceCommit = w.remote.main }, "differs from the verified release"},
		{"another bundle", change{}, func(w *world) { w.request.Coordinator.BundleHash = sum("x") }, "differs from the coordinator commit"},
		{"another policy", change{}, func(w *world) { w.request.Coordinator.PolicyHash = sum("x") }, "differs from the coordinator commit"},
		{"another toolchain", change{}, func(w *world) { w.request.Coordinator.ToolchainHash = sum("x") }, "differs from the coordinator commit"},
		{"another control version", change{}, func(w *world) { w.request.Coordinator.ControlVersion = 4 }, "differs from the coordinator commit"},
		{"another migration manifest", change{}, func(w *world) { w.request.Compatibility.MigrationManifest = sum("x") }, "differs from the verified release"},
		{"another document version", change{}, func(w *world) { w.request.Compatibility.SupportedDocumentVersions = []uint64{1, 2, 3} }, "differs from the verified release"},
		{"no managed files", change{remove: []string{managedPath}}, nil, managedPath + " is missing"},
		{"no toolchain lock", change{remove: []string{toolchainPath}}, nil, toolchainPath + " is missing"},
		{"managed file is missing", change{remove: []string{"deploy/vn/host/etc/example.conf"}}, nil, "example.conf is missing"},
		{"managed file is a link", change{links: map[string]string{"deploy/vn/host/etc/example.conf": "/etc/passwd"}}, nil, "not a regular file"},
		{"managed list is not canonical", put(managedPath, managedJSON+"\n"), nil, "not canonical"},
		{"managed source leaves the tree", put(managedPath, strings.Replace(managedJSON, "host/etc", "../host/etc", 1)), nil, managedPath},
		{"unknown owner", put(ownerPath, strings.Replace(ownerSH, "dntmakers", "someone", 1)), nil, "names no accepted owner"},
		{"schema floor without a newline", put(schemaFloorPath, "v1.1.0"), nil, "one tag and a newline"},
		{"schema floor is a link", change{links: map[string]string{schemaFloorPath: "00001_init.sql"}}, nil, "not a regular file"},
		{"migration number twice", put("apps/server/migrations/0001_again.sql", "-- again\n"), nil, "unexpected migration entry"},
		{"migration with another name", put("apps/server/migrations/next.sql", "-- next\n"), nil, "unexpected migration entry"},
		{"migration in a quoted name", put("apps/server/migrations/00013_\u00e9.sql", "-- next\n"), nil, "unexpected migration entry"},
		{"no migrations", change{remove: []string{"apps/server/migrations/00001_init.sql", "apps/server/migrations/00012_next.sql"}}, nil, "no migration"},
		{"no document versions", put(document, `{"acceptedVersions":[]}`), nil, "no usable versions"},
		{"document version twice", put(document, `{"acceptedVersions":[1,1]}`), nil, "no usable versions"},
		{"document version zero", put(document, `{"acceptedVersions":[0,1]}`), nil, "no usable versions"},
		{"document version as text", put(document, `{"acceptedVersions":["1"]}`), nil, "malformed"},
		{"document list twice", put(document, `{"acceptedVersions":[1],"acceptedVersions":[2]}`), nil, "malformed"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			r := shared
			if tc.alter == nil {
				r = newRemote(t, tc.change)
			}
			w := newWorld(t, r)
			w.overSSH()
			if tc.alter != nil {
				tc.alter(w)
			}
			w.refuses(admission.ErrRefused, tc.reason)
		})
	}
}

func TestForRequest_AcceptsALightweightTagAndTheFirstOwner(t *testing.T) {
	t.Parallel()
	w := newWorld(t, newRemote(t, change{light: true}))
	w.overSSH()
	if w.remote.tagObject != w.remote.source {
		t.Fatal("not a lightweight tag")
	}
	if e, err := w.evidence(); err != nil || e.Release.TagObject != w.remote.source {
		t.Errorf("evidence = %+v, %v", e.Release, err)
	}
	r := repository{program: "git", dir: filepath.Join(newRemote(t, change{remove: []string{ownerPath, schemaFloorPath}}).dir, ".git")}
	commit, err := r.resolve(t.Context(), "main")
	if err != nil {
		t.Fatal(err)
	}
	facts, err := r.facts(t.Context(), commit)
	if err != nil || facts.owner != firstOwner || facts.schemaFloor != nil {
		t.Errorf("facts = %+v, %v", facts, err)
	}
}

func TestForRequest_RefusesMovedRefsInTheFinalRound(t *testing.T) {
	t.Parallel()
	for name, args := range map[string][]string{
		"main": {"commit", "--quiet", "--allow-empty", "-m", "later"},
		"tag":  {"tag", "-f", "-a", "-m", "moved", string(releaseTag), "main"},
	} {
		t.Run(name, func(t *testing.T) {
			w := newWorld(t, newRemote(t, change{}))
			w.overSSH()
			w.pages[w.ciKey(w.remote.source)].onServe = func() {
				if _, err := tool(w.remote.dir, "git", args...); err != nil {
					t.Error(err)
				}
			}
			w.refuses(admission.ErrRefused, "main or the release tag moved")
		})
	}
}

func TestForRequest_NeedsTheRemote(t *testing.T) {
	t.Parallel()
	w := newWorld(t, shared)
	w.overSSH()
	w.remote.url = "file://" + filepath.Join(t.TempDir(), "gone")
	w.open()
	w.refuses(admission.ErrUnavailable, "source repository")
}

func TestKnown_ReadsAnEarlierSourceWithoutNetwork(t *testing.T) {
	t.Parallel()
	w := newWorld(t, shared)
	if _, err := w.source.Known(t.Context(), w.remote.source); !errors.Is(err, admission.ErrUnavailable) {
		t.Errorf("before a fetch: %v", err)
	}
	if _, err := w.source.repository.fetch(t.Context(), releaseTag); err != nil {
		t.Fatal(err)
	}
	w.remote.url = "file:///nonexistent"
	w.open()
	got, err := w.source.Known(t.Context(), w.remote.source)
	if err != nil || !equalIDs(got.Migrations, []protocol.ID{1, 12}) || !equalIDs(got.Documents, []protocol.ID{1, 2}) {
		t.Errorf("Known() = %+v, %v", got, err)
	}
	if len(w.requests()) != 0 {
		t.Errorf("requests = %v", w.requests())
	}
	if _, err := w.source.Known(t.Context(), protocol.SHA(strings.Repeat("a", 40))); !errors.Is(err, admission.ErrUnavailable) {
		t.Errorf("unknown commit: %v", err)
	}
	for _, bad := range []protocol.SHA{"", "--help", w.remote.tagObject} {
		if _, err := w.source.Known(t.Context(), bad); !errors.Is(err, admission.ErrRefused) {
			t.Errorf("%q: %v", bad, err)
		}
	}
}

func TestGit_IgnoresHostileConfigurationAndHooks(t *testing.T) {
	w := newWorld(t, shared)
	w.overSSH()
	home, marker := t.TempDir(), filepath.Join(t.TempDir(), "ran")
	script := filepath.Join(home, "evil.sh")
	if err := os.WriteFile(script, []byte("#!/bin/sh\necho \"$0 $*\" >>"+marker+"\nexit 0\n"), 0o700); err != nil { //nolint:gosec // the test needs a program
		t.Fatal(err)
	}
	hooks := filepath.Join(home, "hooks")
	if err := os.Mkdir(hooks, 0o700); err != nil {
		t.Fatal(err)
	}
	for _, hook := range []string{"reference-transaction", "post-checkout", "pre-auto-gc", "post-merge", "fsmonitor-watchman"} {
		if err := os.Symlink(script, filepath.Join(hooks, hook)); err != nil {
			t.Fatal(err)
		}
	}
	hostile := "[core]\n\thooksPath = " + hooks + "\n\tfsmonitor = " + script + "\n\tsshCommand = " + script + "\n\taskPass = " + script +
		"\n\tpager = " + script + "\n\talternateRefsCommand = " + script + "\n[credential]\n\thelper = !" + script +
		"\n[gpg]\n\tprogram = " + script + "\n[url \"file:///nonexistent/\"]\n\tinsteadOf = file://\n[protocol]\n\tallow = never\n[protocol \"file\"]\n\tallow = never\n" +
		"[uploadpack]\n\tpackObjectsHook = " + script + "\n[gc]\n\tauto = 1\n[remote \"origin\"]\n\turl = ext::" + script + "\n\tuploadpack = " + script + "\n"
	config := filepath.Join(home, ".gitconfig")
	if err := os.WriteFile(config, []byte(hostile), 0o600); err != nil {
		t.Fatal(err)
	}
	for name, value := range map[string]string{
		"HOME": home, "XDG_CONFIG_HOME": home, "GIT_CONFIG_GLOBAL": config, "GIT_CONFIG_SYSTEM": config, "GIT_DIR": home, "GIT_WORK_TREE": home,
		"GIT_CONFIG_COUNT": "1", "GIT_CONFIG_KEY_0": "core.hooksPath", "GIT_CONFIG_VALUE_0": hooks, "GIT_CONFIG_PARAMETERS": "'core.hooksPath'='" + hooks + "'",
		"GIT_ASKPASS": script, "SSH_ASKPASS": script, "GIT_SSH": script, "GIT_SSH_COMMAND": script, "GIT_PROXY_COMMAND": script, "GIT_EXTERNAL_DIFF": script,
		"GIT_PAGER": script, "GIT_OBJECT_DIRECTORY": home, "GIT_ALTERNATE_OBJECT_DIRECTORIES": home, "GIT_NAMESPACE": "evil", "GIT_ALLOW_PROTOCOL": "ext", "GIT_TEMPLATE_DIR": home,
		"http_proxy": "http://127.0.0.1:1", "ALL_PROXY": "http://127.0.0.1:1",
	} {
		t.Setenv(name, value)
	}
	if _, err := w.evidence(); err != nil {
		t.Fatal(err)
	}
	local := filepath.Join(w.dir, "config")
	if err := os.WriteFile(local, []byte("[core]\n\trepositoryformatversion = 0\n\tbare = true\n"+hostile), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := os.CopyFS(filepath.Join(w.dir, "hooks"), os.DirFS(hooks)); err != nil && !strings.Contains(err.Error(), "exist") {
		t.Fatal(err)
	}
	if _, err := w.evidence(); err != nil {
		t.Errorf("hostile repository configuration: %v", err)
	}
	if _, err := w.source.Known(t.Context(), w.remote.source); err != nil {
		t.Error(err)
	}
	if ran, err := os.ReadFile(marker); err == nil {
		t.Errorf("a configured program ran: %s", ran)
	}
	kept, err := os.ReadFile(local) //nolint:gosec // a test path
	if err != nil || string(kept) != gitConfig {
		t.Errorf("config = %q, %v", kept, err)
	}
}

func TestFetch_RecoversFromAnInterruptedFetch(t *testing.T) {
	t.Parallel()
	w := newWorld(t, shared)
	w.overSSH()
	if _, err := w.evidence(); err != nil {
		t.Fatal(err)
	}
	for _, name := range []string{"packed-refs.lock", mainRef + ".lock", tagRefs + string(releaseTag) + ".lock"} {
		if err := os.WriteFile(filepath.Join(w.dir, name), nil, 0o600); err != nil {
			t.Fatal(err)
		}
	}
	for _, name := range []string{mainRef, "config"} {
		if err := os.Remove(filepath.Join(w.dir, name)); err != nil {
			t.Fatal(err)
		}
	}
	if _, err := w.evidence(); err != nil {
		t.Errorf("after an interrupted fetch: %v", err)
	}
}

func TestGit_NeverReplacesObjects(t *testing.T) {
	t.Parallel()
	w := newWorld(t, shared)
	if _, err := w.source.repository.fetch(t.Context(), releaseTag); err != nil {
		t.Fatal(err)
	}
	if _, err := tool(w.dir, "git", "replace", string(w.remote.main), string(w.remote.source)); err != nil {
		t.Fatal(err)
	}
	if err := w.source.repository.signedBy(t.Context(), w.remote.main, w.remote.signers); err != nil {
		t.Error(err)
	}
}

func TestNew_AsksOnlyTheRepositoryOverHTTPS(t *testing.T) {
	t.Parallel()
	s, err := New(Options{Policy: protocol.Policy{RepositoryID: 1318874703}})
	if err != nil {
		t.Fatal(err)
	}
	if s.repository.remote != "https://github.com/dntmakers/aboutme.git" || s.repository.dir != "/var/lib/aboutme-deploy/source.git" ||
		s.github.api != "https://api.github.com" || s.github.downloads != "https://github.com" {
		t.Errorf("source = %+v", s)
	}
	cmd := s.repository.command(t.Context(), "fetch")
	if args := strings.Join(cmd.Args, " "); !strings.Contains(args, "protocol.allow=never -c protocol.https.allow=always") || !strings.Contains(args, "http.followRedirects=false") {
		t.Errorf("arguments = %s", args)
	}
	if env := strings.Join(cmd.Env, "\n"); !strings.Contains(env, "GIT_ALLOW_PROTOCOL=https\n") || strings.Contains(strings.ToLower(env), "proxy") {
		t.Errorf("environment = %s", env)
	}
}
