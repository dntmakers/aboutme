# Proposal tools contract

Status: Accepted (2026-12-25) under the owner's instruction to build the
accepted [change review](change-review.md) design. The server side is built
behind the flag; its database tests have not run yet, no release carries it, and
the screens are separate work. This page fixes how the MCP tools propose instead
of saving, their results, the owner stream frame, the server instructions, the
code layout and the tests. The [proposal contract](proposal-contract.md) fixes
storage, parts and decisions, and its terms S, V and P apply here. Screens and
every other string belong to the UI spec.

## Seam

Tool logic exists once. A proposing call runs the same decoder, handler and
operation as a save, with a different writer behind it.

**Policy.** `mutationSpec` gains `Review`: `proposes` or `refuses`. Every agent
operation on an existing resume sets it, and an agent call whose spec leaves it
unset is refused under review, so a tool added later fails closed.

**Path.** In `executeMutation`, after a stored response had its chance to replay
and before `Prepare`, an agent call with the flag on reads the resume row:

1. The row is missing or not at the named revision: take the normal path, whose
   own checks answer `404` or `412`.
2. Review is not effective: take the normal path.
3. The policy is `refuses`: answer `409 owner_review_required`. This is before
   `upload_photo` decodes the image or writes an object.
4. The policy is `proposes`: take the proposing path, without `Transition`,
   fence or public-state coordinator, because no public row changes.

Both paths compute effective review again from the locked row and answer
`503 public_state_busy` with nothing written when it differs. On the saving path
one check before the operation covers every agent call that names an existing
resume, whether or not it has a transition; a row at another revision keeps its
`412`. That cannot happen while every publish write advances the revision; the
check keeps a later change from opening a hole. Replay first means a retry
returns what the first call returned, `saved` or `proposed`, even when the
setting changed in between. Refusals are not stored.

**Writer.** `mutationContext` gains a writer, and the operations call it instead
of `Service.resumes`:

```go
type resumeWriter interface {
    GetTx(context.Context, *store.Queries, uuid.UUID, uuid.UUID) (resume.Resume, error)
    SaveDocumentTx(context.Context, *store.Queries, uuid.UUID, uuid.UUID, schema.Resume, int64, resume.CheckpointWrite) (resume.Resume, error)
    SaveMetadataAndDocumentTx(context.Context, *store.Queries, uuid.UUID, uuid.UUID, string, *string, schema.Resume, int64, resume.CheckpointWrite) (int64, error)
    RequireSaved(saved resume.Resume, expected int64) error
    Persists() bool
}
```

- The saving writer wraps the current boundary. `RequireSaved` is
  `requireNextRevision` and `Persists` is true.
- The proposing writer validates as the store does (`ValidateForStore`,
  `checkProjectLinksTx`), keeps the title, language and document it was given,
  and returns them at the unchanged revision. `RequireSaved` requires that same
  revision. `Persists` is false, which skips `BeforeSave`; only the photo delete
  uses it, and accept enqueues that deletion.

**Proposing transaction**, inside `idempotency.Execute` and so under the `users`
lock:

1. Check the token and scopes again, as every agent write does.
2. Lock the `resumes` row `FOR NO KEY UPDATE`; check ownership, revision and
   effective review.
3. Lock the grant's pending proposal `FOR UPDATE` and load its changes. Close it
   as `expired` when it is past `expires_at`, and go on without one.
4. Build S and V, and set `CurrentResume` to V at the stored revision.
5. Run the operation with the proposing writer. Its errors are the tool's usual
   errors, and its response is discarded.
6. Build D from the captured values and
   [merge](proposal-merge-contract.md#merging-a-tool-call).
7. Store the changes and answer `200` with
   `{"data": {"outcome": "proposed", "resume": <stored resume>, "view": <new V>}}`.
   The idempotency record commits with them.

The request, its operation identity and its fingerprint are those of a saving
call. A view that links a library project the owner has since deleted answers
`not_found` for every write until the assistant removes that link, because the
proposing writer runs the store's own link check.

## Results

With the flag off, the registry, every schema and every result are byte for byte
those of the release before. `NewServer` takes the flag and registers either the
current output types or the ones below; it never sends an empty new field.

With the flag off the registry has 30 tools. With the flag on it has 31: those
30 and `list_proposals`. Inputs do not change. Existing fields keep their
meaning: `state` and `revision` always describe the stored resume.

| Result                 | Shape with the flag on                                                                                   |
| ---------------------- | -------------------------------------------------------------------------------------------------------- |
| Resume write, saved    | `{outcome: "saved", revision, state}`                                                                    |
| Resume write, proposed | `{outcome: "proposed", revision, state, view}`                                                           |
| `delete_resume`        | `{outcome: "saved", revision, id, deleted}`                                                              |
| Project write          | The current fields and `outcome`                                                                         |
| `get_resume`           | `{state, review: {effective}, view?}`                                                                    |
| `list_resumes`         | Each item adds `review: {effective, pending_changes}` and, with a pending proposal, `view: {title, lng}` |

- `view` is `{title, lng, document}` with the document as REST emits it. A read
  returns it only while the calling grant has a pending proposal, and also when
  review is no longer effective.
- `pending_changes` counts the calling grant's own changes.
- `get_resume_for_comparison` compares the `view` when there is one, because the
  assistant would propose from that text. Its `revision` stays the stored one.
- A read checks the stored document but not the `view`. An owner edit and a
  pending change can each be valid and invalid together; the assistant must see
  that view to repair it. The next write then answers `validation_failed` until
  its result is valid.
- A proposed answer that replays after the flag goes off returns the stored
  resume in the old shape, because the registered output type has no `view`.
- `reviewEnabled` and `pendingChangeCount` join `signInToView` and `showcase` in
  `stripAgentOnlyFields`: no tool shows the setting itself or that another
  assistant has proposals.

### Tools under effective review

| Tool                                                                        | Behavior                                                                                                   |
| --------------------------------------------------------------------------- | ---------------------------------------------------------------------------------------------------------- |
| `list_resumes`, `get_resume`, `list_proposals`                              | Read, as above                                                                                             |
| `get_photo`                                                                 | Reads the stored photo, even with a proposed deletion                                                      |
| `list_projects`, `get_project`                                              | Read the library                                                                                           |
| `get_guide`, `get_resume_for_comparison`                                    | Read; a guide holds no account data, and the comparison follows the rule above                             |
| `get_skill_evidence`                                                        | Reads the stored resume and library, not the `view`: a pending change is no record yet                     |
| `list_track_entries`, `get_track_entry`                                     | Read the private tracks                                                                                    |
| `create_track_entry`, `update_track_entry`, `delete_track_entry`            | Not under review: save at once, with no `outcome`, because a track entry never reaches a public page       |
| `create_resume`, `create_project`                                           | Save; both are on no published page                                                                        |
| `update_resume_metadata`, `update_personal_details`, `update_customization` | Propose                                                                                                    |
| `upsert_entry`, `delete_entry`, `update_section`, `update_structure`        | Propose; an entry or section the assistant proposed earlier can be edited or deleted before it is accepted |
| `link_project`, `refresh_project_entry`                                     | Propose, and pin the project revision                                                                      |
| `update_photo_crop`, `delete_photo`                                         | Propose; a crop after a proposed deletion is `not_found`                                                   |
| `upload_photo`, `delete_resume`                                             | `owner_review_required`                                                                                    |
| `update_project`, `delete_project`                                          | Propose while the [project is under review](project-proposal-contract.md), else save                       |

A tool on a resume without effective review saves, whatever another resume's
setting is.

### `list_proposals`

Description: "List this connection's proposed changes that are pending or were
decided in the last 7 days." It takes no arguments, needs `resumes:read`, reads
by the calling grant and account, and returns, newest first:

```json
{
  "proposals": [
    {
      "id": "018f5b6a-9a3e-7c21-8b1e-0000000000d1",
      "kind": "resume",
      "resume_id": "018f5b6a-9a3e-7c21-8b1e-000000000010",
      "state": "pending",
      "created_at": "2026-12-25T09:00:00Z",
      "expires_at": "2027-01-08T09:00:00Z",
      "changes": [
        {
          "id": "018f5b6a-9a3e-7c21-8b1e-0000000000e1",
          "state": "stale",
          "parts": ["personal:headline"],
          "updated_at": "2026-12-25T09:00:00Z"
        }
      ]
    }
  ]
}
```

- Proposal `state` is `pending`, `decided`, `expired` or `withdrawn`. Change
  `state` is `pending`, `stale`, `accepted`, `rejected`, `dismissed`, `expired`
  or `withdrawn`; a decided change adds `decided_at`.
- A pending proposal past `expires_at` that no sweep has closed yet is listed as
  `expired`, its undecided changes too, with `expires_at` as `decided_at`. It
  leaves the list 7 days after that time. The state then does not depend on when
  the sweep runs.
- It returns keys and outcomes, never part values. The one exception is the
  [`claims`](proposal-sources.md#what-it-adds-to-the-proposal-contract) of a
  pending change, which quote lines the assistant itself proposed. It reads the
  rest of its proposed text with `get_resume`.
- With project proposals, an item with `kind` `project` has `project_id` in
  place of `resume_id` and one change with `parts` `["project"]` and `action`
  `update` or `delete`.
- A client that revoked its own token and was approved again holds a new grant
  and does not see its older proposals. The owner still does.

### Errors

| Handler answer              | Tool error                      |
| --------------------------- | ------------------------------- |
| `409 owner_review_required` | `owner_review_required`         |
| `409 proposal_limit`        | `proposal_limit`                |
| `503 public_state_busy`     | `rate_limited`, as today        |
| Any other                   | As `mapAgentResponseError` does |

Both codes join `closedToolCode` and the REST error vocabulary. No owner route
returns them, so OpenAPI does not list them. Tool calls charge the same limits.

## Owner frame

The listener also listens on `aboutme_proposal`, with its own closed payload
parser; a malformed payload drops the listener as for revisions. The hub
delivers it only to subscriptions of that account, never to public streams or to
the hub's `Observe` hook, which drives preview cards. The owner stream sends:

```text
event: proposals
data: {"version":1,"resume_id":"22222222-2222-4222-8222-222222222222"}
```

A project proposal sends the same event with `project_id` in place of
`resume_id`. It has no `id`, because it carries no revision. The client
refetches the proposals of that resume or project, and the list when it shows
one. Every reconnect refetches both ([realtime](realtime.md#stream-contract)).
An accept sends this frame and the normal revision frame.

## Instructions and public copy

The server instructions stay English only. With the flag on, this text goes
before the sentence on publishing:

> "When review.effective is true, start edits from view if it is present, else
> from state. Writes then return outcome proposed and wait for the owner, who
> accepts or rejects them in the editor; the stored resume and its revision do
> not change, so keep passing that revision. list_proposals shows pending
> changes and their outcomes. owner_review_required means only the owner can do
> this, in the editor: tell them. proposal_limit means the owner must decide
> pending changes first."

The UI spec owns the consent, MCP guide, privacy and Terms text in both
languages, and
[how those pages read the flag](ui/proposed-changes-notices.md#reading-the-flag).
`GET /capabilities` needs no session or cookie, has no limiter and is never
cached. That text must match the [lifetimes](proposal-contract.md#lifetime) and
the tool table above.

## Where sources attach

A later release lets an assistant name the source of what it adds (proposal
sources). It adds one nullable `claims` column, in migration `00025`, to
`resume_proposals` and to `project_proposals`, and attaches at these points
without changing them:

| Point        | What this contract provides                                                                                                                                                                                                                        |
| ------------ | -------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- |
| Tool call    | `resumeapi.AgentCall` and `projectapi.AgentCall` reach the proposing transaction through the mutation input, whose digest covers every member that is present                                                                                      |
| Merge        | `merge` returns the parts, the touched changes and the keys of the parts the tool writes, also when nothing changed. A hook runs on that result before step 8 gives out sequence numbers, may touch more changes, and may add bytes before step 10 |
| Clearing     | Values are removed only by the statements the [lifetime](proposal-contract.md#lifetime) names                                                                                                                                                      |
| Reads        | A pending change in the REST list, `list_proposals` and the export is an object that can gain a member; parts are found by their key, unique in the proposal                                                                                       |
| Write result | The `proposed` data object can gain a member, computed from the touched changes                                                                                                                                                                    |

The proposal's sequence that `claims` compares with is `next_sequence` minus
one, or `sequence` for a project proposal. A decision does not move it.

## Code

No non-test Go file passes 400 lines. Paths are under `apps/server/`.

| File                                                            | Holds                                                            |
| --------------------------------------------------------------- | ---------------------------------------------------------------- |
| `migrations/00023_change_review.sql`, `sql/proposals.sql`       | Schema and queries                                               |
| `internal/config/change_review.go`                              | The flag                                                         |
| `internal/proposal/parts.go`, `values.go`                       | Key grammar, part type, canonical values of a document           |
| `internal/proposal/diff.go`, `apply.go`, `view.go`              | `diff`, part application, the view and placement                 |
| `internal/proposal/state.go`, `pins.go`                         | Open, done, moved, stale; pinned projects                        |
| `internal/proposal/decidable.go`                                | Joining related changes for the owner                            |
| `internal/proposal/named_projects.go`                           | The library projects a pending proposal names                    |
| `internal/proposal/merge.go`, `related.go`                      | The merge and its related-part closure                           |
| `internal/proposal/store.go`, `limits.go`, `close.go`           | Load and save rows, limits, expiry and withdrawal                |
| `internal/resumeapi/review_path.go`, `resume_writer.go`         | Policy, path choice, the two writers                             |
| `internal/resumeapi/proposal_write.go`                          | The proposing transaction and its response                       |
| `internal/resumeapi/proposal_routes.go`, `proposal_response.go` | Owner routes, decoding, list items, targets and labels           |
| `internal/resumeapi/proposal_accept.go`, `proposal_reject.go`   | The two decisions                                                |
| `internal/resumeapi/proposal_agent_reads.go`                    | `review` and `view` on agent reads; the data of `list_proposals` |
| `internal/projectapi/review.go`                                 | The path choice of [library edits](project-proposal-contract.md) |
| `internal/mcpapi/tools_proposals.go`, `review_outputs.go`       | `list_proposals`, the result types with the flag on              |
| `internal/realtime/proposals.go`                                | The second channel's parser and hub delivery                     |
| `internal/accountapi/export_proposals.go`                       | Export                                                           |
| `internal/privacyretention/proposals.go`                        | The retention category                                           |

`internal/proposal` is pure except `store.go`, `limits.go` and `close.go`; it
imports `resume`, `project` and `store`, takes the sanitizer as a function, and
imports no handler package. `oauthsrv` calls the withdraw query directly.
`resumeIDFromPrepared` learns the decision input.

## Tests

| Invariant                                         | Test                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                     |
| ------------------------------------------------- | -------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- |
| **Release test**: no tool changes anything public | On a published resume under review with a photo, a linked project and a showcase listing, call each of the 31 tools with valid input, taking the list from the registry so a new tool fails the test. Compare before and after: every stored row a public read selects, the discovery generation, the preview card and showcase rows; the served JSON, Markdown, photo, `sitemap.xml` and `llms.txt` bytes; and, for the resume and project pages, the whole request the Go handlers send to the renderer. PDF and card images are printed from the same rows and photo object, so they are not rendered |
| A new tool fails closed                           | An agent operation on an existing resume without a `Review` policy is refused under review; every current one sets it                                                                                                                                                                                                                                                                                                                                                                                                                                                                                    |
| Flag off changes nothing                          | Golden registry, schemas, instructions and one result per tool over fixed handler answers, which proves the MCP layer's bytes; the real handlers' reads are the same bytes before and after proposals are hidden, a write answers the bytes of the next read, and both hold the golden's fields and no review field; owner routes 404; pending proposals hidden, still expiring and exported; shown again when the flag returns                                                                                                                                                                          |
| The key list is complete                          | For every field of the document schema, changing it yields exactly one listed part; applying `diff(S, D)` to S gives D, over generated documents                                                                                                                                                                                                                                                                                                                                                                                                                                                         |
| Merge                                             | One case per numbered step: repeat, revert, edit of a proposed insertion, owner edit of the same and of another field, owner reorder, delete after edit, move of an entry between sections, unlink in one entry and link in another, old schema version                                                                                                                                                                                                                                                                                                                                                  |
| Accept writes exactly what the owner saw          | Every kind of change; other changes stay decidable after one is accepted; part already done; changed sequence, stale, invalid subset, second entry for a project; moved, missing and unchanged pin; sanitizer change; one checkpoint, one revision, one media deletion                                                                                                                                                                                                                                                                                                                                   |
| Decisions are safe to repeat and race             | Replay; key reuse; accept against an owner save, against a tool call and against the sweep; two assistants with the same part                                                                                                                                                                                                                                                                                                                                                                                                                                                                            |
| Replay outlives the setting                       | A proposed call replays after review is off; a saved call replays after it is on; a refusal is evaluated again                                                                                                                                                                                                                                                                                                                                                                                                                                                                                           |
| Nothing is written on refusal                     | `upload_photo` leaves no object, `delete_resume` no tombstone, and `proposal_limit` no row, for each limit                                                                                                                                                                                                                                                                                                                                                                                                                                                                                               |
| The setting is the owner's                        | No tool changes or shows it; `reviewEnabled` omitted, on, off, and `disabled` with the flag off; the publish recovery proof                                                                                                                                                                                                                                                                                                                                                                                                                                                                              |
| The owner's list holds still                      | An update or a merge moves no change; stale and pending both count; `connected` after a client revocation; link and refresh pins carry entry, revision, save time and content                                                                                                                                                                                                                                                                                                                                                                                                                            |
| Isolation                                         | Another account's, resume's and grant's proposals: every route, `list_proposals`, `get_resume`; agents get 404 on all owner routes; no digest or object key in any response, export or log                                                                                                                                                                                                                                                                                                                                                                                                               |
| Lifetime                                          | Each row of the [lifetime table](proposal-contract.md#lifetime); a deleted grant keeps the name; cascades (`assertAccountCascadeCounts`); outcomes at 7 days; no value left in a closed row                                                                                                                                                                                                                                                                                                                                                                                                              |
| Frames                                            | One owner frame per committed change, none on rollback, none to public streams or the preview scheduler, none with the flag off                                                                                                                                                                                                                                                                                                                                                                                                                                                                          |
| Contract                                          | OpenAPI parity, header contract, the export at its cap, migration Up, Down, Up, grants and foreign-key indexes, server instructions with the flag on and off                                                                                                                                                                                                                                                                                                                                                                                                                                             |
