package sharedreview

import (
	"errors"
	"sync"
	"testing"
	"time"

	"github.com/google/uuid"
)

func race(first, second func() error) []error {
	results := make([]error, 2)
	var group sync.WaitGroup
	group.Go(func() { results[0] = first() })
	group.Go(func() { results[1] = second() })
	group.Wait()
	return results
}

func requireOneRefusal(t *testing.T, results []error, want error) {
	t.Helper()
	if (results[0] == nil) == (results[1] == nil) || !errors.Is(errors.Join(results...), want) {
		t.Fatalf("results = %v, want one success and one %v", results, want)
	}
}

func (f *fixture) saver(t *testing.T, writer uuid.UUID, slug string) func() error {
	t.Helper()
	return func() error {
		_, err := f.service.Save(t.Context(), writer, slug, note("One"), create())
		return err
	}
}

func TestLimits_ResumeTakesFiftyStandingReviews(t *testing.T) {
	f := newFixture(t)
	resume := f.open(t, f.user(t))
	f.seedReviews(t, resume.id, MaxPerResume-1, f.clock.Add(-time.Hour), f.clock.Add(-time.Hour))
	f.seedReview(t, resume.id, f.user(t), f.clock.Add(-MaxAge), f.clock.Add(-MaxAge))
	requireOneRefusal(t, race(f.saver(t, f.user(t), resume.slug), f.saver(t, f.user(t), resume.slug)), ErrUnavailable)
	if _, err := f.service.Target(t.Context(), f.user(t), resume.slug); !errors.Is(err, ErrUnavailable) {
		t.Fatalf("reading a full resume = %v, want ErrUnavailable", err)
	}
	var writer uuid.UUID
	if err := f.pool.QueryRow(t.Context(), "SELECT reviewer_id FROM resume_reviews WHERE resume_id = $1 AND updated_at = $2 LIMIT 1", resume.id, f.clock.Add(-time.Hour)).Scan(&writer); err != nil {
		t.Fatal(err)
	}
	if edited := f.save(t, writer, resume.slug, note("Edited"), at(1)); edited.Revision != 2 {
		t.Fatalf("editing on a full resume = %+v", edited)
	}
}

func (f *fixture) seedWritten(t *testing.T, writer uuid.UUID, count int, created time.Time) {
	t.Helper()
	for range (count + 2) / 3 {
		owner := f.user(t)
		for range min(3, count) {
			f.seedReview(t, f.open(t, owner).id, writer, created, created)
			count--
		}
	}
}

func TestLimits_AccountCreatesTenReviewsADay(t *testing.T) {
	f := newFixture(t)
	writer := f.user(t)
	f.seedWritten(t, writer, MaxNewPerDay-1, f.clock.Add(-24*time.Hour+time.Microsecond))
	f.seedWritten(t, writer, 1, f.clock.Add(-24*time.Hour))
	first, second := f.open(t, f.user(t)), f.open(t, f.user(t))
	requireOneRefusal(t, race(f.saver(t, writer, first.slug), f.saver(t, writer, second.slug)), ErrDailyLimit)
}

func TestLimits_AccountKeepsFiftyStandingReviews(t *testing.T) {
	f := newFixture(t)
	writer := f.user(t)
	f.seedWritten(t, writer, MaxPerWriter-1, f.clock.Add(-48*time.Hour))
	f.seedWritten(t, writer, 1, f.clock.Add(-MaxAge))
	first, second := f.open(t, f.user(t)), f.open(t, f.user(t))
	requireOneRefusal(t, race(f.saver(t, writer, first.slug), f.saver(t, writer, second.slug)), ErrAccountFull)
}

func TestLimits_OwnerKeepsTwoHundredBlocks(t *testing.T) {
	f := newFixture(t)
	owner := f.user(t)
	resume := f.open(t, owner)
	for range MaxBlocks - 1 {
		f.exec(t, "INSERT INTO review_blocks (owner_id, blocked_id, blocked_name, created_at) VALUES ($1, $2, 'Seeded', $3)", owner, f.user(t), f.clock)
	}
	block := func(review uuid.UUID) func() error {
		return func() error { return f.service.Block(t.Context(), owner, resume.id, review) }
	}
	first := f.seedReview(t, resume.id, f.user(t), f.clock, f.clock)
	second := f.seedReview(t, resume.id, f.user(t), f.clock, f.clock)
	requireOneRefusal(t, race(block(first), block(second)), ErrBlockLimit)
	if got := f.count(t, "SELECT count(*) FROM resume_reviews WHERE resume_id = $1", resume.id); got != 1 {
		t.Fatalf("reviews after one refused block = %d, want 1", got)
	}
}
