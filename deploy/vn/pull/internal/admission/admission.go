package admission

import (
	"context"
	"errors"
	"io"
	"time"

	"danny.vn/aboutme/deploy/vn/pull/internal/protocol"
	"danny.vn/aboutme/deploy/vn/pull/internal/state"
)

var errNotImplemented = errors.New("not implemented")

type Measured struct {
	Candidate    protocol.Candidate
	Applied      bool
	ReleaseJSON  []byte
	TrackedFloor protocol.Tag
	ClockSynced  bool
	Quiet        bool
	Consistent   bool
}

type Host interface {
	Measure(context.Context) (Measured, error)
	Inputs(context.Context) (protocol.Baseline, error)
	Marker(context.Context) (bool, error)
	SetEnabled(ctx context.Context, unit string, enabled bool) error
	Active(ctx context.Context, unit string) (bool, error)
}

type Deps struct {
	Store    *state.Store
	Evidence EvidenceSource
	Host     Host
	Policy   protocol.Policy
	Now      func() time.Time
	Random   io.Reader
}

func Admit(context.Context, Deps, protocol.Request) (protocol.Binding, error) {
	return protocol.Binding{}, errNotImplemented
}

func Enroll(ctx context.Context, d Deps, c protocol.Candidate, confirm protocol.Hash, replace string) (protocol.Expectation, error) {
	return protocol.Expectation{}, errNotImplemented
}

func Unenroll(context.Context, Deps, protocol.UUID) error { return errNotImplemented }

func Hold(context.Context, Deps) (bool, error) { return false, errNotImplemented }

func Handle(context.Context, Deps, []byte) (reply []byte, exit int) {
	return nil, 1
}
