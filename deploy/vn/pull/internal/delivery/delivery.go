package delivery

import (
	"errors"

	"danny.vn/aboutme/deploy/vn/pull/internal/protocol"
)

var errNotImplemented = errors.New("not implemented")

type Refusal struct{ Code protocol.ErrorCode }

func (r Refusal) Error() string { return string(r.Code) }

type FinishedConfig struct {
	ChangeID     protocol.UUID
	Recovery     *protocol.Binding
	BundleCommit *protocol.SHA
	BundleHash   protocol.Hash
	Applied      bool
}

func Enroll(c protocol.Candidate, epoch protocol.UUID, applied bool) protocol.DeliveryState {
	return protocol.DeliveryState{}
}

func Admit(s protocol.DeliveryState, r protocol.Request, b protocol.Binding) (protocol.DeliveryState, error) {
	return protocol.DeliveryState{}, errNotImplemented
}

func Pause(s protocol.DeliveryState, epoch protocol.UUID, revision uint64) (protocol.DeliveryState, error) {
	return protocol.DeliveryState{}, errNotImplemented
}

func Hold(s protocol.DeliveryState) protocol.DeliveryState {
	return protocol.DeliveryState{}
}

func Resume(s protocol.DeliveryState, epoch protocol.UUID, revision uint64, policy protocol.Hash) (protocol.DeliveryState, error) {
	return protocol.DeliveryState{}, errNotImplemented
}

func BeginConfig(s protocol.DeliveryState, epoch protocol.UUID, revision uint64, c protocol.ConfigChange) (protocol.DeliveryState, error) {
	return protocol.DeliveryState{}, errNotImplemented
}

func FinishConfig(s protocol.DeliveryState, epoch protocol.UUID, revision uint64, f FinishedConfig) (protocol.DeliveryState, error) {
	return protocol.DeliveryState{}, errNotImplemented
}

func Commit(s protocol.DeliveryState, c protocol.Completion) (protocol.DeliveryState, error) {
	return protocol.DeliveryState{}, errNotImplemented
}

func Release(s protocol.DeliveryState, b protocol.Binding) (protocol.DeliveryState, error) {
	return protocol.DeliveryState{}, errNotImplemented
}
