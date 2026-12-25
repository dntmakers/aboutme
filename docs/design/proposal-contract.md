# Proposal contract

Status: Accepted (2026-12-25) under the owner's instruction to build the
accepted [change review](change-review.md) design. Not implemented yet. This
page fixes the review setting, storage, part keys, algorithms, owner decisions,
lifetime, export and limits for the review of resume writes. The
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
- A part key occurs in at most one pending change of a proposal.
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

## Part keys

This list is closed. `{s}` is a section key and `{e}` an entry id. A value is
**absent** when the property is optional and missing, and **gone** when what
holds it is missing; gone equals no `base` and no `result`.

| Key                                                        | Value                                                                       | Gone when        |
| ---------------------------------------------------------- | --------------------------------------------------------------------------- | ---------------- |
| `metadata:title`                                           | String                                                                      |                  |
| `metadata:lng`                                             | Canonical language tag; absent when reads show `und`                        |                  |
| `personal:fullName`, `personal:headline`                   | String                                                                      |                  |
| `personal:details`                                         | The whole array                                                             |                  |
| `photo:object`                                             | Lowercase hex SHA-256 of the object key; absent without a photo             |                  |
| `photo:crop`                                               | `{"object": <that digest>, "crop": {...}}`, without `crop` when none is set | No photo         |
| `structure`                                                | `{"main": [...], "sidebar": [...]}`, the section keys of `layout.sections`  |                  |
| `section:{s}`                                              | The whole section with its entries; absent when there is none               |                  |
| `section:{s}:displayName`, `section:{s}:iconKey`           | String                                                                      | No section `{s}` |
| `section:{s}:entryOrder`                                   | Array of entry ids                                                          | No section `{s}` |
| `entry:{s}:{e}`                                            | The whole entry; absent when `{s}` holds no such entry                      | No section `{s}` |
| `entry:{s}:{e}:{field}`                                    | The field of the entry type, other than `id`                                | No entry `{e}`   |
| `customization:{path}`                                     | The value at one of the 26 paths of `customization_allowlist.go`            | No container     |
| `customization:header`, `customization:spacing.pageMargin` | The whole optional container; absent when missing                           |                  |

`photo:object` only ever has an absent `result`, since uploads are refused. The
entry fields are the properties of the entry types in
`packages/schema/resume.schema.json`; a test compares the Go list with the
schema.

### Difference

`diff(S, D)` returns the parts that differ between S and a document D with the
same revision, in this order:

1. The two metadata values and the three personal values.
2. `photo:object` when only one side has a photo, and then no `photo:crop`;
   otherwise `photo:crop` when the crops differ.
3. For each section key of either side: `section:{s}` when one side lacks it or
   the types differ, and then nothing else for that section. Otherwise its two
   settings; `entry:{s}:{e}` for an entry only one side holds; each field of an
   entry both hold; and `section:{s}:entryOrder` when the id lists differ.
4. `structure` when either column differs.
5. For `header` and `spacing.pageMargin`, the container key when one side lacks
   the container, otherwise its paths; then every other path.

## Part and change states

Against S, a part is **open** when the stored value equals `base`, **done** when
it equals `result`, and **moved** otherwise.

The owner sees a pending change as **stale** when any part is moved; a pinned
project is missing or its library revision differs; `schema_version` is not the
current version; or a `result` changes under the current sanitizer. Otherwise it
is **pending**. The state is computed on every read and decision and never
stored.

### View

`view(S, P)` uses the parts of P's pending changes at the current schema
version:

1. Apply every open part except the order parts (`section:{s}:entryOrder` and
   `structure`): section removals and insertions, entry removals, entry
   insertions at the end of the section, fields, settings, customization
   containers and then paths, personal values, metadata, and the photo.
2. For each section, take `entryOrder.result` when that part is open and names
   exactly those entries of moved `entry:{s}:*` object parts that the section
   now holds. Otherwise take the stored order without removed ids and with
   inserted ids at the end.
3. Place sections the same way from `structure` and the `section:{s}` parts; an
   inserted section goes to the column its `structure.result` names, or `main`.

A part the view took is **applied**; moved parts never are. The view leaves out
an open insertion or link that repeats an entry id or project link; accepting it
answers `project_already_linked` or `document_invalid`.

## Merging a tool call

The tool ran against V and produced D ([seam](proposal-tools-contract.md#seam)).
With P the grant's pending proposal, or none:

1. Compute `B = diff(S, V)` and `A = diff(S, D)`.
2. `C` is every key whose `result` differs between A and B, or that only one of
   them holds.
3. Start one new change `c`. For each key of `C`: remove P's part with that key,
   if any; when A holds the key, add its part from A, whose `base` is the stored
   value, to `c`; and when the removed part was applied and A holds the key,
   mark the change it left to merge into `c`. A part that was not applied leaves
   its old change alone, so a new write never joins a stale change.
4. For each order key that A and B hold with the same `result`, whose part in P
   was not applied and is at the current schema version, replace that part's
   `base` and `result` with A's. This moves an insertion's order onto the
   owner's newer order without splitting it from the entry.
5. Merge every marked change into `c`. The result keeps the id and `created_at`
   of the oldest one.
6. Merge changes until no two of them hold related parts. Only open parts count.
   Two parts are related when one is an `entry:{s}:{e}` object part and the
   other is `section:{s}:entryOrder`; when one is a `section:{s}` part and the
   other is `structure`; when one's `base` and the other's `result` hold the
   same entry id; or when one's `base` and the other's `result` name the same
   `projectId`.
7. Pin projects: for each entry with a `projectId` in D that a key of `C`
   touches or that `refresh_project_entry` named, store the project at its
   current library revision in the change that holds the entry's parts,
   replacing an older pin. Drop a pin when no part of its change belongs to an
   entry that names the project in D.
8. Delete changes with no part. A change is **touched** when it is new, gained,
   lost or replaced a part, absorbed another, or got a different pin. Each
   touched change takes the next sequence number, in `created_at` order, and a
   new `updated_at`. A change keeps the `schema_version` it began with; one at
   an older version is never applied, merged or refreshed.
9. A proposal with no pending change left becomes `decided` when it holds
   decided changes, and is deleted otherwise.
10. Compute the proposal's `byte_size` and check the [limits](#limits). Over any
    of them, roll back with `proposal_limit`.

When no change is touched, no proposal row is written and the call still answers
`proposed`. A repeated identical write is therefore harmless, and step 4 lets it
refresh an insertion that went stale because the owner reordered the section.

These rules imply the design's three cases: an open part keeps its `base` and
takes the new `result`; a moved part leaves its change, takes the stored value
as `base` and starts a new change; and a part whose `result` equals its `base`
leaves the proposal.

## Owner routes

Session routes with tag `resumes`. The write routes also need `csrfToken`. `GET`
uses the resume read limiter and the others the resume write limiter. They are
not agent operations, and each answers `ResumeNotFound` to an agent principal.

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

Both decision bodies are `{"changes": [{"id", "sequence"}, ...]}` with 1 to 200
items and no repeated id. All proposals of a resume are decided one proposal per
request, so one request locks one proposal row.

`ResumeSummary` gains required `reviewEnabled`. List items also carry
`pendingChangeCount`, the pending and stale changes of unexpired proposals from
every assistant. MCP never returns that count.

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
   the order of [View](#view), taking the order results exactly.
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
| A second-factor change revokes grants (`RevokeGrantsForEpochChangeTx`)     | `withdrawn`                         |
| The client revokes its own token, or idle-client cleanup deletes the grant | Unchanged                           |
| The owner unpublishes, or turns review off                                 | Unchanged                           |
| The resume or account is deleted                                           | Deleted by cascade                  |

- Closing sets `closed_at` or `decided_at` and removes `parts` and `projects` in
  the same statement. Values leave the tables only through the merge, a
  decision, and the whole-proposal expiry and withdrawal statements, all in
  `proposals.sql`. Withdrawal runs in the revoke transaction, after the grant
  row.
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
each exported project gains `proposals`, which stays an empty array until
library project proposals ship, so the version moves once. A resume proposal
exports its id, assistant name, times and pending changes with id, sequence,
schema version, `parts` and `projects`, read in the same snapshot, with the flag
on or off. `photo:object` exports `true` in place of the digest and `photo:crop`
exports only the crop. Decided outcomes and expired proposals are not exported.

The cap stays 25,165,824 bytes: the worst case is about 12.3 MiB of version 2
content, 6 MiB of checkpoints and 4 MiB of proposals.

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
