package evidence

import (
	"errors"
	"net/http"
	"path/filepath"
	"strconv"
	"strings"
	"sync"
	"testing"
	"time"

	"danny.vn/aboutme/deploy/vn/pull/internal/admission"
	"danny.vn/aboutme/deploy/vn/pull/internal/protocol"
)

func (w *world) budget() Budget {
	w.t.Helper()
	raw, found := w.files.Get(filepath.Join(DefaultDir, budgetName))
	if !found {
		w.t.Fatal("no budget")
	}
	b, err := protocol.Decode[Budget](raw)
	if err != nil {
		w.t.Fatal(err)
	}
	return b
}

func (w *world) spend(n int) {
	w.t.Helper()
	for range n {
		if err := w.source.budget.take(w.t.Context()); err != nil {
			w.t.Fatal(err)
		}
	}
}

func TestBudget_StopsAtFortyInARollingHour(t *testing.T) {
	t.Parallel()
	w := newWorld(t, shared)
	w.spend(20)
	w.advance(30 * time.Minute)
	w.spend(20)
	if err := w.source.budget.take(t.Context()); !errors.Is(err, admission.ErrUnavailable) {
		t.Fatalf("request 41: %v", err)
	}
	w.advance(30 * time.Minute)
	if err := w.source.budget.take(t.Context()); err == nil {
		t.Fatal("the hour ended at its last second")
	}
	w.advance(time.Second)
	w.spend(20)
	if err := w.source.budget.take(t.Context()); err == nil {
		t.Fatal("the later half was forgiven too")
	}
}

func TestBudget_SurvivesARestartAndTwoProcesses(t *testing.T) {
	t.Parallel()
	w := newWorld(t, shared)
	w.spend(38)
	w.open()
	var done sync.WaitGroup
	var mu sync.Mutex
	sent := 0
	for range 8 {
		done.Go(func() {
			if w.source.budget.take(t.Context()) == nil {
				mu.Lock()
				sent++
				mu.Unlock()
			}
		})
	}
	done.Wait()
	if sent != 2 {
		t.Errorf("%d requests passed, want 2", sent)
	}
}

func TestForRequest_StartsNoRoundThatTheBudgetCannotFinish(t *testing.T) {
	t.Parallel()
	for _, tc := range []struct {
		name  string
		setup func(*world)
		need  int
	}{{"GitHub", func(*world) {}, 13}, {"SSH", (*world).overSSH, 7}, {"legacy", (*world).legacy, 5}} {
		t.Run(tc.name, func(t *testing.T) {
			w := newWorld(t, shared)
			tc.setup(w)
			if tc.need == 13 {
				if _, err := w.source.ForRequest(t.Context(), w.request); err == nil {
					t.Fatal("no wait")
				}
				w.advance(61 * time.Second)
			}
			before := len(w.requests())
			w.spend(requestsPerHour - before - tc.need + 1)
			if _, err := w.source.ForRequest(t.Context(), w.request); !errors.Is(err, admission.ErrUnavailable) || !strings.Contains(err.Error(), "budget is spent") {
				t.Fatalf("error = %v", err)
			}
			if n := len(w.requests()); n != before {
				t.Fatalf("%d requests were sent", n-before)
			}
			w.advance(time.Hour + time.Second)
			w.spend(requestsPerHour - tc.need)
			if _, err := w.source.ForRequest(t.Context(), w.request); err != nil {
				t.Fatalf("a budget of exactly %d: %v", tc.need, err)
			}
		})
	}
}

func TestBudget_ObeysGitHubsPauses(t *testing.T) {
	t.Parallel()
	at := func(w *world, d time.Duration) string { return strconv.FormatInt(w.now.Add(d).Unix(), 10) }
	for _, tc := range []struct {
		name   string
		status int
		header func(*world, http.Header)
		wait   time.Duration
	}{
		{"no hint", 429, func(*world, http.Header) {}, time.Minute},
		{"retry-after", 403, func(_ *world, h http.Header) { h.Set("Retry-After", "600") }, 10 * time.Minute},
		{"primary limit", 403, func(w *world, h http.Header) {
			h.Set("X-Ratelimit-Remaining", "0")
			h.Set("X-Ratelimit-Reset", at(w, 40*time.Minute))
		}, 40 * time.Minute},
		{"last request of the hour", 200, func(w *world, h http.Header) {
			h.Set("X-Ratelimit-Remaining", "0")
			h.Set("X-Ratelimit-Reset", at(w, 20*time.Minute))
		}, 20 * time.Minute},
		{"malformed reset", 403, func(_ *world, h http.Header) { h.Set("X-Ratelimit-Remaining", "0") }, time.Hour},
		{"far reset", 403, func(w *world, h http.Header) {
			h.Set("X-Ratelimit-Remaining", "0")
			h.Set("X-Ratelimit-Reset", at(w, 100*time.Hour))
		}, time.Hour},
	} {
		t.Run(tc.name, func(t *testing.T) {
			w := newWorld(t, shared)
			w.overSSH()
			w.pages[releaseKey()].status = tc.status
			w.pages[releaseKey()].header = func(h http.Header) { tc.header(w, h) }
			if _, err := w.source.ForRequest(t.Context(), w.request); !errors.Is(err, admission.ErrUnavailable) {
				t.Fatal(err)
			}
			w.pages[releaseKey()].status, w.pages[releaseKey()].header = 0, nil
			sent := len(w.requests())
			w.advance(tc.wait - time.Second)
			w.open()
			if _, err := w.source.ForRequest(t.Context(), w.request); err == nil || !strings.Contains(err.Error(), "asked for a pause") || len(w.requests()) != sent {
				t.Fatalf("before the pause ended: %v", err)
			}
			w.advance(3 * time.Second)
			if _, err := w.source.ForRequest(t.Context(), w.request); err != nil {
				t.Errorf("after the pause: %v", err)
			}
		})
	}
}

func TestBudget_HealsFromADamagedFileAndAWrongClock(t *testing.T) {
	t.Parallel()
	path := filepath.Join(DefaultDir, budgetName)
	t.Run("damaged", func(t *testing.T) {
		w := newWorld(t, shared)
		w.files.Put(path, []byte("{}"), 0o600)
		if err := w.source.budget.take(t.Context()); !errors.Is(err, admission.ErrUnavailable) {
			t.Fatal(err)
		}
		w.advance(time.Hour + time.Second)
		w.spend(1)
	})
	t.Run("clock was ahead", func(t *testing.T) {
		w := newWorld(t, shared)
		w.advance(1000 * time.Hour)
		w.spend(40)
		until := protocol.NewTime(w.now.Add(time.Hour))
		raw, err := protocol.Encode(Budget{Schema: 1, BlockedUntil: &until, Requests: w.budget().Requests})
		if err != nil {
			t.Fatal(err)
		}
		w.files.Put(path, raw, 0o600)
		w.advance(-1000 * time.Hour)
		if err := w.source.budget.take(t.Context()); err == nil {
			t.Fatal("requests from the future were forgotten")
		}
		w.advance(time.Hour + 2*time.Second)
		w.spend(40)
	})
}

func TestBudget_StoresTheRequestBeforeItIsSent(t *testing.T) {
	t.Parallel()
	w := newWorld(t, shared)
	w.overSSH()
	w.pages[releaseKey()].onServe = func() {
		if n := len(w.budget().Requests); n != 1 {
			t.Errorf("%d requests on file while the first is served", n)
		}
	}
	if _, err := w.source.ForRequest(t.Context(), w.request); err != nil {
		t.Fatal(err)
	}
	if n := len(w.budget().Requests); n != len(w.requests()) {
		t.Errorf("%d requests on file, %d sent", n, len(w.requests()))
	}
}

func TestRead_FollowsNoAPIRedirect(t *testing.T) {
	t.Parallel()
	w := newWorld(t, shared)
	w.overSSH()
	w.pages[releaseKey()].status = http.StatusMovedPermanently
	w.pages[releaseKey()].header = func(h http.Header) { h.Set("Location", w.server.URL+apiRoot+w.ciKey(w.remote.main)) }
	w.refuses(admission.ErrUnavailable, "GitHub answered 301")
	if n := len(w.requests()); n != 1 {
		t.Errorf("%d requests", n)
	}
}
