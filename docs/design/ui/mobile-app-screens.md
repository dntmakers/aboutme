# Mobile app screens

Status: Accepted (2026-12-25) and built; not yet checked on a device. The
screens of the [mobile app UI](mobile-app.md) and their states; Proposed
changes, Projects and Tracks are on the
[library page](mobile-app-screens-library.md). Names in backticks are
[copy keys](mobile-app-copy.md) or
[components](mobile-app-components.md#components). Routes are in the
[route table](../mobile-app.md#screens).

## States every screen shares

| State       | Rule                                                                                                                                                                                                                                                          |
| ----------- | ------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- |
| Loading     | The app bar and title show at once. After 200 ms the content area shows `Skeleton` rows shaped like the result. A cached copy shows instead and refreshes in place, with no spinner                                                                           |
| In flight   | The pressed button reads its “…ing” label; it and its neighbors are disabled; Back cannot close its dialog or sheet                                                                                                                                           |
| Empty       | `EmptyState` with the screen's title, one line, and its create action when it has one                                                                                                                                                                         |
| Error       | `ErrorState` with the screen's message and Try again. When a cached copy is on screen it stays, under an error `StatusBanner`. An unknown code reads `commonError`                                                                                            |
| Busy        | `429` and `503` read `commonBusy` with the wait, or `commonBusySoon` without one; Try again stays disabled until it passes                                                                                                                                    |
| Offline     | `ConnectionLine` under the app bar, which reads `commonBackOnline` for 4 seconds after. Content the [offline table](../mobile-sync.md#offline) allows keeps working. Another control stays visible, and pressing it shows a snackbar, `commonNeedsConnection` |
| Conflict    | Every resume screen shows the conflict banner, `resumeConflictBanner` with Review, which opens Conflict. The field that owns a conflict shows a 2 dp `error` edge until it is resolved                                                                        |
| Signed out  | The session cover. After sign-in to the same account the screen is as it was                                                                                                                                                                                  |
| Unsupported | Update required replaces everything                                                                                                                                                                                                                           |
| Not found   | A panel with the screen's not-found copy and a button back to its list                                                                                                                                                                                        |

Screen-specific states:

| Screen           | Loading                                | Empty                                                                      | Error                                                          | Offline                                                           |
| ---------------- | -------------------------------------- | -------------------------------------------------------------------------- | -------------------------------------------------------------- | ----------------------------------------------------------------- |
| Resumes          | Three 112 dp card skeletons            | `listEmpty`, `listEmptyHelp` in the first slot                             | `listUnavailable`                                              | Cached cards; a resume never opened here reads `listNotCached`    |
| New resume       | None                                   | None                                                                       | `createCreateFailed`, `createCap`, `createUncertain`           | Create reads `commonNeedsConnection`                              |
| Resume, Edit     | Six outline row skeletons              | Outline with Personal details and Add section only                         | `editorEditorUnavailable`; not found `editorResumeUnavailable` | Cached outline; edits queue                                       |
| Resume, Preview  | One page skeleton and `previewLoading` | None; a blank resume still has a page                                      | `editorPreviewUnavailable`                                     | `previewOfflineKept` over the kept PDF, else `previewOfflineNone` |
| Section, Entry   | From the open resume; none             | `sectionEmpty`                                                             | Field errors under fields; `editorCheckFields` summary         | Edits queue                                                       |
| Publish          | From the open resume; none             | None                                                                       | The `publish` issue, failure and blocked copy                  | The button reads `commonNeedsConnection`                          |
| History          | Three 64 dp row skeletons              | `historyEmptyTitle`, `historyEmptyBody`                                    | `historyLoadFailed`                                            | `historyOffline`                                                  |
| Version          | Title, then `historyPreviewLoading`    | `versionEmptySection` for a section without entries                        | `historyPreviewFailed`; gone `historyVersionGone`              | `historyOffline`                                                  |
| Proposed changes | Three card skeletons                   | `proposalsEmptyTitle` and its body                                         | `proposalsLoadFailed`                                          | Loaded cards under `proposalsOffline`; actions disabled           |
| Views            | Headline and chart skeletons           | `viewsChartEmpty`; a draft reads `viewsEmptyDescription`                   | `viewsUnavailable`                                             | Needs a connection                                                |
| Projects         | Three row skeletons                    | `projectsEmpty`, `projectsLead`, New project                               | `projectsUnavailable`                                          | Cached rows                                                       |
| Project          | Field skeletons                        | None                                                                       | `projectsProjectUnavailable`; `projectsNotFoundTitle`          | Cached project; edits queue; address and delete need a connection |
| Tracks           | Three row skeletons                    | `tracksEmptyTitle`, `tracksEmptyLead`, New entry; no match `tracksNoMatch` | `tracksLoadFailed`; an entry gone reads `trackNotFound`        | `tracksOffline`; New entry works                                  |
| Devices          | Three row skeletons                    | Never empty: this device is listed                                         | `devicesLoadFailed`                                            | Needs a connection                                                |
| Connected agents | Two row skeletons, `agentsLoading`     | `agentsEmptyTitle`, `agentsEmptyDescription`, guide                        | `agentsUnavailable`                                            | Needs a connection                                                |
| Delete account   | None                                   | None                                                                       | The `privacyDeleteError` copy                                  | Needs a connection                                                |

## Start, update and session

**Start.** A centered column, at most 360 dp wide: the 48 dp `AppLogo`,
`startStatement` in `displaySmall`, `startLead` in muted `bodyLarge`, Sign in as
a full-width primary button, Create account as an outline button, then
`startBrowserNote` in muted `bodyMedium`. The language control, a
`SegmentedPill` reading VI and EN and named Tiếng Việt and English, sits at the
top trailing corner. Terms and Privacy are links at the bottom. The screen
carries no seal.

| State                  | What shows                                                                                                                                                                                                     |
| ---------------------- | -------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- |
| Browser open           | Both buttons disabled; `startWaiting` with a progress ring                                                                                                                                                     |
| Cancelled or denied    | `startCancelled` as a polite line under the buttons                                                                                                                                                            |
| Failed                 | Error `StatusBanner`, `startFailed`                                                                                                                                                                            |
| No connection          | `startOffline`                                                                                                                                                                                                 |
| Server without the app | `startUnavailable`; both buttons disabled                                                                                                                                                                      |
| After Create account   | The browser opens the web registration page; `startCreateNote` shows under the buttons                                                                                                                         |
| After sign-out         | Info `StatusBanner`, `signOutBrowserNote`, with the link `signOutManageOnWeb`; offline it reads `signOutOfflineNote`. When the device could not delete the stored sign-in, `signOutKeptOnDevice` shows as well |

**Update required.** The logo mark, `updateTitle`, `updateBody` and one primary
button, `updateOpenAppStore` or `updateOpenPlay`. With unsent work in the
journal it adds a panel: `updateUnsentTitle`, `updateUnsentBody` and an outline
button, `updateCopyUnsent`, which copies the resume title and each unsent field
as plain text and answers with `commonCopied`.

**Session cover.** An opaque `surface` page over the current screen: the logo
mark, `sessionTitle`, `sessionBody`, `sessionKept` when the journal holds work,
Sign in as the primary button and Sign out as an outline button. Sign out opens
the sign-out dialog. Signing in to another account opens a dialog,
`sessionOtherTitle`, `sessionOtherBody`, `sessionOtherProjects` and
`sessionOtherTracks`, with `sessionOtherBack` as the primary button and
`sessionOtherDiscard` as the destructive outline.

**Recent sign-in.** A bottom sheet over the action that the server answered with
`reauth_required`: `reauthTitle`, `reauthBody`, `reauthContinue` and Cancel.
When the browser returns, the sheet closes and the app sends the same request
again, once; what changed meanwhile shows as a change from elsewhere. A second
refusal reads `reauthFailed`. While the browser is open the sheet cannot be
dismissed. Another account reads `reauthWrongAccount`; any other failure
`reauthFailed`.

## Resumes

**Resumes.** The header row holds the title in `headlineSmall` and Create
resume, a 48 dp primary pill with a plus icon. At three resumes the pill is
disabled and `listResumeCap` shows under the header. Up to three `PaperCard`s
follow, full width, at least 112 dp high, 16 dp apart:

- the title in `titleMedium`, two lines at most;
- `listUpdated` with the relative time, in `bodySmall`;
- `PublicLink`, or the Draft mark;
- an outline pill with `listPending`, named `listPendingName`, when changes wait
  for review; it opens Proposed changes;
- a `StateMark` while the resume has unsent work or a held rename;
- a More button with Share, Rename, Create the other language version (a web
  link) and Delete.

Each free slot is a 72 dp box with a 2 dp dashed `outline` edge reading
`listEmptySlot`. `WebLinkRow` `listMoreOnWeb` closes the list. The whole card
opens Resume. Rename is a dialog with one field; a rename the queue still holds
reads `listRenameHeld` with Try again. Delete is a dialog with the typed
`DELETE`, needs a connection, and answers a changed resume with
`listResumeChanged`.

**New resume.** `newLead`, then Resume name (required, 160 characters at most)
and Resume language as three radio rows: `createLanguageNameVi`,
`createLanguageNameEn` and `createLanguageOther`, which reveals a code field.
The language starts as the interface language at the moment the screen opens and
never follows a later change. The bottom action bar holds Create resume. An
uncertain result shows `createUncertain` above the button with Refresh list and
Abandon, and blocks another create until one is chosen.

## Resume

```text
+--------------------------------+   +--------------------------------+
| <  CV Backend           [^] :  |   | <  CV Backend           [^] :  |
|    v Đã lưu                    |   |    ~ Đang lưu…                 |
| ((Chỉnh sửa))   (Xem trước)    |   | (Chỉnh sửa)   ((Xem trước))    |
| [a] aboutme.vn/an              |   | Bản xem trước chưa có các      |
|     Thay đổi hiển thị ngay…    |   | thay đổi mới nhất.             |
| ! 1 thay đổi cần bạn xem lại   |   |  +--------------------------+  |
| [u] Thông tin cá nhân        > |   |  | Nguyễn Văn An            |  |
| [b] Kinh nghiệm · 3 mục      > |   |  | Backend Engineer         |  |
| [g] Học vấn · 1 mục          > |   |  +--------------------------+  |
| (+ Thêm phần)                  |   |  Trang 1 trên 2                |
+--------------------------------+   +--------------------------------+
| [   (a) Xuất bản             ] |   | [   (a) Xuất bản             ] |
+--------------------------------+   +--------------------------------+
```

**App bar.** Back, the resume title through `ClampedText` with the save
`StateMark` on a second line, Share, and a More menu: `resumeDetails`,
`resumeArrange`, History, `editorProposals`, Views, `resumeDesignOnWeb` (a web
link) and Delete resume. Proposed changes shows only when the server offers
review, and carries its count as a `CoinBadge`.

**Under the bar**, in order: the Edit and Preview `SegmentedPill`, full width;
the public strip, 48 dp, with `PublicLink` and `statePublicNote`, or the Draft
mark and `stateDraftNote` (a tap on a public strip opens Share); then banners,
at most one of each: conflict, refused fields (`editorCheckFields` naming each),
held write (`editorUnknownWriteTitle`, `resumeHeldBody`, Retry now), stale write
(`editorStaleWriteTitle`, `editorStaleWriteDescription`, Try again),
`resumeJournalUnreadable` with `unreadableKept` when text is left to copy, and
the proposals banner (`proposalsCountName` with Review).

**Edit view.** The outline: rows at least 56 dp high with a 24 dp muted icon, a
title, a muted second line and a chevron. Personal details comes first, with the
name and headline as its second line. Sections follow in resume order, main
column then sidebar, with `arrangeMainGroup` and `arrangeSidebarGroup` as group
titles only when both hold a section. A section's second line is `resumeEntries`
or `resumeNoEntries`, then `resumeHiddenCount` when some are hidden. Add
section, an outline pill, and `WebLinkRow` `resumeDesignOnWeb` close the list.

**Preview view.** The pages of the server's PDF as paper sheets on `surfaceDim`:
fitted to the width less 32 dp, 16 dp apart, 2 dp corners, `shadowPaper`,
scrolling down, with `editorPageCount` under the last. Each page is a button
named with `previewPage` and `previewPageHint`; its action, `previewOpen`, opens
the page full screen with Zoom out, Zoom in, `previewPrevious` and
`previewNext`. Above the first page, when they apply: `previewNotLatest`,
`previewOfflineKept`. The pages stay light in the dark theme.

**Bottom action bar.** Publish, the seal button with the ring “a”, full width,
in both views. It opens Publish and changes nothing by itself. The red fill
appears only here, on the Publish screen's action and on the 20 dp public tile.

**Gone.** When the resume answers `404` while the journal holds work, the screen
shows `resumeGoneTitle`, `resumeGoneBody`, `resumeGoneCopy` and
`resumeGoneDiscard`.

**From 840 dp.** The outline keeps a 360 dp pane. The second pane shows the open
screen, Personal details at first, or the Preview when chosen.

### Content screens

Every one shows the save `StateMark` under its title and the first four banners
of Resume. `resumeJournalFull` shows above the bottom bar when an edit is
refused; the typed text stays in its field. A value the app cannot save stays in
its field with the reason, also after Back, until the app closes. A text over
its limit reads `projectsErrorsTooLong` with the limit.

**Resume details.** Resume name, which keeps the last name when emptied and
shows `createTitleRequired`, and Resume language with `fieldsLanguageHint`.

**Personal details.** The photo block, then Full name without autocorrect,
Headline with `personalHeadlineExample`, and Contact details.

- Photo block: a 72 dp square preview with 10 dp corners, or `controlsNoPhoto`;
  Upload photo or Replace photo, Crop photo, and Delete photo as a destructive
  outline; `controlsPhotoUploadHint`; `photoPublicNote` on a published resume.
  Upload opens the system photo picker and then Photo crop. While uploading the
  block reads `controlsPhotoUploading` with a progress bar; refusals use the
  `controls` image and photo copy, or `photoBlocked` while edits wait; when the
  new photo cannot be read back, `photoCropLater`.
- Contact details: one card per detail with Type, Value, Label for a custom
  type, and Show as; a More menu with Hide, Move up, Move down and Remove; Add
  detail until 16, then `fieldsPersonalContactLimit`.

**Photo crop.** A page that does not scroll: the image fitted to the space left
with a square frame, moved by drag and pinch, and the controls pinned under it,
or beside it in landscape. Under `photoCropHintTouch` a row of 48 dp buttons
does the same without a gesture: `photoNudgeUp`, `photoNudgeDown`,
`photoNudgeLeft`, `photoNudgeRight`, Zoom out and Zoom in. The app bar holds
Cancel and Save crop; Clear crop is an outline button under them, and from 1.3
times the text size Save crop is there too.

**Section.** The app bar title is the section's name, and its menu holds Delete
section. The body holds Section name with `sectionHeadingHint`, then the entries
as a `ReorderList`: rows at least 64 dp high with the handle, the entry's label
(or `sectionsEntry` with its number), a muted second line, the Hidden and
library marks, and a More menu with Move up, Move to start and Move down. The
bottom action bar holds Add entry. In a project section it opens a sheet with
Blank entry and From your projects, which lists the library projects not yet on
this resume.

**Entry.** An entry deleted elsewhere reads `entryGoneTitle`. The fields of the
entry's type, in the web editor's order, with the `fieldsEntry` labels:

| Control      | Behavior                                                                                                                                                  |
| ------------ | --------------------------------------------------------------------------------------------------------------------------------------------------------- |
| Text field   | Commits on Done or on leaving the field. Empty removes the value. The keyboard's action is Next, then Done on the last                                    |
| Link field   | URL keyboard; an address typed without a scheme gets `https://`; `fieldsLinksInvalid` under the field                                                     |
| Date range   | Two `MonthYearField`s and a Present switch. A start without an end is held and reads `fieldsDatesMissingEnd`, as a hint until the person leaves the dates |
| Level        | A sheet with the six levels and Not set                                                                                                                   |
| Rich text    | A read-only block of the formatted text, six lines at most, that opens Text                                                                               |
| Hide         | A switch, `entryHideSwitch`                                                                                                                               |
| Delete entry | A destructive outline button at the end; its dialog uses `fieldsSectionDeleteDescription`                                                                 |

A linked project entry shows the library note on a `surfaceDim` panel with
Refresh from library and Open project; an unlinked one offers Link to a project
and Save to my projects, as the
[projects spec](projects.md#in-the-resume-editor) says.

**Text.** A full-screen page: the field's label as the title and Done. The
editor fills the page, with the cursor at the end. A toolbar docks above the
keyboard with seven 48 dp buttons, Bold, Italic, Underline, Bulleted list,
Numbered list, Link and Remove link; an active one is an ink pill; the row
scrolls sideways under 360 dp. Link opens a sheet with the address field,
`textLinkApply` and Remove link. Text commits after a 400 ms pause and on Done
or Back. Text over the limit shows `fieldsSectionRichTextTooLong`, and leaving
then asks with `textTooLongTitle`: Keep editing, `textCopyAll` or `textDiscard`.
A field the app cannot express opens read-only with `textReadOnlyTitle`,
`textReadOnlyBody` and `textEditOnWeb`, without the toolbar.

**Arrange.** `arrangeLead`, then two `ReorderList`s titled `arrangeMainGroup`
and `arrangeSidebarGroup`, and `arrangeColumnsNote`. A row has the handle, the
section's name and a More menu: Move up, Move down, Move to top, Move to the
other column, Delete section. An empty group reads `arrangeEmptyGroup`. The
bottom action bar holds Add section, a sheet listing the section types and the
column; a type the resume already has reads `controlsSectionCreateDuplicate`.

**Conflict.** A full-screen page with Close: `editorConflictTitle`,
`conflictPager` when more than one is held, `editorConflictDescription`, the
target (section, entry, field), and `ValueCompare` with the marks of Proposed
changes, `conflictLatest` above `conflictYours`, selectable, with
`conflictCopyYours`. When the entry is gone the primary button is
`conflictCopyAndOpen`. The bottom action bar holds Accept latest as an outline
button and the control for the conflict's kind, from `editorConflictControl`, as
the primary one. `conflictLater` closes the page and keeps the banner. After a
choice the next conflict shows, or the page closes with `conflictResolved`.

### Publish and history

**Publish.** A form; nothing changes until the button is pressed, which
`publishStagedNote` says under the title.

1. Address: a field with the fixed prefix `aboutme.vn/` in a `surfaceDim` cell
   and `publishSlugError` under it. Its format is judged when the person leaves
   it.
2. Switches with their help lines: Public resume, on whenever a private resume
   opens the form; PDF download and SEO and GEO; Require sign-in to view; Show
   on the Community page, with its role picker; and last, when the server offers
   review, `publishReviewLabel` with `publishReviewHelp`. It is disabled until
   Public resume is on, and until then reads `publishReviewNeedsPublic` instead.
   Moved from on to off, it shows a `surfaceDim` note,
   `publishReviewOffWarning`, with `publishReviewOffWaiting` when changes wait.
   It is sent with the button, only when it differs from the stored value, and
   never needs recent sign-in. Waiting changes stay as they are. A switch that
   cannot apply, because Public resume is off or viewers must sign in, is
   disabled and shows off; it returns as it was when it can apply again.
3. Browser tab: Page title with its counter and Tab icon.
4. The summary: `publishSummaryLive` or `publishSummarySignIn`, `publishShows`
   naming what the page holds, and `publishSummaryPdf`, `publishSummarySearch`
   and `publishSummaryShowcase` when on; `publishSummaryOff` for a public resume
   switched off; else `publishSummaryPrivate`.
5. The bottom action bar says what the press does: Publish or Update publication
   as the seal button, Save as the primary one when the resume stays private, or
   Unpublish as the destructive outline.

Unpublish asks with `publishUnpublishTitle`, `publishSummaryOff` and
`publishUnpublishNote`. A new address for a live resume asks with
`publishAddressTitle`, `publishAddressBody` and `publishAddressConfirm`.

| Outcome                       | What shows                                                                                                                                                                                                                                            |
| ----------------------------- | ----------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- |
| Blocked                       | The button is disabled under the matching `publishBlocked` line (unsent edits, a conflict, an open issue), `publishNeedsAddress` or `commonFixFields`; with nothing to change, `commonNothingChanged`, or `publishSummaryPrivate` on a private resume |
| Published or updated          | The `SealTicket` lands; `publishPublished`; the link with Copy link and Share                                                                                                                                                                         |
| Unpublished, or saved private | The seal lifts; `publishPrivate` above the button                                                                                                                                                                                                     |
| `reauth_required`             | Recent sign-in, then the app sends the same request once more                                                                                                                                                                                         |
| A field is refused            | `publishSlugTaken` or the issue on the field, which has the focus                                                                                                                                                                                     |
| Changed elsewhere             | `publishStale`; the form reloads the stored settings                                                                                                                                                                                                  |
| Unknown result                | `publishUnknown` with Retry publish, or `publishUnknownPrivate` with Try again; both resend the same request                                                                                                                                          |

**History.** The [history spec](resume-history.md) holds the list rules, the
dialogs and their outcomes. The app shows the count, the lead, Current version
and the version rows as one list, the retention line, and Clear history as a
destructive outline. A row opens Version.

**Version.** The title is `historyVersionTitle`; the menu holds Delete this
version. An info `StatusBanner` reads `versionOutlineNote`. The content is the
checkpoint as text: resume name and language, personal details, then each
section's heading and its entries as labelled fields with formatted rich text.
The bottom action bar holds Restore, disabled with `versionRestoreBlocked` while
the resume has unsent work or a conflict.

**Proposed changes** is on the
[library page](mobile-app-screens-library.md#proposed-changes).

**Views.** The headline count in `displaySmall` with `viewsHeadlineRest`, the
definition, the daily chart of 90 `chartBar` bars with a row per day for a
screen reader, monthly totals, filtered counts, link previews, and
`viewsHonestLimit`.

## Share sheet

The Share sheet is the app's own bottom sheet with five rows; two open the
system share sheet through `share_plus`.

| Row                    | Needs                                             | What happens                                                                                     |
| ---------------------- | ------------------------------------------------- | ------------------------------------------------------------------------------------------------ |
| Open the public page   | A public resume                                   | Opens `https://aboutme.vn/{slug}` in the system browser                                          |
| Copy link              | A public resume                                   | Copies that address; a snackbar reads `shareLinkCopied`. Works offline                           |
| Share the link         | A public resume                                   | System share sheet with the address alone as the item and the resume title as its title          |
| Share the PDF          | A connection, or a kept PDF of the saved revision | System share sheet with the owner PDF file as `application/pdf`, named by the server             |
| Save PDF to this phone | As Share the PDF                                  | The system's save dialog; the person picks the place. `sharePdfSaveDone` or `sharePdfSaveFailed` |

- The address is the canonical one, without tracking parameters or added text.
- On iPad the system sheet anchors to the pressed row.
- A draft has no link. The sheet shows `shareNotPublicTitle`, its body and Open
  publish settings in place of the first three rows, and keeps both PDF rows
  with `shareDraftPdfNote`.
- With sign in to view on, the sheet adds `shareSignInNote` under the link.
- With an unsent change, a PDF row first asks with `sharePdfNotLatestTitle` and
  offers Share the saved version or Cancel.
- The pressed PDF row reads `sharePreparingPdf`, and both stay disabled until
  the system has the file.
- Sharing changes nothing on the server, so it never asks for confirmation.

## Settings

Projects and Tracks are on the [library page](mobile-app-screens-library.md).

**Settings.** A grouped list; rows are at least 56 dp high.

| Group         | Rows                                                                                                                                                                                        |
| ------------- | ------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- |
| Account       | The account's name and email, read only                                                                                                                                                     |
| Display       | Language: Tiếng Việt or English, with `settingsLanguageNote`. Theme: Match device, Light or Dark                                                                                            |
| Security      | Signed-in devices; `WebLinkRow` `settingsSecurityOnWeb`                                                                                                                                     |
| AI assistants | Connected agents, when the server offers it; `WebLinkRow` for the guide                                                                                                                     |
| Privacy       | `WebLinkRow` Download your data; Delete account                                                                                                                                             |
| No title      | `settingsAbout`                                                                                                                                                                             |
| No title      | Sign out, an outline button. Its dialog reads `signOutTitle` and `signOutBody`, adds `signOutUnsent`, `signOutUnsentProjects` and `signOutUnsentTracks` for work kept here, and offers Stay |

A language change redraws the copy in place and sends nothing.

**Devices.** One row per session: the device, with `devicesApp` for an app
session; Last seen; This device; and Log out as a destructive outline. Log out
everywhere is an outline button under the list. Ending another device answers
with `devicesEnded`. Ending this device asks with `devicesEndThisTitle` and
`signOutBody`, and ending all with `devicesEndAllTitle` and `devicesEndAllBody`;
both then show Start.

**Connected agents.** One row per assistant with its name, host, permissions,
created and last used dates, and Revoke, which asks with `agentsRevokeTitle` and
`agentsRevokeDescription`, or `agentsRevokeDescriptionReview` while the server
offers review, since revoking withdraws that assistant's waiting changes. An
assistant that disconnected itself and left changes behind stays listed under
`agentsDisconnected`; its button is `agentsWithdraw`, which asks with
`agentsWithdrawTitle` and `agentsWithdrawDescription`. The guide link follows
the list.

**Delete account.** `privacyDeleteDescription`, `privacyDeletionDisclosure`,
`deleteAccountUnsent` when the journal holds work, the field
`privacyDeleteConfirmInput`, and Delete my account as a destructive outline,
enabled once `DELETE` is typed. `reauth_required` opens recent sign-in. Success
removes local data and shows `deleteAccountDoneTitle`, the disclosure again, and
`deleteAccountDoneAction`, which opens Start.

**Licences and about.** `aboutVersion`, `aboutFree`, `aboutNoTracking`, Source
code and Software and font licences as rows, then Terms and Privacy. The licence
list includes both font licences in full.
