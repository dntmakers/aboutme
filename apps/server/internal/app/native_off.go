package app

import (
	"context"
	"log/slog"
	"time"

	"danny.vn/aboutme/apps/server/internal/auth"
	"danny.vn/aboutme/apps/server/internal/config"
)

const nativeOffRetry = time.Minute

func EndNativeSessionsWhenOff(ctx context.Context, cfg config.Config, logger *slog.Logger, sessions *auth.SessionManager) <-chan struct{} {
	done := make(chan struct{})
	if cfg.NativeApp.Enabled {
		close(done)
		return done
	}
	go func() {
		defer close(done)
		for {
			ended, err := sessions.EndNativeSessions(ctx)
			if err == nil {
				logger.InfoContext(ctx, "native app access is off", "ended_sessions", ended)
				return
			}
			if ctx.Err() != nil {
				return
			}
			logger.ErrorContext(ctx, "ending native app sessions failed; retrying", "ended_sessions", ended)
			select {
			case <-ctx.Done():
				return
			case <-time.After(nativeOffRetry):
			}
		}
	}()
	return done
}
