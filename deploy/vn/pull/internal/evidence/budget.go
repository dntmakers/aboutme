package evidence

import (
	"context"
	"errors"
	"io/fs"
	"net/http"
	"path/filepath"
	"slices"
	"strconv"
	"time"

	"danny.vn/aboutme/deploy/vn/pull/internal/protocol"
	"danny.vn/aboutme/deploy/vn/pull/internal/state"
)

const (
	requestsPerHour = 40
	window          = time.Hour + time.Second
	shortestPause   = time.Minute
	lockWait        = 10 * time.Second
)

type Budget struct {
	Schema       uint64          `json:"schema"`
	BlockedUntil *protocol.Time  `json:"blocked_until"`
	Requests     []protocol.Time `json:"requests"`
}

func (b Budget) Validate() error {
	if b.Schema != protocol.SchemaVersion || len(b.Requests) > requestsPerHour {
		return protocol.ErrInvalid
	}
	for _, at := range b.Requests {
		if err := at.Validate(); err != nil {
			return err
		}
	}
	if b.BlockedUntil != nil {
		return b.BlockedUntil.Validate()
	}
	return nil
}

type budget struct {
	records records
	now     func() time.Time
}

func (b budget) take(ctx context.Context) error {
	return b.update(ctx, func(state *Budget, now time.Time) error {
		if err := state.room(1, now); err != nil {
			return err
		}
		state.Requests = append(state.Requests, protocol.NewTime(now))
		return nil
	})
}

func (b budget) require(ctx context.Context, requests int) error {
	return b.update(ctx, func(state *Budget, now time.Time) error { return state.room(requests, now) })
}

func (b budget) block(ctx context.Context, until time.Time) error {
	return b.update(ctx, func(state *Budget, now time.Time) error {
		if latest := now.Add(time.Hour); until.After(latest) {
			until = latest
		}
		current, err := state.blocked()
		if err == nil && until.After(current) {
			at := protocol.NewTime(until.Add(time.Second))
			state.BlockedUntil = &at
		}
		return err
	})
}

func (b Budget) blocked() (time.Time, error) {
	if b.BlockedUntil == nil {
		return time.Time{}, nil
	}
	return b.BlockedUntil.Instant()
}

func (b Budget) room(requests int, now time.Time) error {
	until, err := b.blocked()
	if err != nil {
		return unavailable("request budget", err)
	}
	if now.Before(until) {
		return unavailable("GitHub asked for a pause", nil)
	}
	if len(b.Requests)+requests > requestsPerHour {
		return unavailable("the hourly request budget is spent", nil)
	}
	return nil
}

func (b budget) update(ctx context.Context, change func(*Budget, time.Time) error) error {
	if err := b.records.open(); err != nil {
		return unavailable("request budget", err)
	}
	lock, err := b.records.files.Lock(ctx, filepath.Join(b.records.dir, budgetLock), lockWait)
	if err != nil {
		return unavailable("request budget", err)
	}
	changeErr := b.locked(change)
	if err := lock.Close(); err != nil && changeErr == nil {
		return unavailable("request budget", err)
	}
	return changeErr
}

func (b budget) locked(change func(*Budget, time.Time) error) error {
	now := b.now()
	spent, err := load[Budget](b.records, budgetName)
	switch {
	case err == nil:
	case errors.Is(err, fs.ErrNotExist):
		spent = Budget{Schema: protocol.SchemaVersion, Requests: []protocol.Time{}}
	case state.Damaged(err):
		until := protocol.NewTime(now.Add(time.Hour))
		spent = Budget{Schema: protocol.SchemaVersion, Requests: []protocol.Time{}, BlockedUntil: &until}
	default:
		return unavailable("request budget", err)
	}
	if err := spent.settle(now); err != nil {
		return unavailable("request budget", err)
	}
	changeErr := change(&spent, now)
	if err := b.records.save(budgetName, spent); err != nil && changeErr == nil {
		return unavailable("request budget", err)
	}
	return changeErr
}

func (b *Budget) settle(now time.Time) error {
	kept := []protocol.Time{}
	for _, request := range b.Requests {
		at, err := request.Instant()
		if err != nil {
			return err
		}
		if at.After(now) {
			at = now
		}
		if now.Sub(at) < window {
			kept = append(kept, protocol.NewTime(at))
		}
	}
	slices.Sort(kept)
	b.Requests = kept
	until, err := b.blocked()
	if err != nil {
		return err
	}
	if latest := now.Add(time.Hour + time.Second); until.After(latest) {
		at := protocol.NewTime(latest)
		b.BlockedUntil = &at
	} else if !now.Before(until) {
		b.BlockedUntil = nil
	}
	return nil
}

func pause(status int, h http.Header, now time.Time) (time.Time, bool) {
	limited := status == http.StatusForbidden || status == http.StatusTooManyRequests
	spent := h.Get("X-Ratelimit-Remaining") == "0"
	if !limited && !spent {
		return time.Time{}, false
	}
	until := now.Add(shortestPause)
	if seconds, err := strconv.ParseInt(h.Get("Retry-After"), 10, 32); err == nil && seconds > 0 {
		until = later(until, now.Add(time.Duration(seconds)*time.Second))
	}
	if spent {
		reset, err := strconv.ParseInt(h.Get("X-Ratelimit-Reset"), 10, 64)
		if err != nil {
			return now.Add(time.Hour), true
		}
		until = later(until, time.Unix(reset, 0))
	}
	return until, true
}

func later(a, b time.Time) time.Time {
	if b.After(a) {
		return b
	}
	return a
}
