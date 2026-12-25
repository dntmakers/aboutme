package admission

import (
	"context"
	"errors"
	"time"

	"danny.vn/aboutme/deploy/vn/pull/internal/protocol"
)

const sessionLifetime = 10 * time.Minute

var ErrNoSession = errors.New("admission: no attendance session")

type SessionSource interface {
	ForRequest(ctx context.Context, request protocol.Hash) (protocol.Attendance, error)
}

type NoSessions struct{}

func (NoSessions) ForRequest(context.Context, protocol.Hash) (protocol.Attendance, error) {
	return protocol.Attendance{}, ErrNoSession
}

func armed(a protocol.Attendance, r protocol.Request, b protocol.Binding, now time.Time) error {
	created, createdErr := a.CreatedAt.Instant()
	until, untilErr := a.AdmitUntil.Instant()
	named := a.Validate() == nil && a.Epoch == r.Epoch && a.Generation == r.Generation && a.RequestHash == b.RequestHash
	open := createdErr == nil && untilErr == nil && !created.After(now) && now.Before(until) &&
		until.Sub(created) <= sessionLifetime
	return refuseUnless(named && open, protocol.CodePrecondition)
}
