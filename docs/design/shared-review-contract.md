# Shared review contract

The data, route and test contract of [shared review](shared-review.md), which
owns the behavior and its reasons. [OpenAPI](../api/openapi.yaml) owns the exact
JSON shapes.

## Names

The setting is Feedback, the word the product shows. The assistant
[review setting](change-review.md) is `reviewEnabled`, a different setting.

| Where                              | Name               |
| ---------------------------------- | ------------------ |
| Publish request and owner's resume | `feedbackEnabled`  |
| Public resume JSON                 | `feedbackOpen`     |
| Column on `resumes`                | `feedback_enabled` |

Tables, packages, `/reviews` routes, operator commands and export keys keep the
word review, which names what a person writes.

## Migration 00028

`apps/server/migrations/00028_shared_review.sql`:

```sql
-- +goose Up
SET LOCAL lock_timeout = '5s';

ALTER TABLE resumes ADD COLUMN feedback_enabled boolean;

CREATE TABLE resume_reviews (
    id uuid PRIMARY KEY DEFAULT uuidv7(),
    resume_id uuid NOT NULL REFERENCES resumes (id) ON DELETE CASCADE,
    reviewer_id uuid NOT NULL REFERENCES users (id) ON DELETE CASCADE,
    reviewer_name text NOT NULL,
    slug_seen text NOT NULL,
    revision bigint NOT NULL DEFAULT 1,
    seen_revision bigint NOT NULL DEFAULT 0,
    created_at timestamptz NOT NULL,
    updated_at timestamptz NOT NULL,
    CONSTRAINT resume_reviews_resume_reviewer_key UNIQUE (resume_id, reviewer_id),
    CONSTRAINT resume_reviews_name_check CHECK (char_length(reviewer_name) BETWEEN 1 AND 80),
    CONSTRAINT resume_reviews_slug_check CHECK (char_length(slug_seen) BETWEEN 4 AND 30),
    CONSTRAINT resume_reviews_revision_check CHECK (revision >= 1),
    CONSTRAINT resume_reviews_seen_check CHECK (seen_revision BETWEEN 0 AND revision),
    CONSTRAINT resume_reviews_times_check CHECK (updated_at >= created_at)
);

CREATE INDEX resume_reviews_reviewer_created_idx ON resume_reviews (reviewer_id, created_at);
CREATE INDEX resume_reviews_updated_idx ON resume_reviews (updated_at);

CREATE TABLE resume_review_comments (
    id uuid PRIMARY KEY DEFAULT uuidv7(),
    review_id uuid NOT NULL REFERENCES resume_reviews (id) ON DELETE CASCADE,
    position smallint NOT NULL,
    section_key text,
    section_type text,
    entry_id uuid,
    body text NOT NULL,
    resolved boolean NOT NULL DEFAULT false,
    CONSTRAINT resume_review_comments_position_key UNIQUE (review_id, position),
    CONSTRAINT resume_review_comments_position_check CHECK (position BETWEEN 0 AND 20),
    CONSTRAINT resume_review_comments_section_check CHECK (section_key ~ '^([a-z]{1,36}|[0-9a-f-]{36})$'),
    CONSTRAINT resume_review_comments_type_check CHECK (section_type IN
        ('profile', 'work', 'education', 'skill', 'language', 'certificate', 'project', 'custom')),
    CONSTRAINT resume_review_comments_anchor_check CHECK (
        (section_key IS NULL) = (section_type IS NULL)
        AND (entry_id IS NULL OR section_key IS NOT NULL)
    ),
    CONSTRAINT resume_review_comments_body_check CHECK (
        char_length(body) BETWEEN 1 AND CASE WHEN section_key IS NULL THEN 2000 ELSE 1000 END
    )
);

CREATE UNIQUE INDEX resume_review_comments_overall_idx
    ON resume_review_comments (review_id) WHERE section_key IS NULL;

CREATE TABLE review_blocks (
    id uuid PRIMARY KEY DEFAULT uuidv7(),
    owner_id uuid NOT NULL REFERENCES users (id) ON DELETE CASCADE,
    blocked_id uuid NOT NULL REFERENCES users (id) ON DELETE CASCADE,
    blocked_name text NOT NULL,
    created_at timestamptz NOT NULL,
    CONSTRAINT review_blocks_pair_key UNIQUE (owner_id, blocked_id),
    CONSTRAINT review_blocks_pair_check CHECK (owner_id <> blocked_id),
    CONSTRAINT review_blocks_name_check CHECK (char_length(blocked_name) BETWEEN 1 AND 80)
);

CREATE INDEX review_blocks_blocked_idx ON review_blocks (blocked_id);

CREATE TABLE review_removals (
    id uuid PRIMARY KEY,
    resume_id uuid NOT NULL REFERENCES resumes (id) ON DELETE CASCADE,
    reviewer_id uuid NOT NULL REFERENCES users (id) ON DELETE CASCADE,
    reviewer_name text NOT NULL,
    removed_by text NOT NULL,
    created_at timestamptz NOT NULL,
    removed_at timestamptz NOT NULL,
    CONSTRAINT review_removals_name_check CHECK (char_length(reviewer_name) BETWEEN 1 AND 80),
    CONSTRAINT review_removals_by_check CHECK (removed_by IN ('writer', 'owner')),
    CONSTRAINT review_removals_times_check CHECK (removed_at >= created_at)
);

CREATE INDEX review_removals_resume_idx ON review_removals (resume_id, removed_at);
CREATE INDEX review_removals_reviewer_idx ON review_removals (reviewer_id, removed_at);
CREATE INDEX review_removals_removed_idx ON review_removals (removed_at);

GRANT SELECT, INSERT, UPDATE, DELETE ON resume_reviews, resume_review_comments, review_removals TO aboutme_app;
GRANT SELECT, INSERT, DELETE ON review_blocks TO aboutme_app;

-- +goose Down
SET LOCAL lock_timeout = '5s';

DROP TABLE review_removals;
DROP TABLE review_blocks;
DROP TABLE resume_review_comments;
DROP TABLE resume_reviews;
ALTER TABLE resumes DROP COLUMN feedback_enabled;
```

- `feedback_enabled` is null until an owner publishes with the switch shown.
  Null is closed. The column has no default, so a server or web tab from before
  the release can never open reviews.
- `review_removals` is the [marker](shared-review.md#removed-reviews) of a
  removed review and keeps its ID. `UPDATE` is granted only because `FOR UPDATE`
  needs it; no query changes a row.
- `reviewer_name` and `blocked_name` are the typed name. No table copies an
  email, account name or resume text.
- `revision` counts the writer's saves. Resolving, reopening and marking seen do
  not change it. `seen_revision` is the newest save the owner has displayed.
- The unique index on `(resume_id, reviewer_id)` also serves the cascade from
  `resumes`; the one on `(review_id, position)` serves the cascade from
  `resume_reviews`.
- PostgreSQL cannot check that the reviewer is not the owner or that the counts
  hold. The write transaction does.

## Transactions and locks

This extends the [database lock order](data.md#relational-model): after the
`resumes` and `public_state` rows come `resume_reviews` rows in ID order, then
`review_removals` rows in ID order, then `review_blocks` rows in ID order.
Comments are locked only through their review. Any transaction that touches more
than one review locks them first with `ORDER BY id FOR UPDATE`.

| Transaction                     | Locks, in order                                                                                                                                                                      |
| ------------------------------- | ------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------ |
| Save                            | The writer's `users` row `FOR NO KEY UPDATE`; the `resumes` row by slug `FOR NO KEY UPDATE`; the writer's review row                                                                 |
| Writer's delete; owner's delete | The writer's `users` row `FOR NO KEY UPDATE`; the `resumes` row `FOR KEY SHARE`; the review row, moved to a marker in one statement                                                  |
| Owner's resolve and seen        | The review rows                                                                                                                                                                      |
| Block                           | Both `users` rows in ID order `FOR NO KEY UPDATE`; the owner's `resumes` rows in ID order `FOR KEY SHARE`; that writer's reviews on them                                             |
| Unblock                         | The block row                                                                                                                                                                        |
| Resume delete                   | Its present locks, then the resume's reviews, then its markers, before the row is deleted                                                                                            |
| Account delete                  | Its present locks, then every review the account wrote or received in one ordered query, then their markers the same way, then its blocks on either side, before the user is deleted |
| Retention sweep                 | Review and marker rows with `FOR UPDATE SKIP LOCKED`                                                                                                                                 |

A save and a publish change meet on the resume row, so whichever commits second
sees the first. A save and a block meet on the writer's `users` row in the same
way. A block takes both users first because its foreign keys would otherwise
wait behind an account deletion while holding review rows. A delete takes the
writer and the resume first for the same reason: the marker's foreign keys point
to both. The save never updates the resume row.

**Save**, in one transaction after the text rules pass:

1. Lock the writer. Resolve the slug, lock the resume, and read `live`,
   `sign_in_to_view`, `feedback_enabled`, the owner and the block.
2. The owner gets `review_own_resume`. A closed or blocking resume gets
   `review_unavailable`.
3. Lock the writer's stored review. One older than 180 days is deleted and
   treated as absent.
4. If the name and the ordered anchors and texts equal the stored review, return
   it unchanged, except that `slug_seen` follows a resume renamed since. This
   makes a retry safe whatever the precondition says, so the route needs no
   [idempotency record](../adr/0006-transactional-idempotency.md).
5. Check the precondition. For a new review, then check the resume's count
   (`review_unavailable` when full) and the writer's own limits, which count
   markers under 7 days old in the same query.
6. Resolve every new or changed anchor against
   [the public projection](api.md#public-absence-and-caching) of the locked
   document and take the section type from it.
7. Delete the stored comments and insert the new list with positions from 0. A
   comment that names a stored ID keeps the ID, and keeps `resolved` only when
   its anchor and text are unchanged. Set `slug_seen`, `updated_at` and
   `revision + 1`.

**Unseen** means `revision > seen_revision`. The seen request names each
displayed review with its revision; the server raises `seen_revision` to at most
that number, so a save that lands while the panel is open stays new.

## Routes

All routes are under `/api/v1`, need the session cookie, and answer
`Cache-Control: no-store, no-transform`. Writes need CSRF. They are registered
outside the agent facade, and no MCP tool reaches them. A review ID that belongs
to neither the caller's resume nor the caller answers like a missing one.

| Route                                                         | Purpose                                                                                                                                       | Success                 |
| ------------------------------------------------------------- | --------------------------------------------------------------------------------------------------------------------------------------------- | ----------------------- |
| `GET /review-targets/{slug}`                                  | Whether the caller may review, and their review there                                                                                         | `200`, review or null   |
| `PUT /review-targets/{slug}`                                  | Create or replace the caller's review                                                                                                         | `200` review            |
| `GET /reviews`                                                | Reviews the caller wrote, newest save first, at most 50                                                                                       | `200` summaries         |
| `GET /reviews/{reviewId}`, `DELETE /reviews/{reviewId}`       | Read or delete one the caller wrote, also when closed                                                                                         | `200` review, `204`     |
| `GET /review-counts`                                          | Total and unseen per owned resume that has any                                                                                                | `200`, at most 3        |
| `GET /resumes/{id}/reviews`                                   | `reviews`: received, newest save first, at most 50, with all comments. `removed`: markers, newest first, at most 200, without blocked writers | `200` both lists        |
| `POST /resumes/{id}/reviews/seen`                             | Mark the displayed revisions seen                                                                                                             | `204`                   |
| `DELETE /resumes/{id}/reviews/{reviewId}`                     | Owner's delete                                                                                                                                | `204`                   |
| `PATCH /resumes/{id}/reviews/{reviewId}/comments/{commentId}` | Resolve or reopen                                                                                                                             | `200` review            |
| `POST /resumes/{id}/reviews/{reviewId}/block`                 | Block the writer of a review or marker, and delete their reviews on all owned resumes                                                         | `204`, also on a repeat |
| `GET /review-blocks`, `DELETE /review-blocks/{blockId}`       | List and remove the owner's blocks                                                                                                            | `200`, `204`            |

**Preconditions.** A save sends `If-None-Match: *` to create or
`If-Match: "r<revision>"` to replace, never both. Resolve sends `If-Match` with
the review revision the owner read. Deletes, seen and block take none: each
means the same whatever the writer saved since.

**The setting.** `PublishResumeRequest.feedbackEnabled` is an optional boolean;
omitted keeps the stored value, and it has no publish issue. The owner's resume
resource and summary return `feedbackEnabled` as the stored boolean or null. The
agent facade removes it from its responses, as it does `showcase`. Public JSON
reads carry `feedbackOpen`: live, sign in to view off, and stored true.

### Errors

Checks run in this order, and the first failure answers.

| Status and code                                     | When                                                                                                        |
| --------------------------------------------------- | ----------------------------------------------------------------------------------------------------------- |
| `400 invalid_client_ip`                             | The client address cannot be derived                                                                        |
| `401 session_required`                              | No valid session                                                                                            |
| `403 csrf_rejected`                                 | A write without a valid token or origin                                                                     |
| `429 rate_limited`                                  | The route's limiter, with `Retry-After`                                                                     |
| `400 request_invalid`, `400 precondition_malformed` | A malformed path, body, unknown field, or header; both preconditions at once                                |
| `413 body_too_large`                                | A save over 32 KiB; another body over 8 KiB                                                                 |
| `428 precondition_required`                         | A save or resolve without its precondition                                                                  |
| `422 review_invalid`                                | A text rule; later in the save, an anchor or comment ID. `details.issues[]` gives `path`, `code`, `message` |
| `403 review_own_resume`                             | The caller owns the resume at that slug                                                                     |
| `404 review_unavailable`                            | Missing, private, gated, closed, full or blocking resume; one body and message for all                      |
| `404 review_not_found`                              | A review, comment or block the caller has no part in, or one already deleted                                |
| `404 resume_not_found`                              | An owner route on a resume the caller does not own                                                          |
| `412 review_changed`                                | The stored revision differs, or a create meets a stored review with other text                              |
| `409 review_account_full`                           | The writer already has 50 standing reviews and markers                                                      |
| `409 review_daily_limit`                            | The writer created 10 reviews in the last 24 hours, removed ones included                                   |
| `409 review_block_limit`                            | The owner already has 200 blocks                                                                            |
| `500 internal_error`                                | Anything else; no text or ID in the message                                                                 |

`review_invalid` issue codes are `required`, `too_long`, `too_many`,
`too_large`, `duplicate`, `invalid_characters`, `link_not_allowed`,
`anchor_unknown` and `comment_unknown`. `path` is `reviewerName`, `comments`,
`comments[2].body`, `comments[2].anchor` or `comments[2].id`.

`412` carries no other person's text: only the writer can meet it on a save, and
the owner rereads the list. Logs name the route, status and request ID, never a
name, text, slug or review ID.

## Public page

The Go public render request for a resume page gains `reviewUrl`,
`/app/review/{slug}`, only while `feedbackOpen` is true. The bar shows one
`a.public-review` inside `span.public-actions`, before Projects and Download.
Go's HTML validator accepts it exactly once, with exactly `class` and `href`,
that address and the language's label as its only text child, outside the
article, and requires it when `reviewUrl` is set. The browser updates the link
from `feedbackOpen` on each live refetch. `htmlFormatVersion` rises. Preview
card, Markdown, JSON-LD, PDF, sitemap, `llms.txt`, showcase and project pages do
not change.

## Retention

The daily [privacy sweep](operations.md) deletes reviews with `updated_at` older
than 178 days, oldest first, 1,000 a page and 10,000 a run, and reports its
backlog as the other categories do. Reads, counts and limits ignore reviews
older than 180 days. `expiresAt` is `updatedAt` plus 178 days, the age at which
the sweep may delete the row.

Markers follow at 7 days after `removed_at`, with the same page and run limits
and their own backlog. Every read, limit and block ignores an older one.
`expiresAt` is `removedAt` plus 7 days.

## Export

`exportVersion` becomes 7, after assistant proposals (4), their sources (5) and
[tracks](tracks-contract.md#export) (6). The version is shared by every change
that extends the export: a release that also adds a field takes the next free
number.

| Field                   | Holds                                                              |
| ----------------------- | ------------------------------------------------------------------ |
| Resume `reviews`        | Reviews received: the `reviews` of `GET /resumes/{id}/reviews`     |
| Resume `removedReviews` | Its markers: the `removed` of that route, blocked writers included |
| `writtenReviews`        | Reviews written: the same shape as `GET /reviews/{reviewId}`       |
| `removedReviews`        | Markers of reviews written, in the same shape as the resume's      |
| `reviewBlocks`          | Typed name and time of each block                                  |

The worst case is 200 reviews of 8 KiB text that doubles when JSON-escaped,
4,200 comments with about 350 bytes of structure each, names, 650 markers and
200 blocks: about 5.5 MB. The export cap rises by 6 MiB, from 34,603,008 to
40,894,464 bytes. All rows come from the export's existing snapshot.

## Operator command

`server account-delete` gains two forms. They reuse the exit codes, end marker,
retry rule and self-delete path of the [slug forms](vietnam-host-operations.md).

| Form                                   | Output                                                                                                                                                                                                                                        |
| -------------------------------------- | --------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- |
| `show-review <review-id>`              | `account user=<uuid> slugs=<sorted,csv>`, then `review id=<uuid> saved=<RFC 3339> name=<JSON string>`, then one `comment <JSON string>` line per comment, then the end marker; 4 when the review is absent, also when only its marker is left |
| `confirm-review <review-id> <user-id>` | `deleted user=<uuid> slugs=<sorted,csv>` and the end marker; 4 when the review is absent, 5 when another account wrote it. A marker still names the writer, so a delete after `show-review` does not stop it                                  |

JSON strings escape every character outside printable ASCII, so stored text
cannot drive a terminal. `operations.sh account-delete show-review <review-id>`
saves the 15-minute plan with the review ID in place of the slug, and `apply`
takes `delete-account:<operation-id>:<user-id>:review:<review-id>`. The plan and
audit files hold no name or text.
[Host operations](vietnam-host-operations.md#deletion-by-review) owns how the
review lines reach the operator only, and their output bound.

## Files

| Area                                              | Files                                                                                                                                                                                                                                                                                                                                                            |
| ------------------------------------------------- | ---------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- |
| Go domain, `apps/server/internal/sharedreview`    | `text.go` (name and body rules), `anchor.go` (projection lookup), `types.go`, `save.go`, `written.go`, `received.go`, `removed.go` (markers), `blocks.go`, `limits.go`                                                                                                                                                                                           |
| Go routes, `apps/server/internal/sharedreviewapi` | `service.go` (dependencies, route specs, limiters), `targets.go`, `written.go`, `received.go`, `blocks.go`, `dto.go`, `errors.go`                                                                                                                                                                                                                                |
| SQL                                               | `sql/shared_review.sql`; additions to `account_deletion.sql`, `account_export.sql`, `privacy_retention.sql` and the publish queries                                                                                                                                                                                                                              |
| Go changes                                        | `internal/resumeapi` (publish input, resource, delete locks), `internal/publicresume` and `internal/publicapi` (`feedbackOpen`, link, validator), `internal/directrender`, `internal/mcpapi` (field removal), `internal/accountapi` (export, delete locks, operator), `internal/privacyretention`, `cmd/server/account_delete.go`, `internal/app` (registration) |
| Host                                              | `deploy/vn/scripts/operations.sh`, `deploy/vn/host/operation-account.sh`, `operation-run.sh`, `operation-state.sh`, `docs/runbooks/account-delete.md`                                                                                                                                                                                                            |
| Web                                               | The [UI design](ui/shared-review.md#files) lists them                                                                                                                                                                                                                                                                                                            |

## Doc changes in the same release

| Document                                                                                       | Change                                                                                                            |
| ---------------------------------------------------------------------------------------------- | ----------------------------------------------------------------------------------------------------------------- |
| [Product](product.md)                                                                          | Accept feedback joins the publish controls and the public behavior table                                          |
| [Localization](localization.md)                                                                | `/app/review/{slug}` and `/app/reviews` join the localized routes, and the bar's Feedback label the public chrome |
| [Public page bar](public-page-bar.md)                                                          | The Feedback link, its order, and the two-row rule for three actions                                              |
| [Shell and editor](ui/shell-and-editor.md)                                                     | The Feedback rail tool and the rail's sizes on narrow screens                                                     |
| [Operations](operations.md)                                                                    | The feedback row of the lifecycle table, the export version and cap, and account deletion's rows                  |
| [Host operations](vietnam-host-operations.md) and the [runbook](../runbooks/account-delete.md) | The two review forms of the deletion command                                                                      |
| [Architecture](../architecture.md)                                                             | The new packages and routes                                                                                       |

## Tests

Each test fails when its invariant is broken on purpose.

| Invariant                                            | Test                                                                                                                                                                                                           |
| ---------------------------------------------------- | -------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- |
| Only the owner and the writer read a review          | `sharedreviewapi/access_test.go`: every route with no session, a third account and the wrong side gets the documented 401 or 404, byte-equal to a missing ID                                                   |
| No public representation shows a review              | `publicapi/review_privacy_test.go`: HTML, JSON, Markdown, card and PDF are byte-equal with 0 and 50 reviews                                                                                                    |
| A public page never depends on the session           | Same file, with real sessions: the page is byte-equal with no cookie, the owner's, a writer's and a blocked account's                                                                                          |
| The link shows only while open                       | `publicapi/review_link_test.go`: the table of live, sign in to view and null, false, true; the validator rejects a missing, second, moved or altered link                                                      |
| Null is closed, and an omitted field keeps the value | `resumeapi/publish_feedback_test.go`, and `migrations/shared_review_test.go` for a live resume migrated from 00027                                                                                             |
| No save commits after closing succeeds               | `sharedreview/save_race_test.go`: a save held before its locks while switch off, unpublish, sign in to view, rename and block each commit                                                                      |
| Every refusal looks the same                         | `sharedreviewapi/unavailable_test.go`: missing, private, gated, closed, full and blocked answer byte-equal bodies and headers but the request ID                                                               |
| The owner learns only the typed name                 | `sharedreviewapi/dto_test.go`: exact key sets, and a seeded email, account name, avatar key and user ID appear in no owner response or export                                                                  |
| Hidden entries stay unknown                          | `sharedreview/anchor_test.go`: a hidden, deleted and random entry give the same issue; a stored anchor to a hidden entry survives an edit                                                                      |
| Text rules hold                                      | `sharedreview/text_test.go`: bounds, NFC, CRLF, controls, bidirectional controls, full-width `://`, mixed-case `www.`, and allowed `node.js`                                                                   |
| Saves neither lose nor repeat                        | `sharedreview/save_test.go`: identical retry with either precondition, stale save, two concurrent creates, resolve against a changed revision, reopening on change                                             |
| Limits hold under concurrency                        | `sharedreview/limits_test.go`: the 50th and 51st review of a resume, an account's 10th and 11th in a day and 50th and 51st standing, the 200th and 201st block                                                 |
| A block covers every owned resume                    | `sharedreview/blocks_test.go`: reviews on three resumes go; new saves fail on all; unblock restores nothing                                                                                                    |
| Deletions do not deadlock and leave nothing          | `accountapi/delete_reviews_test.go`: two accounts that reviewed and blocked each other delete at once; a resume delete races a writer's account delete; no row names a deleted account                         |
| A review write changes no public state               | `sharedreview/save_test.go`: revision, `updated_at` of the resume, checkpoints and notifications are unchanged                                                                                                 |
| Deleting escapes neither the block nor the limits    | `sharedreview/removed_test.go`: a marker holds no text, reaches only the owner, blocks its writer, counts for the writer and ends at 7 days; `accountapi/delete_reviews_test.go`: a delete after `show-review` |
| Seen marks only what was shown                       | `sharedreview/received_test.go`: a save between the read and the mark stays unseen                                                                                                                             |
| Age limits hold                                      | `privacyretention/reviews_test.go` at 178 days; read, count and save at 180 days less 1 µs and at 180 days                                                                                                     |
| The export is complete and bounded                   | `accountapi/export_reviews_test.go`: both sides, and the worst case under the cap                                                                                                                              |
| Agents reach nothing                                 | `mcpapi/shared_review_test.go`: the tool registry, every tool result and a bearer request to each route                                                                                                        |
| The operator sees stored text safely                 | `cmd/server/account_delete_review_test.go`: escapes, absent and wrong-account exits, and deletion of a writer with no slug; host script tests check that plan and audit hold no text                           |
| Review text is inert in the browser                  | `apps/web/test/shared-review/received.test.ts`: markup and addresses render as text with no element or link                                                                                                    |
| The web server never requests a review               | `apps/web/test/shared-review/page.test.ts`: server rendering of each page makes no API call                                                                                                                    |
| The whole path works on real HTTPS                   | `deploy/dev-https-browser/shared-review.spec.ts`: publish, follow the link, sign in, save, see the count, resolve, block, turn off                                                                             |
