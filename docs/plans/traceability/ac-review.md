# AC-REVIEW traceability rows

Twenty acceptance-criterion rows use the `AC-REVIEW-` prefix, for shared review
([design](../../design/shared-review.md),
[contract](../../design/shared-review-contract.md),
[UI](../../design/ui/shared-review.md),
[ADR 0033](../../adr/0033-shared-review.md)). The contract's
[tests](../../design/shared-review-contract.md#tests) name the proof planned for
each invariant. No row is built yet, so every row starts `OPEN`. See
[README.md](./README.md) for matrix rules and the full prefix index.

| ID | Design clause | Statement | Phase/task | State | Test / acceptance reference |
| - | - | - | - | - | - |
| AC-REVIEW-001 | [Rules](../../design/shared-review.md#rules) | A review is readable only by the resume's owner and its writer; no public representation, count or listing changes when one exists | — | OPEN | None yet |
| AC-REVIEW-002 | [Who may review](../../design/shared-review.md#who-may-review) | Only a signed-in account that does not own the resume, is not blocked and finds reviews open may save one; every refusal but the owner's own resume is one identical 404 | — | OPEN | None yet |
| AC-REVIEW-003 | [What a review holds](../../design/shared-review.md#what-a-review-holds) | A review is plain text within its bounds; control and bidirectional characters and text holding `://` or `www.` are refused; no score or link exists | — | OPEN | None yet |
| AC-REVIEW-004 | [Anchors](../../design/shared-review.md#anchors) | A new anchor must exist in the public projection, a hidden and a deleted entry look the same to the writer, and a comment outlives its entry | — | OPEN | None yet |
| AC-REVIEW-005 | [What each side sees](../../design/shared-review.md#what-each-side-sees) | The owner receives the typed name and never the writer's email, account name, avatar or account ID; the writer learns only what is resolved | — | OPEN | None yet |
| AC-REVIEW-006 | [What each side sees](../../design/shared-review.md#what-each-side-sees) | A writer's list links to a resume only while reviews are open to them at the address they last saved against, so a rename never discloses the new address | — | OPEN | None yet |
| AC-REVIEW-007 | [Actions](../../design/shared-review.md#actions) | The owner resolves, deletes and blocks; the writer edits and deletes; deleting removes the review for both; changing a resolved comment reopens it | — | OPEN | None yet |
| AC-REVIEW-008 | [Actions](../../design/shared-review.md#actions) | A block removes that account's reviews from every resume of the owner and refuses new ones; unblocking restores none | — | OPEN | None yet |
| AC-REVIEW-009 | [The setting](../../design/shared-review.md#the-setting) | Reviews are open only after an owner publishes with the switch on; an empty value is closed, a resume live before the release stays closed, and an omitted field keeps the value | — | OPEN | None yet |
| AC-REVIEW-010 | [Publishing and revocation](../../design/shared-review.md#publishing-and-revocation) | After switch off, unpublish, sign in to view or rename succeeds, no save against the old state commits; received reviews stay for the owner | — | OPEN | None yet |
| AC-REVIEW-011 | [Publishing and revocation](../../design/shared-review.md#publishing-and-revocation) | A review write changes no resume revision, cache, card, view count or live stream | — | OPEN | None yet |
| AC-REVIEW-012 | [How the owner learns](../../design/shared-review.md#how-the-owner-learns-of-a-review) | The resume list and editor show unseen reviews; only displayed revisions become seen; no email or stream frame is sent | — | OPEN | None yet |
| AC-REVIEW-013 | [Time and copies](../../design/shared-review.md#time-and-copies) | No read returns a review 180 days after its last save, and the sweep deletes from 178 days | — | OPEN | None yet |
| AC-REVIEW-014 | [Export](../../design/shared-review-contract.md#export) | The export holds reviews received and written and the blocks, within its cap | — | OPEN | None yet |
| AC-REVIEW-015 | [Transactions and locks](../../design/shared-review-contract.md#transactions-and-locks) | Deleting a resume or either account leaves no review or block naming it, and concurrent deletions, blocks and saves do not deadlock | — | OPEN | None yet |
| AC-REVIEW-016 | [Save](../../design/shared-review-contract.md#transactions-and-locks) | An identical save changes nothing, a stale save answers 412, and concurrent saves lose no accepted text | — | OPEN | None yet |
| AC-REVIEW-017 | [Limits](../../design/shared-review.md#limits) | The per-resume, per-account, daily, hourly and block limits hold under concurrency | — | OPEN | None yet |
| AC-REVIEW-018 | [Rules](../../design/shared-review.md#rules) | No agent tool or bearer token reads or writes a review, a block or the setting | — | OPEN | None yet |
| AC-REVIEW-019 | [Reports and removal](../../design/shared-review.md#reports-and-removal) | An operator locates a writer by review ID out of band, sees the stored text escaped, and deletes only the whole account; host records hold no review text | — | OPEN | None yet |
| AC-REVIEW-020 | [UI](../../design/ui/shared-review.md) | Every state shows its copy in Vietnamese and English, a draft survives every failed save, review text is inert, and the bar and rail fit from 320 px | — | OPEN | None yet |
