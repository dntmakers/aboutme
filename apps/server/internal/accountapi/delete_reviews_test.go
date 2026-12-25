package accountapi

import (
	"context"
	"errors"
	"sync"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"danny.vn/aboutme/apps/server/internal/resume"
	"danny.vn/aboutme/apps/server/internal/resume/docmigrate"
	"danny.vn/aboutme/apps/server/internal/store"
	"danny.vn/aboutme/apps/server/internal/testutil"
)

type reviewAccount struct {
	id     uuid.UUID
	resume store.Resume
	slug   string
}

type reviewDeletionFixture struct {
	ctx  context.Context
	pool *store.Pool
	q    *store.Queries
}

func newReviewDeletionFixture(t *testing.T) *reviewDeletionFixture {
	t.Helper()
	ctx, cancel := context.WithTimeout(context.Background(), 40*time.Second)
	t.Cleanup(cancel)
	pool, err := store.NewPool(ctx, testutil.RequireMigratedTestDatabaseURL(t))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { pool.Close(context.Background()) })
	return &reviewDeletionFixture{ctx: ctx, pool: pool, q: store.New(pool)}
}

func (f *reviewDeletionFixture) operator(t *testing.T) *Service {
	t.Helper()
	service, err := NewOperator(OperatorDependencies{Pool: f.pool, Projector: docmigrate.NewIdentityProjector()})
	if err != nil {
		t.Fatal(err)
	}
	return service
}

func (f *reviewDeletionFixture) exec(t *testing.T, query string, args ...any) {
	t.Helper()
	if _, err := f.pool.Exec(f.ctx, query, args...); err != nil {
		t.Fatalf("%s: %v", query, err)
	}
}

func (f *reviewDeletionFixture) user(t *testing.T) uuid.UUID {
	t.Helper()
	user, err := f.q.CreateUser(f.ctx, store.CreateUserParams{Email: uuid.NewString() + "@example.test", Name: "Private account name"})
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		if _, err := f.pool.Exec(context.Background(), "DELETE FROM users WHERE id = $1", user.ID); err != nil {
			t.Error(err)
		}
	})
	return user.ID
}

func (f *reviewDeletionFixture) owner(t *testing.T) reviewAccount {
	t.Helper()
	account := reviewAccount{id: f.user(t), slug: "review-" + uuid.NewString()[:8]}
	created, err := resume.NewStore(f.pool, docmigrate.NewIdentityProjector()).Create(f.ctx, account.id, "Owned", validDeletionDocument(nil))
	if err != nil {
		t.Fatal(err)
	}
	f.exec(t, "UPDATE resumes SET slug = $2, live = true, feedback_enabled = true WHERE id = $1", created.ID, account.slug)
	if account.resume, err = f.q.GetResumeForUser(f.ctx, store.GetResumeForUserParams{ID: created.ID, UserID: account.id}); err != nil {
		t.Fatal(err)
	}
	return account
}

func (f *reviewDeletionFixture) review(t *testing.T, resumeID, writer uuid.UUID, saved time.Time) uuid.UUID {
	t.Helper()
	var id uuid.UUID
	if err := f.pool.QueryRow(f.ctx, `WITH review AS (
		INSERT INTO resume_reviews (resume_id, reviewer_id, reviewer_name, slug_seen, created_at, updated_at)
		VALUES ($1, $2, 'Typed name', 'slug-seen', $3, $3) RETURNING id
	), notes AS (
		INSERT INTO resume_review_comments (review_id, position, section_key, section_type, body)
		SELECT id, 1, 'work', 'work', 'Second note' FROM review
		UNION ALL SELECT id, 0, NULL, NULL, 'First note' FROM review
	) SELECT id FROM review`, resumeID, writer, saved).Scan(&id); err != nil {
		t.Fatal(err)
	}
	return id
}

func (f *reviewDeletionFixture) block(t *testing.T, owner, blocked uuid.UUID) {
	t.Helper()
	f.exec(t, "INSERT INTO review_blocks (owner_id, blocked_id, blocked_name, created_at) VALUES ($1, $2, 'Typed name', now())", owner, blocked)
}

func (f *reviewDeletionFixture) removal(t *testing.T, resumeID, writer uuid.UUID, removed time.Time) uuid.UUID {
	t.Helper()
	id := uuid.New()
	f.exec(t, `INSERT INTO review_removals (id, resume_id, reviewer_id, reviewer_name, removed_by, created_at, removed_at)
		VALUES ($1, $2, $3, 'Typed name', 'writer', $4, $4)`, id, resumeID, writer, removed)
	return id
}

func (f *reviewDeletionFixture) requireNoRows(t *testing.T, users []uuid.UUID, reviews []uuid.UUID) {
	t.Helper()
	var left int
	if err := f.pool.QueryRow(f.ctx, `SELECT (SELECT count(*) FROM users WHERE id = ANY($1))
		+ (SELECT count(*) FROM resume_reviews WHERE reviewer_id = ANY($1) OR id = ANY($2))
		+ (SELECT count(*) FROM resume_review_comments WHERE review_id = ANY($2))
		+ (SELECT count(*) FROM review_removals WHERE reviewer_id = ANY($1) OR id = ANY($2))
		+ (SELECT count(*) FROM review_blocks WHERE owner_id = ANY($1) OR blocked_id = ANY($1))`, users, reviews).Scan(&left); err != nil || left != 0 {
		t.Fatalf("%d rows name a deleted account: %v", left, err)
	}
}

func TestDeleteAccount_TwoAccountsThatReviewedAndBlockedEachOther(t *testing.T) {
	f := newReviewDeletionFixture(t)
	for range 4 {
		first, second := f.owner(t), f.owner(t)
		reviews := []uuid.UUID{f.review(t, first.resume.ID, second.id, time.Now()), f.review(t, second.resume.ID, first.id, time.Now())}
		for range 3 {
			reviews = append(reviews, f.removal(t, first.resume.ID, second.id, time.Now()), f.removal(t, second.resume.ID, first.id, time.Now()))
		}
		f.block(t, first.id, second.id)
		f.block(t, second.id, first.id)
		var ready sync.WaitGroup
		ready.Add(2)
		results := make(chan error, 2)
		for _, account := range []reviewAccount{first, second} {
			service := f.operator(t)
			var once sync.Once
			service.afterPrepare = func() {
				once.Do(func() {
					ready.Done()
					ready.Wait()
				})
			}
			go func() {
				_, err := service.DeleteAccountBySlug(f.ctx, account.slug, account.id)
				results <- err
			}()
		}
		for range 2 {
			if err := <-results; err != nil {
				failOnDeadlock(t, "deletion", err)
				t.Fatalf("deletion: %v", err)
			}
		}
		f.requireNoRows(t, []uuid.UUID{first.id, second.id}, reviews)
	}
}

func TestDeleteAccount_WriterRacesTheOwnersResumeDelete(t *testing.T) {
	f := newReviewDeletionFixture(t)
	owner, writer := f.owner(t), f.user(t)
	review := f.review(t, owner.resume.ID, writer, time.Now())

	tx, err := f.pool.Begin(f.ctx)
	if err != nil {
		t.Fatal(err)
	}
	defer rollbackUnlessClosed(t, tx)()
	q := store.New(tx)
	var ownerPID int
	if err = tx.QueryRow(f.ctx, "SELECT pg_backend_pid()").Scan(&ownerPID); err != nil {
		t.Fatal(err)
	}
	if _, err = q.LockUserForResumeWrite(f.ctx, owner.id); err != nil {
		t.Fatal(err)
	}
	if err = q.LockSlugClaim(f.ctx, owner.slug); err != nil {
		t.Fatal(err)
	}
	if _, err = q.LockPublicState(f.ctx); err != nil {
		t.Fatal(err)
	}
	if _, err = q.LockResumeWithReviews(f.ctx, owner.resume.ID); err != nil {
		t.Fatal(err)
	}

	service := f.operator(t)
	pids := make(chan int, 1)
	begin := service.beginTx
	service.beginTx = func(ctx context.Context) (pgx.Tx, error) {
		deletion, beginErr := begin(ctx)
		if beginErr != nil {
			return nil, beginErr
		}
		var pid int
		if scanErr := deletion.QueryRow(ctx, "SELECT pg_backend_pid()").Scan(&pid); scanErr != nil {
			return nil, errors.Join(scanErr, deletion.Rollback(ctx))
		}
		select {
		case pids <- pid:
		default:
		}
		return deletion, nil
	}
	done := make(chan error, 1)
	go func() {
		_, deleteErr := service.DeleteAccountByReview(f.ctx, review, writer)
		done <- deleteErr
	}()
	select {
	case pid := <-pids:
		waitUntilBlockedBy(f.ctx, t, f.pool, pid, ownerPID)
	case err = <-done:
		t.Fatalf("deletion returned before its transaction began: %v", err)
	}
	if _, err = q.LockReviewsOfResume(f.ctx, owner.resume.ID); err != nil {
		failOnDeadlock(t, "resume delete", err)
		t.Fatal(err)
	}
	if _, err = q.LockReviewRemovalsOfResume(f.ctx, owner.resume.ID); err != nil {
		failOnDeadlock(t, "resume delete", err)
		t.Fatal(err)
	}
	if _, err = q.DeleteResumePublicCAS(f.ctx, store.DeleteResumePublicCASParams{ID: owner.resume.ID, UserID: owner.id, ExpectedRevision: owner.resume.Revision}); err != nil {
		t.Fatal(err)
	}
	if err = tx.Commit(f.ctx); err != nil {
		t.Fatal(err)
	}
	if err = <-done; !errors.Is(err, ErrReviewNotFound) {
		failOnDeadlock(t, "account deletion", err)
		t.Fatalf("deletion by a review that is gone = %v, want ErrReviewNotFound", err)
	}
	if _, err = f.q.GetUserByID(f.ctx, writer); err != nil {
		t.Fatalf("the writer after a refused deletion: %v", err)
	}
}

func TestDeleteAccount_RemovesReviewsAndBlocksOnBothSides(t *testing.T) {
	f := newReviewDeletionFixture(t)
	account, other, third := f.owner(t), f.owner(t), f.user(t)
	gone := []uuid.UUID{
		f.review(t, account.resume.ID, other.id, time.Now()), f.review(t, account.resume.ID, third, time.Now()),
		f.review(t, other.resume.ID, account.id, time.Now()),
		f.removal(t, account.resume.ID, third, time.Now()), f.removal(t, other.resume.ID, account.id, time.Now()),
	}
	keptRemoval := f.removal(t, other.resume.ID, third, time.Now())
	kept := f.review(t, other.resume.ID, third, time.Now())
	f.block(t, account.id, third)
	f.block(t, other.id, account.id)
	f.block(t, other.id, third)
	if _, err := f.operator(t).DeleteAccountBySlug(f.ctx, account.slug, account.id); err != nil {
		t.Fatal(err)
	}
	f.requireNoRows(t, []uuid.UUID{account.id}, gone)
	var left int
	if err := f.pool.QueryRow(f.ctx, `SELECT (SELECT count(*) FROM resume_review_comments WHERE review_id = $1)
		+ (SELECT count(*) FROM review_removals WHERE id = $4)
		+ (SELECT count(*) FROM review_blocks WHERE owner_id = $2 AND blocked_id = $3)`, kept, other.id, third, keptRemoval).Scan(&left); err != nil || left != 4 {
		t.Fatalf("other accounts keep %d rows, want 4: %v", left, err)
	}
}

func TestDeleteAccountByReview_DeletesAWriterWithNoSlug(t *testing.T) {
	f := newReviewDeletionFixture(t)
	owner, writer := f.owner(t), f.user(t)
	saved := time.Now().UTC().Add(-time.Hour).Truncate(time.Microsecond)
	review := f.review(t, owner.resume.ID, writer, saved)
	service := f.operator(t)
	shown, err := service.ReviewForOperator(f.ctx, review)
	if err != nil {
		t.Fatal(err)
	}
	if shown.UserID != writer || len(shown.Slugs) != 0 || shown.ReviewID != review || shown.Name != "Typed name" || !shown.SavedAt.Equal(saved) ||
		len(shown.Comments) != 2 || shown.Comments[0] != "First note" || shown.Comments[1] != "Second note" {
		t.Fatalf("shown review = %+v", shown)
	}
	for _, wrong := range []uuid.UUID{owner.id, uuid.New()} {
		if _, err = service.DeleteAccountByReview(f.ctx, review, wrong); !errors.Is(err, ErrReviewMismatch) {
			t.Fatalf("deletion naming %s = %v, want ErrReviewMismatch", wrong, err)
		}
	}
	if _, err = f.q.GetUserByID(f.ctx, owner.id); err != nil {
		t.Fatalf("the owner after a mismatch: %v", err)
	}
	deleted, err := service.DeleteAccountByReview(f.ctx, review, writer)
	if err != nil || deleted.UserID != writer || len(deleted.Slugs) != 0 {
		t.Fatalf("deletion = %+v, %v", deleted, err)
	}
	f.requireNoRows(t, []uuid.UUID{writer}, []uuid.UUID{review})
	if _, err = f.q.GetUserByID(f.ctx, owner.id); err != nil {
		t.Fatalf("the reviewed owner: %v", err)
	}
	if _, err = service.ReviewForOperator(f.ctx, review); !errors.Is(err, ErrReviewNotFound) {
		t.Fatalf("deleted review = %v, want ErrReviewNotFound", err)
	}
}

func TestReviewForOperator_AnExpiredReviewIsAbsent(t *testing.T) {
	f := newReviewDeletionFixture(t)
	owner, writer := f.owner(t), f.user(t)
	review := f.review(t, owner.resume.ID, writer, time.Now().Add(-181*24*time.Hour))
	service := f.operator(t)
	if _, err := service.ReviewForOperator(f.ctx, review); !errors.Is(err, ErrReviewNotFound) {
		t.Fatalf("show = %v, want ErrReviewNotFound", err)
	}
	if _, err := service.DeleteAccountByReview(f.ctx, review, writer); !errors.Is(err, ErrReviewNotFound) {
		t.Fatalf("confirm = %v, want ErrReviewNotFound", err)
	}
	if _, err := f.q.GetUserByID(f.ctx, writer); err != nil {
		t.Fatalf("the writer after a refused deletion: %v", err)
	}
}

func TestDeleteAccountByReview_AWriterCannotEscapeByDeletingTheReview(t *testing.T) {
	f := newReviewDeletionFixture(t)
	owner, writer, other := f.owner(t), f.user(t), f.user(t)
	service := f.operator(t)
	removed := f.removal(t, owner.resume.ID, writer, time.Now().Add(-time.Minute))
	if _, err := service.ReviewForOperator(f.ctx, removed); !errors.Is(err, ErrReviewNotFound) {
		t.Fatalf("showing a removed review = %v, want ErrReviewNotFound", err)
	}
	if _, err := service.DeleteAccountByReview(f.ctx, removed, other); !errors.Is(err, ErrReviewMismatch) {
		t.Fatalf("confirming another account = %v, want ErrReviewMismatch", err)
	}
	if deleted, err := service.DeleteAccountByReview(f.ctx, removed, writer); err != nil || deleted.UserID != writer {
		t.Fatalf("confirming after the writer deleted it = %+v, %v", deleted, err)
	}
	f.requireNoRows(t, []uuid.UUID{writer}, []uuid.UUID{removed})

	stale := f.removal(t, owner.resume.ID, other, time.Now().Add(-8*24*time.Hour))
	if _, err := service.DeleteAccountByReview(f.ctx, stale, other); !errors.Is(err, ErrReviewNotFound) {
		t.Fatalf("confirming after 7 days = %v, want ErrReviewNotFound", err)
	}
	if _, err := f.q.GetUserByID(f.ctx, other); err != nil {
		t.Fatalf("the writer after a refused deletion: %v", err)
	}
}
