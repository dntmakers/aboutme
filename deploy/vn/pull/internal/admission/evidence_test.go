package admission

import (
	"errors"
	"testing"

	"danny.vn/aboutme/deploy/vn/pull/internal/protocol"
)

func TestRefusingSource_RefusesEveryRead(t *testing.T) {
	var source EvidenceSource = RefusingSource{}
	if _, err := source.ForRequest(t.Context(), protocol.Request{}); !errors.Is(err, ErrRefused) {
		t.Errorf("ForRequest: %v", err)
	}
	if _, err := source.ForRelease(t.Context(), "v0.9.8", protocol.ModeDeploy, protocol.Release{}); !errors.Is(err, ErrRefused) {
		t.Errorf("ForRelease: %v", err)
	}
	if same, err := source.SameDocumentVersions(t.Context(), "", ""); same || !errors.Is(err, ErrRefused) {
		t.Errorf("SameDocumentVersions: %v, %v", same, err)
	}
}
