# aboutme editor tool rail

The editor’s tools, their panels, and settings. Part of the
[shell and editor](shell-and-editor.md).

The horizontal rail holds seven tools and its spacer, eight while change review
is on, and fits them in 320 px without scrolling:

| Rail width           | Tool width | Gap  | Side padding |
| -------------------- | ---------- | ---- | ------------ |
| 27.5 rem and wider   | 44 px      | 8 px | 12 px        |
| 23.5 rem to 27.5 rem | 40 px      | 4 px | 12 px        |
| Below 23.5 rem       | 40 px      | none | none         |

The rail measures itself with a container query: from 42 to 72 rem the outline
sits beside it, so it is 264 px narrower than the screen. Tools stay 44 px high.
Eight 44 px wide targets need 352 px, so a tool is 40 px wide on a narrow
screen, above the 24 px minimum of
[responsive and accessibility](responsive-and-accessibility.md).

The top bar, rail, outline, and inspector sit on `--background` with `--border`
rules between them; the preview sits on `--editor-canvas`. Selection is shown by
shape as well as color. Rail tools are 44 px circles; the selected tool is an
ink disk, a `--foreground` fill with a `--background` icon, in the vertical and
the horizontal rail alike. Outline rows are 38 px pills with
`--muted-foreground` icons; the current row takes the `--accent` fill and
weight 700.

The editor top bar is 64 px high. It holds the 24 px logo linking to the resume
list, a divider, the identity block, the language toggle, Download PDF with the
page size beside it (below 42 rem the size stays in the button's accessible name
only, so the bar fits at 320 px), Publish, and the account menu. Download PDF is
an outline pill. Publish is the seal button, the only red fill, with the ring
"a" before its label. Below 56 rem the logo shows the mark alone and the bar's
gaps shrink from 16 to 8 px; below 64 rem the language toggle reads VI and EN.

The identity block says which resume is open and whether it is public, at every
width. Its first line is the title, the page h1, at 14 px and weight 600. Its
second line, at 12 px, is the save state, then the public mark with its address,
or “Bản nháp” or “Draft”. The block takes the width the controls leave. The
title and the address follow the truncation rule of the
[type scale](typography-and-tokens.md#type) and truncate before any control
moves; their `title` attributes hold the whole text. The save state and the seal
never shrink. Links from the editor and its publish dialog to public pages open
in a new tab, so the draft stays.

The save state reads “Đã lưu”, “Chưa lưu”, “Đang lưu…”, “Chưa lưu, đang thử lại”
or “Lưu không thành công” (Saved, Unsaved, Saving…, Not saved, retrying, or Save
failed). A write the editor still holds after its automatic retries shows an
error banner at the top of the inspector, below any conflicts. The banner never
offers to discard the change, and leaving the page warns while the write is
held. Once a write's outcome has stayed unknown for a minute, the banner reads
“Thay đổi gần nhất chưa được lưu” and “Không kết nối được với máy chủ. Hệ thống
vẫn thử lại mỗi 30 giây.” (“Your latest change isn't saved yet” and “We couldn't
reach the server. We keep trying every 30 seconds.”), with Retry now (“Thử lại
ngay”), which sends it again at once, or after the server's Retry-After. Once a
write has used every rebase, it reads “Thay đổi của bạn liên tục gặp chỉnh sửa
mới hơn” and “CV này đang được thay đổi ở nơi khác. Thay đổi của bạn vẫn được
giữ ở đây.” (“Your change keeps meeting newer edits” and “This resume is being
changed elsewhere. Your change is kept here.”), with Try again (“Thử lại”),
which starts the rebases again. Either button is disabled while the write is on
its way. A held write with a conflict shows the conflict panel instead of this
banner.

When the session check fails for a reason other than a lost session, the editor
stays on screen and shows an error banner in the same place: “Không kiểm tra
được phiên đăng nhập” and “Các thay đổi vẫn ở trong thẻ này và sẽ được lưu khi
có kết nối trở lại.” (“Can't check your sign-in” and “Your changes stay in this
tab and are saved when the connection is back.”), with Try again (“Thử lại”),
which checks at once. While it shows, unsaved work reads “Chưa lưu, đang thử
lại”. Editor unavailable is shown only when the first load fails.

When the session is lost, a dialog covers the editor with three full-width
pills, in this order: Open sign-in in another tab (“Mở trang đăng nhập trong thẻ
khác”), the main pill, which takes focus; I signed in, continue (“Tôi đã đăng
nhập, tiếp tục”), an outline pill; and Discard and sign in (“Bỏ bản nháp và đăng
nhập”), the destructive outline. The dialog opens by itself while the person may
be typing, so its first Enter must not discard the draft. When the cause is
[another account](shell-and-editor.md#another-account), the title reads “Trình
duyệt đã chuyển sang tài khoản khác” or “This browser switched accounts” and the
description is that notice, in place of the usual ones. When nothing is unsaved,
the description reads “Phiên đăng nhập đã kết thúc. CV vẫn mở trong thẻ này.” or
“Your session ended. The resume is still open in this tab.” and the discard pill
is left out. An open publish dialog steps aside while this one shows and comes
back with what the person typed.

The preview opens with a transparent toolbar on the canvas holding a PDF and Web
toggle: a `--card` pill track whose active mode is an ink pill. The choice is
remembered. PDF mode shows each page as its own sheet, then an estimated page
count beside a pencil glyph. Web mode shows the continuous document on one
full-width sheet. The preview area has 24 px padding, 16 px on phones. It
reports loading or unavailable photos without rendering a placeholder image, and
a render failure says that edits are still safe. The active A4 or Letter sheet
remains intact and scrollable. Tablet and desktop PDF previews have a zoom pill
on `--card` with `--shadow-float` (out, percent to reset, in, Default size; 50
to 200%; Ctrl/Cmd +/−/0 and Ctrl/Cmd+wheel; kept per browser; hidden on phones
and in Web mode).

The Design panel opens with a Page & PDF group: page size with its dimensions,
and margins as Narrow, Normal, Wide, or Custom presets, where Custom reveals the
two axes. Margins show millimetres on A4 and inches on Letter, and a note says
the settings apply to the PDF and printing, not the web page.

Each template card in the inspector shows the sample resume rendered with that
template at 0.18 scale. A thumbnail renders only while its card is near the
viewport, and applying a template names any sections it moved between columns. A
search box above the cards filters them as typed by name, purpose, sample tag,
role, and filter chip in both languages, ignoring case and diacritics; every
word must match, Escape or the clear button empties it, and a polite status line
gives the count or a no-match message.

The publish dialog is a scrollable modal with the `aboutme.vn/` slug prefix. It
presents optional fields for the browser-tab title and emoji icon (the title
placeholder is the
[default title](../../adr/0014-public-page-head-and-link-preview.md#title-and-favicon)
in the resume language), followed by the Public resume, PDF download, Show in
search engines and AI, and, when offered, Require sign-in to view switches with
explanations, then the
[showcase block](landing-and-library.md#publish-dialog-block). PDF download and
Show in search engines and AI are disabled until Public resume is enabled. The
primary action is Publish, Unpublish, or Update publication according to the
current state. The dialog follows the
[dialog rule](typography-and-tokens.md#controls); its language toggle is as wide
as its two choices, centered under the title on a phone. The slug prefix sits in
a `--surface-mist` cell inside the input, switches turn on in the main color,
and the actions are the primary action as the seal button, then Cancel as an
outline pill, stacked full width below 640 px. Unpublish is the destructive
outline instead of the seal button. Success shows the seal ticket alone with
`--seal-text`, then the public link in a mist pill with Copy link. When
reauthentication finds a second factor, the dialog stays open, links that step
in a new tab, and sends the same request once more when the owner chooses
Continue.

Settings is a narrow, left-aligned page divided by `--border` top rules, with
section titles at 20/1.4 weight 700. Revoke, Disconnect, Remove (passkey or
authenticator app), Log out of one device, and Delete account are destructive
outline pills; Log out everywhere is an outline pill. Signed-in devices show the
device description, relative last-seen time, This device, and Log out or Revoke
actions, with Log out everywhere below. Password settings are always present.
Account export and deletion appear in the Privacy section. Connected AI
assistants, sign-in providers and
[GitHub evidence](../github-evidence.md#connection) appear only when their
capabilities are enabled. Connected AI assistants links the
[MCP guide](../mcp-guide.md) at `/guide/mcp` from its empty state (“Xem cách kết
nối trợ lý AI” or “See how to connect an AI assistant”) and again under the
grant list when it has entries.
