package sharedreviewapi

import (
	"encoding/json"
	"net/http"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/google/uuid"

	"danny.vn/aboutme/apps/server/internal/sharedreview"
)

func keysOf(t *testing.T, value any) []string {
	t.Helper()
	object, ok := value.(map[string]any)
	if !ok {
		t.Fatalf("%v is not an object", value)
	}
	keys := make([]string, 0, len(object))
	for key := range object {
		keys = append(keys, key)
	}
	slices.Sort(keys)
	return keys
}

func decoded(t *testing.T, value any) map[string]any {
	t.Helper()
	raw, err := json.Marshal(value)
	if err != nil {
		t.Fatal(err)
	}
	var object map[string]any
	if err = json.Unmarshal(raw, &object); err != nil {
		t.Fatal(err)
	}
	return object
}

func TestDTO_ExactKeySets(t *testing.T) {
	t.Parallel()
	entry := uuid.New()
	review := sharedreview.Review{
		ID: uuid.New(), ReviewerName: "Typed", Revision: 2, State: sharedreview.StateEdited, CreatedAt: time.Unix(0, 0).UTC(), UpdatedAt: time.Unix(60, 0).UTC(),
		Comments: []sharedreview.Comment{{ID: uuid.New(), Anchor: &sharedreview.Anchor{SectionKey: "work", SectionType: "work", EntryID: &entry}, Body: "a"}, {ID: uuid.New(), Body: "b", Resolved: true}},
	}
	written := sharedreview.Written{Review: review, Slug: "ada", Open: true}
	received := decoded(t, ReceivedOf(review))
	comments, ok := received["comments"].([]any)
	if !ok || len(comments) != 2 {
		t.Fatalf("comments = %v", received["comments"])
	}
	first, ok := comments[0].(map[string]any)
	if !ok {
		t.Fatalf("comment = %v", comments[0])
	}
	for _, tc := range []struct {
		name string
		got  []string
		want string
	}{
		{"received", keysOf(t, received), "comments createdAt expiresAt id reviewerName revision state updatedAt"},
		{"comment", keysOf(t, comments[1]), "anchor body id resolved"},
		{"anchor", keysOf(t, first["anchor"]), "entryId sectionKey sectionType"},
		{"written", keysOf(t, decoded(t, WrittenOf(written))), "commentCount comments createdAt expiresAt id open resolvedCount reviewerName revision slug updatedAt"},
		{"written summary", keysOf(t, decoded(t, writtenSummaryOf(written))), "commentCount createdAt expiresAt id open resolvedCount revision slug updatedAt"},
		{"block", keysOf(t, decoded(t, BlockOf(sharedreview.Block{}))), "createdAt id name"},
		{"received list", keysOf(t, decoded(t, receivedListJSON{})), "removed reviews"},
		{"removed", keysOf(t, decoded(t, RemovedOf(sharedreview.Removal{}))), "createdAt expiresAt id removedAt removedBy reviewerName"},
		{"count", keysOf(t, decoded(t, countJSON{})), "resumeId total unseen"},
	} {
		if got := strings.Join(tc.got, " "); got != tc.want {
			t.Errorf("%s keys = %s, want %s", tc.name, got, tc.want)
		}
	}
	if received["revision"] != "2" || received["state"] != "edited" || received["expiresAt"] != "1970-06-28T00:01:00Z" {
		t.Errorf("received = %v", received)
	}
	if summary := writtenSummaryOf(written); summary.CommentCount != 2 || summary.ResolvedCount != 1 {
		t.Errorf("summary = %+v", summary)
	}
}

func TestDTO_TheOwnerLearnsOnlyTheTypedName(t *testing.T) {
	f := newFixture(t)
	owner, writer := f.account(t), f.account(t)
	resume := f.resume(t, owner)
	avatar := "avatars/" + uuid.NewString() + ".png"
	f.exec(t, "UPDATE users SET avatar_key = $2 WHERE id = $1", writer.user.ID, avatar)
	review := f.save(t, resume.slug, writer)
	calls := routeCalls(resume.slug, resume.id.String(), review.ID.String(), review.Comments[0].ID.String(), "")
	for _, name := range []string{"counts", "list received", "mark seen", "resolve", "read target", "read written", "block", "list blocks"} {
		body := f.do(t, calls[name], &owner).Body.String()
		for _, secret := range []string{writer.user.Email, writer.user.Name, avatar, writer.user.ID.String()} {
			if strings.Contains(body, secret) {
				t.Errorf("%s shows the owner %q in %s", name, secret, body)
			}
		}
		if (name == "list received" || name == "list blocks") && !strings.Contains(body, "Typed name") {
			t.Errorf("%s = %s, want the typed name", name, body)
		}
	}
	if got := f.do(t, calls["read target"], &owner); got.Code != http.StatusForbidden || errorCode(t, got) != "review_own_resume" {
		t.Errorf("the owner's own target = %d %s", got.Code, got.Body.String())
	}
}

func TestDTO_ARemovedReviewShowsNoTextAndCanBeBlocked(t *testing.T) {
	f := newFixture(t)
	owner, writer := f.account(t), f.account(t)
	resume := f.resume(t, owner)
	review := f.save(t, resume.slug, writer)
	calls := routeCalls(resume.slug, resume.id.String(), review.ID.String(), review.Comments[0].ID.String(), "")
	if got := f.do(t, calls["delete written"], &writer); got.Code != http.StatusNoContent {
		t.Fatalf("the writer's delete = %d %s", got.Code, got.Body.String())
	}
	listed := f.do(t, calls["list received"], &owner)
	var envelope struct {
		Data struct {
			Reviews []json.RawMessage `json:"reviews"`
			Removed []RemovedJSON     `json:"removed"`
		} `json:"data"`
	}
	if err := json.Unmarshal(listed.Body.Bytes(), &envelope); err != nil {
		t.Fatal(err)
	}
	if envelope.Data.Reviews == nil || len(envelope.Data.Reviews) != 0 || len(envelope.Data.Removed) != 1 {
		t.Fatalf("list = %s", listed.Body.String())
	}
	removed := envelope.Data.Removed[0]
	if removed.ID != review.ID || removed.ReviewerName != "Typed name" || removed.RemovedBy != sharedreview.RemovedByWriter ||
		!removed.ExpiresAt.Equal(removed.RemovedAt.Add(sharedreview.RemovalAge)) {
		t.Fatalf("removed = %+v", removed)
	}
	for _, secret := range []string{writer.user.Email, writer.user.Name, writer.user.ID.String(), "Add a result", "Reads well"} {
		if strings.Contains(listed.Body.String(), secret) {
			t.Errorf("the list shows %q in %s", secret, listed.Body.String())
		}
	}
	for _, as := range []account{writer, f.account(t)} {
		if got := f.do(t, calls["block"], &as); got.Code != http.StatusNotFound || errorCode(t, got) != "resume_not_found" {
			t.Errorf("another account's block = %d %s", got.Code, got.Body.String())
		}
	}
	if got := f.do(t, calls["block"], &owner); got.Code != http.StatusNoContent {
		t.Fatalf("block = %d %s", got.Code, got.Body.String())
	}
	if got := f.do(t, calls["list received"], &owner); strings.TrimSpace(got.Body.String()) != `{"data":{"reviews":[],"removed":[]}}` {
		t.Fatalf("list after the block = %s", got.Body.String())
	}
}
