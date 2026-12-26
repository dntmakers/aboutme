# Shared review UI

Status: Accepted (2026-12-25). [Shared review](../shared-review.md) owns the
behavior and the [contract](../shared-review-contract.md) owns the API. This
document owns the public page link, the review page, the reviewer's list, the
owner's Feedback panel, the publish switch, and their copy.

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
there, and returns to the review page.

## Review page

`/app/review/{slug}` uses the app shell in the interface language. The page
reads the public resume and the caller's review in the browser, in parallel. The
resume renders as the editor preview does: paged sheets on `--editor-canvas`,
the resume's own language, zoom pill and page count, and no edit or PDF control.
Its links open in a new tab with `rel="noopener noreferrer"`.

| Width        | Layout                                                                                                                                                                                       |
| ------------ | -------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- |
| From 72 rem  | Two columns: the resume `minmax(0, 1fr)` and the form 26 rem, 32 px gap. The form is sticky 24 px under the header and scrolls inside itself when it is taller than the window               |
| Below 72 rem | One region at a time, with a fixed bottom tab bar in the style of the editor's: “CV” or “Resume”, and “Góp ý” or “Feedback”. Feedback shows first; the page keeps each region's scroll place |

The header row holds the h1 `title(name)`, 32/1.3 at weight 800, wrapping, with
`lead` under it in `--muted-foreground`, and a text link to the public page. The
name is the public full name.

### Form

The form is a `--card` card with a `--border` edge, `--radius-card` and 24 px
padding, 16 px below 42 rem, with 24 px between blocks.

1. **Your name.** A text field, required, starting with the stored name or else
   the account name. Hint `nameHint`.
2. **Overall.** A textarea of 4 rows. Hint `overallHint`.
3. **Comments.** An h2 `commentsTitle` at 20 px with the count “3 / 20” in muted
   14 px. Each comment is a block with a 1 px `--border`, `--radius` corners and
   16 px padding, 12 px apart: a Part select, a textarea of 3 rows, and at the
   top right a 36 px `ghost` icon button, `Trash2`, named `removeComment(n)`.
   Under the list, Add comment is an outline pill with `Plus`; at 20 it is
   disabled and `commentsFull` shows.
4. **Actions.** Send or Save changes, a main pill, 48 px and full width below 42
   rem. When a review exists, Delete is a destructive outline pill beside it.
   `privacyNote` sits above the buttons in 14 px muted text.

Part options follow the resume's order: each visible section by its shown name,
then its entries as `{section}: {entry}`. The entry part is the entry's first
non-empty title field, or “Mục {n}” or “Entry {n}”, and the whole label is cut
at 60 characters with an ellipsis. A new comment starts with no part chosen. A
part that left the resume stays selected with its `partGone` label.

A counter shows under a text field from 100 characters before its limit. A
resolved comment carries the badge `resolved` beside its number, and
`resolvedHint` shows while its text differs from the saved one.

Nothing autosaves, and the draft lives only in the page's memory, never in
browser storage. Leaving with unsaved text asks through the existing
unsaved-navigation guard.

### States

| State                                            | What shows                                                                                                                 |
| ------------------------------------------------ | -------------------------------------------------------------------------------------------------------------------------- |
| Loading                                          | The resume's sheet skeleton and three 40 px field skeletons; `LoadingState` text for screen readers                        |
| New                                              | The empty form                                                                                                             |
| Existing                                         | The stored review in the form; `savedAt` and `expiresAt` above the buttons                                                 |
| Unavailable (`404`, or `400` for a bad address)  | One bordered panel with `unavailableTitle`, `unavailableBody` and a link to Feedback you sent. The same for every reason   |
| Own resume                                       | A panel with `ownTitle`, `ownBody` and a main link to the resume's editor list                                             |
| Load failed                                      | An error `StatusBanner` with `loadFailed` and Try again                                                                    |
| Saving                                           | Send reads `sending`; fields and buttons disabled; `aria-busy` on the form                                                 |
| Saved                                            | A success `StatusBanner` at the top of the form takes focus with `sent` or `updated`; the form shows the stored review     |
| Field errors (`422`)                             | Each message under its field; an error banner `fixErrors` takes focus and links to each field                              |
| Changed elsewhere (`412`)                        | `changed` with Load the saved version, which replaces the draft after a confirm dialog, and Keep mine, which saves over it |
| Closed while writing (`404` on save)             | `closedWhileWriting`; the draft stays readable and selectable; Send is hidden                                              |
| Account or daily limit (`409`)                   | `accountFull` with a link to Feedback you sent, or `dailyLimit`                                                            |
| Rate limited, network failure, any other failure | `busy`, `network` or `failed`; the draft stays; Send works again, after `Retry-After` when given                           |
| Session ended                                    | `sessionEnded` with a sign-in link that opens a new tab; the draft stays, and Send tries again                             |
| Resume updated while open                        | Nothing moves. The resume and the Part options refresh on the next load or save                                            |

Delete opens a confirm dialog with `deleteTitle` and `deleteOwnBody`, focus on
Cancel. On success the form returns to New and a polite status reads `deleted`.

## Feedback you sent

`/app/reviews`, reached from “Góp ý” or “Feedback” (lucide `MessageSquareText`)
in the [menu](shell-and-editor.md#menu-button), and from the panels above. It
uses the shell's column, a page header with `writtenLead`, and rows in one
`--card` card separated by `--hairline`, newest save first, as in
[Projects](projects.md#project-list).

A row shows the resume address `aboutme.vn/{slug}` at weight 700, truncated, as
text when closed and as a link to the review page when open; then `rowDetail` in
muted 14 px; then the badge `closed` when it is not open. A row is a disclosure:
opening it reads the review and shows its comments as text with their part
labels and resolved badges. Its Delete button uses the dialog above. Below 42
rem the row stacks and the button goes last. The empty state is
`writtenEmptyTitle` and `writtenEmptyBody`. Loading shows three 64 px skeleton
rows; a failed load shows `loadFailed` with Try again.

Without the resume at hand, a part label here is the section type's name, as in
the editor's Add section list, with “(một mục)” or “(one entry)” for an entry.

## Owner's Feedback panel

The editor rail gains Feedback, lucide `MessageSquare`, with
`data-action="open-feedback"`, after Photo and before the rail's spacer. It
opens its panel in the inspector and is pressed while open. An 8 px dot in
`--foreground` with a 2 px `--background` ring sits at the button's top right
while anything is unseen, `--background` on the pressed ink pill. The button's
name then reads `toolUnseen(n)`.

The horizontal rail holds up to eight tools and its spacer, and fits them in 320
px without scrolling ([shell and editor](shell-and-editor.md#tool-rail)).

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
- each comment has its part label as a text button at weight 600, which opens
  that section or entry in the inspector; the text at 15/1.5 with line breaks
  kept, `overflow-wrap: anywhere` and vertical overflow clipped to its box; and
  a 36 px outline pill Mark done, or `ghost` Reopen beside the badge `resolved`;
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

The panel reads the list when it opens and after each action, marks exactly what
it displayed as seen after the list has rendered for one second, and keeps the
badges until the panel closes.

| Panel state                | What shows                                                                                        |
| -------------------------- | ------------------------------------------------------------------------------------------------- |
| Loading                    | Heading, lead and three 96 px skeleton cards                                                      |
| Empty, open                | A bordered panel with `emptyTitle` and `emptyOpen`, and a Copy link button for the public address |
| Empty, closed              | `emptyTitle` and `panelClosed`                                                                    |
| Load failed                | An error banner with `loadFailed` and Try again                                                   |
| Full, 50                   | “50 / 50” and `panelFull`                                                                         |
| Resolving                  | That button disabled; a failure restores it and shows `actionFailed` in the card                  |
| Changed since read (`412`) | The list reloads and `reviewChanged` shows in the card, badge Edited                              |
| Gone (`404`)               | The card leaves the list; a polite status reads `reviewGone`                                      |
| Session lost               | The editor's sign-in dialog                                                                       |

Delete and Block open confirm dialogs with the destructive outline action and
focus on Cancel. Block's text names its reach. Report opens a dialog with
`reportBody`, the review ID as selectable text, Copy ID, and Open email, a
`mailto:` link; it sends nothing itself.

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
  `role="tablist"` with arrow keys.
- Adding a comment focuses its Part select. Removing one focuses the next
  comment's select, else Add comment, and a polite status reads
  `commentRemoved`.
- Each comment is a `fieldset` whose legend is “Góp ý {n}” or “Comment {n}”.
  Errors join their field through `aria-describedby`; banners are
  `role="alert"`, results `role="status"`.
- The unseen dot is decoration; the count is in the tool's name. Badges are
  text. No state depends on color.
- Every target is at least 40 px, 44 px on a coarse pointer.
- Text reaches 200 percent zoom and 320 px without a horizontal scroll outside
  the resume's own sheet.
- No motion is added. Skeleton pulse and color transitions stop under
  `prefers-reduced-motion`.
- A locale toggle rerenders copy in place and keeps the draft, open rows and
  dialogs.

## Copy

New keys go in `i18n/shared-review.ts`, with the publish keys in a `reviews`
group of `i18n/publish.ts`. Cancel, Close and Try again reuse the shell's. `{…}`
values render as text.

### Review page and list

| Key                     | Vietnamese                                                                                           | English                                                                                             |
| ----------------------- | ---------------------------------------------------------------------------------------------------- | --------------------------------------------------------------------------------------------------- |
| `publicLink`            | Góp ý                                                                                                | Feedback                                                                                            |
| `title(name)`           | Góp ý cho CV của {name}                                                                              | Feedback on {name}'s resume                                                                         |
| `lead`                  | Chỉ bạn và chủ CV đọc được góp ý này.                                                                | Only you and the resume's owner can read this feedback.                                             |
| `viewPublic`            | Xem CV công khai                                                                                     | View the public resume                                                                              |
| `name`                  | Tên của bạn                                                                                          | Your name                                                                                           |
| `nameHint`              | Chủ CV sẽ thấy tên này. Họ không thấy email của bạn.                                                 | The owner sees this name. They don't see your email.                                                |
| `overall`               | Nhận xét chung                                                                                       | Overall note                                                                                        |
| `overallHint`           | Không bắt buộc. Điều gì đang tốt, điều gì nên sửa trước?                                             | Optional. What works well, and what should change first?                                            |
| `commentsTitle`         | Góp ý từng phần                                                                                      | Comments by part                                                                                    |
| `part`, `partChoose`    | Phần của CV · Chọn một phần                                                                          | Part of the resume · Choose a part                                                                  |
| `comment`               | Góp ý                                                                                                | Comment                                                                                             |
| `addComment`            | Thêm góp ý                                                                                           | Add comment                                                                                         |
| `removeComment(n)`      | Bỏ góp ý {n}                                                                                         | Remove comment {n}                                                                                  |
| `commentRemoved`        | Đã bỏ một góp ý.                                                                                     | Comment removed.                                                                                    |
| `commentsFull`          | Mỗi lần góp ý có tối đa 20 mục.                                                                      | You can add up to 20 comments.                                                                      |
| `partGone(type)`        | {type} (không còn hiển thị trên CV)                                                                  | {type} (no longer shown on the resume)                                                              |
| `resolved`              | Đã xử lý                                                                                             | Done                                                                                                |
| `resolvedHint`          | Nếu bạn lưu thay đổi này, góp ý sẽ trở lại trạng thái chưa xử lý.                                    | Saving this change reopens the comment.                                                             |
| `privacyNote`           | Viết văn bản thường, không kèm đường dẫn. Góp ý được giữ tối đa 180 ngày kể từ lần lưu cuối.         | Plain text only, no links. Feedback is kept for up to 180 days after you last save it.              |
| `send`, `sending`       | Gửi góp ý · Đang gửi…                                                                                | Send feedback · Sending…                                                                            |
| `save`                  | Lưu thay đổi                                                                                         | Save changes                                                                                        |
| `sent`, `updated`       | Đã gửi góp ý. Bạn có thể sửa hoặc xóa bất cứ lúc nào. · Đã lưu thay đổi.                             | Feedback sent. You can edit or delete it at any time. · Changes saved.                              |
| `savedAt(time)`         | Đã lưu {time}                                                                                        | Saved {time}                                                                                        |
| `expiresAt(date)`       | Tự xóa ngày {date}                                                                                   | Deletes itself on {date}                                                                            |
| `unavailableTitle`      | CV này không nhận góp ý                                                                              | This resume isn't taking feedback                                                                   |
| `unavailableBody`       | CV có thể đã ngừng công khai, đã đổi địa chỉ, hoặc chủ CV không nhận thêm góp ý.                     | It may no longer be public, its address may have changed, or its owner isn't taking more feedback.  |
| `ownTitle`, `ownBody`   | Đây là CV của bạn · Người khác dùng trang này để góp ý cho bạn. Bạn đọc góp ý trong trình chỉnh sửa. | This is your resume · Other people use this page to send you feedback. You read it in the editor.   |
| `loadFailed`            | Không tải được góp ý.                                                                                | Couldn't load feedback.                                                                             |
| `fixErrors`             | Hãy sửa các mục được đánh dấu rồi gửi lại.                                                           | Fix the marked fields and send again.                                                               |
| `required`              | Hãy viết nội dung cho mục này.                                                                       | Write something here.                                                                               |
| `emptyReview`           | Hãy viết ít nhất một nhận xét.                                                                       | Write at least one note or comment.                                                                 |
| `choosePart`            | Hãy chọn phần CV mà góp ý này nói đến.                                                               | Choose the part this comment is about.                                                              |
| `partMissing`           | Phần này không còn trên CV. Hãy chọn phần khác.                                                      | This part is no longer on the resume. Choose another one.                                           |
| `tooLong(max)`          | Tối đa {max} ký tự.                                                                                  | At most {max} characters.                                                                           |
| `tooLarge`              | Góp ý quá dài. Hãy rút gọn một vài mục.                                                              | This feedback is too long. Shorten some comments.                                                   |
| `noLinks`               | Góp ý không được chứa đường dẫn. Hãy bỏ phần có “://” hoặc “www.”.                                   | Feedback can't hold links. Remove the part with “://” or “www.”.                                    |
| `badCharacters`         | Có ký tự không dùng được. Hãy gõ lại phần này.                                                       | Some characters can't be used. Retype this part.                                                    |
| `changed`               | Góp ý này vừa được lưu ở nơi khác.                                                                   | This feedback was just saved somewhere else.                                                        |
| `loadSaved`, `keepMine` | Tải bản đã lưu · Giữ bản này                                                                         | Load the saved version · Keep mine                                                                  |
| `loadSavedConfirm`      | Nội dung bạn đang viết ở đây sẽ mất.                                                                 | What you wrote here will be lost.                                                                   |
| `closedWhileWriting`    | CV này vừa ngừng nhận góp ý, nên góp ý chưa được gửi. Bạn vẫn có thể sao chép nội dung bên dưới.     | This resume just stopped taking feedback, so yours wasn't sent. You can still copy the text below.  |
| `accountFull`           | Bạn đang có 50 góp ý, mức tối đa. Hãy xóa bớt góp ý cũ.                                              | You have 50 pieces of feedback, the most allowed. Delete an old one first.                          |
| `dailyLimit`            | Bạn đã góp ý cho 10 CV trong 24 giờ qua. Hãy quay lại sau.                                           | You've sent feedback on 10 resumes in the last 24 hours. Try again later.                           |
| `busy`                  | Bạn thao tác quá nhanh. Hãy thử lại sau ít phút.                                                     | Too many tries. Try again in a few minutes.                                                         |
| `network`               | Chưa xác nhận được việc gửi vì lỗi kết nối. Hãy thử lại; góp ý sẽ không bị gửi hai lần.              | We couldn't confirm it was sent because of a connection problem. Try again; it won't be sent twice. |
| `failed`                | Chưa gửi được góp ý. Hãy thử lại.                                                                    | Couldn't send your feedback. Try again.                                                             |
| `sessionEnded`          | Phiên của bạn đã kết thúc. Đăng nhập trong thẻ mới, rồi quay lại đây và gửi.                         | Your session ended. Sign in in a new tab, then come back and send.                                  |
| `delete`, `deleteTitle` | Xóa góp ý · Xóa góp ý này?                                                                           | Delete feedback · Delete this feedback?                                                             |
| `deleteOwnBody`         | Góp ý sẽ biến mất với cả bạn và chủ CV, và không thể khôi phục.                                      | It disappears for both you and the resume's owner, and can't be restored.                           |
| `deleted`               | Đã xóa góp ý.                                                                                        | Feedback deleted.                                                                                   |
| `written`               | Góp ý đã gửi                                                                                         | Feedback you sent                                                                                   |
| `writtenLead`           | Góp ý bạn đã viết cho CV của người khác.                                                             | Feedback you wrote on other people's resumes.                                                       |
| `rowDetail(n, d, time)` | {n} mục, {d} đã xử lý · lưu {time}                                                                   | {n} comments, {d} done · saved {time}                                                               |
| `closed`                | Ngừng nhận góp ý                                                                                     | Closed                                                                                              |
| `writtenEmptyTitle`     | Bạn chưa gửi góp ý nào                                                                               | You haven't sent any feedback                                                                       |
| `writtenEmptyBody`      | Khi xem một CV công khai có nút Góp ý, bạn có thể viết cho chủ CV ở đó.                              | When a public resume has a Feedback button, you can write to its owner there.                       |

### Owner's panel and publish switch

| Key                             | Vietnamese                                                                                                                                                                                                                                                                | English                                                                                                                                                                                                                                                        |
| ------------------------------- | ------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- | -------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- |
| `tool`, `toolUnseen(n)`         | Góp ý · Góp ý, {n} mới                                                                                                                                                                                                                                                    | Feedback · Feedback, {n} new                                                                                                                                                                                                                                   |
| `panelLead`                     | Chỉ bạn và người viết đọc được. Tên do người viết tự nhập, chưa được xác minh.                                                                                                                                                                                            | Only you and the writer can read this. Writers type their own names; we don't verify them.                                                                                                                                                                     |
| `panelClosed`                   | CV này đang không nhận góp ý mới.                                                                                                                                                                                                                                         | This resume isn't taking new feedback.                                                                                                                                                                                                                         |
| `openPublish`                   | Mở phần xuất bản                                                                                                                                                                                                                                                          | Open publish settings                                                                                                                                                                                                                                          |
| `panelFull`                     | Đã đủ 50 góp ý. Hãy xóa bớt để nhận thêm.                                                                                                                                                                                                                                 | You have 50 pieces of feedback. Delete some to receive more.                                                                                                                                                                                                   |
| `badgeNew`, `badgeEdited`       | Mới · Đã sửa                                                                                                                                                                                                                                                              | New · Edited                                                                                                                                                                                                                                                   |
| `overallLabel`                  | Nhận xét chung                                                                                                                                                                                                                                                            | Overall note                                                                                                                                                                                                                                                   |
| `openPart(part)`                | Mở {part}                                                                                                                                                                                                                                                                 | Open {part}                                                                                                                                                                                                                                                    |
| `markDone`, `reopen`            | Đánh dấu đã xử lý · Mở lại                                                                                                                                                                                                                                                | Mark as done · Reopen                                                                                                                                                                                                                                          |
| `menuLabel(name)`               | Thao tác với góp ý của {name}                                                                                                                                                                                                                                             | Actions for feedback from {name}                                                                                                                                                                                                                               |
| `report`                        | Báo cáo                                                                                                                                                                                                                                                                   | Report                                                                                                                                                                                                                                                         |
| `reportTitle`                   | Báo cáo góp ý này?                                                                                                                                                                                                                                                        | Report this feedback?                                                                                                                                                                                                                                          |
| `reportBody`                    | Hãy gửi email cho chúng tôi, cho biết có vấn đề gì và kèm ảnh chụp màn hình góp ý, vì người viết có thể sửa hoặc xóa góp ý. Đừng xóa góp ý trước khi chúng tôi trả lời, vì chúng tôi cần kiểm tra bản gốc. Với góp ý khiếm nhã hoặc spam, bạn có thể tự xóa và chặn ngay. | Email us, say what is wrong and attach a screenshot of the feedback, because the writer can edit or delete it. Keep the feedback until we answer, because we check the original. For rude or spam feedback, you can delete it and block the writer right away. |
| `reportId`, `copyId`            | Mã góp ý · Sao chép mã                                                                                                                                                                                                                                                    | Feedback ID · Copy ID                                                                                                                                                                                                                                          |
| `openEmail`                     | Mở email                                                                                                                                                                                                                                                                  | Open email                                                                                                                                                                                                                                                     |
| `deleteReceivedBody`            | Góp ý sẽ biến mất với cả bạn và người viết, và không thể khôi phục. Họ vẫn có thể góp ý lại.                                                                                                                                                                              | It disappears for both you and the writer, and can't be restored. They can still write again.                                                                                                                                                                  |
| `block`                         | Chặn người này                                                                                                                                                                                                                                                            | Block this person                                                                                                                                                                                                                                              |
| `blockTitle(name)`              | Chặn {name}?                                                                                                                                                                                                                                                              | Block {name}?                                                                                                                                                                                                                                                  |
| `blockBody`                     | Mọi góp ý của người này trên tất cả CV của bạn sẽ bị xóa, và tài khoản này không thể góp ý cho bạn nữa. Họ không nhận được thông báo, nhưng có thể tự nhận ra.                                                                                                            | All feedback from this person on all your resumes is deleted, and this account can't send you feedback again. We don't tell them, but they may notice.                                                                                                         |
| `blocked(name)`                 | Đã chặn {name}.                                                                                                                                                                                                                                                           | {name} is blocked.                                                                                                                                                                                                                                             |
| `blockedTitle(n)`               | Người đã chặn ({n})                                                                                                                                                                                                                                                       | Blocked people ({n})                                                                                                                                                                                                                                           |
| `unblock`                       | Bỏ chặn                                                                                                                                                                                                                                                                   | Unblock                                                                                                                                                                                                                                                        |
| `blockLimit`                    | Bạn đã chặn 200 người, mức tối đa. Hãy bỏ chặn bớt, hoặc tắt nhận góp ý.                                                                                                                                                                                                  | You've blocked 200 people, the most allowed. Unblock someone, or turn feedback off.                                                                                                                                                                            |
| `actionFailed`                  | Chưa thực hiện được. Hãy thử lại.                                                                                                                                                                                                                                         | That didn't work. Try again.                                                                                                                                                                                                                                   |
| `reviewChanged`                 | Người viết vừa sửa góp ý này. Đây là bản mới nhất.                                                                                                                                                                                                                        | The writer just edited this feedback. This is the latest version.                                                                                                                                                                                              |
| `reviewGone`                    | Góp ý này không còn nữa.                                                                                                                                                                                                                                                  | This feedback is gone.                                                                                                                                                                                                                                         |
| `retention`                     | Góp ý được giữ tối đa 180 ngày kể từ lần lưu cuối của người viết.                                                                                                                                                                                                         | Feedback is kept for up to 180 days after the writer last saved it.                                                                                                                                                                                            |
| `removedTitle(n)`               | Góp ý vừa bị xóa ({n})                                                                                                                                                                                                                                                    | Recently deleted feedback ({n})                                                                                                                                                                                                                                |
| `removedLead`                   | Nội dung không còn nữa. Bạn vẫn có thể chặn người viết trong 7 ngày sau khi góp ý bị xóa.                                                                                                                                                                                 | The text is gone. You can still block the writer for 7 days after the feedback was deleted.                                                                                                                                                                    |
| `removedByWriter(time)`         | Người viết đã xóa · {time}                                                                                                                                                                                                                                                | Deleted by the writer · {time}                                                                                                                                                                                                                                 |
| `removedByOwner(time)`          | Bạn đã xóa · {time}                                                                                                                                                                                                                                                       | Deleted by you · {time}                                                                                                                                                                                                                                        |
| `emptyTitle`                    | Chưa có góp ý nào                                                                                                                                                                                                                                                         | No feedback yet                                                                                                                                                                                                                                                |
| `emptyOpen`                     | Trang CV công khai có nút Góp ý. Gửi đường dẫn cho người bạn muốn hỏi ý kiến.                                                                                                                                                                                             | Your public page has a Feedback button. Send the link to people whose opinion you want.                                                                                                                                                                        |
| `copyLink`                      | Sao chép đường dẫn                                                                                                                                                                                                                                                        | Copy link                                                                                                                                                                                                                                                      |
| `cardNew(n)`                    | {n} góp ý mới                                                                                                                                                                                                                                                             | {n} new feedback                                                                                                                                                                                                                                               |
| `publish.reviews.label`         | Nhận góp ý                                                                                                                                                                                                                                                                | Accept feedback                                                                                                                                                                                                                                                |
| `publish.reviews.help`          | Người đã đăng nhập có thể gửi góp ý cho CV này. Chỉ bạn và người viết đọc được.                                                                                                                                                                                           | Signed-in people can send feedback on this resume. Only you and the writer can read it.                                                                                                                                                                        |
| `publish.reviews.needsPublic`   | Bật CV công khai để nhận góp ý.                                                                                                                                                                                                                                           | Turn on Public resume to accept feedback.                                                                                                                                                                                                                      |
| `publish.reviews.needsOpenView` | Không dùng được khi bật Yêu cầu đăng nhập để xem.                                                                                                                                                                                                                         | Not available while Require sign-in to view is on.                                                                                                                                                                                                             |
| `publish.reviews.offKeeps`      | Góp ý đã nhận vẫn được giữ trong trình chỉnh sửa.                                                                                                                                                                                                                         | Feedback you already received stays in the editor.                                                                                                                                                                                                             |

The report email's subject is `Report feedback: {id}`, and its body is empty.

## Files

| Path under `apps/web/app/`                                                                                                                                       | Holds                                                                                                                                                                                                                                                                                                                                                  |
| ---------------------------------------------------------------------------------------------------------------------------------------------------------------- | ------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------ |
| `pages/app/review/[slug].vue`, `pages/app/reviews.vue`                                                                                                           | The two pages; client-only reads                                                                                                                                                                                                                                                                                                                       |
| `components/shared-review/ReviewForm.vue`, `ReviewCommentField.vue`                                                                                              | The form and one comment                                                                                                                                                                                                                                                                                                                               |
| `components/shared-review/ReviewResume.vue`                                                                                                                      | The read-only resume through `EditorPreview`                                                                                                                                                                                                                                                                                                           |
| `components/shared-review/WrittenReviewRow.vue`, `ReviewText.vue`                                                                                                | A row of the list; the one component that shows review text, text only                                                                                                                                                                                                                                                                                 |
| `components/editor/feedback/FeedbackPanel.vue`, `FeedbackCard.vue`, `FeedbackRemoved.vue`, `FeedbackBlocked.vue`, `FeedbackReportDialog.vue`, `FeedbackTool.vue` | The owner's panel                                                                                                                                                                                                                                                                                                                                      |
| `components/editor/PublishFeedbackSwitch.vue`, `editor/publishFeedbackSwitch.ts`                                                                                 | The switch and its state table                                                                                                                                                                                                                                                                                                                         |
| `shared-review/anchors.ts`, `shared-review/draft.ts`                                                                                                             | Part options and labels; the form draft                                                                                                                                                                                                                                                                                                                |
| `shared-review/textRules.ts`                                                                                                                                     | The same text rules as the server, for early messages                                                                                                                                                                                                                                                                                                  |
| `composables/sharedReviewApi.ts`, `useSharedReview.ts`, `useWrittenReviews.ts`, `useReviewCounts.ts`, `useReceivedReviews.ts`, `useFeedbackLink.ts`              | Requests and state                                                                                                                                                                                                                                                                                                                                     |
| `i18n/shared-review.ts`                                                                                                                                          | Copy                                                                                                                                                                                                                                                                                                                                                   |
| Changed                                                                                                                                                          | `components/public/PublicToolbar.vue`, `PublicResumeApp.vue`, `components/editor/EditorShell.vue`, `PublishDialog.vue`, `components/editor/list/ResumeList.vue`, `components/app/AccountMenu.vue`, `utils/returnPath.ts`, `i18n/locale.ts`, `i18n/publish.ts`, `composables/useEditorHistory.ts`, `composables/useEditorOutline.ts`, `i18n/legal-*.ts` |

## Tests

| Rule                                      | Test                                                                                                                                                               |
| ----------------------------------------- | ------------------------------------------------------------------------------------------------------------------------------------------------------------------ |
| Every state in both tables shows its copy | `test/shared-review/{form,written,received}.test.ts`, in both languages                                                                                            |
| A draft survives every failed save        | `form.test.ts`: 401, 404, 409, 412, 422, 429, 500 and a network failure                                                                                            |
| The switch follows its table              | `test/editor/publish-feedback-switch.test.ts`                                                                                                                      |
| Labels follow edits, hides and deletions  | `test/shared-review/anchors.test.ts`                                                                                                                               |
| Sign-in returns to the review page        | `test/return-path.test.ts`                                                                                                                                         |
| Layout holds                              | Display assertions at 320, 360, 390, 768 and 1440 px, light and dark: no overflow, target sizes, bar rows, eight rail tools, a 1,000-character word, stacked marks |
