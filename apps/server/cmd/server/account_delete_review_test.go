package main

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"strings"
	"testing"
	"time"

	"github.com/google/uuid"

	"danny.vn/aboutme/apps/server/internal/accountapi"
)

type fakeReviewOperator struct {
	reported accountapi.ReportedReview
	deleted  accountapi.Account
	err      error
}

func (f fakeReviewOperator) ReviewForOperator(context.Context, uuid.UUID) (accountapi.ReportedReview, error) {
	return f.reported, f.err
}

func (f fakeReviewOperator) DeleteAccountByReview(context.Context, uuid.UUID, uuid.UUID) (accountapi.Account, error) {
	return f.deleted, f.err
}

func runReviewDelete(t *testing.T, operator fakeReviewOperator, args accountDeleteArgs) (stdout, logs string, err error) {
	t.Helper()
	var out, diag bytes.Buffer
	err = executeReviewDelete(t.Context(), operator, args, &out, slog.New(slog.NewJSONHandler(&diag, nil)))
	return out.String(), diag.String(), err
}

func TestParseAccountDeleteArgs_ReviewForms(t *testing.T) {
	t.Parallel()
	review, user := uuid.New(), uuid.New()
	for _, args := range [][]string{
		{"show-review"},
		{"show-review", "valid-slug"},
		{"show-review", strings.ToUpper(review.String()) + "A"},
		{"show-review", "{" + review.String() + "}"},
		{"show-review", uuid.Nil.String()},
		{"show-review", review.String(), user.String()},
		{"confirm-review", review.String()},
		{"confirm-review", review.String(), "not-a-uuid"},
		{"confirm-review", review.String(), uuid.Nil.String()},
		{"confirm-review", "valid-slug", user.String()},
		{"confirm-review", review.String(), user.String(), "extra"},
	} {
		_, err := parseAccountDeleteArgs(args)
		var exit accountDeleteExitError
		if !errors.As(err, &exit) || exit.code != accountDeleteUsageExitCode || exit.message != accountDeleteUsage {
			t.Errorf("parseAccountDeleteArgs(%q) = %v, want usage exit", args, err)
		}
	}
	show, err := parseAccountDeleteArgs([]string{"show-review", review.String()})
	if err != nil || show != (accountDeleteArgs{review: review}) {
		t.Errorf("show-review = %+v, %v", show, err)
	}
	confirm, err := parseAccountDeleteArgs([]string{"confirm-review", review.String(), user.String()})
	if err != nil || confirm != (accountDeleteArgs{confirm: true, review: review, userID: user}) {
		t.Errorf("confirm-review = %+v, %v", confirm, err)
	}
}

func TestShowReview_EscapesEveryStoredCharacter(t *testing.T) {
	t.Parallel()
	review, user := uuid.New(), uuid.New()
	hostile := "\x1b]0;owned\x07\u202eabc\u007f\u009b31m\U0001F600\nVi\u1ec7t \"q\" \\"
	stdout, logs, err := runReviewDelete(t, fakeReviewOperator{reported: accountapi.ReportedReview{
		Account: accountapi.Account{UserID: user, Slugs: []string{"ada", "ada-two"}}, ReviewID: review, Name: "Ada\u202e",
		SavedAt: time.Date(2026, 9, 6, 1, 2, 3, 0, time.UTC), Comments: []string{hostile, "plain sentinel"},
	}}, accountDeleteArgs{review: review})
	if err != nil {
		t.Fatal(err)
	}
	want := fmt.Sprintf("account user=%s slugs=ada,ada-two\nreview id=%s saved=2026-09-06T01:02:03Z name=\"Ada\\u202e\"\n", user, review) +
		`comment "\u001b]0;owned\u0007\u202eabc\u007f\u009b31m\ud83d\ude00\nVi\u1ec7t \"q\" \\"` + "\ncomment \"plain sentinel\"\naccount-delete: end\n"
	if stdout != want {
		t.Fatalf("stdout = %q, want %q", stdout, want)
	}
	for _, r := range stdout {
		if r != '\n' && (r < ' ' || r > '~') {
			t.Fatalf("stdout holds %U", r)
		}
	}
	var decoded string
	line := strings.Split(stdout, "\n")[2]
	if err = json.Unmarshal([]byte(strings.TrimPrefix(line, "comment ")), &decoded); err != nil || decoded != hostile {
		t.Errorf("decoded comment = %q, %v", decoded, err)
	}
	for _, text := range []string{"Ada", "plain sentinel", "owned"} {
		if strings.Contains(logs, text) {
			t.Errorf("log %q holds the stored text %q", logs, text)
		}
	}
	if !strings.Contains(logs, `"action":"show-review","outcome":"shown"`) || !strings.Contains(logs, review.String()) {
		t.Errorf("log = %q", logs)
	}
}

func TestReviewForms_ExitsAndOutput(t *testing.T) {
	t.Parallel()
	review, user := uuid.New(), uuid.New()
	show, confirm := accountDeleteArgs{review: review}, accountDeleteArgs{confirm: true, review: review, userID: user}
	for _, tc := range []struct {
		name     string
		args     accountDeleteArgs
		operator fakeReviewOperator
		exit     int
		stdout   string
		outcome  string
	}{
		{"show an absent review", show, fakeReviewOperator{err: accountapi.ErrReviewNotFound}, 4, "not found: " + review.String() + "\naccount-delete: end\n", "not_found"},
		{"confirm an absent review", confirm, fakeReviewOperator{err: accountapi.ErrReviewNotFound}, 4, "not found: " + review.String() + "\naccount-delete: end\n", "not_found"},
		{"confirm another writer", confirm, fakeReviewOperator{err: accountapi.ErrReviewMismatch}, 5,
			fmt.Sprintf("mismatch: %s was not written by %s; nothing deleted\naccount-delete: end\n", review, user), "mismatch"},
		{"an unknown outcome", confirm, fakeReviewOperator{err: fmt.Errorf("wrapped: %w", accountapi.ErrOutcomeUnknown)}, 3,
			"result unknown: run account-delete status " + user.String() + " after proving the attempt stopped\n", "unknown"},
		{"a writer with no slug", confirm, fakeReviewOperator{deleted: accountapi.Account{UserID: user}}, 0,
			fmt.Sprintf("deleted user=%s slugs=\naccount-delete: end\n", user), "deleted"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			stdout, logs, err := runReviewDelete(t, tc.operator, tc.args)
			if tc.exit == 0 && err != nil {
				t.Fatal(err)
			}
			if tc.exit != 0 {
				assertExit(t, err, tc.exit)
			}
			if stdout != tc.stdout || !strings.Contains(logs, `"outcome":"`+tc.outcome+`"`) {
				t.Errorf("stdout = %q logs = %q, want %q and outcome %q", stdout, logs, tc.stdout, tc.outcome)
			}
		})
	}
	stdout, logs, err := runReviewDelete(t, fakeReviewOperator{err: errors.New("secret detail")}, confirm)
	if err == nil || err.Error() != "account-delete failed; nothing was deleted" || stdout != "" || strings.Contains(logs, "secret detail") {
		t.Errorf("failure = %v, stdout = %q, logs = %q", err, stdout, logs)
	}
}

func TestReviewForms_DeleteAWriterWithNoSlug(t *testing.T) {
	a := seedReportedAccount(t)
	ctx := t.Context()
	var writer, review uuid.UUID
	if err := a.pool.QueryRow(ctx, "INSERT INTO users (email, name) VALUES ($1, 'Writer') RETURNING id", uuid.NewString()+"@example.com").Scan(&writer); err != nil {
		t.Fatal(err)
	}
	if err := a.pool.QueryRow(ctx, `INSERT INTO resume_reviews (resume_id, reviewer_id, reviewer_name, slug_seen, created_at, updated_at)
		VALUES ($1, $2, 'Typed', 'slug', now(), now()) RETURNING id`, a.resumeIDs[0], writer).Scan(&review); err != nil {
		t.Fatal(err)
	}
	stdout, _, err := a.run(t, accountDeleteArgs{review: review})
	if err != nil || !strings.HasPrefix(stdout, fmt.Sprintf("account user=%s slugs=\nreview id=%s saved=", writer, review)) {
		t.Fatalf("show-review = %q, %v", stdout, err)
	}
	stdout, _, err = a.run(t, accountDeleteArgs{confirm: true, review: review, userID: a.userID})
	assertExit(t, err, accountDeleteMismatchExitCode)
	a.assertIntact(t)
	if want := fmt.Sprintf("mismatch: %s was not written by %s; nothing deleted\naccount-delete: end\n", review, a.userID); stdout != want {
		t.Fatalf("mismatch = %q, want %q", stdout, want)
	}
	stdout, _, err = a.run(t, accountDeleteArgs{confirm: true, review: review, userID: writer})
	if want := fmt.Sprintf("deleted user=%s slugs=\naccount-delete: end\n", writer); err != nil || stdout != want {
		t.Fatalf("confirm-review = %q, %v, want %q", stdout, err, want)
	}
	_, _, err = a.run(t, accountDeleteArgs{review: review})
	assertExit(t, err, accountDeleteNotFoundExitCode)
	a.assertIntact(t)
}
