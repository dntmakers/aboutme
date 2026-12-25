# Proposal contract

Status: Accepted (2026-12-25) under the owner's instruction to build the
accepted [change review](change-review.md) design. The server side is built
behind the flag; its database tests have not run yet and no release carries it.
This page fixes the review setting, storage, owner decisions, lifetime, export
and limits for the review of resume writes. The
[proposal merge contract](proposal-merge-contract.md) fixes part keys, states,
the view and the merge, the
[proposal tools contract](proposal-tools-contract.md) fixes the server seam, the
MCP results, copy and tests, and the
[project proposal contract](project-proposal-contract.md) fixes library project
proposals. Product rules stay in the design and
[ADR 0031](../adr/0031-reviewed-assistant-changes.md); wire shapes are in
[OpenAPI](../api/openapi.yaml).

## Terms

- **S** is the stored resume converted to the current schema version and passed
  through the persistence sanitizer, not saved.
- **V**, the assistant's view, is S with one proposal's open parts applied.
- **Canonical JSON** is the value decoded into the generated Go document types
  and encoded by `encoding/json` with `SetEscapeHTML(false)`. Every comparison
  below compares canonical JSON bytes.

## Flag and setting

`CHANGE_REVIEW_ENABLED` is `true` or `false`, blank meaning `false`; any other
value stops startup. `GET /capabilities` returns it as `changeReview`. Review is
**effective** for a resume when the flag is on, the resume is `live`, and its
`review_enabled` is true.

`PublishResumeRequest` gains optional `reviewEnabled`; omitted keeps the stored
value. It changes no slug, discovery generation or showcase state. Turning it
off or on needs no recent reauthentication: the same session can already change
the published page directly, so a prompt would protect nothing. The write
advances the revision as every publish write does, as a non-draining change. The
publish recovery proof includes it. While the flag is off, a request that
carries it gets the publish issue `disabled` at `reviewEnabled`. Owner resume
responses return the stored `reviewEnabled` with the flag on or off.

While the flag is off the routes under [Owner routes](#owner-routes) answer
`404 resume_not_found`, `pendingChangeCount` is 0, no owner frame is sent, and
everything else behaves as before this contract. Expiry, withdrawal, retention
and export run whether the flag is on or off.

The deploy refuses `CHANGE_REVIEW_ENABLED=true` while the release fence or the
candidate is below the first release that carries this contract, with a
`check_floor` line in `deploy-host.sh`, the same line in `operation-account.sh`,
and a `false` default in `flags.env.example`.

## Storage

Migration `00023_change_review.sql`, with `SET LOCAL lock_timeout = '5s'` in Up
and Down, `GRANT SELECT, INSERT, UPDATE, DELETE` on both tables to
`aboutme_app`, and entries in `grants_test.go`. It only adds, so `schema-floor`
does not move.

`resumes` gains `review_enabled boolean NOT NULL DEFAULT true`.

`resume_proposals`, one assistant's pending changes to one resume:

| Column          | Type               | Rule                                                                                                                  |
| --------------- | ------------------ | --------------------------------------------------------------------------------------------------------------------- |
| `id`            | `uuid`             | Primary key, `DEFAULT uuidv7()`                                                                                       |
| `resume_id`     | `uuid`             | `REFERENCES resumes (id) ON DELETE CASCADE`                                                                           |
| `grant_id`      | `uuid` null        | `REFERENCES oauth_grants (id) ON DELETE SET NULL`                                                                     |
| `client_name`   | `text`             | Copied from the client at insert; `CHECK (char_length(...) <= 64)`                                                    |
| `state`         | `text`             | `CHECK` in `pending`, `decided`, `expired`, `withdrawn`                                                               |
| `next_sequence` | `bigint`           | `DEFAULT 1`, `CHECK (next_sequence >= 1)`; the next number to give out. The proposal's own sequence is this minus one |
| `byte_size`     | `integer`          | UTF-8 length of the canonical JSON values the row and its changes hold; 0 once closed; `CHECK (byte_size >= 0)`       |
| `created_at`    | `timestamptz`      | Time of the first part                                                                                                |
| `updated_at`    | `timestamptz`      | Set by every write to the proposal or its changes                                                                     |
| `expires_at`    | `timestamptz`      | `created_at` plus 14 days, never moved; `CHECK (expires_at > created_at)`                                             |
| `closed_at`     | `timestamptz` null | `CHECK ((state = 'pending') = (closed_at IS NULL))`                                                                   |

- Unique partial index `(grant_id, resume_id) WHERE state = 'pending'`: one
  pending proposal per grant and resume. Rows with a null grant never collide.
- Indexes: `(resume_id, created_at)`, `(grant_id)`,
  `(expires_at) WHERE state = 'pending'`, and
  `(closed_at) WHERE closed_at IS NOT NULL`.

`resume_proposal_changes`, what the owner decides on:

| Column           | Type               | Rule                                                                                                  |
| ---------------- | ------------------ | ----------------------------------------------------------------------------------------------------- |
| `id`             | `uuid`             | Primary key, `DEFAULT uuidv7()`                                                                       |
| `proposal_id`    | `uuid`             | `REFERENCES resume_proposals (id) ON DELETE CASCADE`                                                  |
| `sequence`       | `bigint`           | `CHECK (sequence >= 1)`, `UNIQUE (proposal_id, sequence)`                                             |
| `state`          | `text`             | `CHECK` in `pending`, `accepted`, `rejected`, `dismissed`, `expired`, `withdrawn`                     |
| `part_keys`      | `text[]`           | The keys of `parts` in the same order, kept after the decision; `CHECK (cardinality(part_keys) >= 1)` |
| `parts`          | `jsonb` null       | Array of parts, sorted by key bytes                                                                   |
| `projects`       | `jsonb` null       | Array of pinned projects, empty when there are none                                                   |
| `schema_version` | `integer`          | Document version of the values, set when the change is created                                        |
| `created_at`     | `timestamptz`      |                                                                                                       |
| `updated_at`     | `timestamptz`      | Last time the assistant touched it                                                                    |
| `decided_at`     | `timestamptz` null | `CHECK`: null exactly while `pending`, when `parts` and `projects` are set                            |

- Index `(decided_at) WHERE decided_at IS NOT NULL`. The unique key covers the
  foreign key.
- Every query joins `resumes` on `id` and `user_id`. The grant and the client
  name come from the token's own grant, never from input.
- `byte_size` counts `{"parts", "projects"}` of every pending change, values
  only, no row ids or times. It is one number per proposal, so a later value on
  the row joins the same limits.
- A part key occurs in at most one pending change of a proposal whose values can
  be read.
- Migration `00025` adds its nullable `claims` column to `resume_proposals`, not
  to the changes
  ([attachment points](proposal-tools-contract.md#where-sources-attach)).

A part is `{"key", "base", "result"}`. An omitted `base` or `result` means the
value is absent. JSON `null` is never a part value. A pinned project is
`{"id", "revision", "slug", "updatedAt", "document"}`, the library row as
stored, with `revision` as a decimal string.

Trigger `resume_proposal_notification` runs `notify_resume_proposal()` after
each insert, each update of `state` or `updated_at`, and each delete of a
pending row of `resume_proposals`. It looks up the owner in `resumes`, sends
nothing when the resume is gone, and otherwise calls
`pg_notify('aboutme_proposal', {"account_id", "resume_id"})`. PostgreSQL folds
equal payloads of one transaction, so a decision sends one notification.

## Owner routes

Session routes with tag `resumes`. The write routes also need `csrfToken`. `GET`
uses the resume read limiter and the others the resume write limiter. They are
not agent operations, and each answers `ResumeNotFound` to an agent principal.
The six owner routes,
[project routes](project-proposal-contract.md#owner-routes) included, choose by
the `Authorization` header before they read a session:

- No header: the browser's cookie session.
- App sign-in on, and any value of the header holds a word that starts with the
  assistant prefixes `amat_` or `amrt_`: `404`, with nothing looked up.
- App sign-in on, any other header:
  [bearer mode](mobile-auth.md#authentication-mode). A native token must be
  live; anything else is `401`.
- App sign-in off, any header: `404`, because every bearer is then an
  assistant's or a mistake.

An app session keeps the owner's gates: accepting a project deletion or a new
slug still needs a recent sign-in.

| Method and path                                    | operationId            | Headers                       | Success              |
| -------------------------------------------------- | ---------------------- | ----------------------------- | -------------------- |
| `GET /resumes/{id}/proposals`                      | `listResumeProposals`  |                               | 200                  |
| `POST /resumes/{id}/proposals/{proposalId}/accept` | `acceptResumeProposal` | `If-Match`, `Idempotency-Key` | 200, `ResumeWritten` |
| `POST /resumes/{id}/proposals/{proposalId}/reject` | `rejectResumeProposal` | `Idempotency-Key`             | 204                  |

The list returns the resume `revision` it was computed against and the pending,
unexpired proposals, oldest first, each with the assistant's copied name and
`connected`, false once its grant is deleted or revoked, with their changes by
`created_at` and then id. An update keeps both, and a merge keeps the older, so
a change never moves when the assistant touches it. Each change has one item per
part, in key order: its key, a kind, a target the owner can locate (section with
key, type and name; entry with id and label; field), and `current` beside
`proposed`. `current` is the stored value now, not `base`. `null` means absent,
or gone. For a pending change `current` is also the value the assistant changed;
a stale change shows what the resume holds now.

- A section name is the `displayName` in V, else in S, else an empty string, and
  the web shows the default name of the type.
- An entry label is the first non-empty plain-text value of `jobTitle`,
  `employer`; `degree`, `school`; `name`; or `title`, by type, in V and else in
  S. A profile entry has an empty label.
- An entry order lists `{id, label}` and a structure lists `{key, type, name}`.
- Each pinned project carries its id, revision, `updatedAt` as its save time,
  status, whole content in every language, and `entryId`, the entry that names
  it after the change. The change links the project when it inserts that entry
  or sets its `projectId`, and refreshes it otherwise. The web picks the
  language as the project page does.
- `photo:object` is `true` or `false` for photo and no photo. The digest never
  leaves the server.
- Text is stored text. The web renders it through the editor's sanitizer path.

Related pending changes are listed and decided as one, under the
[joining rule](proposal-merge-contract.md#what-the-owner-decides). A decision
names the joined change by the id and sequence the list gave it and applies to
its members when it runs. Only an owner save makes a stale change pending again,
so `If-Match` keeps an accept from taking a member the owner did not see in the
joined change. A reject has no `If-Match` and may also close a member such a
save joined since; it saves nothing. A change the server cannot read or build is
listed as stale, with `null` where a value does not fit its kind, and reject
closes it without building anything.

Both decision bodies are `{"changes": [{"id", "sequence"}, ...]}` with 1 to 200
items and no repeated id. All proposals of a resume are decided one proposal per
request, so one request locks one proposal row.

`ResumeSummary` gains required `reviewEnabled`. List items also carry
`pendingChangeCount`, the stored pending and stale changes of unexpired
proposals from every assistant, so joined changes count one by one. MCP never
returns that count.

### Accept

A `mutationSpec` with `nonDrainingTransition` and the revision precheck. Its
operation runs after the `users` lock, in this order, and any failure saves
nothing:

1. Lock the `resumes` row `FOR NO KEY UPDATE`. A missing row is
   `404 resume_not_found`; another revision is `412 revision_mismatch`.
2. Lock the `resume_proposals` row `FOR UPDATE`. One that is not on this resume
   is `404 resume_not_found`. One that is closed or past `expires_at` is
   `409 proposal_changed`.
3. Each selected change must be pending with the given sequence number, or the
   answer is `409 proposal_changed`.
4. Each selected change must not be stale, or the answer is
   `409 proposal_stale`.
5. Build the document: S with every open selected part set to its `result`, in
   the order of [View](proposal-merge-contract.md#view), taking the order
   results exactly.
6. Sanitize and validate it once. An invalid document is `422 document_invalid`
   with `details.issues` as on every resume write, for example when one change
   only fits together with another. Its paths point into the resulting document,
   not at a part. A project two entries would name is
   `409 project_already_linked`.
7. Every selected part must now be done, or the answer is `409 proposal_stale`:
   the owner gets exactly what they saw.
8. When `photo:object` is selected, enqueue the deletion of the current object
   key, as the owner's photo delete does.
9. Save through `SaveMetadataAndDocumentTx` with cause `accept` and `Force`, so
   the state before is one checkpoint and the revision advances by one.
10. Set the changes to `accepted` with `decided_at` and null values, and
    recompute the proposal's `byte_size`. With no pending change left the
    proposal is `decided`.
11. Commit with the idempotency record.

Accepting a change whose parts are all done still saves, so the accept path has
one shape. Accepting works while the resume is unpublished or its setting is
off.

### Reject

A versionless `mutationSpec` without `If-Match` or transition: steps 2 and 3
above, then each stale change becomes `dismissed` and each other one `rejected`,
closed as in step 10. Stale changes are accepted input here: Dismiss is this
request. The resume row is read, not locked or written.

`idempotency_key_reuse`, `public_state_busy` and the common errors are as on
every resume write. [Data](data.md#relational-model) owns the lock order.

## Lifetime

| Event                                                                      | Pending changes and proposal become |
| -------------------------------------------------------------------------- | ----------------------------------- |
| `expires_at` passes                                                        | `expired`                           |
| The owner revokes the assistant in Settings (`session_http.go`)            | `withdrawn`                         |
| The owner revokes an already revoked assistant that has pending proposals  | `withdrawn`                         |
| A second-factor change revokes grants (`RevokeGrantsForEpochChangeTx`)     | `withdrawn`                         |
| The client revokes its own token, or idle-client cleanup deletes the grant | Unchanged                           |
| The owner unpublishes, or turns review off                                 | Unchanged                           |
| The resume or account is deleted                                           | Deleted by cascade                  |

- Closing sets `closed_at` or `decided_at` and removes `parts` and `projects` in
  the same statement. Values leave the tables only through the merge, a
  decision, and the whole-proposal expiry and withdrawal statements, all in
  `proposals.sql`. Withdrawal runs in the revoke transaction, after the grant
  row.
- `GET /me/agents` also lists a revoked grant while it has a pending, unexpired
  resume or project proposal, after the live grants, so an assistant that
  disconnects itself cannot leave changes the owner has no control for. Each
  grant carries `connected`, false for such a grant, and the list holds at most
  ten live and ten disconnected grants. Revoking such a grant withdraws them and
  answers 204; with nothing to withdraw it is `404`, as before. A second-factor
  change withdraws them too.
- Every read treats a pending proposal past `expires_at` as gone. A tool call
  that finds one closes it as `expired` first and starts a new proposal.
- The daily privacy retention sweep gains the category `resume_proposals`: close
  expired proposals with `FOR UPDATE SKIP LOCKED`; delete changes decided more
  than 7 days ago; delete proposals closed more than 7 days ago. Each step runs
  1,000 per page and 10,000 per run with a backlog query. Outcomes older than 7
  days are never read. Proposed text is therefore gone within a day of its
  expiry.

## Export

`exportVersion` becomes 4 in Go, OpenAPI, `docs/api/test/privacy.test.ts` and
the Go tests. Each exported resume gains `reviewEnabled` and `proposals`, and
each exported project gains `proposals`
([project proposals](project-proposal-contract.md#lifetime-and-export)), so the
version moves once. A resume proposal exports its id, assistant name, times and
pending changes with id, sequence, schema version, `parts` and `projects`, read
in the same snapshot, with the flag on or off. `photo:object` exports `true` in
place of the digest and `photo:crop` exports only the crop. Decided outcomes and
expired proposals are not exported. A part whose key this release does not know
exports as stored, except that an unknown `photo:` key exports without its
values.

Proposals fit the 25,165,824 bytes that version 3 allows: the worst case is
about 12.3 MiB of version 2 content, 6 MiB of checkpoints and 4 MiB of
proposals. Version 5 adds their
[sources](proposal-sources.md#export-and-retention), version 6 adds
[tracks](tracks-contract.md#export) and version 7 adds
[shared review](shared-review-contract.md#export). They raise the cap by 9 MiB
and 6 MiB to 40,894,464 bytes.

## Limits

[Budgets](budgets.md) holds these rows.

| Limit                                            | Value                                       |
| ------------------------------------------------ | ------------------------------------------- |
| `byte_size` of one proposal's pending changes    | 1,048,576 bytes                             |
| `byte_size` of all pending proposals per account | 4,194,304 bytes, project proposals included |
| Pending changes per proposal                     | 200                                         |
| Pending proposal age                             | 14 days from the first part                 |
| Outcome age                                      | 7 days                                      |

The account sum is read under the `users` row lock, so two assistants cannot
pass it together. The 200 changes bound the panel and one decision request.

## Decisions here

| Decision                                                                  | Reason                                                                                                                                   |
| ------------------------------------------------------------------------- | ---------------------------------------------------------------------------------------------------------------------------------------- |
| An invalid accept answers `422 document_invalid`, not `validation_failed` | REST has one code for an invalid document ([API](api.md#conventions)); `validation_failed` is the MCP code. The design text is corrected |
| One decision request covers one proposal                                  | The design locks one proposal row; two assistants may propose different values for one part, and the second is then stale                |
| Order parts can be refreshed in place                                     | The design keeps an insertion and its order in one change. Without this, one owner reorder would strand every pending insertion          |
| Closed proposals answer `proposal_changed`, not 404                       | The panel already reloads on that code, and the row is the owner's own                                                                   |
| 200 pending changes per proposal                                          | A byte limit alone allows thousands of tiny changes nobody can review                                                                    |
| Proposal routes answer 404 while the flag is off                          | Hidden proposals must look as if review did not exist, and the route table stays equal to OpenAPI                                        |
| A revoked assistant stays listed while its proposals are pending          | A stolen token can fill proposals and then revoke itself; without the row the owner could only reject them one resume at a time          |
| Related changes are joined when read and decided, not stored joined       | An owner edit and its revert can make two stored changes related without a tool call. Joining on read needs no write on an owner save    |
