package delivery_test

import (
	"encoding/json/jsontext"
	"encoding/json/v2"
	"errors"
	"os"
	"reflect"
	"testing"

	"danny.vn/aboutme/deploy/vn/pull/internal/delivery"
	"danny.vn/aboutme/deploy/vn/pull/internal/protocol"
)

const (
	epoch      = protocol.UUID("00000001-0000-4000-8000-000000000001")
	otherEpoch = protocol.UUID("00000009-0000-4000-8000-000000000009")
	changeID   = protocol.UUID("00000003-0000-4000-8000-000000000003")
	now        = protocol.Time("2026-12-25T01:10:00Z")
	newCommit  = protocol.SHA("0808080808080808080808080808080808080808")
)

type fixture struct {
	policy    protocol.Policy
	installed protocol.Installed
	request   protocol.Request
}

func load(tb testing.TB) fixture {
	tb.Helper()
	raw, err := os.ReadFile("../protocol/testdata/examples.json")
	if err != nil {
		tb.Fatal(err)
	}
	var examples map[string]jsontext.Value
	if err := json.Unmarshal(raw, &examples); err != nil {
		tb.Fatal(err)
	}
	return fixture{
		installed: decode[protocol.Installed](tb, examples["Installed"]),
		request:   decode[protocol.Request](tb, examples["Request"]),
	}
}

func decode[T any](tb testing.TB, raw []byte) T {
	tb.Helper()
	value, err := protocol.DecodeEmbedded[T](raw)
	if err != nil {
		tb.Fatal(err)
	}
	return value
}

func hash(tb testing.TB, v any) protocol.Hash {
	tb.Helper()
	h, err := protocol.HashOf(v)
	if err != nil {
		tb.Fatal(err)
	}
	return h
}

func clone[T any](tb testing.TB, v T) T {
	tb.Helper()
	raw, err := protocol.Encode(v)
	if err != nil {
		tb.Fatalf("%T does not encode: %v", v, err)
	}
	out, err := protocol.Decode[T](raw)
	if err != nil {
		tb.Fatal(err)
	}
	return out
}

func with[T any](v T, edits ...func(*T)) T {
	for _, edit := range edits {
		edit(&v)
	}
	return v
}

func ptr[T any](v T) *T { return &v }

func proofHash(n byte) protocol.Hash { return protocol.HashBytes([]byte{n}) }

func proofs(n int) []protocol.Hash {
	out := []protocol.Hash{}
	for i := range n {
		out = append(out, proofHash(byte(i)))
	}
	return out
}

func (f fixture) idle() protocol.DeliveryState {
	installed := f.installed
	installed.ConfigRevision, installed.AppliedConfigRevision = 3, 3
	return protocol.DeliveryState{
		Schema: protocol.SchemaVersion,
		Expectation: protocol.Expectation{
			Epoch: epoch, Generation: 6, Revision: 9, Paused: true, Installed: installed,
		},
	}
}

func (f fixture) requestFor(tb testing.TB, s protocol.DeliveryState, mode protocol.Mode) protocol.Request {
	tb.Helper()
	installed := s.Expectation.Installed
	r := f.request
	r.Epoch = s.Expectation.Epoch
	r.Generation = protocol.ID(s.Expectation.Generation + 1)
	r.ExpectedState = hash(tb, s.Expectation)
	r.Authorization = protocol.Authorization{Kind: protocol.AuthorizationSSH}
	r.Mode = mode
	switch mode {
	case protocol.ModeRollback:
		r.Release.Tag = installed.MinimumTag
		r.Compatibility.RollbackEvidenceHash = ptr(proofHash(99))
	case protocol.ModeActivate:
		r.Release = installed.Release
		r.Images.Server.AMD64Digest = installed.Server
		r.Images.Web.AMD64Digest = installed.Web
		r.Images.Caddy.AMD64Digest = installed.Caddy
		r.Observer = protocol.Observer{Action: protocol.ObserverKeep, Image: installed.Observer}
	}
	return r
}

func bind(tb testing.TB, r protocol.Request) protocol.Binding {
	tb.Helper()
	return protocol.Binding{
		DeploymentID: "00000002-0000-4000-8000-000000000002", RequestHash: hash(tb, r), Generation: r.Generation,
	}
}

func (f fixture) owned(tb testing.TB, mode protocol.Mode) (protocol.DeliveryState, protocol.Journal) {
	tb.Helper()
	s := f.idle()
	r := f.requestFor(tb, s, mode)
	b := bind(tb, r)
	next, err := delivery.Admit(s, r, b)
	if err != nil {
		tb.Fatal(err)
	}
	return next, delivery.NewJournal(r, b, s.Expectation.Installed, delivery.Claims(r).Installs(f.policy, mode, s.Expectation.Installed), now)
}

func (f fixture) target(r protocol.Request) protocol.Installed {
	out := f.installed
	out.Release = r.Release
	out.Server, out.Web, out.Caddy = r.Images.Server.AMD64Digest, r.Images.Web.AMD64Digest, r.Images.Caddy.AMD64Digest
	out.Observer = r.Observer.Image
	out.BundleCommit, out.BundleHash = r.Coordinator.Commit, r.Coordinator.BundleHash
	if r.Mode != protocol.ModeRollback {
		out.Maintenance = protocol.ObserverState{Tag: r.Release.Tag, SourceCommit: r.Release.SourceCommit, Digest: out.Caddy}
	}
	out.ConfigRevision, out.AppliedConfigRevision = 3, 3
	return out
}

func (f fixture) repair(tag protocol.Tag) protocol.Recovery {
	proposed := f.target(f.request)
	proposed.Release.Tag = tag
	proposed.Release.SourceCommit = newCommit
	proposed.Maintenance = protocol.ObserverState{Tag: tag, SourceCommit: newCommit, Digest: proposed.Caddy}
	if tag.Compare(f.installed.Release.Tag) < 0 {
		proposed.Maintenance = f.installed.Maintenance
	}
	return protocol.Recovery{
		Action: protocol.ActionSettleRepaired, EvidenceHash: proofHash(90), ProposedInstalled: &proposed,
	}
}

func (f fixture) returning() protocol.Recovery {
	proposed := f.installed
	proposed.ConfigRevision, proposed.AppliedConfigRevision = 3, 3
	return protocol.Recovery{
		Action: protocol.ActionSettleRepaired, EvidenceHash: proofHash(91), ProposedInstalled: &proposed,
	}
}

func plain(action protocol.RecoveryAction) protocol.Recovery {
	return protocol.Recovery{Action: action, EvidenceHash: proofHash(92)}
}

func executor(attempt uint64) protocol.Executor {
	return protocol.Executor{
		BootID: "00000004-0000-4000-8000-000000000004", InvocationID: string(rune('a' + attempt%26)),
		RecoveryAttempt: attempt,
	}
}

func running(phase protocol.Phase, edits ...func(*protocol.Journal)) func(*protocol.Journal) {
	return func(j *protocol.Journal) {
		j.Executor = ptr(executor(0))
		j.Phase = phase
		for _, edit := range edits {
			edit(j)
		}
	}
}

func recovering(r protocol.Recovery, edits ...func(*protocol.Journal)) func(*protocol.Journal) {
	return func(j *protocol.Journal) {
		j.Executor = ptr(executor(1))
		j.Phase = protocol.PhaseRecovering
		j.Recovery = &r
		for _, edit := range edits {
			edit(j)
		}
	}
}

func proved(n int) func(*protocol.Journal) {
	return func(j *protocol.Journal) { j.Proofs = proofs(n) }
}

func pending(step protocol.Step) func(*protocol.Journal) {
	return func(j *protocol.Journal) { j.PendingStep = &step }
}

func cleaned(c protocol.Cleanup) func(*protocol.Journal) {
	return func(j *protocol.Journal) { j.Cleanup = c }
}

func did(steps ...protocol.Step) func(*protocol.Journal) {
	return func(j *protocol.Journal) { j.FinishedSteps = append([]protocol.Step{}, steps...) }
}

func quiesced(j *protocol.Journal) { j.QuiesceIntent = true }

type stateCase struct {
	name string
	from protocol.DeliveryState
	call func(protocol.DeliveryState) (protocol.DeliveryState, error)
	code protocol.ErrorCode
}

type journalCase struct {
	name string
	from protocol.Journal
	call func(protocol.Journal) (protocol.Journal, error)
	code protocol.ErrorCode
	want func(*protocol.Journal)
}

func refusal(tb testing.TB, err error) protocol.ErrorCode {
	tb.Helper()
	if err == nil {
		return ""
	}
	var refused delivery.Refusal
	if !errors.As(err, &refused) {
		tb.Fatalf("error %v is not a Refusal", err)
	}
	if refused.Error() != string(refused.Code) || refused.Code.Validate() != nil {
		tb.Fatalf("refusal %v has no valid code", err)
	}
	return refused.Code
}

func requireStates(t *testing.T, cases []stateCase) {
	t.Helper()
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			before := clone(t, tc.from)
			got, err := tc.call(tc.from)
			if code := refusal(t, err); code != tc.code {
				t.Fatalf("refusal = %q, want %q", code, tc.code)
			}
			if !reflect.DeepEqual(tc.from, before) {
				t.Error("the input changed")
			}
			if err != nil && !reflect.DeepEqual(got, protocol.DeliveryState{}) {
				t.Error("a refusal returned a state")
			}
			if err == nil {
				clone(t, got)
			}
		})
	}
}

func requireJournals(t *testing.T, cases []journalCase) {
	t.Helper()
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			before := clone(t, tc.from)
			got, err := tc.call(tc.from)
			if code := refusal(t, err); code != tc.code {
				t.Fatalf("refusal = %q, want %q", code, tc.code)
			}
			if !reflect.DeepEqual(tc.from, before) {
				t.Error("the input changed")
			}
			want := protocol.Journal{}
			if tc.code == "" {
				want = before
				if tc.want != nil {
					tc.want(&want)
				}
				clone(t, got)
			}
			if !reflect.DeepEqual(got, want) {
				t.Errorf("got  %+v\nwant %+v", got, want)
			}
		})
	}
}
