package oauthsrv

import (
	"testing"

	"danny.vn/aboutme/apps/server/internal/store"
)

func TestListedGrantsKeepsBothKindsWithinTheirLimits(t *testing.T) {
	t.Parallel()
	for _, c := range []struct{ live, gone, wantLive, wantGone int }{
		{0, 0, 0, 0}, {10, 3, 10, 3}, {12, 14, 10, 10}, {0, 11, 0, 10},
	} {
		var rows []store.ListRevocableOAuthGrantsForUserRow
		for range c.live {
			rows = append(rows, store.ListRevocableOAuthGrantsForUserRow{Connected: true})
		}
		for range c.gone {
			rows = append(rows, store.ListRevocableOAuthGrantsForUserRow{})
		}
		live, gone := 0, 0
		for _, row := range listedGrants(rows) {
			if row.Connected {
				live++
			} else {
				gone++
			}
		}
		if live != c.wantLive || gone != c.wantGone {
			t.Errorf("%d live, %d gone listed %d and %d", c.live, c.gone, live, gone)
		}
	}
}
