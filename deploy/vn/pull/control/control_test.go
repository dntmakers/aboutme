package control

import (
	"crypto/sha256"
	"encoding/hex"
	"strings"
	"testing"

	"danny.vn/aboutme/deploy/vn/pull/internal/protocol"
)

func TestPolicy_BlocksPolling(t *testing.T) {
	policy, err := Policy()
	if err != nil {
		t.Fatal(err)
	}
	if policy.Floor != nil {
		t.Errorf("floor = %+v, want null", policy.Floor)
	}
	if policy.EnvironmentID != nil || policy.ApprovalWorkflowID != nil || len(policy.MaintainerIDs) != 0 {
		t.Errorf("policy enrolls approval identities: %+v", policy)
	}
	if policy.RepositoryID != 1318874703 {
		t.Errorf("repository_id = %d", policy.RepositoryID)
	}
}

func TestPolicyHash_CoversBothFiles(t *testing.T) {
	sum := func(b []byte) string {
		h := sha256.Sum256(b)
		return "sha256:" + hex.EncodeToString(h[:])
	}
	object := `{"allowed_signers":"` + sum(allowedSignersFile) + `","policy":"` + sum(policyFile) + `"}`
	got, err := PolicyHash()
	if err != nil {
		t.Fatal(err)
	}
	if want := protocol.Hash(sum([]byte(object))); got != want {
		t.Errorf("PolicyHash() = %s, want %s", got, want)
	}
}

func TestAllowedSigners_HoldsOneGitKey(t *testing.T) {
	signers := string(AllowedSigners())
	if strings.Count(signers, "\n") != 1 || !strings.HasSuffix(signers, "\n") {
		t.Fatalf("allowed_signers must hold exactly one line")
	}
	if fields := strings.Fields(signers); len(fields) != 4 || fields[1] != `namespaces="git"` || fields[2] != "ssh-ed25519" {
		t.Errorf("allowed_signers fields = %q", fields)
	}
}

func TestVersion_IsTheLastEntry(t *testing.T) {
	versions, err := protocol.Decode[protocol.ControlVersions](versionsFile)
	if err != nil {
		t.Fatal(err)
	}
	var want uint64
	for _, v := range versions {
		want = uint64(v.Version)
	}
	got, err := Version()
	if err != nil || got != want {
		t.Errorf("Version() = %d, %v, want %d", got, err, want)
	}
}
