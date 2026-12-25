package delivery

import "danny.vn/aboutme/deploy/vn/pull/internal/protocol"

func AllowedActions(s protocol.DeliveryState, j protocol.Journal) []protocol.RecoveryAction {
	return nil
}

func View(s protocol.DeliveryState, j *protocol.Journal, now protocol.Time) (protocol.Status, error) {
	return protocol.Status{}, errNotImplemented
}
