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
  notice and Terms;
- [layout and components](proposed-changes-layout.md): sizes, breakpoints,
  mockups and the files that hold the panel.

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

The rail then holds eight tools; its sizes on narrow screens are in
[tool rail](tool-rail.md).

An icon with a number does not say what waits, so the words appear where a
person first meets them:

- the resume list's link reads `resumeList.pending(n)` beside the same icon;
- below 72 rem, where the rail is a row of icons, the inspector starts with a
  text button that has the icon and the same words while changes wait and
  another tool is open. It opens the panel and moves focus to the rail tool, so
  the words and the badge meet;
- from 72 rem the rail tool's tooltip says its name.

While Preview is open below 72 rem the rail is hidden, so the Edit tab carries
the coin with the count, `aria-hidden`, and a visually hidden `countName(n)`
after its label.

Opening `/app/resumes/{id}?panel=proposals` opens the editor on this panel; the
resume list's count links there. The editor reads the count when it opens and
again on each owner stream frame that names this resume's proposals. When a
frame raises the count while the panel is closed, a polite status reads
`arrived`; nothing else moves. That status sits beside the rail, not inside it,
because the rail is hidden while Preview is open and a hidden live region is
silent.

## Panel

The person opens this to see what changed, so the first card comes before
everything that can wait. On a 390 by 844 screen the first card shows its
current and proposed text and its Accept button without scrolling. At 320 by 640
it shows the card's title, its current text and the start of the proposed text;
the count is 12 px there so the heading keeps one line.

The panel uses `InspectorPanel`: the h2 `editorShell.proposals` with `count(n)`
in muted 14 px at the end of the heading row, on one line. Under it one line at
weight 600 carries both facts a person needs before deciding: nothing is saved
until they accept, and where an accepted change shows (`publicNote` with the
display link as text while the resume is public, else `privateNote`). It shows
while the list loads and while a change can be accepted; the empty state says
its own. When changes wait and review is not effective, an info `StatusBanner`
reads `reviewOffNote` (published, setting off) or `unpublishedNote`.

Below 42 rem the Sections button of the inspector is hidden while this panel is
open, because the panel has no sections; the Document tool brings it back.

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
card that is gone leaves, and the status reads `withdrawn`. An assistant without
a name is called `assistantUnnamed` there too.

The server joins related changes when it answers the list and when it decides
([proposal merge](../proposal-merge-contract.md)), so one card can hold several
stored changes, and an edit can join or split cards:

- a card counts as arrived only when its sequence is above every one its
  proposal showed before and none of its parts was on an earlier card; a card a
  split brings back is not new;
- a card with an id not seen before that holds a part of an earlier card is that
  card, updated: it gains the `updatedTag` and no arrival is read;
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
- row 2, 12 px muted, its items joined by “ · ”: `expires(days)` or
  `expiresToday`, the
  [count of changes with no source](../proposal-sources.md#on-the-review-screen)
  when there is one, and `disconnected` when the assistant's grant no longer
  exists;
- the cards;
- last, Accept all (outline pill) while two or more of its changes are pending,
  and Reject all (ghost pill) while it holds two or more changes. They follow
  the cards, so a person reaches them after reading.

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
   then `openEntry` or `openSection` as a link button when the card's entry or
   section is in the resume ([open the place](#open-the-place));
3. the parts, each with its heading and comparison
   ([forms](proposed-changes-cards.md#forms));
4. the new-content marks, when the change carries claims
   ([source](proposed-changes-cards.md#source));
5. notes and alerts for this card;
6. the actions: Accept (main pill) and Reject (outline pill), 36 px high, 44 px
   under `pointer: coarse`.

A stale card has a 1 px dashed `--control` border, a 16 px muted `Unlink` icon
before `stale`, its proposed values under the closed `staleShow` disclosure with
no current values and no marks, and one action, Dismiss (outline pill). It
claims no effect of accepting and does not ask for a check before one. Its “show
more” button sits inside the disclosure. When nothing of what was proposed can
be read, the card reads `staleUnreadable` in place of the disclosure and keeps
the title of its place; when only a part cannot, the disclosure ends with
`stalePartUnreadable`. A pending change the panel cannot show in full is never
shown in part: the list reads `loadFailed`. The browser checks the shape of
every value of every kind before it shows a card.

### Open the place

A card for one entry or section that the resume holds opens it in the editor, so
the owner can read what is around it before deciding. An entry opens as from
Feedback, with focus on its card; a section opens at its top. A visit to another
tool keeps the panel's scroll position, open disclosures and “show more” state.
Coming back from this button also keeps each `updatedTag` and moves focus to the
card it was on.

The other way round, an entry with a pending change shows one `--surface-mist`
note, 10 px radius, above its fields: `entryWaiting` and `showChange`, which
opens the panel on that card. Personal details shows `personalWaiting` in the
same form. There is one note however many changes wait, it is not announced, and
it blocks nothing.

## Actions

Accept and Accept all send the selected changes of one proposal with the
sequence number each card showed, `If-Match` with the accepted revision, and a
new idempotency key. The accepted revision is the newer of the one the list was
read at and the one the editor holds: an accept moves both on with its answer,
so the next Accept can be pressed at once, before the list is read again.
Reject, Reject all and Dismiss send the same selection with no `If-Match`. A
retry after a network failure reuses the key and the revision. One request runs
at a time.

An accept that adds or refreshes a project on a public resume also waits until
the browser knows whether another public resume shows that project
([project content](proposed-changes-cards.md#project-content)). Until then
Accept on that card, Accept all and an open confirmation are off, and
`projectChecking` shows beside each of them. Reject stays on.

Accept and Accept all are `aria-disabled` while save state is not Saved, a
conflict or held write shows, or the session check fails, so `If-Match` names a
revision the owner has seen. One `acceptBlocked` line then shows under the
effect line, and each blocked button is described by it. Reject and Dismiss stay
enabled. A blocked button looks [disabled](typography-and-tokens.md#controls);
pressing it sends nothing and shows its reason under the buttons it belongs to,
`acceptBlocked` or, without a connection, `offlineBlocked`, because the line at
the top may be off screen. A confirmation that is blocked says the same above
its buttons.

Accept has no confirmation: the card shows what is written, the panel states the
public effect, and History holds the version before. Accept all and Reject all
confirm in an alert dialog under the
[dialog rule](typography-and-tokens.md#controls), at most 32 rem wide, focus on
Cancel:

- Accept all: `acceptAllTitle`; `acceptAllPublic` with the display link or
  `acceptAllPrivate`, weight 600; `acceptAllStale(n)` when the group holds stale
  changes, which it leaves in place; `acceptAllUnsourced(n)` when any selected
  change is marked as having no source; `acceptAllShared(names)` with
  `projects.sharedReader` when the resume is public and a selected change holds
  a project another public resume shows, since its card may be past the first
  page; `undoNote`; Cancel and Accept all (main pill). It selects every pending
  change of the group, shown or not.
- Reject all: `rejectAllTitle`, `rejectAllBody`, Cancel and Reject all
  (destructive outline). It selects every change of the group, stale ones too.

### After an action

A result banner, a `StatusBanner`, shows the last result where the person is
looking: in the place of the card that left, above the next one, or after the
last card. When the assistant has no card left, or the banner is `gone`, it
shows at the top of the panel and takes focus. It stays until the next action or
until the panel closes. Alerts on a card sit 12 px above its actions: failures
are error banners, `changed`, `staleNow` and `revisionChanged` are info banners.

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
| `409 project_already_linked` | Nothing is saved. The card shows `projectLinked`; after Accept all the dialog closes and the group shows `projectLinkedAll`                                                                                                                                                                               |
| `404 resume_not_found`       | The proposal or resume is missing: the panel reloads and an error banner reads `gone`. A proposal that is closed, expired or already decided answers `409 proposal_changed` instead                                                                                                                       |
| Network failure or no answer | The card or dialog shows `network`; the pressed button reads Try again and resends the same request                                                                                                                                                                                                       |
| Rate limited or unavailable  | `busy`; the action buttons stay disabled until any `Retry-After` passes                                                                                                                                                                                                                                   |
| Session lost                 | An open dialog closes; the editor's sign-in dialog opens; nothing is resent on its own; the list reads again after sign-in                                                                                                                                                                                |
| Any other code               | `failed`                                                                                                                                                                                                                                                                                                  |

Open History opens the History panel, whose top row is the version before the
accept (`causeAccept`). When cards leave, focus moves to the next card's title
in the group, else the previous one, else the result banner. A reload after a
`409` or `412` moves focus to the title of the card acted on, or to the group
heading after Accept all or Reject all. After any other failure focus returns to
the button that was pressed, or to the card's title while the button cannot be
pressed.

## States

| State               | What the panel shows                                                                                                                                                                                                                                                                     |
| ------------------- | ---------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- |
| Loading             | The heading and lead, then three 96 px skeleton cards with a 10 px radius; no count and no badge                                                                                                                                                                                         |
| Empty               | No effect line. A bordered 10 px panel with `emptyTitle` as an h3 (`tabindex="-1"`) and one body: `emptyOn` while review is effective, `emptyUnpublished` for an unpublished resume, or `emptyOff` with Open publish settings (outline pill) for a published resume whose setting is off |
| Load failed         | An error `StatusBanner` with `loadFailed` and Try again; no cards. The rail badge keeps its last count                                                                                                                                                                                   |
| Offline             | While the browser reports that it is offline, an info `StatusBanner` reads `offline(time)` with the time of the last read; the loaded cards stay readable and every action button is `aria-disabled`. Back online, the panel reloads. With nothing loaded, it is `loadFailed`            |
| Session lost        | The editor's sign-in dialog; the list reads again after sign-in                                                                                                                                                                                                                          |
| Very long content   | Blocks collapse, cards page by 20, and marks stop past their bounds ([long content](proposed-changes-cards.md#long-content)); names and links wrap or truncate and nothing scrolls sideways                                                                                              |
| Assistant untrusted | Display names, proposed values and source text are an assistant's input: they render as text or through the sanitizer ([untrusted content](proposed-changes-cards.md#untrusted-content))                                                                                                 |
| Flag turned off     | The tool and panel leave on the next capability read; an open panel returns the inspector to the tool open before it                                                                                                                                                                     |

## Keyboard, screen readers, contrast and motion

- Cards are a `ul` named `groupLabel(name)`, of `article`s each named by its
  title; groups are `section`s named by their h3. Tab order follows the DOM:
  each card's disclosures, Accept, Reject, then the group actions. There is no
  roving focus and no single-key shortcut, so no keystroke accepts by accident.
- Accept, Reject and Dismiss keep their visible label as their name and are
  described by the card title, so a screen reader hears which change a button
  decides. An `aria-disabled` button stays focusable and is described by every
  reason that applies, the offline banner included.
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
7. The editor's forms carry no proposed text and no marks. The panel is the one
   place a proposal is read and decided. An entry only says that a change waits
   for it, because an edit made first is the commonest way a good proposal goes
   stale.
8. Absolute times use the browser's time zone, as in History: this panel is
   owner-only.
9. The count is a coin. The main color acts, ink selects and the red publishes
   ([rules](typography-and-tokens.md#rules)), so none of them can mean
   “waiting”.
10. A pending change the panel cannot show in full fails the list, because
    Accept writes the whole change and the owner must see all of it.
11. Accept all and Reject all come after the cards. At the top they pushed the
    first change below the fold of a phone and offered a decision before there
    was anything to read.
12. The words for the badge are a button in the inspector, not a one-time tip. A
    tip needs storage and is gone when a person needs it; the words show exactly
    while something waits.
