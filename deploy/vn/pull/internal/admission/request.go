package admission

import (
	"cmp"
	"slices"
	"time"

	"danny.vn/aboutme/deploy/vn/pull/internal/delivery"
	"danny.vn/aboutme/deploy/vn/pull/internal/protocol"
	"danny.vn/aboutme/deploy/vn/pull/internal/state"
)

const evidenceLifetime = 120 * time.Second

func (d Deps) next(f state.Fence, r protocol.Request, b protocol.Binding, now time.Time) (protocol.DeliveryState, error) {
	s, err := enrolled(f)
	if err != nil {
		return protocol.DeliveryState{}, err
	}
	admitted, err := delivery.Admit(s, r, b)
	if err != nil {
		return protocol.DeliveryState{}, err
	}
	return admitted, cmp.Or(
		unowned(f), lifetime(r, now), publication(d.Policy, r.Release.Tag, r.Publication), approval(d.Policy, r),
		requestAllowed(d.Policy, r),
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

func modern(p protocol.Policy, tag protocol.Tag) bool {
	return p.Floor != nil && tag.Compare(p.Floor.Tag) >= 0
}

func publication(p protocol.Policy, tag protocol.Tag, published *protocol.Publication) error {
	if !modern(p, tag) {
		return refuseUnless(published == nil, protocol.CodeEvidenceRefused)
	}
	return refuseUnless(published != nil && enrolledID(p.ReleaseWorkflowID, published.WorkflowID) &&
		!slices.Contains(p.DeniedRuns, published.RunID), protocol.CodeEvidenceRefused)
}

func approval(p protocol.Policy, r protocol.Request) error {
	if r.Authorization.Kind != protocol.AuthorizationGitHub {
		return nil
	}
	known := enrolledID(p.ApprovalWorkflowID, r.Authorization.WorkflowID) &&
		enrolledID(p.EnvironmentID, r.Authorization.EnvironmentID)
	return cmp.Or(
		refuseUnless(modern(p, r.Release.Tag), protocol.CodePrecondition),
		refuseUnless(known, protocol.CodeEvidenceRefused),
	)
}

func enrolledID(want *protocol.ID, got protocol.ID) bool { return want != nil && *want == got }

func requestAllowed(p protocol.Policy, r protocol.Request) error {
	digests := []protocol.Hash{observerDigest(r.Observer.Image)}
	for _, image := range []protocol.Image{r.Images.Server, r.Images.Web, r.Images.Caddy} {
		digests = append(digests, image.IndexDigest, image.AMD64Digest, image.ARM64Digest)
	}
	commits := []protocol.SHA{r.Release.SourceCommit, r.Coordinator.Commit}
	if r.Observer.Image != nil {
		commits = append(commits, r.Observer.Image.SourceCommit)
	}
	return cmp.Or(
		refuseUnless(!slices.Contains(p.DeniedRuns, r.Authorization.RunID), protocol.CodeEvidenceRefused),
		allowed(p, commits, digests),
	)
}

func allowed(p protocol.Policy, commits []protocol.SHA, digests []protocol.Hash) error {
	denied := intersects(p.DeniedDigests, digests) || intersects(p.DeniedCommits, commits)
	return refuseUnless(!denied, protocol.CodeEvidenceRefused)
}

func intersects[T comparable](denied, used []T) bool {
	return slices.ContainsFunc(used, func(v T) bool { return slices.Contains(denied, v) })
}

func proved(r protocol.Request, e Evidence) error {
	same := e.Release == r.Release && e.Images == r.Images &&
		e.Observer.Action == r.Observer.Action && samePointee(e.Observer.Image, r.Observer.Image) &&
		e.BundleHash == r.Coordinator.BundleHash &&
		e.MigrationManifest == r.Compatibility.MigrationManifest &&
		samePointee(e.Publication, r.Publication) &&
		samePointee(e.RollbackEvidence, r.Compatibility.RollbackEvidenceHash) &&
		sameVersions(e.Known.Documents, r.Compatibility.SupportedDocumentVersions)
	return refuseUnless(same, protocol.CodeEvidenceRefused)
}

func sameVersions(known []protocol.ID, requested []uint64) bool {
	sorted := slices.Sorted(slices.Values(requested))
	return slices.EqualFunc(known, sorted, func(a protocol.ID, b uint64) bool { return uint64(a) == b })
}

func floors(mode protocol.Mode, tag protocol.Tag, e Evidence, tracked protocol.Tag) error {
	switch mode {
	case protocol.ModeDeploy:
		if e.SchemaFloor == nil {
			return nil
		}
		if e.SchemaFloor.Validate() != nil {
			return refuse(protocol.CodeEvidenceRefused)
		}
		return refuseUnless(e.SchemaFloor.Compare(tag) <= 0 && e.SchemaFloor.Compare(tracked) <= 0, protocol.CodePrecondition)
	case protocol.ModeActivate:
		return refuseUnless(tag.Compare(tracked) <= 0, protocol.CodePrecondition)
	default:
		return nil
	}
}

func fresh(e Evidence, now time.Time) error {
	age := now.Sub(e.OldestRead)
	comparable := monotonic(e.OldestRead) || !monotonic(now)
	return refuseUnless(comparable && age >= 0 && age <= evidenceLifetime, protocol.CodeEvidenceUnavailable)
}

func monotonic(t time.Time) bool { return t != t.Round(0) }
