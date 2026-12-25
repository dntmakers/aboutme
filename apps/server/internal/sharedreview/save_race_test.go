package sharedreview

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"danny.vn/aboutme/apps/server/internal/resume/docmigrate"
	"danny.vn/aboutme/apps/server/internal/store"
)

type closing struct {
	name  string
	close func(context.Context, *Service, pgx.Tx, target, uuid.UUID, uuid.UUID) error
}

func closings() []closing {
	update := func(set string) func(context.Context, *Service, pgx.Tx, target, uuid.UUID, uuid.UUID) error {
		return func(ctx context.Context, _ *Service, tx pgx.Tx, resume target, _, _ uuid.UUID) error {
			_, err := tx.Exec(ctx, "UPDATE resumes SET "+set+" WHERE id = $1", resume.id)
			return err
		}
	}
	return []closing{
		{"switch off", update("feedback_enabled = false")},
		{"unpublish", update("live = false")},
		{"sign in to view", update("sign_in_to_view = true")},
		{"rename", update("slug = 'renamed-' || left(id::text, 8)")},
		{"block", func(ctx context.Context, s *Service, tx pgx.Tx, resume target, writer, reviewID uuid.UUID) error {
			return s.blockTx(ctx, s.q.WithTx(tx), resume.owner, resume.id, reviewID, writer)
		}},
	}
}

func TestSave_HeldBeforeItsLocksNeverCommitsAfterClosing(t *testing.T) {
	for _, tc := range closings() {
		t.Run(tc.name, func(t *testing.T) {
			f := newFixture(t)
			resume, writer := f.open(t, f.user(t)), f.user(t)
			first := f.save(t, writer, resume.slug, note("One"), create())
			held, err := New(f.pool, docmigrate.NewIdentityProjector(), f.service.now)
			if err != nil {
				t.Fatal(err)
			}
			held.beforeLocks = func() {
				if closeErr := pgx.BeginFunc(t.Context(), f.pool, func(tx pgx.Tx) error {
					return tc.close(t.Context(), f.service, tx, resume, writer, first.ID)
				}); closeErr != nil {
					t.Errorf("close: %v", closeErr)
				}
			}
			if _, err = held.Save(t.Context(), writer, resume.slug, note("Two"), at(1)); !errors.Is(err, ErrUnavailable) {
				t.Fatalf("save after closing = %v, want ErrUnavailable", err)
			}
			f.assertNotSaved(t, resume.id, writer)
		})
	}
}

func TestSave_WaitsForAClosingInFlight(t *testing.T) {
	for _, tc := range closings() {
		t.Run(tc.name, func(t *testing.T) {
			f := newFixture(t)
			resume, writer := f.open(t, f.user(t)), f.user(t)
			first := f.save(t, writer, resume.slug, note("One"), create())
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
			if err = tc.close(ctx, f.service, tx, resume, writer, first.ID); err != nil {
				t.Fatal(err)
			}
			done := make(chan error, 1)
			go func() {
				_, saveErr := f.service.Save(ctx, writer, resume.slug, note("Two"), at(1))
				done <- saveErr
			}()
			f.waitForWaiter(ctx, t, tx)
			if err = tx.Commit(ctx); err != nil {
				t.Fatal(err)
			}
			if saveErr := <-done; !errors.Is(saveErr, ErrUnavailable) {
				t.Fatalf("save after closing = %v, want ErrUnavailable", saveErr)
			}
			f.assertNotSaved(t, resume.id, writer)
		})
	}
}

func (f *fixture) assertNotSaved(t *testing.T, resumeID, writer uuid.UUID) {
	t.Helper()
	if got := f.count(t, "SELECT count(*) FROM resume_reviews WHERE resume_id = $1 AND reviewer_id = $2 AND revision > 1", resumeID, writer); got != 0 {
		t.Fatal("a save committed after closing succeeded")
	}
}

func (f *fixture) waitForWaiter(ctx context.Context, t *testing.T, holder store.DBTX) {
	t.Helper()
	var pid int
	if err := holder.QueryRow(ctx, "SELECT pg_backend_pid()").Scan(&pid); err != nil {
		t.Fatal(err)
	}
	for {
		var waiting bool
		if err := f.pool.QueryRow(ctx, "SELECT EXISTS (SELECT 1 FROM pg_stat_activity WHERE $1::int = ANY(pg_blocking_pids(pid)))", pid).Scan(&waiting); err != nil {
			t.Fatalf("nothing waited for the held transaction: %v", err)
		}
		if waiting {
			return
		}
		select {
		case <-ctx.Done():
			t.Fatal("nothing waited for the held transaction")
		case <-time.After(5 * time.Millisecond):
		}
	}
}
