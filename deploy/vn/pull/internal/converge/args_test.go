package converge

import (
	"slices"
	"testing"

	"danny.vn/aboutme/deploy/vn/pull/internal/protocol"
)

const testCommit = protocol.SHA("0123456789abcdef0123456789abcdef01234567")

func TestPullArguments(t *testing.T) {
	p := Paths{Source: "/var/lib/aboutme-deploy/source.git", Checkout: "/var/lib/aboutme-deploy/checkout"}
	want := []string{
		"--full", "-U", "file:///var/lib/aboutme-deploy/source.git", "-C", string(testCommit),
		"-d", "/var/lib/aboutme-deploy/checkout", "-i", "localhost,", "deploy/vn/ansible/site.yml",
	}
	if got := pullArguments(p, testCommit, true); !slices.Equal(got, want) {
		t.Errorf("apply arguments = %q", got)
	}
	want = slices.Insert(want, len(want)-1, "--check")
	if got := pullArguments(p, testCommit, false); !slices.Equal(got, want) {
		t.Errorf("check arguments = %q", got)
	}
}

func TestPlainName(t *testing.T) {
	for _, name := range []string{"aboutme-prod", "host.example", "a", "1.vn"} {
		if !plainName(name) {
			t.Errorf("%q refused", name)
		}
	}
	for _, name := range []string{"", "-x", ".x", "a b", `a"b`, "a;b", "a'b", "a_b", "a\nb", "x,y", "máy"} {
		if plainName(name) {
			t.Errorf("%q accepted", name)
		}
	}
}
