package state_test

import (
	"testing"

	"danny.vn/aboutme/deploy/vn/pull/internal/state"
)

func TestLinuxMountTable(t *testing.T) {
	got, err := state.OS().Mounted("/proc")
	if err != nil || !got {
		t.Fatalf("Mounted(/proc) = %v, %v", got, err)
	}
}
