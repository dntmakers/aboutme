# Shared review UI

Status: Accepted (2026-12-25). [Shared review](../shared-review.md) owns the
behavior and the [contract](../shared-review-contract.md) owns the API. This
document owns the public page link, the review page, the reviewer's list, the
owner's Feedback panel and the publish switch. Their copy is in
[Shared review copy](shared-review-copy.md).

Every color, radius and size is a token or control from
[Typography and tokens](typography-and-tokens.md). No new token is added. No
place shows a score, star, avatar or total to anyone but the two people of a
review.

## Public page link

`a.public-review` joins the [page bar](../public-page-bar.md) while reviews are
open. It is a plain link to `/app/review/{slug}` in the same tab, in the
Projects button's style: no icon, 32 px high, 40 px on a coarse pointer with a
44 px target, 12 px side padding, 10 px below 30 rem. Its accessible name is its
visible label, which follows the resume language: “Góp ý” for a Vietnamese
resume, “Feedback” otherwise.

Inside `span.public-actions` the order is Feedback, Projects, Download, 8 px
apart. Feedback and Download share one row down to 360 px. With all three, below
30 rem, the actions take a second row, right-aligned, with an 8 px row gap, so
the credit text and the labels never shrink. A display check at 320, 360, 390
and 480 px proves both cases in both languages.

A signed-out visitor who follows the link lands on sign in, or sign up from
there, and returns to the review page. Both pages then say why in place of their
lead, in one line on a phone: “Đăng nhập để góp ý cho CV này.” or “Sign in to
send your feedback.”, and “Tạo tài khoản để góp ý cho CV này.” or “Sign up to
send your feedback.” No other destination changes the lead.

## Review page

`/app/review/{slug}` uses the app shell in the interface language. The page
reads the public resume and the caller's review in the browser, in parallel. The
resume renders as the editor preview does: paged sheets on `--editor-canvas`,
the resume's own language, zoom pill and page count, and no edit or PDF control.
Its links open in a new tab with `rel="noopener noreferrer"`. The page keeps the
header's gutters, so its edges line up with the header's 1200 px column. A
resume that cannot be drawn shows `resumeUnavailable` with `viewPublic`, also in
a new tab. The preview renders when its region gets room: a region that starts
hidden behind a tab is measured when it is first shown, not reported as a
failure.

| Width        | Layout                                                                                                                                                                                                               |
| ------------ | -------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- |
| From 72 rem  | Two columns: the resume `minmax(46rem, 1fr)`, which holds a whole sheet, and the form up to 26 rem, 32 px gap. The form is sticky 24 px under the header and scrolls inside itself when it is taller than the window |
| Below 72 rem | One region at a time, with a fixed bottom tab bar in the style of the editor's: “CV” or “Resume”, and “Góp ý” or “Feedback”. Feedback shows first; the page keeps each region's scroll place                         |

The header row holds the h1 `title(name)`, 32/1.3 at weight 800, wrapping, with
`lead` under it in `--muted-foreground`, and a text link to the public page,
which opens in a new tab so the draft stays. The name is the public full name.

### Form

The form is a `--card` card with a `--border` edge, `--radius-card` and 24 px
padding, 16 px below 42 rem, with 24 px between blocks.

1. **Your name.** A text field, required, starting with the stored name or else
   the account name. Hint `nameHint`. Enter moves to the overall note; only the
   Send button sends.
2. **Overall.** A textarea of 4 rows. Hint `overallHint`.
3. **Comments.** An h2 `commentsTitle` at 20 px with the count “3 / 20” in muted
   14 px. Each comment is a block with a 1 px `--border`, `--radius` corners and
   16 px padding, 12 px apart: a Part select, a textarea of 3 rows, and at the
   top right a 36 px `ghost` icon button, `Trash2`, named `removeComment(n)`.
   Under the list, Add comment is an outline pill with `Plus`; at 20 it is
   disabled and `commentsFull` shows. Removing a comment leaves `commentRemoved`
   in its place, on a mist strip with Undo when the comment held a part or text.
   Undo puts it back where it was. The strip goes with the next removal, load or
   successful save, and Undo hides while the form holds 20 comments.
4. **Actions.** Send or Save changes, a main pill, 48 px and full width below 42
   rem. When a review exists, Delete is a destructive outline pill beside it.
   `privacyNote` sits above the buttons in 14 px muted text.

Part options follow the resume's order: each visible section by its shown name,
then its entries as `{section}: {entry}`. The entry part is what a reader sees
on the resume: job title and employer, degree and school, or title with its
subtitle or issuer, joined by “ · ”; else the skill or language; else the start
of the entry's text. Only an entry with no text reads “Mục {n}” or “Entry {n}”.
The whole label is cut at 60 characters with an ellipsis. A new comment starts
with no part chosen. A part that left the resume stays selected with its
`partGone` label.

A counter shows under a text field from 100 characters before its limit. A
resolved comment carries the badge `resolved` beside its number, and
`resolvedHint` shows while its text differs from the saved one.

Text that a paste or drop inserts is cleaned at once, and all text when its
field is left and before sending ([text rules](../shared-review.md)). Typing
itself is never rewritten, so an input method keeps its composition. A field's
message goes when the field changes, and `fixErrors` with the last of them.

Nothing autosaves, and the draft lives only in the page's memory, never in
browser storage. Leaving with unsaved text asks through the existing
unsaved-navigation guard.

### States

| State                                            | What shows                                                                                                                                           |
| ------------------------------------------------ | ---------------------------------------------------------------------------------------------------------------------------------------------------- |
| Loading                                          | The resume's sheet skeleton and three 40 px field skeletons; `LoadingState` text for screen readers                                                  |
| New                                              | The empty form                                                                                                                                       |
| Existing                                         | The stored review in the form; `savedAt` and `expiresAt` above the buttons                                                                           |
| Unavailable (`404`, or `400` for a bad address)  | One bordered panel with `unavailableTitle`, `unavailableBody` and a link to Feedback you sent. The same for every reason                             |
| Own resume                                       | A panel with `ownTitle`, `ownBody` and a main link `ownOpen` to the resume list                                                                      |
| Load failed                                      | An error `StatusBanner` with `loadFailed` and Try again                                                                                              |
| Saving                                           | Send reads `sending`; fields and buttons disabled; `aria-busy` on the form                                                                           |
| Saved                                            | A success `StatusBanner` at the top of the form takes focus with `sent` or `updated`; the form shows the stored review; the first new edit clears it |
| Field errors (`422`)                             | Each message under its field; an error banner `fixErrors` takes focus and links to each field                                                        |
| Changed elsewhere (`412`)                        | `changed` with Load the saved version, which replaces the draft after a confirm dialog, and Keep mine, which saves over it                           |
| Closed while writing (`404` on save)             | `closedWhileWriting`; the draft stays readable and selectable; Send is hidden                                                                        |
| Account or daily limit (`409`)                   | `accountFull` with a link to Feedback you sent, or `dailyLimit`                                                                                      |
| Rate limited, network failure, any other failure | `busy`, `network` or `failed`; the draft stays; Send works again, after `Retry-After` when given                                                     |
| Session ended                                    | `sessionEnded` with a sign-in link that opens a new tab; the draft stays, and Send tries again                                                       |
| Another account signed in                        | The [account notice](shell-and-editor.md#another-account) with both of its actions                                                                   |
| Account unknown, because `GET /me` failed        | `network`                                                                                                                                            |
| Resume updated while open                        | Nothing moves. The resume and the Part options refresh on the next load, save or `422`                                                               |

Every result other than Saved and Field errors shows directly above the buttons
and takes focus each time it appears, so a second failed Send is as visible as
the first.

Delete opens a confirm dialog with `deleteTitle` and `deleteOwnBody`, focus on
Cancel. On success the form returns to New and a polite status reads `deleted`.

## Feedback you sent

`/app/reviews`, reached from “Góp ý đã gửi” or “Feedback you sent” (lucide
`MessageSquareText`) in the [menu](shell-and-editor.md#menu-button), and from
the panels above. It uses the shell's column, a page header with `writtenLead`,
and rows in one `--card` card separated by `--hairline`, newest save first, as
in [Projects](projects.md#project-list).

A row shows the resume address `aboutme.vn/{slug}` at weight 700, truncated, as
text when closed and as an underlined `--link` link to the review page when
open; then `rowDetail` in muted 14 px, whose count includes the overall comment;
then the disclosure `rowComments`, a chevron and 14 px text at weight 600; then
the badge `closed` when it is not open. Opening the disclosure reads the review
and shows its comments as text with their part labels and resolved badges. An
open row also has Edit, an outline pill to the review page. Its Delete button
uses the dialog above. Below 42 rem the row stacks and the buttons go last. When
opening finds the review gone, the row leaves and `reviewGone` takes its place
and focus. The empty state is `writtenEmptyTitle` and `writtenEmptyBody`.
Loading shows three 64 px skeleton rows; a failed load shows `loadFailed` with
Try again.

Opening a row whose resume still takes feedback also reads the public resume, so
its parts carry the same labels as in the form. Once reviews are closed or that
read fails, a part label is the section type's name, as in the editor's Add
section list, with “(một mục)” or “(one entry)” for an entry. The comments sit
between the row's summary and its buttons on a phone, so the buttons never split
a row from its text.

## Owner's Feedback panel

The editor rail gains Feedback, lucide `MessageSquare`, with
`data-action="open-feedback"`, after Photo and before the rail's spacer. It
opens its panel in the inspector and is pressed while open. An 8 px dot in
`--foreground` with a 2 px `--background` ring sits at the button's top right
while anything is unseen. On the pressed ink disk it is `--background` with a
`--foreground` ring and sits 8 px in from the edge, so it never reads as a bite
out of the disk. The button's name then reads `toolUnseen(n)`.

The horizontal rail holds up to eight tools and its spacer, and fits them in 320
px without scrolling ([tool rail](tool-rail.md)).

The panel uses `InspectorPanel`: the h2, the count “3 / 50” in muted 14 px, and
`panelLead`. When reviews are closed, a mist panel says `panelClosed` with an
outline button that opens the publish dialog. The list is newest save first.

Each review is an `article` in a `--card` card with a `--border` edge,
`--radius` corners and 16 px padding, 12 px apart:

- a header with the typed name as an h3 at 16 px weight 700, wrapping; the
  relative save time with the absolute time as its title, muted 14 px; and the
  badge `badgeNew` or `badgeEdited` while unseen;
- the overall note first, then the comments in the writer's order, separated by
  `--hairline` rules with 12 px above and below;
- each comment has its part label as an underlined `--link` text button at
  weight 600, which opens that section or entry in the inspector; the text at
  15/1.5 with line breaks kept, `overflow-wrap: anywhere` and vertical overflow
  clipped to its box; and a 36 px outline pill Mark done, or `ghost` Reopen
  beside the badge `resolved`;
- a menu, `MoreHorizontal`, 36 px, named `menuLabel(name)`: Report, Delete, and
  Block this person.

A part no longer on the resume shows `partGone` as plain text. A resolved
comment keeps full-contrast text; only its badge changes. The panel ends with
`retention`, then the disclosure `removedTitle(n)` when any removed review
exists: `removedLead`, then rows of typed name, `removedByWriter` or
`removedByOwner`, and an outline Block this person button that opens the same
confirm dialog. It shows also when no review is left. Last comes the disclosure
`blockedTitle(n)` when any block exists: rows of typed name, date and an outline
Unblock button.

The panel reads the list when it opens and after each action, and marks exactly
what it displayed as seen after the list has rendered for one second. The editor
keeps the panel's list, badges and scroll place until the owner leaves the
resume. After a part label opened a section, coming back to the panel shows the
same place and focuses that label, or its card's name when the part is gone; the
list then refreshes in the background.

| Panel state                | What shows                                                                                                              |
| -------------------------- | ----------------------------------------------------------------------------------------------------------------------- |
| Loading                    | Heading, lead and three 96 px skeleton cards                                                                            |
| Empty, open                | A bordered panel with `emptyTitle` and `emptyOpen`, and a Copy link button for the public address                       |
| Empty, closed              | `emptyTitle` and `panelClosed`                                                                                          |
| Load failed                | An error banner with `loadFailed` and Try again                                                                         |
| Full, 50                   | “50 / 50” and `panelFull`                                                                                               |
| Resolving                  | Every Mark done and Reopen blocked, focus kept; a failure restores them and shows `actionFailed` in the card            |
| Changed since read (`412`) | The list reloads and `reviewChanged` shows in the card, badge Edited                                                    |
| Gone (`404`)               | The card leaves the list; `reviewGone` shows in its place, on a mist strip, and takes focus                             |
| Unblocked                  | The row leaves; `unblocked(name)` shows under the disclosure, which takes focus, or the line does when no block is left |
| Unblock failed             | `actionFailed` in that row                                                                                              |
| Session lost               | The editor's sign-in dialog                                                                                             |

Delete and Block open confirm dialogs with the destructive outline action and
focus on Cancel. Block's text names its reach. Report opens a dialog with
`reportBody`, the address and the review ID as selectable text, each with its
copy button, and Open email, a `mailto:` link; it sends nothing itself. The
address is on screen because a browser without a mail program does nothing with
the link.

On success focus moves to the next card's heading, else the previous one, else
the panel heading, and a polite status reads the result.

### Resume list

A card with unseen feedback shows `cardNew(n)` on its own line under the updated
time, 14 px weight 600, underlined on hover and focus, above the sheet link's
overlay. It links to `/app/resumes/{id}?panel=feedback`, which opens the editor
on the panel; the editor removes the query after reading it. The list shows
nothing when the count is 0 or its read fails.

## Publish switch

`PublishFeedbackSwitch.vue` sits after Require sign-in to view and before the
showcase switch, a `SwitchField` with `data-action="publish-feedback"` and the
help text 14 px below its label column.

| Condition                              | Switch                                                            |
| -------------------------------------- | ----------------------------------------------------------------- |
| Public resume off in the dialog        | Disabled, keeps its value, help `needsPublic`                     |
| Require sign-in to view on             | Disabled, reads off, keeps the stored value, help `needsOpenView` |
| Stored value null, resume not live yet | On, help `help`                                                   |
| Stored value null, resume already live | Off, help `help`                                                  |
| Otherwise                              | The stored value                                                  |

The request carries `feedbackEnabled` only when the switch is enabled. Turning
it off while feedback exists shows `offKeeps` under the help.

## Keyboard, screen readers and motion

- Tab order on the review page follows the reading order: header, resume, form
  on wide screens; the bottom tab bar comes last on narrow ones and uses
  `role="tablist"`, named `tabsLabel`, with arrow keys. Each region is the
  `tabpanel` its tab names.
- Adding a comment focuses its Part select. Removing one focuses the next
  comment's select, else Add comment, and a polite status reads
  `commentRemoved`, again for each removal. Undo focuses the restored text.
- Each comment is a `fieldset` whose legend is “Nhận xét {n}” or “Comment {n}”.
  Errors join their field through `aria-describedby`; banners are
  `role="alert"`, results `role="status"`.
- The unseen dot is decoration; the count is in the tool's name. Badges are
  text. No state depends on color.
- Buttons that repeat name their subject after their own words, as in “Đánh dấu
  đã xử lý: Kinh nghiệm” or “Delete all feedback: aboutme.vn/an”.
- Every target is at least 40 px, 44 px on a coarse pointer.
- Text reaches 200 percent zoom and 320 px without a horizontal scroll outside
  the resume's own sheet.
- No motion is added. Skeleton pulse and color transitions stop under
  `prefers-reduced-motion`.
- A locale toggle rerenders copy in place and keeps the draft, open rows and
  dialogs.

## Copy

[Shared review copy](shared-review-copy.md) holds every string in both
languages.

## Files

| Path under `apps/web/app/`                                                                                                                                                   | Holds                                                                                                                                                                                                                                                                                                                                                  |
| ---------------------------------------------------------------------------------------------------------------------------------------------------------------------------- | ------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------ |
| `pages/app/review/[slug].vue`, `pages/app/reviews.vue`                                                                                                                       | The two pages; client-only reads                                                                                                                                                                                                                                                                                                                       |
| `components/shared-review/ReviewForm.vue`, `ReviewCommentField.vue`, `ReviewCommentRemoved.vue`, `ReviewSendResult.vue`, `cleanField.ts`                                     | The form and one comment                                                                                                                                                                                                                                                                                                                               |
| `components/shared-review/ReviewResume.vue`                                                                                                                                  | The read-only resume through `EditorPreview`                                                                                                                                                                                                                                                                                                           |
| `components/shared-review/WrittenReviewRow.vue`, `ReviewText.vue`                                                                                                            | A row of the list; the one component that shows review text, text only                                                                                                                                                                                                                                                                                 |
| `components/editor/feedback/FeedbackPanel.vue`, `FeedbackCard.vue`, `FeedbackRemoved.vue`, `FeedbackBlocked.vue`, `FeedbackReportDialog.vue`, `FeedbackTool.vue`             | The owner's panel                                                                                                                                                                                                                                                                                                                                      |
| `components/editor/PublishFeedbackSwitch.vue`, `editor/publishFeedbackSwitch.ts`                                                                                             | The switch and its state table                                                                                                                                                                                                                                                                                                                         |
| `shared-review/anchors.ts`, `shared-review/draft.ts`                                                                                                                         | Part options and labels; the form draft                                                                                                                                                                                                                                                                                                                |
| `shared-review/textRules.ts`                                                                                                                                                 | The same text rules as the server, for early messages                                                                                                                                                                                                                                                                                                  |
| `composables/sharedReviewApi.ts`, `useSharedReview.ts`, `useWrittenReviews.ts`, `useReviewCounts.ts`, `useReceivedReviews.ts`, `useFeedbackSession.ts`, `useFeedbackLink.ts` | Requests and state                                                                                                                                                                                                                                                                                                                                     |
| `i18n/shared-review.ts`                                                                                                                                                      | Copy                                                                                                                                                                                                                                                                                                                                                   |
| Changed                                                                                                                                                                      | `components/public/PublicToolbar.vue`, `PublicResumeApp.vue`, `components/editor/EditorShell.vue`, `PublishDialog.vue`, `components/editor/list/ResumeList.vue`, `components/app/AccountMenu.vue`, `utils/returnPath.ts`, `i18n/locale.ts`, `i18n/publish.ts`, `composables/useEditorHistory.ts`, `composables/useEditorOutline.ts`, `i18n/legal-*.ts` |

## Tests

| Rule                                                                       | Test                                                                                                                                                               |
| -------------------------------------------------------------------------- | ------------------------------------------------------------------------------------------------------------------------------------------------------------------ |
| Every state in both tables shows its copy                                  | `test/shared-review/{form,written,received}.test.ts`, in both languages                                                                                            |
| A draft survives every failed save, and the result takes focus beside Send | `writing.test.ts`: 401, 404, 409, 412, 422, 429, 500 and a network failure                                                                                         |
| Pasted text is cleaned, removal can be undone, Enter sends nothing         | `test/shared-review/writing.test.ts`                                                                                                                               |
| The panel keeps its place, badges and card                                 | `test/shared-review/received.test.ts`                                                                                                                              |
| The switch follows its table                                               | `test/editor/publish-feedback-switch.test.ts`                                                                                                                      |
| Labels follow edits, hides and deletions                                   | `test/shared-review/anchors.test.ts`                                                                                                                               |
| Sign-in returns to the review page                                         | `test/return-path.test.ts`                                                                                                                                         |
| Layout holds                                                               | Display assertions at 320, 360, 390, 768 and 1440 px, light and dark: no overflow, target sizes, bar rows, eight rail tools, a 1,000-character word, stacked marks |
