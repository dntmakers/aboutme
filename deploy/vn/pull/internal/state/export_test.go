//go:build unix

package state

import (
	"golang.org/x/sys/unix"

	"danny.vn/aboutme/deploy/vn/pull/internal/protocol"
)

func SingleFile(uid uint32, st unix.Stat_t) bool { return osFiles{uid: uid}.singleFile(st) }

func OSOwnedBy(uid uint32) Files { return osFiles{uid: uid} }

func SetView(s *Store, view func(protocol.DeliveryState, *protocol.Journal, protocol.Time) (protocol.Status, error)) {
	s.view = view
}
