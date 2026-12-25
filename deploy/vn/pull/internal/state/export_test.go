//go:build unix

package state

import "danny.vn/aboutme/deploy/vn/pull/internal/protocol"

func OSOwnedBy(uid uint32) Files { return osFiles{uid: uid} }

func SetView(s *Store, view func(protocol.DeliveryState, *protocol.Journal, protocol.Time) (protocol.Status, error)) {
	s.view = view
}
