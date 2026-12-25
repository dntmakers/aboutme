package sourcehash

import (
	"os"
	"path/filepath"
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

func TestCheck(t *testing.T) {
	offline(t)
	root := fixture(t)
	current := hashOf(t, root)
	old := protocol.HashBytes([]byte("old"))
	one := protocol.ControlVersion{Version: 1, SourceHash: old}
	two := protocol.ControlVersion{Version: 2, SourceHash: current}
	first := protocol.ControlVersion{Version: 1, SourceHash: current}

	for _, tc := range []struct {
		name       string
		base, head []byte
		ok         bool
	}{
		{"empty lists", list(t), list(t), true},
		{"first entry", list(t), list(t, first), true},
		{"unchanged source", list(t, first), list(t, first), true},
		{"new entry", list(t, one), list(t, one, two), true},
		{"changed source without an entry", list(t, one), list(t, one), false},
		{"edited entry", list(t, one), list(t, first), false},
		{"removed entry", list(t, one, two), list(t, two), false},
		{"emptied list", list(t, one), list(t), false},
		{"descending versions", list(t), []byte(`[{"source_hash":"` + string(old) + `","version":2},{"source_hash":"` + string(current) + `","version":1}]`), false},
		{"noncanonical list", list(t), []byte("[]\n"), false},
		{"unreadable base", []byte("{"), list(t), false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			write(t, root, versions, string(tc.head))
			got, err := Check(t.Context(), root, tc.base)
			if (err == nil) != tc.ok {
				t.Fatalf("Check() error = %v, want ok %t", err, tc.ok)
			}
			if tc.ok && got != current {
				t.Errorf("Check() = %s, want %s", got, current)
			}
		})
	}
}

func TestCheck_RequiresAnEntryOnceTheInstallerShips(t *testing.T) {
	offline(t)
	root := fixture(t)
	write(t, root, "deploy/vn/pull/install-control.sh", "true\n")
	if _, err := Check(t.Context(), root, list(t)); err == nil {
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
	if _, err := Check(t.Context(), root, head); err != nil {
		t.Error(err)
	}
}
