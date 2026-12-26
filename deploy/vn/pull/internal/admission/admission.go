package admission

import (
	"context"
	"io"
	"time"

	"danny.vn/aboutme/deploy/vn/pull/internal/protocol"
	"danny.vn/aboutme/deploy/vn/pull/internal/state"
)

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
	Unit(ctx context.Context, name string) (protocol.QuiescenceUnit, error)
	Versions(context.Context) (protocol.Versions, error)
}

type Deps struct {
	Store    *state.Store
	Evidence EvidenceSource
	Sessions SessionSource
	Host     Host
	Policy   protocol.Policy
	Now      func() time.Time
	Random   io.Reader
}
