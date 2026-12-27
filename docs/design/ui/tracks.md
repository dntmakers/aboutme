# Tracks workspace

The Tracks page, its dialogs and their copy. The [tracks design](../tracks.md)
owns the product rules, and the [tracks contract](../tracks-contract.md) owns
the API this screen calls. Part of the [visual design](../../../DESIGN.md);
every value is a token from [typography and tokens](typography-and-tokens.md).

The feature is “Nhật ký” in Vietnamese and “Tracks” in English.

## Navigation

- The [menu](shell-and-editor.md#menu-button) lists “Nhật ký” / “Tracks” after
  Projects at every width, in the header's Projects, Tracks order.
- The signed-in header gains the same link after Projects from 80 rem, with
  `aria-current="page"` on `/app/tracks`. Below 80 rem the menu item is the way
  in. The header must not overflow at 1280 px in either language.
- No signed-out page links to it except Knowledge articles; opening it signed
  out goes to sign in and returns.
- The links and the project editor's section show only when the server's
  [capabilities](../tracks-contract.md#capability) name tracks. Without them the
  page asks for no entries and reads as a failed load, whose Retry asks again.
- `/app/tracks` is a localized workspace route with the title “Nhật ký ·
  aboutme.vn” or “Tracks · aboutme.vn”.

## Page

`/app/tracks` uses the shell's column and gutters, as the project list does.

**Header.** `PageHeader` with the lead under it:

| Part        | Vietnamese                                          | English                                                  |
| ----------- | --------------------------------------------------- | -------------------------------------------------------- |
| h1          | Nhật ký                                             | Tracks                                                   |
| Lead        | Ghi lại việc bạn học và làm. Chỉ mình bạn xem được. | A record of what you learn and do. Only you can read it. |
| Count       | 128 / 1.000                                         | 128 / 1,000                                              |
| Main button | Thêm mục                                            | New entry                                                |

The count is the list `total` over the entry limit, formatted with
`Intl.NumberFormat` in the interface language, at 14/1.5 in
`--muted-foreground`. The button is a 40 px `default` pill with a `Plus`, 44 px
under `pointer: coarse`. At 1,000 entries it is disabled and a line under the
header reads “Đã đạt giới hạn 1.000 mục. Xóa bớt mục cũ để thêm mục mới.” or
“You have reached the limit of 1,000 entries. Delete old entries to add new
ones.”

**First screen on a phone.** Below 640 px the title, the count and the button
share one row from 360 px, with the count at 12/1.5; narrower, the count and the
button take the next row, one at each end; the lead sits under it at 14/1.5, the
page starts 24 px under the shell header, and its blocks are 16 px apart. At 390
by 844 px at least two entries show in full before any scrolling. From 640 px
the page starts 48 px down, the lead is 15/1.5 and the blocks are 24 px apart.

**Filters.** They show once the account has an entry and stay while a later load
fails; an account with no entry sees only the empty panel. State lives in the
address as `kind`, `technology`, `projectId` and `q`. A value the page cannot
use is dropped with a replacing navigation. The page offers no date filter;
months are headings.

- From 1024 px, one row 24 px under the header: the kind control on the left,
  then on the right a technology select, a project select and the search field,
  8 px apart. The selects are as wide as the chosen text, at most 176 px, and
  256 px from 1280 px, so “Tất cả công nghệ” is never cut.
- Below 1024 px, the 44 px search field takes the row with a 44 px Filters
  button (“Bộ lọc” / “Filters”) that opens the shared `FilterSheet` with the
  kind, technology and project controls, its selects at full width; chosen
  filters show under the row as removable chips from `ActiveFilters`. The
  button, badge, sheet and chips follow
  [showcase filters](showcase-filters.md#filters-below-1024-px). Clear all in
  the chips moves focus to the Filters button.

| Control    | Form                                                                             | Vietnamese                  | English                  |
| ---------- | -------------------------------------------------------------------------------- | --------------------------- | ------------------------ |
| Kind       | Single-choice `ToggleGroup` of `--input` outlines; the chosen one is an ink pill | Tất cả, then the five kinds | All, then the five kinds |
| Technology | `native-select` of the list response's `technologies`                            | Tất cả công nghệ            | All technologies         |
| Project    | `native-select` of the library's projects by default-language name               | Tất cả dự án                | All projects             |
| Search     | Input 16 rem wide from 1024 px, with a lucide `Search` at 16 px                  | Tìm trong nhật ký           | Search your tracks       |

Search commits on Enter and 300 ms after typing stops, and waits while an input
method composes a word. Nothing replaces text the person is typing: the address
follows the field, never the reverse, until another page or Clear filters
changes it. Any other filter sends the typed text with it. Clear filters empties
the field, cancels a search that has not been sent and moves focus to the first
entry once it loads; Clear all in the chips and the sheet resets the other
filters and keeps the search text. Each select has a visible label above it in
the sheet and a visually hidden label in the row.

| Kind          | Vietnamese | English     |
| ------------- | ---------- | ----------- |
| `learning`    | Học        | Learning    |
| `work`        | Công việc  | Work        |
| `project`     | Dự án      | Project     |
| `achievement` | Thành tích | Achievement |
| `note`        | Ghi chú    | Note        |

**List.** Entries are grouped by month, newest first. Each month is a `section`
named by its `h2` at 20/1.4, weight 700: “Tháng 12, 2026” or “December 2026”.
Under it, one `--card` card with a 1 px `--border` edge and `--radius-card`
holds a `ul` of rows separated by `--hairline`. Months are 24 px apart, 32 px
from 640 px.

A row (`TrackEntryRow.vue`) has 16 px padding, 20 px from 640 px, and three
columns from 640 px: the date (56 px), the body, and the menu.

- **Date.** The day number at 20/1.4, weight 700, over the weekday at 12/1.5 in
  `--muted-foreground` (“T6” or “Fri”). Below 640 px it becomes one line above
  the title: “26/12 · T7” or “Dec 26 · Sat”. A screen reader hears the whole
  date once at every width, such as “Thứ Bảy, 26/12/2026” or “Saturday, Dec 26,
  2026”.
- **Kind.** A `--surface-mist` pill at 12/1.5, weight 600. Below 640 px it
  follows the date on the date line; from 640 px it starts the title line. The
  gap beside it is 8 px in both places.
- **Title.** A button that opens the entry dialog, 15/1.6, weight 700. It wraps
  and is never cut, because the title may be the only text that tells two
  entries apart. Below 640 px it has the full row width, 6 px under the date
  line.
- **Text.** 6 px under the title, the body at 15/1.5 in `--muted-foreground`,
  line breaks run together, clamped to two lines with the
  [clamp padding rule](typography-and-tokens.md#type); left out when empty.
- **Meta line**, 8 px under the text, wrapping with an 8 px gap: up to three
  technology chips and a “+n” chip; the project as a link chip with a lucide
  `FolderOpen` at 14 px to `/app/projects/{id}`; up to two links, each showing
  its label or else its host, opening in a new tab with
  `rel="noopener noreferrer nofollow"`, and a “+n” count for the rest; and, when
  `updatedBy` is `agent`, a lucide `Bot` at 14 px with “Trợ lý AI viết” or “By
  an AI assistant” at 12/1.5 in `--muted-foreground`.
- **Menu.** A 36 px `IconButton` (44 px under `pointer: coarse`) with a lucide
  `MoreHorizontal`, named “Tùy chọn cho “{title}”” or “Options for “{title}””.

| Menu item        | Vietnamese           | English                         |
| ---------------- | -------------------- | ------------------------------- |
| Edit             | Sửa                  | Edit                            |
| Start a project  | Tạo dự án từ mục này | Start a project from this entry |
| Add to a project | Thêm vào dự án       | Add to a project                |
| Delete           | Xóa                  | Delete                          |

Delete is `--destructive` text. At 30 projects, Start a project is disabled and
reads “Đã đủ 30 dự án” or “Project limit reached (30)”. With an empty library,
Add to a project is disabled and reads “Chưa có dự án nào” or “No projects yet”.

**More.** While `nextCursor` is set, a 40 px `outline` pill “Xem thêm” / “Show
more” sits centered 24 px under the list. It shows “Đang tải…” / “Loading…”
while it loads and keeps focus, so a failed load leaves the person on it. New
rows go to their months, and focus moves to the first new title, or to the last
title when nothing new came and the button is gone.

**A saved entry stays in the list.** An entry the person just created, edited or
linked shows in its date position even when it is older than the loaded range;
Show more then fills the entries before it. One that no longer matches the
chosen filters also stays until the filters change, and the status says “Đã lưu
mục. Mục này không khớp bộ lọc bạn đang chọn.” or “Entry saved. It does not
match the filters you chose.”

| State          | What the page shows                                                                                                                                                                      |
| -------------- | ---------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- |
| Loading        | Three skeleton rows in one card while no row is on the page, also for a new filter; the first time the count is a 6 rem skeleton                                                         |
| No entries     | One bordered panel: “Chưa có mục nào.” / “No entries yet.”, the empty lead below, the New entry button, and the link “Đọc cách ghi nhật ký” / “Read how to keep a record” to the article |
| No match       | “Không có mục nào khớp bộ lọc.” / “No entries match these filters.” with “Xóa bộ lọc” / “Clear filters”                                                                                  |
| Load failed    | An alert “Không tải được nhật ký.” / “Could not load your tracks.” with “Thử lại” / “Retry”; a failed Show more keeps the loaded rows                                                    |
| Saved, deleted | The list updates in place and a polite status says “Đã lưu mục.” / “Entry saved.” or “Đã xóa mục.” / “Entry deleted.”                                                                    |

Empty lead: “Mỗi ngày viết vài dòng về điều bạn học hoặc làm. Sau này bạn sẽ có
sẵn chất liệu để viết CV và dự án.” or “Write a few lines each day about what
you learned or did. Later you will have the material for your resume and
projects.”

## Entry dialog

`TrackEntryDialog.vue` is a `FormDialog`, 36 rem wide, titled “Thêm mục” / “New
entry” or “Sửa mục” / “Edit entry”. Saving is explicit. Fields, in order:

| Field        | Control                                                                                                                   | Vietnamese label and hint                                            | English label and hint                                      |
| ------------ | ------------------------------------------------------------------------------------------------------------------------- | -------------------------------------------------------------------- | ----------------------------------------------------------- |
| Date         | Native date input; today by default; no later than the device's tomorrow when the dialog opened                           | Ngày                                                                 | Date                                                        |
| Kind         | `ToggleGroup` of five pills with radio semantics; `learning` by default                                                   | Loại                                                                 | Kind                                                        |
| Title        | Input, 120 characters; a counter within 20 of the limit                                                                   | Tiêu đề. Ví dụ: Học xong phần index trong PostgreSQL                 | Title. Example: Finished the indexing chapter of PostgreSQL |
| Details      | Textarea, 4 rows growing to 16                                                                                            | Nội dung. Văn bản thuần. Xuống dòng được giữ nguyên.                 | Details. Plain text. Line breaks are kept.                  |
| Technologies | The project chip input, up to 10, with a `datalist` of the account's names                                                | Công nghệ                                                            | Technologies                                                |
| Links        | Up to five rows of an address input, a label input and a remove button; a ghost Add link button, then `linksFull` at five | Liên kết; Tên hiển thị; Thêm liên kết; Mỗi mục có tối đa 5 liên kết. | Links; Label; Add link; An entry holds at most 5 links.     |
| Project      | `native-select`: none, then the library's projects                                                                        | Dự án; Không gắn dự án                                               | Project; No project                                         |

Actions: “Lưu” / “Save” (`default`), “Hủy” / “Cancel” (`outline`), and in edit
mode “Xóa mục” / “Delete entry” (`destructive`), left-aligned from 640 px and
first in the row below that. Save is enabled when something changed, and every
field is locked while it runs.

- **Actions stay in view** under the
  [dialog rule](typography-and-tokens.md#controls). Here, in Start a project and
  in Add to a project they share one row and wrap when needed.
- **Another account signed in.** When the browser changes account while one of
  these dialogs is open, the
  [held work notice](shell-and-editor.md#another-account) shows inside it and
  the main action looks off, with the reason above it: “Không lưu được vì trình
  duyệt này đã đăng nhập tài khoản khác.” or “You cannot save here because this
  browser signed in to another account.” Pressing it checks the account again,
  so it saves once the first account is back, and otherwise shows the notice
  again.
- **When an error shows.** An error appears under its field after the person
  leaves the field or presses Save, never while they type, and goes as soon as
  the value is right. A missing value is named only by Save. Save on an invalid
  entry sends nothing, shows every error and focuses the first field that has
  one.
- **Typed technology.** Text in the technology input that is not a chip yet
  counts as an unsaved change. Leaving the field or Save turns it into a chip. A
  name over 40 characters, or one past the limit of 10, stays in the input with
  its message and holds the save. The project editor and Start a project follow
  the same rule.
- **Title.** The counter measures the title without the space around it and
  turns red past the limit. The errors are “Hãy nhập tiêu đề.” / “Enter a
  title.” and “Tối đa 120 ký tự.” / “Use at most 120 characters.”
- **Date.** A date outside the range shows “Chọn ngày từ 01/01/1970 đến {date}.”
  or “Choose a date from Jan 1, 1970 to {date}.”, with the real last date. An
  entry already dated later keeps its own date as the last one.
- Within 10 percent of the text limit the Details hint adds “Sắp đạt giới hạn độ
  dài.” or “Close to the length limit.”; over it the hint, and then the error,
  reads “Nội dung dài quá giới hạn.” or “The text is over the length limit.”
- **Links.** The address and its label each carry their own error, from the
  table below. A pasted `HTTPS://` is accepted, and nothing shortens a pasted
  address.
- A hidden control character in the title, details, a technology or a label
  shows “Có ký tự ẩn không dùng được, thường do dán từ nơi khác. Hãy xóa rồi gõ
  lại.” or “There is a hidden character here, often from pasted text. Delete it
  and type again.”
- An entry an assistant last wrote shows one muted line above the fields: “Trợ
  lý AI sửa mục này lần cuối, {time}.” or “An AI assistant last edited this
  entry, {time}.”, with a relative time.
- **Unsaved work.** This dialog, Start a project and Add to a project follow the
  [dialog rule](projects.md#unsaved-work-in-a-dialog). In Add to a project the
  choices count as unsaved work.

| Link error           | Vietnamese                                          | English                                                              |
| -------------------- | --------------------------------------------------- | -------------------------------------------------------------------- |
| Not `https://`       | Liên kết phải bắt đầu bằng https://                 | A link must start with https://                                      |
| Label, no address    | Hãy nhập địa chỉ cho liên kết này.                  | Enter an address for this link.                                      |
| Not a usable address | Địa chỉ này chưa đủ, hoặc có dấu cách hay ký tự lạ. | This address is not complete or has a space or an unusual character. |
| Address too long     | Địa chỉ này quá dài. Hãy dùng đường dẫn ngắn hơn.   | This address is too long. Use a shorter link.                        |
| Label too long       | Tối đa 80 ký tự.                                    | Use at most 80 characters.                                           |

| Outcome                     | What the dialog does                                                                                                                                     |
| --------------------------- | -------------------------------------------------------------------------------------------------------------------------------------------------------- |
| Saved                       | Closes; the row appears or moves to its place                                                                                                            |
| `revision_mismatch`         | Keeps the typed text; “Mục này đã thay đổi ở nơi khác.” / “This entry changed somewhere else.” with “Tải lại” / “Reload”, which loads the current entry  |
| `document_invalid`          | Marks the fields and focuses the error summary                                                                                                           |
| `track_entry_not_found`     | Closes and removes the row; “Mục này không còn tồn tại.” / “This entry no longer exists.”                                                                |
| `project_not_found`         | Clears the project; “Dự án đã bị xóa. Lưu lại để giữ mục không gắn dự án.” / “That project was deleted. Save again to keep the entry without a project.” |
| `track_limit`               | “Nhật ký đã đầy. Xóa hoặc rút gọn mục cũ để thêm mục mới.” / “Your tracks are full. Delete or shorten old entries to add new ones.”                      |
| Session ended               | Keeps the typed text; “Phiên đăng nhập đã kết thúc. Hãy đăng nhập lại.” / “Your session ended. Sign in again.” with Open sign-in in another tab          |
| Rate limited or unavailable | Keeps the typed text; “Chưa lưu được. Thử lại sau ít phút.” / “Could not save. Try again in a moment.”                                                   |

**Delete** opens a `ConfirmDialog`: “Xóa mục này?” / “Delete this entry?”, the
line ““{title}” sẽ bị xóa ngay và không khôi phục được.” / ““{title}” will be
deleted at once and cannot be restored.”, and “Xóa mục” / “Delete entry”
(`destructive`) with “Hủy” / “Cancel”. When the session ended while the entry
dialog holds an edit, the question stays and shows the session message with Open
sign-in in another tab.

## Start a project

`TrackToProjectDialog.vue`, 36 rem wide, titled “Tạo dự án từ mục này” / “Start
a project from this entry”, with the description “Bạn có thể sửa trước khi tạo.
Dự án mới chưa hiển thị trên CV nào.” or “Edit anything before you create it.
The new project is not shown on any resume yet.”

| Field           | Control                                              | Vietnamese                  | English                               |
| --------------- | ---------------------------------------------------- | --------------------------- | ------------------------------------- |
| Name            | Input, prefilled with the entry title                | Tên dự án                   | Project name                          |
| Technologies    | Chip input, prefilled                                | Công nghệ                   | Technologies                          |
| Description     | Checkbox, checked; hidden when the entry has no text | Dùng nội dung mục làm mô tả | Use the entry text as the description |
| Repository link | `native-select`: none, then the entry's links        | Liên kết mã nguồn; Không có | Repository link; None                 |
| Demo link       | `native-select`: none, then the entry's links        | Liên kết demo; Không có     | Demo link; None                       |

Actions: “Tạo dự án” / “Create project” and “Hủy” / “Cancel”. Create is enabled
once the name is not blank; a name over the limit shows its error after the
person leaves the field or presses Create.

| Outcome                     | What happens                                                                                                                                                                                                      |
| --------------------------- | ----------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- |
| Created and linked          | The project editor opens with the [next step](#project-editor)                                                                                                                                                    |
| Created, link failed        | The dialog closes; an alert on the page reads “Đã tạo dự án “{name}”, nhưng chưa gắn được mục này.” / “The project “{name}” was created, but this entry could not be linked to it.” with “Gắn lại” / “Link again” |
| `project_limit`             | “Đã đủ 30 dự án.” / “You have reached the limit of 30 projects.”                                                                                                                                                  |
| Validation error            | Marks the fields, as the project editor does                                                                                                                                                                      |
| Rate limited or unavailable | Keeps the fields; says to try again                                                                                                                                                                               |

## Add to a project

`TrackAddToProjectDialog.vue`, 36 rem wide, titled “Thêm vào dự án” / “Add to a
project”.

| Control              | Rule                                                                                                                                      | Vietnamese                            | English                                  |
| -------------------- | ----------------------------------------------------------------------------------------------------------------------------------------- | ------------------------------------- | ---------------------------------------- |
| Project              | Required `native-select` of the library; “Chọn một dự án” / “Choose a project” until one is chosen; a library of one project starts on it | Dự án                                 | Project                                  |
| Missing technologies | Checkbox naming them; hidden when none are missing                                                                                        | Thêm công nghệ còn thiếu: {list}      | Add missing technologies: {list}         |
| Append text          | Checkbox; hidden when the entry has no text                                                                                               | Thêm nội dung mục vào cuối phần mô tả | Append the entry text to the description |
| Description language | `native-select`, shown when the project has more than one language; its default language first                                            | Ngôn ngữ mô tả                        | Description language                     |

The other controls show once a project is chosen. A project without a name reads
“Dự án chưa có tên” or “Untitled project”. While the library loads the dialog
says so; when it did not load, it shows “Không tải được danh sách dự án.” or
“Could not load your projects.” with Retry. For the project the entry is already
linked to, the action stays disabled until a checkbox is on, with the line “Mục
này đã gắn với dự án này.” or “This entry is already linked to this project.”

Both checkboxes start unchecked, so the default action only links. A checkbox
whose result would pass a project limit is disabled with its reason: “Dự án đã
đủ 20 công nghệ.” / “The project already has 20 technologies.” or “Mô tả sẽ dài
quá giới hạn.” / “The description would pass its limit.”

With a checkbox on and the project on a resume, the action waits until the
resumes are read: a status reads “Đang kiểm tra dự án này có trên CV công khai
nào không…” or “Checking which public resumes show this project…”. When that
read failed, an alert reads “Chưa kiểm tra được dự án này có trên CV công khai
nào không. Hãy thử lại, hoặc bỏ chọn các ô ở trên để chỉ gắn mục.” or “Could not
check which public resumes show this project. Try again, or clear the boxes
above to only link the entry.” with Retry. When the session ended, only the
session message shows, with Open sign-in in another tab and Retry.

With a checkbox on and the project shown on at least one published resume, a
`StatusBanner` with an alert icon reads “Dự án này đang hiển thị trên {n} CV
công khai. Thay đổi sẽ hiện ngay trên trang dự án.” or “This project is shown on
{n} public resumes. The change appears on its project page at once.”

Actions: “Thêm vào dự án” / “Add to project” and “Hủy” / “Cancel”.

| Outcome                         | What happens                                                                                                                                                                  |
| ------------------------------- | ----------------------------------------------------------------------------------------------------------------------------------------------------------------------------- |
| Done                            | Closes; a polite status reads “Đã gắn mục với dự án “{name}”.” / “Entry linked to “{name}”.”                                                                                  |
| Project `revision_mismatch`     | Reads the project again, recomputes the additions, keeps the dialog open: “Dự án vừa thay đổi. Kiểm tra lại rồi thử lại.” / “The project just changed. Check and try again.”  |
| Project saved, link failed      | Closes; the page alert “Đã cập nhật dự án, nhưng chưa gắn được mục này.” / “The project was updated, but this entry could not be linked to it.” with “Gắn lại” / “Link again” |
| `public_state_busy`, rate limit | Keeps the choices; says to try again                                                                                                                                          |

### Link again

The button keeps focus while it runs. A failure shows its reason inside the
alert each time, and an ended session adds Open sign-in in another tab. Once
linked, the alert goes and focus moves to the entry's title. When the entry is
gone, the alert and the row go and the status says so. When the project is gone,
the alert goes and the status reads “Dự án đó đã bị xóa nên chưa gắn được mục
này.” or “That project was deleted, so the entry was not linked.”

## Project editor

`ProjectTracks.vue` adds a section “Nhật ký liên quan” / “Related tracks”
between Resumes and Address in the [project editor](projects.md#project-editor).
It lists the five newest linked entries, each as its date and title, and the
link “Xem tất cả trong Nhật ký” / “See all in Tracks” to
`/app/tracks?projectId={id}`. With none it shows one muted line: “Chưa có mục
nhật ký nào gắn với dự án này.” or “No track entries are linked to this
project.” A failed read shows “Không tải được nhật ký liên quan.” or “Could not
load related tracks.” with Retry in place of the list and never blocks the
editor.

A project just started from an entry opens with one line above its sections
while no resume shows it: “Dự án này chưa có trên CV nào. Bước tiếp theo: Hiển
thị trên CV” or “This project is not on any resume yet. Next step: Show on
resumes”. The last words are a button that moves focus to the Resumes section.

## Consent

The consent page gains two scope rows and one note.

| Scope          | Vietnamese name and description                          | English name and description                            |
| -------------- | -------------------------------------------------------- | ------------------------------------------------------- |
| `tracks:read`  | Đọc nhật ký. Xem mọi mục trong nhật ký riêng tư của bạn. | Read tracks. View every entry in your private tracks.   |
| `tracks:write` | Chỉnh sửa nhật ký. Thêm, sửa và xóa mục nhật ký của bạn. | Write tracks. Add, edit, and delete your track entries. |

When a request asks for `tracks:read`, the page adds “Nội dung trợ lý đọc sẽ
được gửi tới nhà cung cấp của trợ lý.” or “What the assistant reads goes to its
provider.” under the scope list.

## Accessibility and fit

- Every control has a visible label; the row's title button has
  `aria-haspopup="dialog"`.
- The kind controls are radio groups with arrow-key movement. Technology chips
  are a list whose remove buttons name their chip. Link rows name their inputs
  with the row number.
- Dialogs trap focus and return it to their trigger; after a delete, focus moves
  to the next row's title, or to New entry when the list is empty.
- A session that ends returns the person to the same filtered page after sign
  in.
- Status changes are announced politely; errors that block saving are assertive
  and keep `role="alert"`.
- Dates are formatted from the calendar date's parts in UTC, so a time zone
  never shifts the day.
- Entry text and titles render as text; a link's visible text is never used as
  its address.
- Nothing overflows horizontally from 320 px; targets are at least 44 px under
  `pointer: coarse`; no animation runs beyond the primitives' own, and reduced
  motion removes those.
- No serious or critical axe violation in light or dark theme.

## Components

`TrackList.vue`, `TrackEntryRow.vue`, `TrackFilters.vue`,
`TrackEntryDialog.vue`, `TrackLinksField.vue`, `TrackToProjectDialog.vue`,
`TrackAddToProjectDialog.vue` and `TrackDeleteDialog.vue` in
`apps/web/app/components/tracks/`, with the pure helpers `trackDocument.ts`
(validation and size), `trackIssues.ts` (which message goes where) and
`trackToProject.ts` (text to description and merges).
`apps/web/app/i18n/tracks.ts` holds every string above with identical keys in
both languages.
