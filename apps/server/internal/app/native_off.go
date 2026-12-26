package app

import (
	"context"
	"errors"
	"log/slog"
	"time"

	"github.com/jackc/pgx/v5/pgconn"

	"danny.vn/aboutme/apps/server/internal/auth"
	"danny.vn/aboutme/apps/server/internal/config"
)

const (
	nativeOffAttempt = time.Minute
	nativeOffRetry   = time.Minute
)

func EndNativeSessionsWhenOff(ctx context.Context, cfg config.Config, logger *slog.Logger, sessions *auth.SessionManager) <-chan struct{} {
	done := make(chan struct{})
	if cfg.NativeApp.Enabled {
		close(done)
		return done
	}
	go func() {
		defer close(done)
		endNativeSessions(ctx, logger, sessions.EndNativeSessions, nativeOffAttempt, nativeOffRetry)
	}()
	return done
}

func endNativeSessions(ctx context.Context, logger *slog.Logger, end func(context.Context) (int64, error), attempt, retry time.Duration) {
	for {
		attemptCtx, cancel := context.WithTimeout(ctx, attempt)
		ended, err := end(attemptCtx)
		cancel()
		if err == nil {
			logger.InfoContext(ctx, "native app access is off", "ended_sessions", ended)
			return
		}
		if ctx.Err() != nil {
			return
		}
		attrs := []any{"ended_sessions", ended, "timed_out", errors.Is(err, context.DeadlineExceeded)}
		var pgErr *pgconn.PgError
		if errors.As(err, &pgErr) {
			attrs = append(attrs, "sqlstate", pgErr.Code)
		}
		logger.ErrorContext(ctx, "ending native app sessions failed; retrying", attrs...)
		select {
		case <-ctx.Done():
			return
		case <-time.After(retry):
		}
	}
}
