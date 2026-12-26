package admission

import (
	"cmp"
	"slices"
	"time"

	"danny.vn/aboutme/deploy/vn/pull/internal/delivery"
	"danny.vn/aboutme/deploy/vn/pull/internal/protocol"
	"danny.vn/aboutme/deploy/vn/pull/internal/state"
)

func (d Deps) next(f state.Fence, r protocol.Request, b protocol.Binding, now time.Time) (protocol.DeliveryState, error) {
	s, err := enrolled(f)
	if err != nil {
		return protocol.DeliveryState{}, err
	}
	admitted, err := delivery.Admit(s, r, b)
	if err != nil {
		return protocol.DeliveryState{}, err
	}
	claims := delivery.Claims(r)
	return admitted, cmp.Or(
		unowned(f), lifetime(r, now),
		delivery.Permitted(d.Policy, r.Mode, claims.Installs(r.Mode, s.Expectation.Installed), &claims),
		approval(d.Policy, r),
	)
}

func lifetime(r protocol.Request, now time.Time) error {
	created, createdErr := r.CreatedAt.Instant()
	expires, expiresErr := r.ExpiresAt.Instant()
	if createdErr != nil || expiresErr != nil {
		return refuse(protocol.CodeInvalidRequest)
	}
	return cmp.Or(
		refuseUnless(!created.After(now), protocol.CodePrecondition),
		refuseUnless(now.Before(expires), protocol.CodeStale),
	)
}

func samePointee[T comparable](a, b *T) bool {
	if a == nil || b == nil {
		return a == b
	}
	return *a == *b
}

func approval(p protocol.Policy, r protocol.Request) error {
	if r.Authorization.Kind != protocol.AuthorizationGitHub {
		return nil
	}
	known := enrolledID(p.ApprovalWorkflowID, r.Authorization.WorkflowID) &&
		enrolledID(p.EnvironmentID, r.Authorization.EnvironmentID) &&
		!slices.Contains(p.DeniedRuns, r.Authorization.RunID)
	return cmp.Or(
		refuseUnless(delivery.Modern(p, r.Release.Tag), protocol.CodePrecondition),
		refuseUnless(known, protocol.CodeEvidenceRefused),
	)
}

func enrolledID(want *protocol.ID, got protocol.ID) bool { return want != nil && *want == got }

func proved(r protocol.Request, e delivery.Evidence) error {
	want := delivery.Claims(r)
	same := e.Release == want.Release && e.Images == want.Images &&
		e.Observer.Action == want.Observer.Action && samePointee(e.Observer.Image, want.Observer.Image) &&
		e.BundleCommit == want.BundleCommit && e.BundleHash == want.BundleHash &&
		e.MigrationManifest == want.MigrationManifest &&
		samePointee(e.Publication, want.Publication) && samePointee(e.RollbackEvidence, want.RollbackEvidence) &&
		sameVersions(e.Known.Documents, r.Compatibility.SupportedDocumentVersions)
	return refuseUnless(same, protocol.CodeEvidenceRefused)
}

func sameVersions(known []protocol.ID, requested []uint64) bool {
	sorted := slices.Sorted(slices.Values(requested))
	return slices.EqualFunc(known, sorted, func(a protocol.ID, b uint64) bool { return uint64(a) == b })
}
