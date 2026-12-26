package admission_test

import (
	"bytes"
	"errors"
	"fmt"
	"io"
	"path/filepath"
	"testing"

	"danny.vn/aboutme/deploy/vn/pull/internal/admission"
	"danny.vn/aboutme/deploy/vn/pull/internal/delivery"
	"danny.vn/aboutme/deploy/vn/pull/internal/protocol"
	"danny.vn/aboutme/deploy/vn/pull/internal/state"
)

func (x *fixture) status() protocol.AdminStatus {
	x.t.Helper()
	reply, exit := x.admin(protocol.AdminCommand{Verb: protocol.VerbStatus})
	if exit != 0 || !reply.OK {
		x.t.Fatalf("exit %d, reply %+v", exit, reply)
	}
	status, err := protocol.Decode[protocol.AdminStatus](reply.Result)
	must(x.t, err)
	return status
}

func TestStatus_ReportsTheEnrollmentWithoutALockOrAHost(t *testing.T) {
	x := newFixture(t).seed()
	before := *x.host
	x.host.err = errors.New("must not be asked")
	got := x.status()
	x.host.err = before.err
	if got.Operation != nil || got.Status.ExpectedState != hashOf(t, x.state.Expectation) || got.Status.ObservedAt != "2026-12-25T02:00:00Z" {
		t.Errorf("status = %+v", got)
	}
	if len(*x.trace) != 0 {
		t.Errorf("trace = %v", *x.trace)
	}
	x.wantUntouched()
}

func TestStatus_ReportsTheOwnedOperation(t *testing.T) {
	x := newFixture(t)
	j := x.recoveringOwner()
	j.Phase, j.Cleanup = protocol.PhaseFailed, protocol.CleanupDone
	x.putJournal(j)
	x.seed(x.ownerOperation("deploy"))
	got := x.status()
	o := got.Operation
	if got.Status.Operation == nil || *got.Status.Operation != j.Binding || o == nil {
		t.Fatalf("status = %+v", got)
	}
	if o.NextRecoveryAttempt != 2 || !o.QuiesceIntent || !o.RenderIntent || o.MigrationIntent || o.Database == nil || len(o.Database.Migrations) != 3 ||
		o.LastProposal == nil || *o.LastProposal != "v0.9.9" || len(o.AllowedActions) == 0 {
		t.Errorf("operation = %+v", o)
	}
}

func TestStatus_NamesTheFirstRecoveryOfAnUnstartedOperation(t *testing.T) {
	x := newFixture(t)
	x.putJournal(x.own())
	x.seed(x.ownerOperation("deploy"))
	if o := x.status().Operation; o == nil || o.NextRecoveryAttempt != 1 || o.LastProposal != nil {
		t.Errorf("operation = %+v", o)
	}
}

func TestStatus_HasNoOperationWithoutItsJournal(t *testing.T) {
	x := newFixture(t)
	j := x.own()
	x.seed(x.ownerOperation("deploy"))
	if got := x.status(); got.Operation != nil || got.Status.Operation == nil {
		t.Errorf("missing journal: %+v", got)
	}
	j.Request.Nonce = digest("7")
	j.Binding.RequestHash = hashOf(t, j.Request)
	x.putJournal(j)
	if got := x.status(); got.Operation != nil || got.Status.Phase != nil {
		t.Errorf("another request's journal: %+v", got)
	}
}

func TestHandle_AnswersOneCanonicalReply(t *testing.T) {
	status := encode(t, protocol.AdminCommand{Verb: protocol.VerbStatus})
	for _, tc := range []struct {
		name    string
		raw     []byte
		code    protocol.ErrorCode
		exit    int
		prepare func(*fixture)
	}{
		{"not enrolled", status, protocol.CodeNotEnrolled, 1, func(x *fixture) { x.putFence() }},
		{"unreadable delivery", status, protocol.CodeUnsafeState, 1, func(x *fixture) { x.putFence(`"delivery": 1`) }},
		{"no fence", status, protocol.CodeInternal, 1, func(x *fixture) { must(x.t, x.disk.Remove(paths().Fence)) }},
		{"empty input", nil, protocol.CodeInvalidRequest, 2, nil},
		{"trailing newline", append(bytes.Clone(status), '\n'), protocol.CodeInvalidRequest, 2, nil},
		{"unknown verb", []byte(`{"verb":"deploy"}`), protocol.CodeInvalidRequest, 2, nil},
		{"extra field", []byte(`{"epoch":"x","verb":"status"}`), protocol.CodeInvalidRequest, 2, nil},
		{"oversized input", bytes.Repeat([]byte(" "), 16<<10+1), protocol.CodeInvalidRequest, 2, nil},
	} {
		t.Run(tc.name, func(t *testing.T) {
			x := newFixture(t).seed()
			if tc.prepare != nil {
				tc.prepare(x)
			}
			reply, exit := x.adminBytes(tc.raw)
			if reply.OK || reply.Error != tc.code || exit != tc.exit {
				t.Errorf("exit %d, reply %+v, want %d %s", exit, reply, tc.exit, tc.code)
			}
		})
	}
}

func TestHandle_RefusesVerbsOfALaterRelease(t *testing.T) {
	for _, verb := range []protocol.Verb{
		protocol.VerbAttend, protocol.VerbSubmit, protocol.VerbChallenge, protocol.VerbProof, protocol.VerbRecover,
	} {
		t.Run(string(verb), func(t *testing.T) {
			x := newFixture(t).seed()
			reply, exit := x.admin(example[protocol.AdminCommand](t, "AdminCommand/"+string(verb)))
			x.wantRefusal(reply, exit, protocol.CodeInvalidRequest)
			x.wantUntouched()
		})
	}
}

func TestHandle_NeedsAHostForEveryChange(t *testing.T) {
	for _, verb := range []protocol.Verb{
		protocol.VerbPause, protocol.VerbResumePolling, protocol.VerbConfigBegin, protocol.VerbConfigFinish,
	} {
		t.Run(string(verb), func(t *testing.T) {
			x := newFixture(t).seed()
			d := x.deps()
			d.Host = nil
			line, exit := admission.Handle(t.Context(), d, encode(t, example[protocol.AdminCommand](t, "AdminCommand/"+string(verb))))
			reply, err := protocol.Decode[protocol.Reply](line)
			must(t, err)
			x.wantRefusal(reply, exit, protocol.CodePrecondition)
			x.wantUntouched()
		})
	}
}

func TestCode_MapsEachError(t *testing.T) {
	for _, tc := range []struct {
		err  error
		code protocol.ErrorCode
	}{
		{delivery.Refusal{Code: protocol.CodeBusy}, protocol.CodeBusy},
		{admission.ErrUnavailable, protocol.CodeEvidenceUnavailable},
		{admission.ErrRefused, protocol.CodeEvidenceRefused},
		{state.ErrUnsafe, protocol.CodeUnsafeState},
		{io.ErrUnexpectedEOF, protocol.CodeInternal},
	} {
		if got := admission.Code(fmt.Errorf("wrapped: %w", tc.err)); got != tc.code {
			t.Errorf("Code(%v) = %s, want %s", tc.err, got, tc.code)
		}
	}
}

func TestCommands_ReportNothingThatTheyCannotSync(t *testing.T) {
	journalDir := filepath.Dir(journalPath("00000002-0000-4000-8000-000000000002", "journal.json"))
	for name, dir := range map[string]string{"journal": journalDir, "fence": filepath.Dir(paths().Fence)} {
		t.Run(name, func(t *testing.T) {
			x := newFixture(t)
			j := x.own()
			j.Phase, j.Outcome, j.Cleanup = protocol.PhaseFailed, protocol.OutcomeFailed, protocol.CleanupDone
			x.putJournal(j)
			x.seed(x.ownerOperation("deploy"))
			x.files.stuck = dir
			reply, exit := x.admin(protocol.AdminCommand{Verb: protocol.VerbStatus})
			x.wantRefusal(reply, exit, protocol.CodeInternal)
			_, err := admission.RefreshStatus(t.Context(), x.deps())
			wantCode(t, err, protocol.CodeInternal)
			c := candidate(x)
			_, err = admission.Enroll(t.Context(), x.deps(), c, hashOf(t, c), string(x.state.Expectation.Epoch))
			wantCode(t, err, protocol.CodeInternal)
			x.wantUntouched()
		})
	}
	t.Run("hold and pause", func(t *testing.T) {
		x := newFixture(t).polling().seed()
		x.files.stuck = filepath.Dir(paths().Fence)
		_, err := admission.Hold(t.Context(), x.deps())
		wantCode(t, err, protocol.CodeInternal)
		reply, exit := x.admin(x.command(protocol.VerbPause))
		x.wantRefusal(reply, exit, protocol.CodeInternal)
		x.wantUntouched()
	})
	t.Run("hold and pause beside the journal", func(t *testing.T) {
		for name, run := range map[string]func(*fixture) error{
			"hold": func(x *fixture) error {
				_, err := admission.Hold(x.t.Context(), x.deps())
				return err
			},
			"pause": func(x *fixture) error {
				if reply, _ := x.admin(x.command(protocol.VerbPause)); reply.Error != protocol.CodeInternal {
					x.t.Errorf("pause = %+v", reply)
				}
				if enabled, changed := x.host.enabled[timer]; enabled || !changed {
					x.t.Error("the timer still runs")
				}
				return io.ErrUnexpectedEOF
			},
		} {
			x := newFixture(t).polling()
			x.putJournal(x.own())
			x.seed(x.ownerOperation("deploy"))
			x.files.stuck = journalDir
			wantCode(t, run(x), protocol.CodeInternal)
			if !x.fence().Delivery.Expectation.Paused {
				t.Errorf("%s did not pause", name)
			}
		}
	})
}
