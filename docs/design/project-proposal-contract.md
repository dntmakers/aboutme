# Project proposal contract

Status: Accepted (2026-12-25) under the owner's instruction to build the
accepted [change review](change-review.md#library-project-proposals) design. The
server side is built behind the flag; its database tests have not run yet and no
release carries it. It reuses the terms, flag and limits of the
[proposal contract](proposal-contract.md).

## When a project is under review

A project is under review when the flag is on and one of the account's resumes
under effective review links it in its stored content, hidden entries included,
or in a pin or the `result` of any part of any assistant's pending proposal,
whether that part is open or moved. A moved link counts because the owner can
bring its section back, and the link would then be pending again. The resumes,
their proposals and the library are read under the `users` row lock.

`projectapi` decides this before it plans any public fence, so a refused or
proposed write never drains a page, and again inside the transaction:

1. Replay a stored idempotent response first, as today.
2. Read the state. Under review, take the proposal path; otherwise the normal
   path.
3. Inside the transaction, after the token and scope check, read it again. A
   difference rolls back and repeats from step 2, at most three times, then
   answers `503 public_state_busy`.

## Storage

Migration `00024_project_proposals.sql`, with the same lock timeout, grants and
test entries as [00023](proposal-contract.md#storage). It only adds.

`project_proposals`:

| Column                                   | Type               | Rule                                                                                      |
| ---------------------------------------- | ------------------ | ----------------------------------------------------------------------------------------- |
| `id`                                     | `uuid`             | Primary key, `DEFAULT uuidv7()`                                                           |
| `user_id`                                | `uuid`             | `REFERENCES users (id) ON DELETE CASCADE`                                                 |
| `project_id`                             | `uuid`             | The library project; no foreign key, so an accepted deletion keeps its outcome for 7 days |
| `grant_id`                               | `uuid` null        | `REFERENCES oauth_grants (id) ON DELETE SET NULL`                                         |
| `client_name`                            | `text`             | As in `resume_proposals`                                                                  |
| `kind`                                   | `text`             | `CHECK` in `update`, `delete`                                                             |
| `state`                                  | `text`             | `CHECK` in `pending`, `accepted`, `rejected`, `dismissed`, `expired`, `withdrawn`         |
| `sequence`                               | `bigint`           | `DEFAULT 1`; plus one on every write that changes the row while pending                   |
| `base_revision`                          | `bigint`           | The project revision the tool named; `CHECK (base_revision >= 1)`                         |
| `result`                                 | `jsonb` null       | `{"slug", "document"}` after `project.Prepare`; set only while a pending `update`         |
| `byte_size`                              | `integer`          | Canonical JSON length of the values the row holds; 0 for a deletion and once closed       |
| `created_at`, `updated_at`, `expires_at` | `timestamptz`      | As in `resume_proposals`                                                                  |
| `closed_at`                              | `timestamptz` null | Null exactly while `pending`                                                              |

- The row is at once the proposal and its one change, so `sequence` serves both.
- Unique partial index `(grant_id, project_id) WHERE state = 'pending'`.
- Indexes: `(user_id, project_id)`, `(grant_id)`,
  `(expires_at) WHERE state = 'pending'`, and
  `(closed_at) WHERE closed_at IS NOT NULL`.
- Trigger `project_proposal_notification`, on the same events as the resume one,
  sends `{"account_id", "project_id"}` on `aboutme_proposal`. The payload parser
  accepts exactly one of `resume_id` and `project_id`.

Any delete of a library project, by the owner or by an accepted proposal, closes
the project's other pending proposals as `dismissed` and removes their values in
the same transaction, because the owner no longer has a project editor to open.
No owner read returns them; each assistant can read that outcome for 7 days. A
pending resume change that pinned the project becomes stale.

## Proposing

One part, with the key `project`, holds the whole project. `00025` adds its
nullable `claims` column to `project_proposals` too, under the same
[attachment points](proposal-tools-contract.md#where-sources-attach). It is
**pending** while the project's revision equals `base_revision`, and **stale**
when the revision moved, or an `update` `result` cannot be read or changes under
the current sanitizer.

`update_project` under review, in one transaction with its idempotency record:

1. Lock the `users` row, check the token and scopes, and match the named
   revision, or answer `revision_conflict`.
2. Run the checks of a normal replace without writing: `project.Prepare`, the
   stored size with evidence, and slug availability. A slug change also consumes
   the slug limiter. `ReplaceTx` and this path share one function for them.
3. When the slug and document equal the stored project, delete the grant's
   pending proposal, if any. Otherwise insert or replace it: `kind` `update`,
   the new `result` and `base_revision`, the next `sequence`, and the unchanged
   `created_at` and `expires_at`. An update replaces a pending deletion. A write
   equal to the pending proposal changes nothing.
4. Check the per-proposal and per-account [limits](proposal-contract.md#limits).
   The account sum covers resume and project proposals.

`delete_project` does step 1, then stores `kind` `delete` with no `result`.

## Owner routes

Session routes with tag `projects`, under the rules of the
[resume proposal routes](proposal-contract.md#owner-routes): the same limiters,
CSRF and flag behavior, with `404 project_not_found` in place of
`resume_not_found`. No agent reaches them: a request that carries an assistant
token answers that 404 before the session is read, by the
[same header rule](proposal-contract.md#owner-routes).

| Method and path                                     | operationId             | Headers                       | Success |
| --------------------------------------------------- | ----------------------- | ----------------------------- | ------- |
| `GET /projects/{id}/proposals`                      | `listProjectProposals`  |                               | 200     |
| `POST /projects/{id}/proposals/{proposalId}/accept` | `acceptProjectProposal` | `If-Match`, `Idempotency-Key` | 200     |
| `POST /projects/{id}/proposals/{proposalId}/reject` | `rejectProjectProposal` | `Idempotency-Key`             | 204     |

The list returns the project's `revision` and `current` slug and content, the
published linking resumes an accept would change at once, and each pending
proposal with its assistant, times, sequence, kind, status and `proposed` slug
and content, which is null for a deletion. A proposed slug may differ from the
current one, because `update_project` can rename; the owner must see it, since
accepting it moves the project's public address. Evidence is never part of a
proposal. `listProjects` items carry `pendingProposalCount`; no other project
response does, and MCP never returns it.

Both decision bodies are `{"sequence": n}`.

**Accept** is the owner's library save with the stored result, so it reuses
`ReplaceProject` and `RemoveProject` with their fences, revision advances and
slug holds:

1. `If-Match` names the project revision; a different one is
   `412 revision_mismatch`.
2. The `Authorize` closure checks the session, then locks the proposal row.
   Unknown is `404 project_not_found`; closed, expired or at another sequence is
   `409 proposal_changed`; stale is `409 proposal_stale`.
3. A deletion or a slug change needs recent reauthentication, or
   `403 reauth_required`, exactly as `deleteProject` and `replaceProject` do.
4. The replace or remove closure applies the edit and closes the proposal as
   `accepted`. Slug conflicts, the slug limiter and `public_state_busy` answer
   as they do on a library save, and so does `422 document_invalid`, which
   carries no issue paths there either.

The response holds the project, or null after a deletion, and `changedResumes`.

**Reject** closes the proposal as `rejected`, or `dismissed` when it was stale.
It takes the same request either way.

An accepted update moves the project's revision, so a pending resume change that
pinned the old revision becomes stale, and the assistant links or refreshes it
again.

## Lifetime and export

Expiry, withdrawal, client revocation, retention and outcome age follow the
[resume proposal lifetime](proposal-contract.md#lifetime); the retention
category is `project_proposals`. Unpublishing, or turning review off, leaves the
proposal pending. Project proposals export under each project's `proposals`
array, from export version 4 on, with id, assistant name, times, kind, sequence,
base revision and `result`.

A rollback to a release that has review of resume writes but not this contract
leaves the rows in place, unread, and refuses the two tools, so this contract
needs no floor of its own.

## Tool results

| Tool             | Result under review                                                                                                                          |
| ---------------- | -------------------------------------------------------------------------------------------------------------------------------------------- |
| `update_project` | `{outcome: "proposed", revision, project, view, changed_resumes: []}`: the stored project, and `view` with the result                        |
| `delete_project` | `{outcome: "proposed", id, deleted: false, changed_resumes: []}`                                                                             |
| `get_project`    | Adds `review: {effective}`, true when the project is under review, and `view` while the calling grant has a pending update that is not stale |
| `list_projects`  | Each item adds `review: {effective}`                                                                                                         |
| `list_proposals` | Adds the grant's project proposals when it also holds `projects:read`                                                                        |

A `view` is `{slug, document}` with the REST field names of a project write.
When `view` is present, the next `update_project` starts from it.

## Code

| File                                                              | Holds                                                         |
| ----------------------------------------------------------------- | ------------------------------------------------------------- |
| `migrations/00024_project_proposals.sql`                          | The table, trigger and grants                                 |
| `sql/project_proposals.sql`                                       | Queries                                                       |
| `internal/proposal/library.go`, `library_store.go`                | State, limits, insert, replace, close                         |
| `internal/projectapi/review.go`                                   | The under-review read, the path choice and its three attempts |
| `internal/projectapi/proposal_write.go`                           | Proposing an update or a deletion                             |
| `internal/projectapi/proposal_routes.go`, `proposal_decisions.go` | The three owner routes                                        |
| `internal/mcpapi/tools_projects_review.go`                        | The result types above                                        |

## Tests

| Invariant                                    | Test                                                                                                                                    |
| -------------------------------------------- | --------------------------------------------------------------------------------------------------------------------------------------- |
| No library write reaches a page under review | The release test with both tools proposing; linked by stored content, by a hidden entry, and by another grant's pending link            |
| The path cannot change under a write         | Review turned on, off, and a link accepted between the read and the transaction; three changes answer `public_state_busy` with no write |
| A refused or proposed write drains nothing   | The coordinator sees no plan for either tool under review                                                                               |
| Accept equals the owner's save               | Same rows, revisions, holds and fences as `replaceProject` and `deleteProject`; reauthentication for a rename and a deletion            |
| Accept applies only what the owner saw       | Another sequence, a moved revision, an evidence write between, an expired proposal, a replay of the same key                            |
| A deletion leaves nothing undecidable        | Other pending proposals become `dismissed`; the accepted outcome stays readable for 7 days                                              |
| Bounds and lifetime                          | The account limit across both tables; expiry, withdrawal, retention, account deletion counts, export; migration Up, Down, Up            |
| Scope and privacy                            | Another account's project and proposal ids answer 404; agents get 404 on all three routes; `projects:read` is needed to list them       |
