package delivery_test

import (
	"reflect"
	"slices"
	"time"

	"danny.vn/aboutme/deploy/vn/pull/internal/delivery"
	"danny.vn/aboutme/deploy/vn/pull/internal/protocol"
)

var clock = time.Date(2026, 12, 25, 2, 0, 0, 0, time.UTC)

func source(tag protocol.Tag) protocol.SHA {
	return protocol.SHA(protocol.HashBytes([]byte(tag))[7:47])
}

func observerOf(tag protocol.Tag) *protocol.ObserverState {
	return &protocol.ObserverState{Tag: tag, SourceCommit: source(tag), Digest: protocol.HashBytes([]byte("observer " + tag))}
}

func withoutDenied(i protocol.Installed, denied []protocol.SHA) protocol.Installed {
	if slices.Contains(denied, i.Maintenance.SourceCommit) {
		i.Maintenance = protocol.ObserverState{Tag: i.Release.Tag, SourceCommit: i.Release.SourceCommit, Digest: i.Caddy}
	}
	if i.Observer != nil && slices.Contains(denied, i.Observer.SourceCommit) {
		i.Observer = nil
	}
	return i
}

func runsDenied(i protocol.Installed, denied []protocol.SHA) bool {
	return slices.Contains(denied, i.Release.SourceCommit) || slices.Contains(denied, i.Maintenance.SourceCommit) ||
		i.Observer != nil && slices.Contains(denied, i.Observer.SourceCommit)
}

func current(release protocol.Release) delivery.Database {
	same := contract{2, 2}.versions()
	return delivery.Database{Release: release, Known: same, Live: same}
}

func evidenceFor(enrolled, i protocol.Installed) *delivery.Evidence {
	e := &delivery.Evidence{
		Release: i.Release, Observer: protocol.Observer{Action: protocol.ObserverReplace, Image: i.Observer},
		BundleCommit: i.BundleCommit, BundleHash: i.BundleHash, OldestRead: clock,
	}
	e.Images.Server.AMD64Digest, e.Images.Web.AMD64Digest, e.Images.Caddy.AMD64Digest = i.Server, i.Web, i.Caddy
	if i.Observer == nil {
		e.Observer.Action = protocol.ObserverKeep
	}
	if i.Release.Tag.Compare(enrolled.Release.Tag) < 0 {
		e.RollbackEvidence = ptr(proofHash(99))
	}
	return e
}

func offerFor(s state, r protocol.Recovery, denied ...protocol.SHA) delivery.Offer {
	enrolled := s.Expectation.Installed
	o := delivery.Offer{Tracked: "v1.0.0", Now: clock, Database: current(enrolled.Release)}
	p, back := r.ProposedInstalled, withoutDenied(enrolled, denied)
	if p != nil && (r.Migrate || p.Release != back.Release || p.Server != back.Server || p.Maintenance != back.Maintenance ||
		!reflect.DeepEqual(p.Observer, back.Observer)) {
		o.Evidence, o.Database = evidenceFor(enrolled, *p), current(p.Release)
	}
	return o
}

func (h host) database(w world, release protocol.Release) delivery.Database {
	return delivery.Database{Release: release, Known: h.knows(release.Tag).versions(), Live: w.truth.holds.versions()}
}

func (h host) judged(w world, o delivery.Offer) delivery.Offer {
	for _, tag := range h.denied {
		o.Policy.DeniedCommits = append(o.Policy.DeniedCommits, source(tag))
	}
	o.Policy.DeniedCommits = append(o.Policy.DeniedCommits, w.denied...)
	if h.tracked != "" {
		o.Tracked = h.tracked
	}
	if e := o.Evidence; e != nil {
		if floor, ok := h.floors[e.Release.Tag]; ok {
			e.SchemaFloor = &floor
		}
	}
	o.Database = h.database(w, o.Database.Release)
	return o
}

func (h host) recoverAt(w world, revision uint64, r protocol.Recovery) (journal, error) {
	return delivery.Recover(w.s, *w.j, revision, r, h.judged(w, offerFor(w.s, r, w.denied...)))
}

func (h host) begin(w world, step protocol.Step, run *protocol.MigrationRun) (journal, error) {
	return delivery.Begin(w.s, *w.j, step, run, h.database(w, delivery.WantedRelease(*w.j)))
}

func (h host) beginConfig(w world, revision uint64, c protocol.ConfigChange) (state, error) {
	return delivery.BeginConfig(w.s, epoch, revision, c, w.j)
}

func (h host) finishConfig(w world, revision uint64, f delivery.FinishedConfig) (state, error) {
	return delivery.FinishConfig(w.s, epoch, revision, f, w.j)
}

func (h host) admits(w world, r protocol.Request) (protocol.Installed, bool) {
	enrolled, claims := w.s.Expectation.Installed, delivery.Claims(r)
	claims.Publication, claims.OldestRead = nil, clock
	o := h.judged(w, delivery.Offer{
		Evidence: &claims, Tracked: "v1.0.0", Now: clock, Database: delivery.Database{Release: r.Release},
	})
	target := claims.Installs(o.Policy, r.Mode, enrolled)
	return target, delivery.Accept(r.Mode, enrolled, target, r.Mode == protocol.ModeDeploy, o) == nil
}
