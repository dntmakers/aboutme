# Proposal merge contract

Status: Accepted (2026-12-25) with the
[proposal contract](proposal-contract.md), whose terms S and V apply here. It is
built, and its generated-sequence tests pass without a database. This page fixes
the closed list of part keys, how two documents differ, part and change states,
the assistant's view, what the owner decides on, and how a tool call merges into
a proposal.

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
project is missing or its library revision differs; a part's `result` names a
library project the change has no pin for; `schema_version` is not the current
version; a `result` changes under the current sanitizer; or the change is
**unusable**: a key or value cannot be read, or its parts cannot be built onto
S, for example because a section changed its type under the same key. Otherwise
it is **pending**. An unusable change never fails the view, the other changes, a
list, the export or a reject; the view leaves it out, and it is not merged or
refreshed. The state is computed on every read and decision and never stored.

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

## What the owner decides

Two stored changes that were apart can become related without a tool call: an
assistant deletes an entry, the owner edits it, the assistant inserts another,
and the owner reverts the edit. So the owner list and both decisions join
pending changes that hold related open parts, by the relations of merge step 6,
each time they run. Nothing is stored. The joined change has:

- an id of its own, a version 5 UUID over the ids of all its members, so another
  set of members always has another id;
- the `created_at` of its oldest member, the highest member sequence and the
  latest `updated_at`;
- every member's parts and pins. An order part takes the order the members give
  together, and a part another member overrides is left out, such as a crop
  beside a photo removal.

A change that joins no other keeps its own id. A stale change never joins. The
next tool call on the proposal stores the join in its oldest member.

The members can change while the resume does not: a library save makes one
member's pin stale, and the oldest member may be the one touched last, so
neither its id nor the highest sequence would show the loss. The joined id does,
and every touch of a member raises the highest sequence. The id and sequence of
a listed change therefore select exactly the members that were listed, or
nothing.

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
   same entry id; when one's `base` and the other's `result` name the same
   `projectId`, or when one is `photo:object` and the other is `photo:crop`.
7. Pin projects: for each entry with a `projectId` in D that a key of `C`
   touches or that `refresh_project_entry` named, store the project at its
   current library revision in the change that holds the entry's parts,
   replacing an older pin. Keep a pin while any part's `result` in its change
   names the project, while any part of its change is moved, or while a part
   belongs to an entry that names the project in D; drop it otherwise. A link
   whose section the owner removed therefore keeps its pin, so it is stale, not
   pending, if the project changed before the section comes back.
8. Delete changes with no part. A change is **touched** when it is new, gained,
   lost or replaced a part, absorbed another, or got a different pin. Each
   touched change takes the next sequence number, in `created_at` order, and a
   new `updated_at`. A change keeps the `schema_version` it began with; one at
   an older version is never applied, merged or refreshed.
9. A proposal with no pending change left becomes `decided` when it holds
   decided changes, and is deleted otherwise.
10. Compute the proposal's `byte_size` and check the
    [limits](proposal-contract.md#limits). Over any of them, roll back with
    `proposal_limit`.

When no change is touched, no proposal row is written and the call still answers
`proposed`. A repeated identical write is therefore harmless, and step 4 lets it
refresh an insertion that went stale because the owner reordered the section.

These rules imply the design's three cases: an open part keeps its `base` and
takes the new `result`; a moved part leaves its change, takes the stored value
as `base` and starts a new change; and a part whose `result` equals its `base`
leaves the proposal.
