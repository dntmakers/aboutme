# Mobile app screens: review, projects and tracks

Status: Accepted (2026-12-25) and built; not yet checked on a device. The
Proposed changes screen and the Projects and Tracks destinations of the
[mobile app UI](mobile-app.md). The other screens, and the states every screen
shares, are on the [screens page](mobile-app-screens.md). Names in backticks are
[copy keys](mobile-app-copy.md) or
[components](mobile-app-components.md#components).

| Fact                                                | Owner                                                                                                                            |
| --------------------------------------------------- | -------------------------------------------------------------------------------------------------------------------------------- |
| What a proposal, a part, a change and staleness are | [Change review](../change-review.md), [ADR 0031](../../adr/0031-reviewed-assistant-changes.md)                                   |
| The owner routes and their answers                  | [Proposal contract](../proposal-contract.md), [project proposal contract](../project-proposal-contract.md)                       |
| The web panel, its cards and its copy               | [Proposed changes panel](proposed-changes.md), [cards](proposed-changes-cards.md), [other screens](proposed-changes-surfaces.md) |
| Track rules, routes and the web page                | [Tracks](../tracks.md), [tracks contract](../tracks-contract.md), [tracks page](tracks.md)                                       |

The app shows the same facts in the same sentences as the web. Where this page
gives no value, the web page's value holds, read in dp.

## Proposed changes

The screen exists for every resume while the server offers `changeReview`. It
opens from the Resume menu row `editorProposals`, from the Resume banner, and
from a resume card's `listPending` pill. The count is the pending and stale
changes of every assistant: a card reads `pendingChangeCount`, and the Resume
screen counts the list. Above zero the menu row carries a `CoinBadge`, “9+”
above nine, and is named `proposalsToolName`.

**Screen.** In order: the title `editorProposals` with `proposalsCount` in muted
text beside it; `proposalsLead`; one line at weight 600 stating the effect of
accepting, `proposalsPublicNote` with the link as text or
`proposalsPrivateNote`; an info `StatusBanner` reading `proposalsReviewOffNote`
(published, setting off) or `proposalsUnpublishedNote` when changes wait and
review is not effective; the groups; and `proposalsRetention` in muted
`bodySmall`. The screen has no bottom action bar; the result banner is pinned at
the bottom, with Close.

**Group.** One per proposal, so one per assistant, in the order the list
returns. Its header is the `smart_toy_outlined` icon, the assistant's name on
one line or `proposalsAssistantUnnamed`, and `proposalsGroupCount`. A
`bodySmall` line reads `proposalsExpires` or `proposalsExpiresToday`, then
`proposalsDisconnected` when `connected` is false. A row of two buttons follows:
Accept all (outline) while two or more of its changes are pending, and Reject
all (text button) while it holds two or more changes. A group shows 20 cards,
then `proposalsMoreCards` for the next 20.

**Card.** `surface`, a 1 dp `outlineVariant` edge, 10 dp corners, 12 dp padding,
12 dp apart, in the list's stable order.

1. The title, a header in `titleSmall`, two lines at most, with the
   `proposalsUpdatedTag` pill when the change's sequence moved.
2. The meta line in muted `bodySmall`: the assistant's name, the absolute time
   the change was last proposed, and the relative time while it is under 7 days
   old.
3. Up to six parts, then `proposalsMoreParts`. Each part has a `labelMedium`
   heading and one form from the table below.
4. `proposalsNewContent`, only when the change has
   [claims](../proposal-sources.md#on-the-review-screen): the ones without a
   source first, five shown, then `proposalsMoreClaims`. A claim is its line,
   with `proposalsSourceLabel` and the source the assistant named, three lines
   at most, or the `proposalsNoSource` tag (a dashed `outline` pill with
   `help_outline`) and the numbers no known text holds. `proposalsNoSourceHelp`
   shows once when a claim has none. The text is the assistant's words, never a
   link, and never shown as checked.
5. Alerts for this card.
6. `proposalsBlocked` while Accept is blocked, then Accept (primary) and Reject
   (outline), sharing the row equally. Each is hinted with the card's title.

A stale card has a dashed `outline` edge, the `link_off` icon before
`proposalsStale`, its proposed values under the closed `proposalsStaleShow`
disclosure with no current values and no marks, and one button, Dismiss. A value
the app cannot read, as in a change the server itself cannot read, shows
`proposalsOnWebPart` in its place.

| Parts of the change                      | Card title                              |
| ---------------------------------------- | --------------------------------------- |
| All in one entry that exists             | `proposalsTitleEntry`                   |
| All in one section: entries, order, name | The section's name as the outline shows |
| Sections added, deleted or moved         | `editorStructure`                       |
| Resume title or language                 | `proposalsTitleMetadata`                |
| Name, headline or contact details        | `editorPersonalDetails`                 |
| Style values                             | `editorDesign`                          |
| Photo crop or removal                    | `editorPhoto`                           |
| Anything else                            | `proposalsTitleSeveral`                 |

| Kind of part                                       | Heading                                   | Form                                                                                                                                                                                                                |
| -------------------------------------------------- | ----------------------------------------- | ------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- |
| Plain field                                        | The field's `fields` label                | `ValueCompare` with word marks                                                                                                                                                                                      |
| Date, date range, level, language, hidden, address | The field's label                         | `ShortRow`; hidden reads `proposalsShown` or `proposalsHidden`                                                                                                                                                      |
| Rich text                                          | The field's label                         | `ValueCompare` with block marks                                                                                                                                                                                     |
| Contact details                                    | `fieldsPersonalContactDetails`            | Rows of type, value and label; an added or changed row carries the changed bar, a removed row is struck in Current                                                                                                  |
| Inserted entry                                     | `proposalsNewEntry` and the entry's title | The entry as a field list, then `proposalsPosition`                                                                                                                                                                 |
| Deleted entry                                      | `proposalsDeletedEntry` and its title     | The entry as a closed field list under `proposalsEntryDetails`, then `proposalsDeleteEntryNote`                                                                                                                     |
| Entry order                                        | `controlsEntryOrder`                      | Current and Proposed as numbered titles; a moved row ends with `proposalsMovedFrom`. Left out when only this change's inserts and deletes differ                                                                    |
| Section name                                       | `controlsSectionName`                     | `ShortRow`                                                                                                                                                                                                          |
| Inserted section                                   | `proposalsNewSection` and its name        | Type, column and position, then its entries closed under `proposalsSectionEntries`                                                                                                                                  |
| Deleted section                                    | `proposalsDeletedSection` and its name    | Type and its entries, closed, then `proposalsDeleteSectionNote`                                                                                                                                                     |
| Section placement                                  | `proposalsPlacement`                      | Main column and sidebar as numbered names; a moved one ends with `proposalsMovedFrom` or `proposalsMovedFromColumn`                                                                                                 |
| Photo crop                                         | `proposalsPhotoCrop`                      | Two 80 dp thumbnails from the app's own photo read, or `proposalsNoCrop`; unreadable, two dashed frames and `proposalsPhotoUnavailable`; a stale card shows the proposed one, or `proposalsPhotoCurrentUnavailable` |
| Photo removal                                      | `proposalsPhotoDelete`                    | The photo, a dashed frame reading `proposalsNoPhoto`, then `proposalsPhotoDeleteNote`; unreadable, `proposalsPhotoCurrentUnavailable`                                                                               |
| Project link                                       | `proposalsProjectLink`                    | The new entry as a field list, `proposalsPosition`, then the project content                                                                                                                                        |
| Project refresh                                    | `proposalsProjectRefresh`                 | Title, subtitle, link, dates and description in their forms, `proposalsProjectRefreshNote`, then the project content                                                                                                |
| A style value, a heading icon, or an unknown kind  | The card's title                          | `proposalsOnWebPart`; see below                                                                                                                                                                                     |

- **Values.** `current` is the value stored now, not the value before the
  proposal. An absent value reads `proposalsEmpty`. Text an assistant sent is
  text: rich text passes the converter and its allowlist, a link inside it is
  not tappable and shows its address after its words, and no value picks an
  icon, a color or an address to load.
- **Marks** are shapes, never colors. Added words in Proposed have a
  `secondaryContainer` fill and a 2 dp `onSurface` underline; removed words in
  Current are struck in `onSurfaceVariant`. A changed block, list row or contact
  row has a 3 dp `onSurface` bar at its start edge, and a removed one a 3 dp
  `outline` bar. Plain fields compare by word, split on white space; rich text
  compares by paragraph and list item. Past 800 words or 200 blocks the pair
  shows no marks and `proposalsMarksSkipped`. Each pair's screen reader label
  ends with `proposalsMarkSummary` or `proposalsBlockSummary`, and a marked row
  starts with `proposalsMarkChanged` or `proposalsMarkRemoved`.
- **Long content.** A block taller than 240 dp shows 240 dp and
  `proposalsShowMore`, with `proposalsMarksBelow` when a mark is under the cut;
  both blocks of a pair open together, and `proposalsShowLess` closes them.
- **Project content** is a closed disclosure, `proposalsProjectContent`, under
  `proposalsProjectPinned`: what the project page shows at the pinned revision,
  in the language that page would use. `proposalsProjectLinkPublic` follows on a
  public resume, and `projectsSharedPublic` with `projectsSharedReader` on a
  `surfaceDim` panel when another public resume of the account shows the
  project. No second question follows Accept.
- **Changes the app cannot show.** Design stays on the web, so the app has no
  form for a style value or a heading icon. A card holding such a part, or a
  kind this build does not know, shows `proposalsOnWebNote`, the `WebLinkRow`
  `proposalsReviewOnWeb`, and Reject. It has no Accept: the app never accepts
  what it did not show.

**Actions.** Accept and Accept all send the selected changes of one proposal
with the sequence number each card showed, `If-Match` with the accepted
revision, and a new idempotency key. Reject, Reject all and Dismiss send the
same selection without `If-Match`; the server takes a stale change there, and
Dismiss is that request. One request runs at a time, each needs a connection,
and Try again resends the same key.

- Accept and Accept all are disabled while the resume has unsent work, a
  conflict or a held write, so the revision is one the owner has seen. Reject
  and Dismiss stay enabled.
- Accept has no dialog: the card shows what is written, the screen states the
  public effect, and History holds the version before.
- Accept all asks: `proposalsAcceptAllTitle`; `proposalsAcceptAllPublic` or
  `proposalsAcceptAllPrivate` at weight 600; `proposalsAcceptAllStale`,
  `proposalsAcceptAllUnsourced` and `proposalsAcceptAllOnWeb` when they apply;
  `proposalsUndoNote`; Cancel and Accept all. It selects every pending change of
  the group that the app can show, on screen or not.
- Reject all asks: `proposalsRejectAllTitle`, `proposalsRejectAllBody`, Cancel
  and Reject all as the destructive outline. It selects every change of the
  group.

| Outcome                      | What shows                                                                                                                                                                                                                                                                                                                                                                                                                                                                |
| ---------------------------- | ------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- |
| In flight                    | The button reads `proposalsAccepting`, `proposalsRejecting` or `proposalsDismissing`; every action button on the screen is disabled                                                                                                                                                                                                                                                                                                                                       |
| Accepted                     | The cards leave. The app takes the returned resume as saved and current. The result banner reads `proposalsAcceptedPublic` or `proposalsAcceptedPrivate` with `proposalsOpenHistory`                                                                                                                                                                                                                                                                                      |
| Rejected, dismissed          | The cards leave; the banner reads `proposalsRejected` or `proposalsDismissed`. The resume does not change                                                                                                                                                                                                                                                                                                                                                                 |
| `409 proposal_changed`       | Nothing is saved; the list reloads. The card shows `proposalsChanged` and the updated tag; after a group action the group shows `proposalsChangedAll`. A proposal that closed, expired or was decided answers this too A [joined change](../proposal-merge-contract.md#what-the-owner-decides) whose members changed also answers it. Its id is then another, so the card that now holds one of the same parts shows the alert; with none, the list shows `proposalsGone` |
| `409 proposal_stale`         | Nothing is saved; the list reloads; the card, or the stale card that now holds one of its parts, shows `proposalsStaleNow`, or the group shows `proposalsStaleAll`                                                                                                                                                                                                                                                                                                        |
| `412 revision_mismatch`      | The resume reconciles as for any `412`; the card or group shows `proposalsRevisionChanged`; the next Accept uses the new revision and a new key                                                                                                                                                                                                                                                                                                                           |
| `422 document_invalid`       | Nothing is saved; the card shows `proposalsInvalid` and keeps Accept, or the group shows `proposalsInvalidAll`. No part is marked from the answer                                                                                                                                                                                                                                                                                                                         |
| `409 project_already_linked` | The card or group shows `proposalsProjectLinked`                                                                                                                                                                                                                                                                                                                                                                                                                          |
| `404 resume_not_found`       | The list reloads under an error banner, `proposalsGone`                                                                                                                                                                                                                                                                                                                                                                                                                   |
| No answer                    | The card or dialog shows `proposalsNetwork`; the button reads Try again                                                                                                                                                                                                                                                                                                                                                                                                   |
| `429`, `503`                 | `proposalsBusy`; the buttons stay disabled until any wait passes                                                                                                                                                                                                                                                                                                                                                                                                          |
| Anything else                | `proposalsFailed`                                                                                                                                                                                                                                                                                                                                                                                                                                                         |

| State       | What shows                                                                                                                                                                |
| ----------- | ------------------------------------------------------------------------------------------------------------------------------------------------------------------------- |
| Loading     | The title and lead, then three 96 dp card skeletons; no count                                                                                                             |
| Empty       | `proposalsEmptyTitle` with `proposalsEmptyOn`, `proposalsEmptyUnpublished`, or `proposalsEmptyOff` and `proposalsOpenPublish`, which opens Publish                        |
| Load failed | An error `StatusBanner`, `proposalsLoadFailed`, with Try again                                                                                                            |
| Offline     | An info `StatusBanner`, `proposalsOffline`, over the cards already loaded; every action button is disabled. With nothing loaded, the screen reads `commonNeedsConnection` |
| Feature off | The menu row, the banner and the pill leave on the next capability read, and an open screen returns to Resume                                                             |

The list is read when the screen opens, after each of its own actions, on each
`GET /events` frame that names this resume's proposals, when the accepted
revision changes, on pull to refresh and on return to the foreground, never
while its own request or dialog is open. A reload keeps each card and its open
disclosures in place. New cards join the end of their group under a polite
`proposalsArrived`; a card that is gone leaves under `proposalsWithdrawn`. When
cards leave, focus moves to the next card's title, else the previous one, else
the result banner. From 840 dp, Current and Proposed sit side by side.

## Projects

**Projects.** The header holds the title, `projectsCount`, and New project as a
primary pill, disabled at 30 with `projectsLimitReached`; `projectsLead`
follows. Rows sit in one card: the name in the default language, the role, up to
three technology chips and a `projectsMoreTechnologies` chip, `projectsUpdated`,
a `StateMark` while unsent, and, when proposals wait, a `projectsPending` pill
named `projectsPendingName` that opens the project at its proposals. New project
is a sheet with Name and Show on resumes, as the
[projects spec](projects.md#in-the-project-screens) says.

**Project.** The app bar holds the name and the save `StateMark`. In order:

1. `projectPublicNote` when a published resume shows the project.
2. Proposed changes, when any wait; see below.
3. Text: a scrolling tab row, one tab per language with the default marked and
   Add language; Remove language asks with `projectRemoveLanguageBody`; Name,
   Role, Summary and Outcome with `projectsCounter` within 20 characters of the
   limit; Description, which opens Text.
4. Details: the date range, Repository link, Demo link, and Technologies as a
   `ChipInput` with `projectTechnologiesHintTouch`.
5. GitHub evidence, when the server offers it: a read-only list and `WebLinkRow`
   `projectEvidenceOnWeb`; `projectEvidenceEmpty` when none.
6. Resumes: each resume with Shown and Open in editor, or Add to this resume.
7. `projectTracksTitle`, when the server offers tracks: the five newest entries
   linked to the project, each as its date and title, and `projectTracksSeeAll`,
   which opens Tracks filtered by this project. With none it reads
   `projectTracksEmpty`. A failed read shows Try again in place of the list and
   never blocks the screen.
8. Address: the address and Change address, a sheet that needs recent sign-in.
9. Delete project, a destructive outline; its dialog names the resumes, adds
   `projectProposalsDeletePages` when a published resume shows the project, and
   needs recent sign-in.

Fields commit as resume fields do. A conflict opens the Conflict page with the
project field as its target.

### Proposed changes to a project

The section is titled `projectProposalsTitle` and holds one card per assistant,
built from the forms above. It needs `changeReview` and a connection.

1. The meta line: the assistant icon, its name and the time; then the expiry and
   `proposalsDisconnected`, as in a resume's group.
2. `projectProposalsLeadUpdate` or `projectProposalsLeadDelete`.
3. For an update, `projectProposalsChangedFields`, then one part per field that
   differs between the saved project and the proposed one, in the form's order:
   Name, Role, Summary and Outcome as plain fields and Description as rich text,
   each headed by its language when the project has more than one; the dates,
   Repository link and Demo link as `ShortRow`s; Technologies as two chip lists,
   added chips with the changed bar and removed chips struck;
   `projectProposalsLanguageAdded` with that language's fields,
   `projectProposalsLanguageRemoved` with its text closed under
   `projectProposalsRemovedText`, and `projectProposalsDefaultLanguage` as a
   `ShortRow`. A proposal can rename the project: the address shows as a
   `ShortRow` headed `projectsAddressLabel`, since accepting it moves the public
   address. Evidence is never part of a proposal.
4. For a deletion, `projectsDeleteLinked` when resumes link the project, then
   `projectProposalsDeletePages`.
5. The effect at weight 600: `projectProposalsPublicEffect` naming the public
   resumes, else `projectProposalsPrivateEffect`; then `projectProposalsNoUndo`
   in muted text, and `projectProposalsSeveral` when two or more cards show.
6. Accept and Reject, or Dismiss alone on a stale card, which reads
   `projectProposalsStale` with the proposed values under `proposalsStaleShow`.

Accept is disabled under `proposalsBlocked` while the project has unsent work,
so the comparison is against what is saved. It sends the proposal's sequence
number, `If-Match` with the project revision, and a new key. Accepting a
deletion opens the Delete project dialog, and confirming there sends the accept.
Reject and Dismiss are one request and need no revision.

| Outcome                 | What shows                                                                                                                                           |
| ----------------------- | ---------------------------------------------------------------------------------------------------------------------------------------------------- |
| Accepted update         | The screen takes the returned project and revision; the card leaves; a snackbar reads `projectProposalsAccepted` or `projectProposalsAcceptedPublic` |
| Accepted deletion       | The app returns to Projects, which shows `projectProposalsDeletedByAccept`                                                                           |
| Rejected or dismissed   | The card leaves; a snackbar reads `projectProposalsRejected` or `projectProposalsDismissed`                                                          |
| `403 reauth_required`   | A deletion, or an update that changes the address, opens recent sign-in; afterwards the app sends the accept once more                               |
| `409 proposal_changed`  | Nothing is saved; the section reloads; the card shows `proposalsChanged` and the updated tag, or is gone under `proposalsGone`                       |
| `409 proposal_stale`    | Nothing is saved; the section reloads; the card turns stale with `projectProposalsStaleNow`                                                          |
| `412 revision_mismatch` | The project reloads as for any save, then the section                                                                                                |
| `422 document_invalid`  | `projectProposalsInvalid`; the card keeps both buttons                                                                                               |
| Address taken or held   | `projectsSlugTaken` or `projectsSlugHeld` on the card                                                                                                |
| `404 project_not_found` | The section reloads under `proposalsGone`; a missing project shows the not-found panel                                                               |
| Read failed             | An error `StatusBanner`, `projectProposalsLoadFailed`, with Try again; the form stays usable                                                         |
| No answer, busy, other  | `proposalsNetwork` with Try again, `proposalsBusy`, `proposalsFailed`                                                                                |

## Tracks

Tracks, “Nhật ký” in Vietnamese, exist only while the server offers `tracks`.
Entries are private and plain text; nothing here is public, so no track action
asks about a public effect except adding to a project. Reading needs a
connection, and offline the list reads `tracksOffline`. Writing does not: a
[draft](../mobile-sync.md#track-drafts) keeps what is typed, and Save offline
queues it.

**Tracks.** The header holds `tracksTitle`, `tracksCount` in muted text, and
`tracksNew` as a primary pill; `tracksLead` follows. At the entry limit the pill
is disabled and `tracksLimitReached` shows under the header.

- **On this device.** While drafts exist, `tracksOnDevice` heads a card above
  the filters: one row per draft with its title or `tracksUntitled`,
  `tracksDraft`, `tracksQueued` or `tracksNeedsReview`, its date, and
  `trackDraftDiscard`, which asks. A row opens its form, and a queued one is
  still sent unless it is changed.
- **Filters.** A search field, `tracksSearch`, takes the row with a 48 dp filter
  button named `tracksFilters`, or `tracksActiveFilters` while any is on. Search
  runs on the keyboard's search action and 300 ms after typing stops. The button
  opens a sheet with Kind as `ChoicePills` (`tracksKindAll`, then the five
  kinds), a technology picker starting with `tracksAllTechnologies`, and a
  project picker starting with `tracksAllProjects`. Chosen filters show under
  the row as chips, each with a remove button named `tracksRemoveFilter`. There
  is no date filter; months are headings.
- **List.** Entries are grouped by month, newest first, each month a header over
  one card of rows. A row is one node that opens Track: the date line; the kind
  as a `surfaceDim` pill; the title in `titleMedium` on one line; the details in
  muted `bodyMedium`, two lines through `ClampedText`, left out when empty; then
  up to three technology chips and a `projectsMoreTechnologies` chip, the linked
  project's name with a folder icon, up to two links as their label or host, and
  `tracksByAssistant` with the assistant icon when `updatedBy` is `agent`. Links
  in a row are text.
- **Row menu**, named `tracksOptions`: `tracksEdit`, `tracksStartProject`,
  `tracksAddToProject` and Delete. At the project limit Start a project is
  disabled and reads `tracksProjectLimit`; with an empty library Add to a
  project is disabled and reads `tracksNoProjects`.
- **More.** While the list has a next page, an outline pill, `tracksShowMore`,
  sits under it. It reads `commonLoading` while it loads, and focus moves to the
  first new title.

| State       | What shows                                                                                        |
| ----------- | ------------------------------------------------------------------------------------------------- |
| First load  | Three row skeletons in one card; the count is a skeleton                                          |
| No entries  | `EmptyState` with `tracksEmptyTitle`, `tracksEmptyLead` and New entry                             |
| No match    | `tracksNoMatch` with `tracksClearFilters`                                                         |
| Load failed | `ErrorState` with `tracksLoadFailed`; a failed Show more keeps the loaded rows                    |
| Saved       | The list updates in place; a snackbar reads `tracksSaved`, `tracksQueuedSaved` or `tracksDeleted` |

**Track.** The entry form, titled `tracksNew` or `trackEditTitle`. Saving is
explicit: the bottom action bar holds Save, enabled when something changed and
no field is invalid, else under `trackNeedsTitle`, `commonFixFields` or
`commonNothingChanged`. Back keeps the draft and says `trackDraftKept`, or
`trackDraftNotKept` when the disk refused it; opening it again shows
`trackDraftRestored`, or `tracksQueued`, with `trackDraftDiscard`.

| Field        | Control                                                                                                                                                                                |
| ------------ | -------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- |
| Date         | `trackDate`: the platform date picker, today at first, from 1970-01-01 to tomorrow                                                                                                     |
| Kind         | `trackKind`: `ChoicePills` of the five kinds, Learning at first                                                                                                                        |
| Title        | `trackTitle` with `trackTitleExample` as the hint: one line, 120 characters, `projectsCounter` within 20 of the limit                                                                  |
| Details      | `trackDetails` with `trackDetailsHint`: plain text, six lines growing with the text. Within 10 percent of 8,192 bytes it adds `trackNearLimit`; over it, `trackOverLimit`              |
| Technologies | `trackTechnologies`: `ChipInput`, up to 10 of 40 characters, suggesting the account's names from the list read; a name typed but not confirmed is added on leaving the field or saving |
| Links        | `trackLinks`: up to five rows of an address field, a `trackLinkLabel` field, Open and Remove, named with the row number; `trackAddLink`. A wrong address reads `trackLinkHttps`        |
| Project      | `trackProject`: a picker of `trackNoProject`, then the library's projects by default-language name                                                                                     |

An entry an assistant last wrote shows `trackByAssistant` in muted text above
the fields. Open sends the row's address, which is on screen beside it, to the
system browser; it is enabled only for an `https` address. In edit mode
`trackDelete`, a destructive outline, ends the form and asks with
`trackDeleteTitle` and `trackDeleteBody`.

| Outcome                 | What shows                                                                                                    |
| ----------------------- | ------------------------------------------------------------------------------------------------------------- |
| Saved                   | The form closes; the row appears or moves to its place                                                        |
| `revision_mismatch`     | The typed text stays; `trackChanged` with `conflictCopyYours` and `trackReload`, which loads the stored entry |
| `document_invalid`      | The fields are marked, `commonFixFields` shows, and focus moves to the first one                              |
| `track_entry_not_found` | The form closes and the row leaves; `trackNotFound`; the text stays as a draft of a new entry                 |
| `project_not_found`     | The project clears; `trackProjectDeleted`                                                                     |
| `track_limit`           | `trackLimit`                                                                                                  |
| `429`, `503`, no answer | The entry is queued; the form closes under `tracksQueuedSaved`                                                |

**Start a project.** A full-screen page with Cancel, titled
`tracksStartProject`, under `trackToProjectLead`. It holds `trackToProjectName`,
filled with the entry's title; Technologies, filled; a switch,
`trackToProjectUseText`, on at first and disabled when the entry has no text;
and two pickers, Repository link and Demo link, each offering
`trackToProjectNoLink` and the entry's links. `trackToProjectCreate` creates the
project in the interface language, then links the entry to it. The app turns the
text into a description as the web does: every character escaped, a paragraph
for each run between blank lines and a line break for each single one. Nothing
is added to a resume.

| Outcome              | What shows                                                                     |
| -------------------- | ------------------------------------------------------------------------------ |
| Created and linked   | Project opens on the new project                                               |
| Created, link failed | The page closes; Tracks shows `trackToProjectLinkFailed` with `trackLinkAgain` |
| `project_limit`      | `trackToProjectLimit`                                                          |
| A field is refused   | The fields are marked, as on Project                                           |
| `429`, `503`         | The fields stay; `commonBusySoon`                                              |

**Add to a project.** A full-screen page with Cancel, titled
`tracksAddToProject`: a required project picker; a switch, `trackAddMissing`,
naming the entry's technologies the project lacks, hidden when none are missing;
a switch, `trackAddAppend`, hidden when the entry has no text; and
`trackAddLanguage`, a picker shown when the project has more than one language,
its default first. Both switches start off, so the default only links. A switch
whose result would pass a project limit is disabled with
`trackAddTechnologiesFull` or `trackAddTooLong`. With a switch on and the
project shown on a published resume, a `StatusBanner` reads `trackAddPublic`.
`trackAddAction` saves the merged project when a switch is on, then links the
entry. A project with unsent work reads `trackProjectUnsent` and is not written.

| Outcome                     | What shows                                                                       |
| --------------------------- | -------------------------------------------------------------------------------- |
| Done                        | The page closes; a snackbar reads `trackAddDone`                                 |
| Project `revision_mismatch` | The project is read again and the additions recomputed; `trackAddProjectChanged` |
| Project saved, link failed  | The page closes; Tracks shows `trackAddLinkFailed` with `trackLinkAgain`         |
| `public_state_busy`, `429`  | The choices stay; `commonBusySoon`                                               |
