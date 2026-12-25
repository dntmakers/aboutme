package sharedreview

import (
	"errors"
	"testing"
	"time"

	"github.com/google/uuid"
)

func (f *fixture) unseen(t *testing.T, resume target) int64 {
	t.Helper()
	counts, err := f.service.Counts(t.Context(), resume.owner)
	if err != nil || len(counts) != 1 || counts[0].ResumeID != resume.id {
		t.Fatalf("counts = %+v error = %v", counts, err)
	}
	return counts[0].Unseen
}

func TestMarkSeen_MarksOnlyWhatWasShown(t *testing.T) {
	f := newFixture(t)
	resume, writer := f.open(t, f.user(t)), f.user(t)
	f.save(t, writer, resume.slug, note("One"), create())
	shown, err := f.service.ListReceived(t.Context(), resume.owner, resume.id)
	if err != nil || len(shown) != 1 || shown[0].State != StateNew || f.unseen(t, resume) != 1 {
		t.Fatalf("shown = %+v error = %v", shown, err)
	}
	f.save(t, writer, resume.slug, note("Two"), at(1))
	if err = f.service.MarkSeen(t.Context(), resume.owner, resume.id, []Seen{{shown[0].ID, shown[0].Revision}}); err != nil {
		t.Fatal(err)
	}
	if f.unseen(t, resume) != 1 {
		t.Fatal("a save between the read and the mark counts as seen")
	}
	if shown, err = f.service.ListReceived(t.Context(), resume.owner, resume.id); err != nil || shown[0].State != StateEdited {
		t.Fatalf("shown = %+v error = %v, want an edited review", shown, err)
	}
	if err = f.service.MarkSeen(t.Context(), resume.owner, resume.id, []Seen{{shown[0].ID, 99}, {shown[0].ID, 1}, {uuid.New(), 1}}); err != nil {
		t.Fatal(err)
	}
	if f.unseen(t, resume) != 0 {
		t.Fatal("the displayed review stayed unseen")
	}
	f.save(t, writer, resume.slug, note("Three"), at(2))
	if f.unseen(t, resume) != 1 {
		t.Fatal("a mark above the stored revision hid a later save")
	}
	if err = f.service.MarkSeen(t.Context(), resume.owner, resume.id, []Seen{{shown[0].ID, 1}}); err != nil {
		t.Fatal(err)
	}
	if got := f.count(t, "SELECT seen_revision FROM resume_reviews WHERE id = $1", shown[0].ID); got != 2 {
		t.Fatalf("seen revision = %d, want it never lowered from 2", got)
	}
}

func TestListReceived_NewestSaveFirstWithResolvedComments(t *testing.T) {
	f := newFixture(t)
	resume, writer := f.open(t, f.user(t)), f.user(t)
	older := f.save(t, writer, resume.slug, note("One"), create())
	f.clock = f.clock.Add(time.Minute)
	newer := f.save(t, f.user(t), resume.slug, note("Two"), create())
	updated, err := f.service.SetResolved(t.Context(), resume.owner, resume.id, older.ID, older.Comments[0].ID, true, 1)
	if err != nil || !updated.Comments[0].Resolved || updated.Revision != 1 {
		t.Fatalf("resolved = %+v error = %v", updated, err)
	}
	received, err := f.service.ListReceived(t.Context(), resume.owner, resume.id)
	if err != nil || len(received) != 2 || received[0].ID != newer.ID || received[1].ID != older.ID || !received[1].Comments[0].Resolved {
		t.Fatalf("received = %+v error = %v", received, err)
	}
	updated, err = f.service.SetResolved(t.Context(), resume.owner, resume.id, older.ID, older.Comments[0].ID, false, 1)
	if err != nil || updated.Comments[0].Resolved {
		t.Fatalf("reopened = %+v error = %v", updated, err)
	}
}

func TestReceived_AnotherOwnerAndAnotherResumeReachNothing(t *testing.T) {
	f := newFixture(t)
	resume, stranger := f.open(t, f.user(t)), f.user(t)
	sibling := f.open(t, resume.owner)
	review := f.save(t, f.user(t), resume.slug, note("One"), create())
	comment := review.Comments[0].ID
	for _, tc := range []struct {
		name          string
		owner, resume uuid.UUID
		want          error
	}{
		{"another account", stranger, resume.id, ErrResumeNotFound},
		{"another resume of the owner", resume.owner, sibling.id, ErrNotFound},
	} {
		if _, err := f.service.SetResolved(t.Context(), tc.owner, tc.resume, review.ID, comment, true, 1); !errors.Is(err, tc.want) {
			t.Errorf("%s: resolve = %v, want %v", tc.name, err, tc.want)
		}
		if err := f.service.DeleteReceived(t.Context(), tc.owner, tc.resume, review.ID); !errors.Is(err, tc.want) {
			t.Errorf("%s: delete = %v, want %v", tc.name, err, tc.want)
		}
		if err := f.service.Block(t.Context(), tc.owner, tc.resume, review.ID); !errors.Is(err, tc.want) {
			t.Errorf("%s: block = %v, want %v", tc.name, err, tc.want)
		}
	}
	if err := f.service.MarkSeen(t.Context(), resume.owner, sibling.id, []Seen{{review.ID, 1}}); err != nil {
		t.Fatal(err)
	}
	if f.unseen(t, resume) != 1 {
		t.Fatal("marking through another resume marked the review")
	}
	if err := f.service.DeleteReceived(t.Context(), resume.owner, resume.id, review.ID); err != nil {
		t.Fatal(err)
	}
	if err := f.service.DeleteWritten(t.Context(), stranger, review.ID); !errors.Is(err, ErrNotFound) {
		t.Fatalf("deleting a deleted review = %v, want ErrNotFound", err)
	}
}
