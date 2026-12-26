package converge

import (
	"errors"
	"os"
	"path/filepath"
	"testing"

	"danny.vn/aboutme/deploy/vn/pull/internal/protocol"
)

func TestHosted_ConvergesWithThePinnedToolchain(t *testing.T) {
	repo, wheels := os.Getenv("ABOUTME_CONVERGE_REPO"), os.Getenv("ABOUTME_CONVERGE_WHEELS")
	if repo == "" {
		t.Skip("needs root on a disposable Ubuntu host; deploy/vn/tests/ansible-converge-test.sh runs it")
	}
	vn := filepath.Join(repo, "deploy", "vn")
	c := OnHost(filepath.Join(vn, "ansible"))
	lock := filepath.Join(vn, "ansible", lockName)
	if _, err := c.toolchain().Build(t.Context(), lock, wheels); err != nil {
		t.Fatal(err)
	}
	read := func(path string) []byte {
		raw, err := os.ReadFile(path)
		if err != nil {
			t.Fatal(err)
		}
		return raw
	}
	managed, err := protocol.Decode[protocol.Managed](read(filepath.Join(vn, "ansible", "managed.json")))
	if err != nil {
		t.Fatal(err)
	}
	bundle := protocol.Bundle{}
	altered := ""
	for _, f := range managed.Files {
		hash := protocol.HashBytes(read(filepath.Join(vn, f.Source)))
		bundle = append(bundle, protocol.BundleEntry{Group: f.Group, Mode: f.Mode, Owner: f.Owner, Path: f.Path, SHA256: hash})
		if f.Converge {
			altered = f.Path
		}
	}
	bundleHash, err := protocol.HashOf(bundle)
	if err != nil {
		t.Fatal(err)
	}
	request := Request{
		Commit: protocol.SHA(os.Getenv("ABOUTME_CONVERGE_COMMIT")), BundleHash: bundleHash,
		ToolchainHash: protocol.HashBytes(read(lock)),
	}
	for pass := range 2 {
		if report, runErr := c.Run(t.Context(), request); runErr != nil || report.Changed != 0 {
			t.Fatalf("unchanged check %d = %+v, %v", pass+1, report, runErr)
		}
	}
	changed := append(read(altered), "# altered\n"...)
	if err = os.WriteFile(altered, changed, 0o644); err != nil {
		t.Fatal(err)
	}
	report, err := c.Run(t.Context(), request)
	if !errors.Is(err, ErrDrift) || report.Changed != 1 {
		t.Fatalf("altered check = %+v, %v; want one predicted change", report, err)
	}
	if string(read(altered)) != string(changed) {
		t.Fatalf("check mode wrote %s", altered)
	}
}
