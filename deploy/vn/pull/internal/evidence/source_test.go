package evidence

import (
	"path/filepath"
	"testing"
	"time"

	"danny.vn/aboutme/deploy/vn/pull/internal/admission"
	"danny.vn/aboutme/deploy/vn/pull/internal/protocol"
)

func TestForRequest_VerifiesAnApprovedRelease(t *testing.T) {
	t.Parallel()
	w := newWorld(t, shared)
	e, err := w.evidence()
	if err != nil {
		t.Fatal(err)
	}
	r, floor := w.request, protocol.Tag("v1.1.0")
	if e.Release != r.Release || e.Images != r.Images || e.Observer.Action != protocol.ObserverReplace || *e.Observer.Image != *r.Observer.Image ||
		e.BundleCommit != r.Coordinator.Commit || e.BundleHash != r.Coordinator.BundleHash || *e.SchemaFloor != floor ||
		e.MigrationManifest != r.Compatibility.MigrationManifest || *e.Publication != *r.Publication || e.RollbackEvidence != nil {
		t.Errorf("evidence = %+v", e)
	}
	if want := []protocol.ID{1, 12}; !equalIDs(e.Known.Migrations, want) || !equalIDs(e.Known.Documents, []protocol.ID{1, 2}) {
		t.Errorf("known = %+v", e.Known)
	}
	if !e.OldestRead.Equal(w.clock()) || e.Fresh(w.clock().Add(120*time.Second)) != nil || e.Fresh(w.clock().Add(121*time.Second)) == nil {
		t.Errorf("oldest read = %s at %s", e.OldestRead, w.clock())
	}
	if n := len(w.requests()); n != 14 {
		t.Errorf("%d GitHub requests, want 1 to observe, 8 to gather and 5 to repeat: %v", n, w.requests())
	}
}

func equalIDs(a, b []protocol.ID) bool {
	if len(a) != len(b) {
		return false
	}
	for i := range a {
		if a[i] != b[i] {
			return false
		}
	}
	return true
}

func TestForRequest_CountsTheRequestsOfEachPath(t *testing.T) {
	t.Parallel()
	for _, tc := range []struct {
		name  string
		setup func(*world)
		want  int
	}{
		{"SSH from the floor on", (*world).overSSH, 7},
		{"SSH below the floor", (*world).legacy, 5},
	} {
		t.Run(tc.name, func(t *testing.T) {
			w := newWorld(t, shared)
			tc.setup(w)
			if _, err := w.evidence(); err != nil {
				t.Fatal(err)
			}
			if n := len(w.requests()); n != tc.want {
				t.Errorf("%d requests, want %d: %v", n, tc.want, w.requests())
			}
		})
	}
}

func TestForRequest_RecordsTheDatesOfTheFinalRound(t *testing.T) {
	t.Parallel()
	w := newWorld(t, shared)
	if _, err := w.evidence(); err != nil {
		t.Fatal(err)
	}
	raw, _ := w.files.Get(filepath.Join(DefaultDir, proofName))
	proof, err := protocol.Decode[Proof](raw)
	if err != nil {
		t.Fatal(err)
	}
	hash, err := protocol.HashOf(w.request)
	if err != nil {
		t.Fatal(err)
	}
	if proof.Tag != releaseTag || *proof.RequestHash != hash || len(proof.Reads) != 5 {
		t.Fatalf("proof = %+v", proof)
	}
	for _, read := range proof.Reads {
		if at := protocol.NewTime(w.clock()); read.Date != at || read.Received != at {
			t.Errorf("read = %+v, want %s", read, at)
		}
	}
}

func TestForRelease_ProvesAProposalWithoutARequest(t *testing.T) {
	t.Parallel()
	w := newWorld(t, shared)
	e, err := w.source.ForRelease(t.Context(), releaseTag, protocol.ModeDeploy)
	if err != nil {
		t.Fatal(err)
	}
	if e.Release != w.request.Release || e.Images != w.request.Images || *e.Publication != *w.request.Publication || e.BundleCommit != w.remote.main {
		t.Errorf("evidence = %+v", e)
	}
	if n := len(w.requests()); n != 7 {
		t.Errorf("%d requests, want 7", n)
	}
	for _, tc := range []struct {
		tag  protocol.Tag
		mode protocol.Mode
	}{{releaseTag, protocol.ModeRollback}, {releaseTag, protocol.ModeActivate}, {"main", protocol.ModeDeploy}} {
		if _, err := w.source.ForRelease(t.Context(), tc.tag, tc.mode); admission.Code(err) != protocol.CodeEvidenceRefused {
			t.Errorf("%s %s: %v", tc.mode, tc.tag, err)
		}
	}
	if n := len(w.requests()); n != 7 {
		t.Errorf("a refused proposal used the network")
	}
}
