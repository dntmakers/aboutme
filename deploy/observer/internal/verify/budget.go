package verify

import (
	"slices"
	"time"
)

const (
	apiRequestsPerHour = 12
	uncheckedWait      = 10 * time.Minute
)

type budget struct{ spent []time.Time }

func (b *budget) take(now time.Time) bool {
	b.spent = slices.DeleteFunc(b.spent, func(at time.Time) bool { return now.Sub(at) >= time.Hour })
	if len(b.spent) >= apiRequestsPerHour {
		return false
	}
	b.spent = append(b.spent, now)
	return true
}

type waits map[string]time.Time

func (w waits) until(digest string, now time.Time) bool { return now.Before(w[digest]) }

func (w waits) set(digest string, now time.Time) {
	for d, at := range w {
		if !now.Before(at) {
			delete(w, d)
		}
	}
	w[digest] = now.Add(uncheckedWait)
}
