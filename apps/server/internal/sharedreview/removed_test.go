package sharedreview

import (
	"context"
	"errors"
	"sync/atomic"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
)

func (f *fixture) received(t *testing.T, resume target) Received {
	t.Helper()
	received, err := f.service.ListReceived(t.Context(), resume.owner, resume.id)
	if err != nil {
		t.Fatal(err)
	}
	return received
}

func (f *fixture) deleteWritten(t *testing.T, writer, review uuid.UUID) {
	t.Helper()
	if err := f.service.DeleteWritten(t.Context(), writer, review); err != nil {
		t.Fatal(err)
	}
}

func TestRemove_LeavesTheOwnerARowWithoutText(t *testing.T) {
	f := newFixture(t)
	resume, first, second := f.open(t, f.user(t)), f.user(t), f.user(t)
	byWriter := f.save(t, first, resume.slug, note("One"), create())
	byOwner := f.save(t, second, resume.slug, note("Two"), create())
	created := f.clock
	f.clock = f.clock.Add(time.Hour)
	f.deleteWritten(t, first, byWriter.ID)
	f.clock = f.clock.Add(time.Hour)
	if err := f.service.DeleteReceived(t.Context(), resume.owner, resume.id, byOwner.ID); err != nil {
		t.Fatal(err)
	}
	want := []Removal{
		{ID: byOwner.ID, ReviewerName: "Typed name", By: RemovedByOwner, CreatedAt: created, RemovedAt: created.Add(2 * time.Hour)},
		{ID: byWriter.ID, ReviewerName: "Typed name", By: RemovedByWriter, CreatedAt: created, RemovedAt: created.Add(time.Hour)},
	}
	received := f.received(t, resume)
	if len(received.Reviews) != 0 || len(received.Removed) != 2 || received.Removed[0] != want[0] || received.Removed[1] != want[1] {
		t.Fatalf("received = %+v, want %+v", received, want)
	}
	if got := f.count(t, "SELECT count(*) FROM resume_reviews WHERE resume_id = $1", resume.id) +
		f.count(t, "SELECT count(*) FROM resume_review_comments WHERE review_id = ANY($1)", []uuid.UUID{byWriter.ID, byOwner.ID}); got != 0 {
		t.Fatalf("a removal kept %d review or comment rows", got)
	}
	if got := f.count(t, `SELECT count(*) FROM information_schema.columns WHERE table_name = 'review_removals'
		AND column_name NOT IN ('id', 'resume_id', 'reviewer_id', 'reviewer_name', 'removed_by', 'created_at', 'removed_at')`); got != 0 {
		t.Fatalf("a removal holds %d more columns", got)
	}
	if counts, err := f.service.Counts(t.Context(), resume.owner); err != nil || len(counts) != 0 {
		t.Fatalf("counts = %+v error = %v, want no removed review counted", counts, err)
	}
	for _, writer := range []uuid.UUID{first, second} {
		if written, err := f.service.ListWritten(t.Context(), writer); err != nil || len(written) != 0 {
			t.Fatalf("the writer's list = %+v error = %v", written, err)
		}
	}
	f.clock = created.Add(time.Hour + RemovalAge - time.Microsecond)
	if got := len(f.received(t, resume).Removed); got != 2 {
		t.Fatalf("removed rows just before 7 days = %d, want 2", got)
	}
	f.clock = created.Add(time.Hour + RemovalAge)
	if got := f.received(t, resume).Removed; len(got) != 1 || got[0].ID != byOwner.ID {
		t.Fatalf("removed rows at 7 days = %+v, want the later one", got)
	}
	if err := f.service.Block(t.Context(), resume.owner, resume.id, byWriter.ID); !errors.Is(err, ErrNotFound) {
		t.Fatalf("block at 7 days = %v, want ErrNotFound", err)
	}
}

func TestRemove_OnlyTheOwnerReachesARemovedReview(t *testing.T) {
	f := newFixture(t)
	resume, writer := f.open(t, f.user(t)), f.user(t)
	sibling := f.open(t, resume.owner)
	review := f.save(t, writer, resume.slug, note("One"), create())
	f.deleteWritten(t, writer, review.ID)
	if got := len(f.received(t, sibling).Removed); got != 0 {
		t.Fatalf("another resume lists %d removed rows", got)
	}
	for _, tc := range []struct {
		name          string
		owner, resume uuid.UUID
		want          error
	}{
		{"the writer", writer, resume.id, ErrResumeNotFound},
		{"a stranger", f.user(t), resume.id, ErrResumeNotFound},
		{"another resume of the owner", resume.owner, sibling.id, ErrNotFound},
	} {
		if err := f.service.Block(t.Context(), tc.owner, tc.resume, review.ID); !errors.Is(err, tc.want) {
			t.Errorf("%s: block = %v, want %v", tc.name, err, tc.want)
		}
	}
	if _, err := f.service.ListReceived(t.Context(), writer, resume.id); !errors.Is(err, ErrResumeNotFound) {
		t.Errorf("the writer's list of the resume = %v, want ErrResumeNotFound", err)
	}
	if err := f.service.DeleteReceived(t.Context(), resume.owner, resume.id, review.ID); !errors.Is(err, ErrNotFound) {
		t.Errorf("deleting a removed review = %v, want ErrNotFound", err)
	}
	if err := f.service.DeleteWritten(t.Context(), writer, review.ID); !errors.Is(err, ErrNotFound) {
		t.Errorf("the writer deleting it again = %v, want ErrNotFound", err)
	}
	if _, err := f.service.GetWritten(t.Context(), writer, review.ID); !errors.Is(err, ErrNotFound) {
		t.Errorf("the writer reading it = %v, want ErrNotFound", err)
	}
}

func TestRemove_OwnerBlocksTheWriterWhoDeletedFirst(t *testing.T) {
	f := newFixture(t)
	resume, writer := f.open(t, f.user(t)), f.user(t)
	sibling := f.open(t, resume.owner)
	review := f.save(t, writer, resume.slug, note("One"), create())
	other := f.save(t, writer, sibling.slug, note("Two"), create())
	f.deleteWritten(t, writer, review.ID)
	for range 2 {
		if err := f.service.Block(t.Context(), resume.owner, resume.id, review.ID); err != nil {
			t.Fatal(err)
		}
	}
	if blocks, err := f.service.ListBlocks(t.Context(), resume.owner); err != nil || len(blocks) != 1 || blocks[0].Name != "Typed name" {
		t.Fatalf("blocks = %+v error = %v", blocks, err)
	}
	if _, err := f.service.GetWritten(t.Context(), writer, other.ID); !errors.Is(err, ErrNotFound) {
		t.Fatalf("the writer's other review = %v, want ErrNotFound", err)
	}
	for _, slug := range []string{resume.slug, sibling.slug} {
		if _, err := f.service.Save(t.Context(), writer, slug, note("Again"), create()); !errors.Is(err, ErrUnavailable) {
			t.Fatalf("save after the block = %v, want ErrUnavailable", err)
		}
	}
	for _, listed := range []target{resume, sibling} {
		if got := f.received(t, listed); len(got.Reviews) != 0 || len(got.Removed) != 0 {
			t.Fatalf("a blocked writer still shows: %+v", got)
		}
	}
	if got := f.count(t, "SELECT count(*) FROM review_removals WHERE reviewer_id = $1", writer); got != 2 {
		t.Fatalf("stored removals = %d, want 2", got)
	}
}

func TestRemove_DeletingResetsNoLimit(t *testing.T) {
	f := newFixture(t)
	writer, resume := f.user(t), f.open(t, f.user(t))
	for i := range MaxNewPerDay {
		review := f.save(t, writer, resume.slug, note("One"), create())
		if i%2 == 0 {
			f.deleteWritten(t, writer, review.ID)
		} else if err := f.service.DeleteReceived(t.Context(), resume.owner, resume.id, review.ID); err != nil {
			t.Fatal(err)
		}
	}
	if err := f.saver(t, writer, resume.slug)(); !errors.Is(err, ErrDailyLimit) {
		t.Fatalf("save after ten created and deleted = %v, want ErrDailyLimit", err)
	}
	f.clock = f.clock.Add(24 * time.Hour)
	f.save(t, writer, resume.slug, note("One"), create())
}

func TestRemove_CountsTowardTheWritersFifty(t *testing.T) {
	f := newFixture(t)
	writer, resume := f.user(t), f.open(t, f.user(t))
	f.seedWritten(t, writer, MaxPerWriter-1, f.clock.Add(-48*time.Hour))
	old := f.seedReview(t, resume.id, writer, f.clock.Add(-48*time.Hour), f.clock.Add(-48*time.Hour))
	f.deleteWritten(t, writer, old)
	if err := f.saver(t, writer, resume.slug)(); !errors.Is(err, ErrAccountFull) {
		t.Fatalf("save with 49 standing and one removed = %v, want ErrAccountFull", err)
	}
	f.clock = f.clock.Add(RemovalAge)
	f.save(t, writer, resume.slug, note("One"), create())
}

func TestRemove_BothSidesAtOnceLeaveOneRow(t *testing.T) {
	f := newFixture(t)
	resume, writer := f.open(t, f.user(t)), f.user(t)
	review := f.save(t, writer, resume.slug, note("One"), create())
	requireOneRefusal(t, race(
		func() error { return f.service.DeleteWritten(t.Context(), writer, review.ID) },
		func() error { return f.service.DeleteReceived(t.Context(), resume.owner, resume.id, review.ID) },
	), ErrNotFound)
	if got := f.count(t, "SELECT count(*) FROM review_removals WHERE resume_id = $1", resume.id); got != 1 {
		t.Fatalf("stored removals = %d, want 1", got)
	}
}

func TestRemove_WaitsForAResumeDeleteWithoutHoldingTheReview(t *testing.T) {
	f := newFixture(t)
	resume, writer := f.open(t, f.user(t)), f.user(t)
	review := f.save(t, writer, resume.slug, note("One"), create())
	ctx, cancel := context.WithTimeout(t.Context(), 20*time.Second)
	defer cancel()
	tx, err := f.pool.Begin(ctx)
	if err != nil {
		t.Fatal(err)
	}
	defer func() {
		if rollbackErr := tx.Rollback(context.WithoutCancel(ctx)); rollbackErr != nil && !errors.Is(rollbackErr, pgx.ErrTxClosed) {
			t.Error(rollbackErr)
		}
	}()
	q := f.q.WithTx(tx)
	if _, err = q.LockResumeWithReviews(ctx, resume.id); err != nil {
		t.Fatal(err)
	}
	done := make(chan error, 1)
	go func() { done <- f.service.DeleteWritten(ctx, writer, review.ID) }()
	f.waitForWaiter(ctx, t, tx)
	if _, err = tx.Exec(ctx, "SET LOCAL lock_timeout = '2s'"); err != nil {
		t.Fatal(err)
	}
	if _, err = q.LockReviewsOfResume(ctx, resume.id); err != nil {
		t.Fatalf("the resume delete cannot lock the review: %v", err)
	}
	if _, err = tx.Exec(ctx, "DELETE FROM resumes WHERE id = $1", resume.id); err != nil {
		t.Fatal(err)
	}
	if err = tx.Commit(ctx); err != nil {
		t.Fatal(err)
	}
	if err = <-done; !errors.Is(err, ErrNotFound) {
		t.Fatalf("the writer's delete = %v, want ErrNotFound", err)
	}
}

func TestBlock_SeesAReviewDeletedWhileItWaited(t *testing.T) {
	f := newFixture(t)
	resume, writer := f.open(t, f.user(t)), f.user(t)
	review := f.save(t, writer, resume.slug, note("One"), create())
	var calls atomic.Int32
	f.service.beforeLocks = func() {
		if calls.Add(1) == 1 {
			f.deleteWritten(t, writer, review.ID)
		}
	}
	if err := f.service.Block(t.Context(), resume.owner, resume.id, review.ID); err != nil {
		t.Fatal(err)
	}
	if got := f.count(t, "SELECT count(*) FROM review_blocks WHERE owner_id = $1 AND blocked_id = $2", resume.owner, writer); got != 1 {
		t.Fatalf("blocks = %d, want 1", got)
	}
}
