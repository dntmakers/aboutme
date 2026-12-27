package sharedreview

import (
	"errors"
	"reflect"
	"sync"
	"testing"
	"time"

	"github.com/google/uuid"
)

func TestSave_IdenticalRetryIsSafeWithEitherPrecondition(t *testing.T) {
	f := newFixture(t)
	resume, writer := f.open(t, f.user(t)), f.user(t)
	first := f.save(t, writer, resume.slug, note("One"), create())
	if first.Revision != 1 || first.State != StateNew || !first.Open || first.Slug != resume.slug || len(first.Comments) != 2 {
		t.Fatalf("created review = %+v", first)
	}
	f.clock = f.clock.Add(time.Hour)
	for _, match := range []Precondition{create(), at(1), at(9)} {
		again := f.save(t, writer, resume.slug, note(" One\r\n"), match)
		if !reflect.DeepEqual(again, first) {
			t.Fatalf("retry with %+v = %+v, want %+v", match, again, first)
		}
	}
	if got := f.count(t, "SELECT count(*) FROM resume_reviews WHERE resume_id = $1", resume.id); got != 1 {
		t.Fatalf("stored reviews = %d, want 1", got)
	}
}

func TestSave_StaleSaveChangesNothing(t *testing.T) {
	f := newFixture(t)
	resume, writer := f.open(t, f.user(t)), f.user(t)
	f.save(t, writer, resume.slug, note("One"), create())
	second := f.save(t, writer, resume.slug, note("Two"), at(1))
	if second.Revision != 2 {
		t.Fatalf("revision = %d, want 2", second.Revision)
	}
	for _, match := range []Precondition{create(), at(1), at(3)} {
		if _, err := f.service.Save(t.Context(), writer, resume.slug, note("Three"), match); !errors.Is(err, ErrChanged) {
			t.Fatalf("save with %+v = %v, want ErrChanged", match, err)
		}
	}
	stored, err := f.service.GetWritten(t.Context(), writer, second.ID)
	if err != nil || stored.Revision != 2 || stored.Comments[0].Body != "Two" {
		t.Fatalf("stored = %+v error = %v", stored, err)
	}
	if _, err := f.service.Save(t.Context(), f.user(t), resume.slug, note("One"), at(1)); !errors.Is(err, ErrChanged) {
		t.Fatalf("replacing an absent review = %v, want ErrChanged", err)
	}
}

func TestSave_TwoConcurrentCreatesKeepOne(t *testing.T) {
	f := newFixture(t)
	resume, writer := f.open(t, f.user(t)), f.user(t)
	var group sync.WaitGroup
	results := make([]error, 2)
	for i, body := range []string{"One", "Two"} {
		group.Go(func() { _, results[i] = f.service.Save(t.Context(), writer, resume.slug, note(body), create()) })
	}
	group.Wait()
	if (results[0] == nil) == (results[1] == nil) || !errors.Is(errors.Join(results...), ErrChanged) {
		t.Fatalf("results = %v, want one success and one ErrChanged", results)
	}
	if got := f.count(t, "SELECT count(*) FROM resume_reviews WHERE resume_id = $1", resume.id); got != 1 {
		t.Fatalf("stored reviews = %d, want 1", got)
	}
}

func TestSave_KeepsResolvedOnlyOnUnchangedComments(t *testing.T) {
	f := newFixture(t)
	resume, writer := f.open(t, f.user(t)), f.user(t)
	first := f.save(t, writer, resume.slug, note("One"), create())
	for _, comment := range first.Comments {
		if _, err := f.service.SetResolved(t.Context(), resume.owner, resume.id, first.ID, comment.ID, true, 1); err != nil {
			t.Fatal(err)
		}
	}
	draft := note("One changed")
	draft.Comments[0].ID, draft.Comments[1].ID = &first.Comments[0].ID, &first.Comments[1].ID
	second := f.save(t, writer, resume.slug, draft, at(1))
	if second.Comments[0].Resolved || !second.Comments[1].Resolved {
		t.Fatalf("comments = %+v, want the changed one reopened and the other still resolved", second.Comments)
	}
	if second.Comments[0].ID != first.Comments[0].ID || second.Comments[1].ID != first.Comments[1].ID {
		t.Fatal("comments that name their ID lost it")
	}
	if _, err := f.service.SetResolved(t.Context(), resume.owner, resume.id, first.ID, first.Comments[0].ID, true, 1); !errors.Is(err, ErrChanged) {
		t.Fatalf("resolve against the old revision = %v, want ErrChanged", err)
	}
	if f.count(t, "SELECT count(*) FROM resume_review_comments WHERE id = $1 AND resolved", first.Comments[0].ID) != 0 {
		t.Fatal("a refused resolve was stored")
	}
}

func TestSave_IdenticalSaveFollowsARename(t *testing.T) {
	f := newFixture(t)
	resume, writer := f.open(t, f.user(t)), f.user(t)
	first := f.save(t, writer, resume.slug, note("One"), create())
	renamed := "renamed-" + uuid.NewString()[:8]
	f.exec(t, "UPDATE resumes SET slug = $2 WHERE id = $1", resume.id, renamed)
	if stored, err := f.service.GetWritten(t.Context(), writer, first.ID); err != nil || stored.Open || stored.Slug != resume.slug {
		t.Fatalf("after the rename = %+v error = %v, want a closed review at the old address", stored, err)
	}
	f.clock = f.clock.Add(time.Hour)
	again := f.save(t, writer, renamed, note("One"), at(1))
	if !again.Open || again.Slug != renamed || again.ID != first.ID || again.Revision != 1 || !again.UpdatedAt.Equal(first.UpdatedAt) {
		t.Fatalf("identical save = %+v, want only the address changed from %+v", again, first)
	}
	stored, err := f.service.GetWritten(t.Context(), writer, first.ID)
	if err != nil || !stored.Open || stored.Slug != renamed || stored.Revision != 1 || !stored.UpdatedAt.Equal(first.UpdatedAt) {
		t.Fatalf("stored = %+v error = %v", stored, err)
	}
}

func TestSave_CommentOfAnotherReviewIsUnknown(t *testing.T) {
	f := newFixture(t)
	resume := f.open(t, f.user(t))
	other := f.save(t, f.user(t), resume.slug, note("One"), create())
	draft := note("Two")
	draft.Comments[0].ID = &other.Comments[0].ID
	_, err := f.service.Save(t.Context(), f.user(t), resume.slug, draft, create())
	if got := issueList(t, err); len(got) != 1 || got[0] != (Issue{Path: "comments[0].id", Code: CodeCommentUnknown}) {
		t.Fatalf("issues = %v", got)
	}
}

func TestSave_AgeLimit(t *testing.T) {
	f := newFixture(t)
	resume, writer := f.open(t, f.user(t)), f.user(t)
	old := f.save(t, writer, resume.slug, note("One"), create())
	saved := f.clock
	f.clock = saved.Add(MaxAge - time.Microsecond)
	if stored, err := f.service.Target(t.Context(), writer, resume.slug); err != nil || stored == nil || stored.ID != old.ID {
		t.Fatalf("just before 180 days: %+v error = %v", stored, err)
	}
	if counts, err := f.service.Counts(t.Context(), resume.owner); err != nil || len(counts) != 1 || counts[0].Total != 1 {
		t.Fatalf("counts just before 180 days = %+v error = %v", counts, err)
	}
	f.clock = saved.Add(MaxAge)
	if stored, err := f.service.Target(t.Context(), writer, resume.slug); err != nil || stored != nil {
		t.Fatalf("at 180 days: %+v error = %v, want no review", stored, err)
	}
	if _, err := f.service.GetWritten(t.Context(), writer, old.ID); !errors.Is(err, ErrNotFound) {
		t.Fatalf("read at 180 days = %v", err)
	}
	if counts, err := f.service.Counts(t.Context(), resume.owner); err != nil || len(counts) != 0 {
		t.Fatalf("counts at 180 days = %+v error = %v", counts, err)
	}
	if received := f.received(t, resume); len(received.Reviews) != 0 || len(received.Removed) != 0 {
		t.Fatalf("received at 180 days = %+v", received)
	}
	fresh := f.save(t, writer, resume.slug, note("One"), create())
	if got := f.received(t, resume).Removed; len(got) != 0 {
		t.Fatalf("an expired review left %+v", got)
	}
	if fresh.ID == old.ID || fresh.Revision != 1 || !fresh.CreatedAt.Equal(f.clock) {
		t.Fatalf("saving at 180 days = %+v, want a new review", fresh)
	}
}

func TestSave_ChangesNoPublicState(t *testing.T) {
	f := newFixture(t)
	resume, writer := f.open(t, f.user(t)), f.user(t)
	state := func() (string, int) {
		var row string
		if err := f.pool.QueryRow(t.Context(), "SELECT to_jsonb(resumes)::text FROM resumes WHERE id = $1", resume.id).Scan(&row); err != nil {
			t.Fatal(err)
		}
		return row, f.count(t, "SELECT count(*) FROM resume_checkpoints WHERE resume_id = $1", resume.id)
	}
	before, checkpoints := state()
	written := f.save(t, writer, resume.slug, note("One"), create())
	f.save(t, writer, resume.slug, note("Two"), at(1))
	if err := f.service.MarkSeen(t.Context(), resume.owner, resume.id, []Seen{{written.ID, 2}}); err != nil {
		t.Fatal(err)
	}
	if err := f.service.Block(t.Context(), resume.owner, resume.id, written.ID); err != nil {
		t.Fatal(err)
	}
	if after, count := state(); after != before || count != checkpoints {
		t.Fatalf("resume changed from %s to %s, checkpoints %d to %d", before, after, checkpoints, count)
	}
	if triggers := f.count(t, `SELECT count(*) FROM pg_trigger WHERE NOT tgisinternal
		AND tgrelid IN ('resume_reviews'::regclass, 'resume_review_comments'::regclass, 'review_removals'::regclass, 'review_blocks'::regclass)`); triggers != 0 {
		t.Fatalf("review tables have %d triggers, want none that could notify", triggers)
	}
}

func TestSave_RefusesTheOwnerAndAnUnknownAccount(t *testing.T) {
	f := newFixture(t)
	resume := f.open(t, f.user(t))
	if _, err := f.service.Save(t.Context(), resume.owner, resume.slug, note("One"), create()); !errors.Is(err, ErrOwnResume) {
		t.Fatalf("owner's save = %v, want ErrOwnResume", err)
	}
	if _, err := f.service.Save(t.Context(), uuid.New(), resume.slug, note("One"), create()); !errors.Is(err, ErrAccountGone) {
		t.Fatalf("save by a deleted account = %v, want ErrAccountGone", err)
	}
}
