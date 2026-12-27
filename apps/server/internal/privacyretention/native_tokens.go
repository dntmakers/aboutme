package privacyretention

import (
	"context"
	"time"

	"danny.vn/aboutme/apps/server/internal/store"
)

type nativeTokenLimits struct {
	pairs    int32
	sessions int32
	run      int64
}

func deleteEndedNativeTokens(ctx context.Context, q *store.Queries, now time.Time, pages int64, limits nativeTokenLimits) (total, updatedPages int64, err error) {
	page := store.DeleteEndedNativeSessionTokensPageParams{Now: now, LimitRows: limits.pairs, LimitSessions: limits.sessions}
	for total < limits.run {
		sessions, runErr := q.DeleteEndedNativeSessionTokensPage(ctx, page)
		if runErr != nil {
			return total, pages, runErr
		}
		var deleted int64
		for _, session := range sessions {
			deleted += session.Pairs
			page.FromExpiresAt, page.FromID = session.AbsoluteExpiresAt, session.SessionID
			if deleted == int64(limits.pairs) {
				break
			}
		}
		total += deleted
		if deleted > 0 {
			pages++
		}
		if deleted < int64(limits.pairs) && len(sessions) < int(limits.sessions) {
			return total, pages, nil
		}
	}
	return total, pages, nil
}
