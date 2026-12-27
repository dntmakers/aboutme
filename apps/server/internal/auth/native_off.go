package auth

import (
	"context"
	"fmt"
	"time"

	"danny.vn/aboutme/apps/server/internal/store"
)

const (
	nativeRevocationPage = 1000
	nativeRevocationWait = 100 * time.Millisecond
)

func (m *SessionManager) EndNativeSessions(ctx context.Context) (int64, error) {
	var ended int64
	for {
		count, err := m.q.RevokeNativeSessionsPage(ctx, store.RevokeNativeSessionsPageParams{Now: m.now(), LimitRows: nativeRevocationPage})
		if err != nil {
			return ended, fmt.Errorf("auth: revoke native sessions: %w", err)
		}
		ended += count
		if count > 0 {
			continue
		}
		left, err := m.q.HasUnrevokedNativeSession(ctx, m.now())
		if err != nil {
			return ended, fmt.Errorf("auth: check native sessions: %w", err)
		}
		if !left {
			return ended, nil
		}
		select {
		case <-ctx.Done():
			return ended, ctx.Err()
		case <-time.After(nativeRevocationWait):
		}
	}
}
