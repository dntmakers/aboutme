package sharedreview

import (
	"errors"
	"testing"

	"github.com/google/uuid"
)

func TestBlock_CoversEveryOwnedResume(t *testing.T) {
	f := newFixture(t)
	owner, writer := f.user(t), f.user(t)
	var resumes []target
	var reviews []Written
	for range 3 {
		resume := f.open(t, owner)
		resumes = append(resumes, resume)
		reviews = append(reviews, f.save(t, writer, resume.slug, note("One"), create()))
	}
	bystander := f.save(t, f.user(t), resumes[0].slug, note("Other"), create())
	elsewhere := f.open(t, f.user(t))
	kept := f.save(t, writer, elsewhere.slug, note("Elsewhere"), create())

	if err := f.service.Block(t.Context(), owner, resumes[1].id, reviews[1].ID); err != nil {
		t.Fatal(err)
	}
	for i, resume := range resumes {
		if _, err := f.service.GetWritten(t.Context(), writer, reviews[i].ID); !errors.Is(err, ErrNotFound) {
			t.Errorf("review %d after the block = %v, want ErrNotFound", i, err)
		}
		if _, err := f.service.Save(t.Context(), writer, resume.slug, note("Again"), create()); !errors.Is(err, ErrUnavailable) {
			t.Errorf("save on resume %d after the block = %v, want ErrUnavailable", i, err)
		}
	}
	for _, id := range []uuid.UUID{bystander.ID, kept.ID} {
		if f.count(t, "SELECT count(*) FROM resume_reviews WHERE id = $1", id) != 1 {
			t.Errorf("review %s was deleted with the block", id)
		}
	}
	blocks, err := f.service.ListBlocks(t.Context(), owner)
	if err != nil || len(blocks) != 1 || blocks[0].Name != "Typed name" || !blocks[0].CreatedAt.Equal(f.clock) {
		t.Fatalf("blocks = %+v error = %v", blocks, err)
	}

	if err := f.service.Unblock(t.Context(), f.user(t), blocks[0].ID); !errors.Is(err, ErrNotFound) {
		t.Fatalf("another account's unblock = %v, want ErrNotFound", err)
	}
	if err := f.service.Unblock(t.Context(), owner, blocks[0].ID); err != nil {
		t.Fatal(err)
	}
	if stored, err := f.service.Target(t.Context(), writer, resumes[0].slug); err != nil || stored != nil {
		t.Fatalf("after unblock: %+v error = %v, want an empty target", stored, err)
	}
	if again := f.save(t, writer, resumes[0].slug, note("Again"), create()); again.Revision != 1 {
		t.Fatalf("save after unblock = %+v", again)
	}
}

func TestBlock_KeepsWrittenReviewsOfTheOtherSide(t *testing.T) {
	f := newFixture(t)
	first, second := f.user(t), f.user(t)
	firstResume, secondResume := f.open(t, first), f.open(t, second)
	byFirst := f.save(t, first, secondResume.slug, note("One"), create())
	bySecond := f.save(t, second, firstResume.slug, note("Two"), create())
	if err := f.service.Block(t.Context(), first, firstResume.id, bySecond.ID); err != nil {
		t.Fatal(err)
	}
	if stored, err := f.service.GetWritten(t.Context(), first, byFirst.ID); err != nil || !stored.Open {
		t.Fatalf("the blocking account's own review = %+v error = %v", stored, err)
	}
}
