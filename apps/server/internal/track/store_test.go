package track

import (
	"context"
	"errors"
	"slices"
	"strings"
	"sync"
	"testing"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"danny.vn/aboutme/apps/server/internal/store"
	"danny.vn/aboutme/apps/server/internal/testutil"
)

func trackDB(t *testing.T) (context.Context, *store.Pool, *store.Queries, uuid.UUID) {
	t.Helper()
	ctx := t.Context()
	pool, err := store.NewPool(ctx, testutil.RequireMigratedTestDatabaseURL(t))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { pool.Close(context.Background()) })
	q := store.New(pool)
	u, err := q.CreateUser(ctx, store.CreateUserParams{Email: uuid.NewString() + "@example.test", Name: "Track test"})
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		if _, err := pool.Exec(context.Background(), "DELETE FROM users WHERE id=$1", u.ID); err != nil {
			t.Error(err)
		}
	})
	return ctx, pool, q, u.ID
}

func seedRows(ctx context.Context, t *testing.T, pool *store.Pool, owner uuid.UUID, rows, size int) {
	t.Helper()
	if _, err := pool.Exec(ctx, `INSERT INTO track_entries (user_id, entry_date, kind, title, created_by, updated_by, byte_size)
		SELECT $1, DATE '2026-01-01', 'note', 't', 'owner', 'owner', $3 FROM generate_series(1, $2)`, owner, rows, size); err != nil {
		t.Fatal(err)
	}
}

func createConcurrently(ctx context.Context, pool *store.Pool, q *store.Queries, owner uuid.UUID, content Content) []error {
	results := make([]error, 4)
	var wait sync.WaitGroup
	for i := range results {
		wait.Go(func() {
			results[i] = pgx.BeginFunc(ctx, pool, func(tx pgx.Tx) error {
				locked := q.WithTx(tx)
				if _, err := locked.LockUserForResumeWrite(ctx, owner); err != nil {
					return err
				}
				_, err := NewStore().CreateTx(ctx, locked, owner, content, WriterOwner, testNow)
				return err
			})
		})
	}
	wait.Wait()
	return results
}

func requireOneAdmitted(t *testing.T, results []error) {
	t.Helper()
	admitted := 0
	for _, err := range results {
		switch {
		case err == nil:
			admitted++
		case !errors.Is(err, ErrLimit):
			t.Fatalf("create error = %v", err)
		}
	}
	if admitted != 1 {
		t.Fatalf("admitted %d creates, want 1", admitted)
	}
}

func TestStore_EntryLimitUnderConcurrentCreates(t *testing.T) {
	ctx, pool, q, owner := trackDB(t)
	seedRows(ctx, t, pool, owner, MaxEntries-1, 1)
	requireOneAdmitted(t, createConcurrently(ctx, pool, q, owner, validContent()))
}

func TestStore_ByteLimitUnderConcurrentCreatesAndReplace(t *testing.T) {
	ctx, pool, q, owner := trackDB(t)
	seedRows(ctx, t, pool, owner, 246, 16992)
	content := validContent()
	content.Body = strings.Repeat("a", 8192)
	requireOneAdmitted(t, createConcurrently(ctx, pool, q, owner, content))
	s := NewStore()
	page, err := s.ListTx(ctx, q, owner, Filter{Limit: 1, Text: "aaaa"})
	if err != nil || len(page.Entries) != 1 {
		t.Fatalf("list = %+v, %v", page, err)
	}
	stored := page.Entries[0]
	replaced, err := s.ReplaceTx(ctx, q, owner, stored.ID, stored.Revision, content, WriterAgent, testNow)
	if err != nil || replaced.Revision != 2 || replaced.UpdatedBy != WriterAgent || replaced.CreatedBy != WriterOwner {
		t.Fatalf("replace at the same size = %+v, %v", replaced, err)
	}
	content.Links = []Link{}
	for range 5 {
		content.Links = append(content.Links, Link{URL: "https://a.test/" + strings.Repeat("a", 1000), Label: strings.Repeat("ộ", 80)})
	}
	content.Technologies = []string{"Go"}
	content.Title = strings.Repeat("ộ", 120)
	if _, err = s.ReplaceTx(ctx, q, owner, stored.ID, 2, content, WriterOwner, testNow); err != nil {
		if !errors.Is(err, ErrLimit) {
			t.Fatalf("replace error = %v", err)
		}
		return
	}
	t.Fatal("a replacement past the byte limit was stored")
}

func TestStore_OrderFiltersAndCursor(t *testing.T) {
	ctx, pool, q, owner := trackDB(t)
	s := NewStore()
	var projectID uuid.UUID
	if err := pool.QueryRow(ctx, `INSERT INTO projects (user_id, slug, document) VALUES ($1, 'atlas', '{}') RETURNING id`, owner).Scan(&projectID); err != nil {
		t.Fatal(err)
	}
	create := func(date, kind, title, body string, project *uuid.UUID, technologies ...string) Entry {
		entry, err := s.CreateTx(ctx, q, owner, Content{Date: date, Kind: kind, Title: title, Body: body, ProjectID: project, Technologies: technologies}, WriterOwner, testNow)
		if err != nil {
			t.Fatal(err)
		}
		return entry
	}
	old := create("2026-01-01", "work", "Old", "100% covered", nil, "go")
	mid := create("2026-02-01", "learning", "Mid", "a_b", &projectID, "PostgreSQL")
	first := create("2026-03-01", "note", "First", "plain", nil, "Go")
	second := create("2026-03-01", "note", "Second", "Plain", nil)

	list := func(filter Filter) []uuid.UUID {
		if filter.Limit == 0 {
			filter.Limit = DefaultPageSize
		}
		page, err := s.ListTx(ctx, q, owner, filter)
		if err != nil {
			t.Fatal(err)
		}
		if page.Total != 4 || !slices.Equal(page.Technologies, []string{"Go", "PostgreSQL"}) {
			t.Fatalf("total=%d technologies=%v", page.Total, page.Technologies)
		}
		ids := []uuid.UUID{}
		for _, entry := range page.Entries {
			ids = append(ids, entry.ID)
		}
		return ids
	}
	for _, test := range []struct {
		name   string
		filter Filter
		want   []uuid.UUID
	}{
		{"all", Filter{}, []uuid.UUID{second.ID, first.ID, mid.ID, old.ID}},
		{"kind", Filter{Kind: "note"}, []uuid.UUID{second.ID, first.ID}},
		{"technology ignoring case", Filter{Technology: "GO"}, []uuid.UUID{first.ID, old.ID}},
		{"project", Filter{ProjectID: &projectID}, []uuid.UUID{mid.ID}},
		{"from", Filter{From: "2026-02-01"}, []uuid.UUID{second.ID, first.ID, mid.ID}},
		{"to", Filter{To: "2026-02-01"}, []uuid.UUID{mid.ID, old.ID}},
		{"text ignoring case", Filter{Text: "PLAIN"}, []uuid.UUID{second.ID, first.ID}},
		{"literal percent", Filter{Text: "0%"}, []uuid.UUID{old.ID}},
		{"literal underscore", Filter{Text: "a_b"}, []uuid.UUID{mid.ID}},
		{"wildcard matches nothing", Filter{Text: "a%b"}, []uuid.UUID{}},
		{"combined", Filter{Kind: "work", Technology: "go", From: "2026-01-01", To: "2026-01-01", Text: "covered"}, []uuid.UUID{old.ID}},
	} {
		if got := list(test.filter); !slices.Equal(got, test.want) {
			t.Errorf("%s = %v, want %v", test.name, got, test.want)
		}
	}

	var seen []uuid.UUID
	filter := Filter{Limit: 1}
	for {
		page, err := s.ListTx(ctx, q, owner, filter)
		if err != nil {
			t.Fatal(err)
		}
		seen = append(seen, page.Entries[0].ID)
		if page.Next == nil {
			break
		}
		next, ok := parseCursor(*page.Next)
		if !ok {
			t.Fatalf("cursor %q does not parse", *page.Next)
		}
		filter.After = &next
	}
	if want := []uuid.UUID{second.ID, first.ID, mid.ID, old.ID}; !slices.Equal(seen, want) {
		t.Fatalf("paged = %v, want %v", seen, want)
	}
}
