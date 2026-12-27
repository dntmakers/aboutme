package app

import (
	"bytes"
	"context"
	"fmt"
	"log/slog"
	"strings"
	"testing"
	"time"

	"github.com/jackc/pgx/v5/pgconn"
)

func runNativeOff(t *testing.T, end func(context.Context) (int64, error)) string {
	t.Helper()
	ctx, cancel := context.WithTimeout(t.Context(), 5*time.Second)
	defer cancel()
	var logs bytes.Buffer
	endNativeSessions(ctx, slog.New(slog.NewTextHandler(&logs, nil)), end, 20*time.Millisecond, time.Millisecond)
	if ctx.Err() != nil {
		t.Fatalf("the run did not finish; logs: %s", logs.String())
	}
	return logs.String()
}

func TestEndNativeSessions_BoundsAnAttemptThatNeverFinishes(t *testing.T) {
	calls := 0
	logs := runNativeOff(t, func(ctx context.Context) (int64, error) {
		calls++
		if calls == 1 {
			<-ctx.Done()
			return 2, ctx.Err()
		}
		return 1, nil
	})
	if calls != 2 {
		t.Fatalf("attempts = %d, want 2", calls)
	}
	for _, want := range []string{`msg="ending native app sessions failed; retrying" ended_sessions=2 timed_out=true`, `msg="native app access is off" ended_sessions=1`} {
		if !strings.Contains(logs, want) {
			t.Errorf("logs lack %q: %s", want, logs)
		}
	}
}

func TestEndNativeSessions_LogsTheSQLStateAndNoRowData(t *testing.T) {
	calls := 0
	logs := runNativeOff(t, func(context.Context) (int64, error) {
		calls++
		if calls == 1 {
			return 0, fmt.Errorf("auth: revoke native sessions: %w", &pgconn.PgError{Code: "53300", Message: "row-message", Detail: "row-detail"})
		}
		return 0, nil
	})
	if !strings.Contains(logs, "timed_out=false sqlstate=53300") {
		t.Errorf("logs lack the SQL state: %s", logs)
	}
	if strings.Contains(logs, "row-") {
		t.Errorf("logs hold the database's text: %s", logs)
	}
}

func TestEndNativeSessions_StopsQuietlyWithTheServer(t *testing.T) {
	ctx, cancel := context.WithCancel(t.Context())
	var logs bytes.Buffer
	endNativeSessions(ctx, slog.New(slog.NewTextHandler(&logs, nil)), func(ctx context.Context) (int64, error) {
		cancel()
		return 0, ctx.Err()
	}, time.Minute, time.Minute)
	if logs.Len() != 0 {
		t.Fatalf("a stopping server logged: %s", logs.String())
	}
}
