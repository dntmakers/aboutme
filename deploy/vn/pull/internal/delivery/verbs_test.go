package delivery_test

import (
	"strings"

	"danny.vn/aboutme/deploy/vn/pull/internal/delivery"
	"danny.vn/aboutme/deploy/vn/pull/internal/protocol"
)

type verb struct {
	name    string
	guarded bool
	run     func(world) (world, error)
}

func (h host) verbs(w world) []verb {
	revision, installed := w.s.Expectation.Revision, w.s.Expectation.Installed
	onState := func(name string, guarded bool, call func(state) (state, error)) verb {
		return verb{name, guarded, func(x world) (world, error) {
			next, err := call(x.s)
			x.s = next
			return x, err
		}}
	}
	onWorld := func(name string, call func(world) (state, error)) verb {
		return verb{name, true, func(x world) (world, error) {
			next, err := call(x)
			x.s = next
			return x, err
		}}
	}
	onJournal := func(name string, guarded bool, call func(world) (journal, error)) verb {
		return verb{name, guarded, func(x world) (world, error) {
			next, err := call(x)
			x.j = &next
			return x, err
		}}
	}
	out := []verb{
		onState("pause", true, func(s state) (state, error) { return delivery.Pause(s, epoch, revision) }),
		onState("hold", false, func(s state) (state, error) { return delivery.Hold(s), nil }),
		onState("resume", true, func(s state) (state, error) { return delivery.Resume(s, epoch, revision, proofHash(70)) }),
		onWorld("begin", func(x world) (state, error) {
			return h.beginConfig(x, revision, *change(installed.ConfigRevision, nil))
		}),
		onWorld("begin for a repair", func(x world) (state, error) {
			return h.beginConfig(x, revision, *change(installed.ConfigRevision, w.s.Owner))
		}),
		onWorld("finish", func(x world) (state, error) {
			f := delivery.FinishedConfig{ChangeID: changeID, BundleHash: installed.BundleHash}
			if w.s.ConfigChange != nil {
				f.Recovery = w.s.ConfigChange.RecoveryBinding
			}
			return h.finishConfig(x, revision, f)
		}),
	}
	for name, id := range map[string]protocol.UUID{
		"admit": "0000000a-0000-4000-8000-00000000000a", "admit at once": "0000000b-0000-4000-8000-00000000000b",
	} {
		r := h.f.requestFor(h.tb, w.s, protocol.ModeDeploy)
		r.Release.Tag = nextTag(h.tb, installed.Release.Tag)
		r.Nonce = protocol.HashBytes([]byte(id))
		b := bind(h.tb, r)
		b.DeploymentID = id
		out = append(out, onState(name, true, func(s state) (state, error) { return delivery.Admit(s, r, b) }))
	}
	j := *w.j
	for _, action := range []protocol.RecoveryAction{protocol.ActionAbortUnchanged, protocol.ActionRestorePrevious} {
		out = append(out, onJournal("recover "+string(action), true, func(x world) (journal, error) {
			return h.recoverAt(x, revision, plain(action))
		}))
	}
	for _, r := range h.repairs(w) {
		out = append(out, onJournal("recover "+r.name, true, func(x world) (journal, error) {
			return h.recoverAt(x, revision, r.record)
		}))
	}
	for _, invocation := range []string{"first", "second"} {
		e := executor(attemptOf(j))
		if j.Phase == protocol.PhaseRecovering {
			e.RecoveryAttempt++
		}
		e.InvocationID = invocation
		out = append(out, onJournal("claim "+invocation, false, func(x world) (journal, error) { return delivery.Claim(*x.j, e) }))
	}
	return out
}

func (h host) twoVerbs(w world) {
	verbs := h.verbs(w)
	for _, first := range verbs {
		between, err := first.run(w)
		if err != nil {
			continue
		}
		if fault := broken(w, between); fault != "" {
			h.tb.Fatalf("%s by %s from %s", fault, first.name, describe(w))
		}
		for _, second := range verbs {
			after, err := second.run(between)
			if err != nil {
				continue
			}
			if fault := broken(between, after); fault != "" {
				h.tb.Fatalf("%s by %s after %s from %s", fault, second.name, first.name, describe(w))
			}
			stale := second.guarded && between.s.Expectation.Revision != w.s.Expectation.Revision
			twice := strings.HasPrefix(first.name, "admit") && strings.HasPrefix(second.name, "admit")
			started := strings.HasPrefix(first.name, "claim") &&
				(strings.HasPrefix(second.name, "claim") || strings.HasPrefix(second.name, "recover"))
			if stale || twice || started {
				h.tb.Fatalf("compare_and_set: %s was accepted after %s from %s", second.name, first.name, describe(w))
			}
		}
	}
}
