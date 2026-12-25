# Proposed changes panel

Status: Draft (2026-12-25) for v0.10.1, review of resume writes, and v0.10.2,
review of library project edits. The owner asked for this work to proceed
without an approval gate, so the choices under [Decisions](#decisions) are
decided. The [change review design](../change-review.md#review) and
[ADR 0031](../../adr/0031-reviewed-assistant-changes.md) own proposals, parts,
changes, staleness, lifetimes and refusals; the
[proposal contract](../proposal-contract.md) owns the API. This document owns
the editor's Proposed changes panel. Sibling pages own the rest:

- [change cards](proposed-changes-cards.md): how each kind of change sets the
  current value beside the proposed one, long content, and the source marks;
- [copy](proposed-changes-copy.md): the panel's Vietnamese and English text;
- [other screens](proposed-changes-surfaces.md): the counts in the resume list
  and the project library, the review setting, and the project editor's review;
- [notices](proposed-changes-notices.md): the consent screen, MCP guide, privacy
  notice and Terms.

It reuses the History panel's parts ([resume history](resume-history.md)):
`InspectorPanel`, `StatusBanner`, `ConfirmDialog`, the time format, the skeleton
rows, and the tokens of the [token page](typography-and-tokens.md). It adds no
token.

## When it shows

Every surface in these pages shows only while the server's review flag is on.
The web reads the flag as a capability. Until that read settles, and when it
fails, each surface behaves as with the flag off: no Proposed changes tool, no
review switch, no counts, and the earlier public text
([change review](../change-review.md#review)).

## Entry point and count

The editor rail gains Proposed changes (“Thay đổi được đề xuất”), a 44 px rail
tool with the lucide `FileDiff` icon and `data-action="open-proposals"`, after
the rail's spacer and before History. It opens its panel in the inspector and is
pressed while open, as History is. It is present for every resume while the flag
is on, so the entry stays in one place.

The count is the number of changes waiting for a decision, pending and stale
together, across every assistant. Above zero it shows on the tool as a coin
badge: `--coin` fill, a 1 px `--coin-edge` border, `--coin-ink` numerals at 11
px weight 700, a pill 18 px high and at least 18 px wide, 2 px inside the tool's
top right corner, “9+” above nine. The badge is `aria-hidden`; the tool's name
becomes `toolName(n)`. A pressed tool keeps its badge.

History's rule fits six tools at 320 px. While this seventh tool shows, below
360 px the horizontal rail's gap is 0 px and its side padding 6 px, so seven 44
px tools fill 320 px exactly.

Opening `/app/resumes/{id}?panel=proposals` opens the editor on this panel; the
resume list's count links there. The editor reads the count when it opens and
again on each owner stream frame that names this resume's proposals. When a
frame raises the count while the panel is closed, a polite status in the rail
reads `arrived`; nothing else moves.

## Panel

The panel uses `InspectorPanel`: the h2 `editorShell.proposals`, `count(n)` in
muted 14 px at the end of the heading row, and the lead line. Under the lead,
one line states the effect of accepting, weight 600: `publicNote` with the
display link as text while the resume is public, else `privateNote`. When
changes wait and review is not effective, an info `StatusBanner` reads
`reviewOffNote` (published, setting off) or `unpublishedNote`.

While the panel is open, errors, conflicts, the held-write banner and the
session banner stay above it, the top bar is unchanged, and the preview keeps
showing the current resume. The panel has no fields. Choosing an outline row or
another rail tool leaves it.

The panel reads the list when it opens, after each of its own actions, on each
owner stream frame for this resume's proposals, when the accepted revision
changes while it is open (an owner edit can make a change stale), and when the
browser comes back online; one read at a time, and never while a request or a
dialog of the panel is open. A reload keeps each card in place with its open
disclosures. New cards join the end of their group, and a polite status reads
`arrived`. A card whose sequence or set of parts moved gains the `updatedTag`. A
card that is gone leaves, and the status reads `withdrawn`.

The server joins related changes when it answers the list and when it decides
([proposal merge](../proposal-merge-contract.md)), so one card can hold several
stored changes, and an edit can join or split cards:

- a card counts as arrived only when its sequence is above every one its
  proposal showed before; a card a split brings back is not new;
- a card counts as withdrawn only when no card of its proposal holds any of its
  parts; a photo's crop and removal are one place;
- after a `409` or `412`, the alert and the focus go to the card that now holds
  the change acted on; with none left, or the whole proposal gone after Accept
  all or Reject all, the banner reads `gone`.

### Assistants

Changes are grouped by assistant, one group per proposal, in the order the
contract returns them. A group is a `section` named by its h3:

- row 1: a 16 px muted `Bot` icon, the assistant's copied display name in a
  `bdi` at 14 px weight 700, truncated, then `groupCount(n)` in muted text. An
  empty name reads `assistantUnnamed`;
- row 2, 12 px muted: `expires(days)` or `expiresToday`, then `disconnected`
  when the assistant's grant no longer exists;
- row 3: Accept all (outline pill) while two or more of its changes are pending,
  and Reject all (ghost pill) while it holds two or more changes.

The second and later groups start 24 px lower with a `--border` top rule and 16
px above the heading. Under the last group, 24 px down, the `retention` line in
12 px muted text.

### Change card

Each change is an `article` in a list, 12 px apart, in the contract's stable
order: an update by the assistant never moves a card. A group renders 20 cards,
then `moreCards(n)` for the next 20. A proposal holds at most 200 pending
changes. Card parts, in order:

1. the title, an h4 at 14/1.5 weight 700, `tabindex="-1"`, naming the place
   ([titles](proposed-changes-cards.md#titles)), with the `updatedTag` after it
   when it applies;
2. the meta line, 12/1.5 muted, one line, truncated: the assistant name, “ · ”,
   the absolute time the change was last proposed in `<time datetime>`, and “ ·
   ” with the relative time while it is under 7 days old, in History's formats;
3. the parts, each with its heading and comparison
   ([forms](proposed-changes-cards.md#forms));
4. the new-content marks, when the change carries claims
   ([source](proposed-changes-cards.md#source));
5. notes and alerts for this card;
6. the actions: Accept (main pill) and Reject (outline pill), 36 px high.

A stale card has a 1 px dashed `--control` border, a 16 px muted `Unlink` icon
before `stale`, its proposed values under the closed `staleShow` disclosure with
no current values and no marks, and one action, Dismiss (outline pill). When the
server can no longer read what was proposed, the card reads `staleUnreadable` in
place of the disclosure and keeps the title of its place. A pending change the
panel cannot show in full is never shown in part: the list reads `loadFailed`.

## Actions

Accept and Accept all send the selected changes of one proposal with the
sequence number each card showed, `If-Match` with the accepted revision, and a
new idempotency key. Reject, Reject all and Dismiss send the same selection with
no `If-Match`. A retry after a network failure reuses the key and the revision.
One request runs at a time.

Accept and Accept all are `aria-disabled` while save state is not Saved, a
conflict or held write shows, or the session check fails, so `If-Match` names a
revision the owner has seen. One `acceptBlocked` line then shows under the
panel's lead, and each blocked button is described by it. Reject and Dismiss
stay enabled.

Accept has no confirmation: the card shows what is written, the panel states the
public effect, and History holds the version before. Accept all and Reject all
confirm in an alert dialog under the
[dialog rule](typography-and-tokens.md#controls), at most 32 rem wide, focus on
Cancel:

- Accept all: `acceptAllTitle`; `acceptAllPublic` with the display link or
  `acceptAllPrivate`, weight 600; `acceptAllStale(n)` when the group holds stale
  changes, which it leaves in place; `acceptAllUnsourced(n)` when any selected
  change is marked as having no source; `undoNote`; Cancel and Accept all (main
  pill). It selects every pending change of the group, shown or not.
- Reject all: `rejectAllTitle`, `rejectAllBody`, Cancel and Reject all
  (destructive outline). It selects every change of the group, stale ones too.

### After an action

A result banner, a `StatusBanner` at the top of the panel, shows the last
result. It stays until the next action or until the panel closes. Alerts on a
card sit 12 px above its actions: failures are error banners, `changed`,
`staleNow` and `revisionChanged` are info banners.

| Outcome                      | What the person sees                                                                                                                                                                                                                                                                                      |
| ---------------------------- | --------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- |
| In flight                    | The pressed button reads `accepting`, `rejecting` or `dismissing`; every action button in the panel is disabled; the card or dialog is `aria-busy`; Escape and outside clicks are ignored in a dialog                                                                                                     |
| Accepted                     | The cards leave and the count drops. The editor takes the returned resume as accepted and current, as after a restore: title, forms and preview show the new values, and a template Undo offer is dropped. The banner reads `acceptedPublic` or `acceptedPrivate` with Open History                       |
| Rejected                     | The cards leave; the banner reads `rejected`. The resume, its revision and save state do not change                                                                                                                                                                                                       |
| Dismissed                    | The card leaves; the banner reads `dismissed`                                                                                                                                                                                                                                                             |
| `409 proposal_changed`       | Nothing is saved. The panel reloads. Each card whose sequence moved carries the `updatedTag`; the card acted on shows `changed`. After Accept all or Reject all the dialog closes and the group shows `changedAll` under its heading. A card the assistant removed leaves, and the banner is `gone`       |
| `409 proposal_stale`         | Nothing is saved. The panel reloads; the card turns stale and shows `staleNow`. After Accept all the dialog closes and the group shows `staleAll(n)`; the next Accept all selects the changes still pending                                                                                               |
| `412` revision mismatch      | The editor reconciles with the response's resume, as for any 412; the card or group shows `revisionChanged`; the list reloads; the next Accept uses the new revision and a new key                                                                                                                        |
| `422 document_invalid`       | Nothing is saved. The card shows `invalid` and keeps Accept, since an edit elsewhere in the resume can clear the cause. After Accept all the dialog closes and the group shows `invalidAll`. The answer's `details.issues` point into the resulting document, so the panel does not mark a part from them |
| `404 resume_not_found`       | The proposal or resume is missing: the panel reloads and an error banner reads `gone`. A proposal that is closed, expired or already decided answers `409 proposal_changed` instead                                                                                                                       |
| Network failure or no answer | The card or dialog shows `network`; the pressed button reads Try again and resends the same request                                                                                                                                                                                                       |
| Rate limited or unavailable  | `busy`; the action buttons stay disabled until any `Retry-After` passes                                                                                                                                                                                                                                   |
| Session lost                 | An open dialog closes; the editor's sign-in dialog opens; nothing is resent on its own; the list reads again after sign-in                                                                                                                                                                                |
| Any other code               | `failed`                                                                                                                                                                                                                                                                                                  |

Open History opens the History panel, whose top row is the version before the
accept (`causeAccept`). When cards leave, focus moves to the next card's title
in the group, else the previous one, else the result banner. A reload after a
`409` or `412` moves focus to the title of the card acted on, or to the group
heading after Accept all or Reject all.

## States

| State               | What the panel shows                                                                                                                                                                                                                                                          |
| ------------------- | ----------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- |
| Loading             | The heading and lead, then three 96 px skeleton cards with a 10 px radius; no count and no badge                                                                                                                                                                              |
| Empty               | A bordered 10 px panel with `emptyTitle` as an h3 (`tabindex="-1"`) and one body: `emptyOn` while review is effective, `emptyUnpublished` for an unpublished resume, or `emptyOff` with Open publish settings (outline pill) for a published resume whose setting is off      |
| Load failed         | An error `StatusBanner` with `loadFailed` and Try again; no cards. The rail badge keeps its last count                                                                                                                                                                        |
| Offline             | While the browser reports that it is offline, an info `StatusBanner` reads `offline(time)` with the time of the last read; the loaded cards stay readable and every action button is `aria-disabled`. Back online, the panel reloads. With nothing loaded, it is `loadFailed` |
| Session lost        | The editor's sign-in dialog; the list reads again after sign-in                                                                                                                                                                                                               |
| Very long content   | Blocks collapse, cards page by 20, and marks stop past their bounds ([long content](proposed-changes-cards.md#long-content)); names and links wrap or truncate and nothing scrolls sideways                                                                                   |
| Assistant untrusted | Display names, proposed values and source text are an assistant's input: they render as text or through the sanitizer ([untrusted content](proposed-changes-cards.md#untrusted-content))                                                                                      |
| Flag turned off     | The tool and panel leave on the next capability read; an open panel returns the inspector to the tool open before it                                                                                                                                                          |

## Layout

| Width                  | Layout                                                                                                                                                                               |
| ---------------------- | ------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------ |
| From 72 rem (1440 px)  | Panel in the inspector column, 22 rem, draggable to 48 rem; the preview shows the current resume                                                                                     |
| 42 to 72 rem           | Horizontal rail; panel in the editor region beside the outline; the Preview tab shows the current resume                                                                             |
| Below 42 rem (390 px)  | As above, full width. Card padding 12 px; 40 px buttons; Accept and Reject share the card's row equally, and Accept all and Reject all share the group's row; photo thumbnails 80 px |
| Panel content ≥ 36 rem | A container query sets Current and Proposed side by side in two equal columns, 12 px apart; narrower, Proposed sits under Current, 8 px apart                                        |

- Card: `--background`, a 1 px `--border` edge, 10 px radius, 16 px padding, 12
  px between its parts, 16 px above the actions, 8 px between buttons. Buttons
  keep their labels on one line from 360 px and let them wrap below it; nothing
  is truncated.
- The card title wraps to two lines, then clamps under the 0.3 em padding rule
  of the [type scale](typography-and-tokens.md#type). The `updatedTag` is a 20
  px `--surface-mist` pill at 12 px weight 600.
- The group heading and its action row stay in the flow; nothing is sticky.
- Dialog paragraphs: 14/1.5, 12 px apart. Nothing overflows from 320 px.

## Keyboard, screen readers, contrast and motion

- Cards are a `ul` named `groupLabel(name)`, of `article`s each named by its
  title; groups are `section`s named by their h3. Tab order follows the DOM:
  group actions, then each card's disclosures, Accept, Reject. There is no
  roving focus and no single-key shortcut, so no keystroke accepts by accident.
- Accept, Reject and Dismiss keep their visible label as their name and are
  described by the card title, so a screen reader hears which change a button
  decides. An `aria-disabled` button stays focusable.
- One polite `role="status"` region in the panel carries arrivals and
  withdrawals. Results are read from the result banner when it takes focus, and
  otherwise from the same region. Card and group failures are `role="alert"`.
  The count's name is `countName(n)`.
- Value blocks carry the resume's language in `lang`; chrome copy carries the
  interface language. `ins` and `del` mark changed text, and each comparison
  ends with a visually hidden `markSummary` or `blockSummary`, since not every
  screen reader announces insertions.
- Dialogs trap focus and return it to their trigger on Cancel. After a confirmed
  action focus follows [After an action](#after-an-action).
- A locale toggle rerenders copy and times in place, keeps open disclosures, an
  open dialog, a request in flight and alerts, and sends nothing. Proposed text
  is never translated.
- Contrast uses pairs the [token page](typography-and-tokens.md#contrast)
  already lists: `--foreground` and `--muted-foreground` on `--background` and
  `--surface-mist`, `--coin-ink` on `--coin` (11.41:1), and the `--control` edge
  of the stale card and the dashed marks (3.96 light, 4.08 dark). State is
  marked by shape and words: the dashed edge, the underline, the strike, the
  tag. No state color is added. Under `forced-colors: active` every block keeps
  a 1 px border and the marks keep their text decoration.
- No motion is added. Cards leave at once; skeletons pulse; reduced motion makes
  the pulse and the 150 ms color transitions static.

## Data the panel reads

The [proposal contract](../proposal-contract.md) names these; this page needs
them by meaning:

- the review capability, and each resume's review setting;
- per resume, the count of changes waiting for a decision: the editor counts the
  cards of the proposal list, read again after a stream frame; the resume list
  item carries `pendingChangeCount`, which counts stored changes and can be
  higher;
- per proposal: an identifier, the assistant's copied display name, whether its
  grant still exists, and when it expires;
- per change: an identifier, its sequence number, when it was last proposed,
  whether it is pending or stale, and its parts in a stable order;
- per part: which place it changes, `current`, the value stored now (not the
  value before the proposal), and `proposed`, also for a stale change; a photo
  part needs only what it does;
- for a link or refresh part: the pinned project, with its identifier, when the
  pinned revision was saved and its content in every language; the web picks the
  language the project page would use;
- accept and reject for a selection of one proposal's changes, with the answers
  in [After an action](#after-an-action); accept returns the saved resume;
- per change: the claims of
  [proposal sources](../proposal-sources.md#attaching-a-source).

## Components

| File                                                | Holds                                                               |
| --------------------------------------------------- | ------------------------------------------------------------------- |
| `components/editor/EditorRail.vue`                  | The rail, moved out of `EditorShell.vue`, with the badge and status |
| `components/editor/proposals/ProposalsPanel.vue`    | Panel, banners, states, dialogs                                     |
| `components/editor/proposals/ProposalGroup.vue`     | One assistant's heading, actions and card list                      |
| `components/editor/proposals/ProposalCard.vue`      | Title, meta, parts, claims, alerts, actions                         |
| `components/editor/proposals/ProposalPart.vue`      | Chooses the form for one part                                       |
| `components/editor/proposals/ProposalValuePair.vue` | Current and Proposed blocks, collapse, marks                        |
| `components/editor/proposals/ProposalRichText.vue`  | Sanitized rich text with block marks and inert links                |
| `components/editor/proposals/ProposalRichPair.vue`  | A rich-text pair with its block marks, shared with the project card |
| `components/editor/proposals/ProposalShortRow.vue`  | One-line values, swatches, enums                                    |
| `components/editor/proposals/ProposalObject.vue`    | A whole entry or section as a field list                            |
| `components/editor/proposals/ProposalOrder.vue`     | Entry order and section placement lists                             |
| `components/editor/proposals/ProposalPhoto.vue`     | Crop and removal thumbnails                                         |
| `components/editor/proposals/ProposalProject.vue`   | Pinned project page content and its notes                           |
| `components/editor/ProposalClaims.vue`              | The new-content marks, shared with the project card                 |
| `components/editor/proposals/ProposalAllDialog.vue` | Accept all and Reject all confirmations                             |
| `components/editor/proposals/proposalFormat.ts`     | Titles, labels and value text from parts                            |
| `editor/proposalsApi.ts`                            | List, accept and reject requests and their closed outcomes          |
| `editor/proposalsController.ts`                     | List, action, banner, focus and reload state                        |
| `editor/proposalParts.ts`                           | Part places to the display model                                    |
| `editor/proposalState.ts`                           | The list, card, group, dialog and focus state types                 |
| `editor/proposalDisplay.ts`                         | API proposals to the props the components take                      |
| `editor/proposals/types.ts`                         | The props the components take                                       |
| `editor/proposalGuards.ts`                          | Shape checks both proposal APIs share                               |
| `editor/proposalMarks.ts`                           | Word and block marks within their bounds                            |
| `composables/useEditorProposals.ts`                 | Wires the controller to the shell, the count, and the deep link     |
| `composables/useSharedProjects.ts`                  | The projects another public resume shows                            |
| `i18n/editor-proposals.ts`                          | The `editorProposals` catalog                                       |

`EditorShell.vue` gains only the `proposals` inspector kind and the panel mount.
`useCapabilities` gains the review capability. Tests sit beside each file under
the [naming rules](../../standards/engineering.md#naming).

## Mockups

Desktop, 1440 px (`P*` pressed tool, `(3)` coin badge, `~` word mark):

```text
+---+-----------+------------------------------+-----------------------------+
| D | CV     v +|                              | Thay đổi được đề xuất  3 chờ |
| S | Thông tin |   +----------------------+   | Trợ lý AI đề xuất các thay...|
| T | Kinh ngh. |   | Nguyễn Văn An        |   | CV này đang công khai. Thay  |
| M | Học vấn   |   | Backend Engineer     |   | đổi bạn chấp nhận sẽ hiện... |
| P | Dự án     |   +----------------------+   | [b] Claude · 3 thay đổi      |
|   |           |                              | Hết hạn sau 9 ngày           |
|P* |           |                              | (Chấp nhận tất cả) Từ chối.. |
|(3)|           |                              | +--------------------------+ |
| H |           |                              | | Kinh nghiệm › Backend En.| |
|   |           |                              | | Claude · 14:05, 21 thg 11| |
|   |           |                              | | Mô tả                    | |
|   |           |                              | | Hiện tại                 | |
|   |           |                              | | [ Xây dựng API thanh... ]| |
|   |           |                              | | Đề xuất                  | |
|   |           |                              | | [ Xây dựng ~và vận hành~]| |
|   |           |                              | | ((Chấp nhận)) (Từ chối)  | |
|   |           |                              | +--------------------------+ |
+---+-----------+------------------------------+-----------------------------+
```

Phone, 390 px, Edit tab, with a stale card:

```text
+----------------------------+
| (a) v Đã lưu         VI|EN |
|   (Tải PDF) (Xuất bản)  O  |
| [D][S][T][M][P]  [P*(3)][H]|
| Thay đổi được đề xuất 3 chờ|
| [b] Claude · 3 thay đổi    |
| (Chấp nhận tất cả)(Từ chối)|
| +------------------------+ |
| | Thiết kế               | |
| | Màu chính              | |
| | o #594BAD -> o #1A1650 | |
| |((Chấp nhận)) (Từ chối) | |
| +------------------------+ |
| + - - - - - - - - - - - -+ |
| | Thông tin cá nhân      | |
| | Không còn áp dụng được | |
| | (Bỏ qua)               | |
| + - - - - - - - - - - - -+ |
+----------------------------+
| ((Chỉnh sửa))  (Xem trước) |
+----------------------------+
```

## Decisions

1. The tool is present for every resume while the flag is on. A tool that comes
   and goes would move the rail under the pointer, and the empty state is where
   a person learns why nothing waits.
2. The count includes stale changes. They stay in the panel until dismissed, so
   a count that left them out would disagree with what the panel shows.
3. Accept all and Reject all act on one assistant. An accept locks one proposal
   ([change review](../change-review.md#accept-and-reject)), so each button is
   one request with one outcome.
4. Accept has no confirmation; Accept all and Reject all have one. A dialog per
   card would make ten changes cost twenty presses, and a restore from History
   undoes an accept. Reject all cannot be undone, and Accept all writes changes
   that may be off screen.
5. Accept waits until every edit is saved, as Restore does, so it never sends a
   revision the owner has not seen.
6. The preview shows no proposal. Accept writes the stored values, and a preview
   built in the browser from parts would be a second copy of the server's rule
   that could show something accept does not save.
7. The editor's forms carry no proposal marks. The panel is the one place a
   proposal is read and decided.
8. Absolute times use the browser's time zone, as in History: this panel is
   owner-only.
9. The count is a coin. The main color acts, ink selects and the red publishes
   ([rules](typography-and-tokens.md#rules)), so none of them can mean
   “waiting”.
10. A pending change the panel cannot show in full fails the list, because
    Accept writes the whole change and the owner must see all of it.
