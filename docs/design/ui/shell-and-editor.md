# aboutme shell and editor

The application shell, account pages, resume list, and editor. Part of the
[visual design](../../../DESIGN.md).

## Authenticated chrome and editor

The shared application shell is a bar on `--background` with a 1 px `--border`
rule below, 56 px high and 64 px from 48 rem. Its content is held to a 1200 px
column with 16, 24, and 32 px gutters, as on the home page. Header links are 15
px, weight 600, in `--foreground`; hover and the current page fill a pill with
`--accent`. The locale toggle is a `--surface-mist` pill track whose pressed
option is an ink pill. The theme button is a 36 px circle with an icon and no
visible label at any width; its name stays in `aria-label`. Sign in is a ghost
pill and the create button a brand pill, both 40 px high. The
[menu button](#menu-button) holds the rest.

It has the 24 px `AppLogo`, linked home, and a Library link for every visitor,
then a Community link (“Cộng đồng”) to the [community showcase](showcase.md),
then a link to the [Knowledge index](knowledge.md#navigation) (“Cẩm nang” or
“Guides”) at `/guide` or `/guide/en`, public like the Library link. Below 64 rem
the logo shows the mark alone, signed in or out. Below 64 rem the signed-out
header is also compact, with VI and EN, so every link and both account buttons
fit ([Navigation](landing-and-library.md#navigation)). Signed-out navigation
adds an Open source link to the GitHub repository from 72 rem, the theme toggle,
a ghost Sign in button, and a primary create button. The create button reads
Create your resume on the home page, the Library, template pages, the showcase,
Terms, Privacy, the Knowledge pages and the MCP guide, and Create account
elsewhere. Below 44 rem both account buttons move into the [menu](#menu-button),
so sign in and create are one tap away on every page with this header. Signed-in
navigation also shows Resumes, Settings, and an account menu. A Projects link
(“Dự án”) follows Resumes, hides below 768 px
([projects workspace](projects.md#navigation)). A Tracks link (“Nhật ký”)
follows Projects from 80 rem ([tracks workspace](tracks.md#navigation)). On
signed-in screens below 640 px, the direct Library and Community links are
hidden. The Settings link hides below 768 px. The guide link hides below 44 rem
signed out and below 64 rem signed in, where the signed-in bar also carries
Resumes, Views, and Settings. Signed out below 22.5 rem the Community link hides
too, so the bar fits 320 px. A link the bar hides is in the
[menu](#menu-button). On localized routes, the shell adds the Vietnamese and
English toggle. Below 640 px its visible labels shorten to VI and EN while their
accessible names remain complete.

Public pages end with the home page's footer band: the Library, template pages,
the showcase, the MCP guide, the legal pages, the verify page, the account
pages, and the error page. The workspace, the editor, and the public resume page
have no footer.

The legal pages sit on the plain ground with a 44 rem measure: the h1 at 32/1.3,
section headings at 24/1.35, body text at 16/1.6, and links underlined in
`--link`. The error page shows a `--surface-mist` panel with `--radius-panel`
holding the h1 and one main pill back home, with no illustration.

The six account pages (sign in, second factor, create account, forgot password,
reset password, and verify email) share `AuthLayout`. Below 1024 px they are a
single 26 rem column with the form alone on the page ground. From 1024 px a
`--panel` brand panel with `--radius-panel` fills the left column and the form
sits on the plain ground in the right column, held to 26 rem. There is no outer
card, border, or shadow. The form comes first in the DOM; the brand panel
follows it and holds no focusable element. The panel shows the 32 px logo with
its inverse mark, the statement “CV của bạn luôn riêng tư cho đến khi bạn xuất
bản.” or “Your resume stays private until you publish it.” in
`--panel-foreground` at 32/1.3 weight 800, three points with 28 px `--coin`
bullets holding `--coin-ink` icons (Free and open source, One link per resume,
PDF in A4 or Letter), and a decorative white sheet tilted 3 degrees, cropped by
the panel's bottom edge, with a lock coin. The panel carries no seal. The page
heading is 32/1.3 weight 800 with no rule below it. The submit button is a
full-width 48 px main pill; provider buttons are full-width outline pills; text
links in the form use `--link`. Copy, field order, and test ids are unchanged,
except the lead [on the way to a review](shared-review.md#public-page-link).

The consent page at `/authorize` is one card on the plain ground, up to 32 rem
wide, with `--radius-card`, a `--border` edge, and no shadow. It starts 24 px
under the header, 64 px from 640 px, and its heading is 24 px high there, 32 px
from 640 px, so a long assistant name leaves the permissions on a phone's first
screen. The heading and the line under it say exactly what the scopes allow
([consent](../mcp-cimd-authorization.md#consent)). Each scope row holds a name
and its description, and `--hairline` separates the rows. Under them and the
notes, in 14 px muted text: “Bạn có thể thu hồi quyền này bất cứ lúc nào trong
Cài đặt.” or “You can revoke this access at any time in Settings.”, then “Đang
đăng nhập bằng {email}” or “Signed in as {email}” with the email in
`--foreground` at weight 500. Allow is the main pill, Deny an outline pill,
since denying deletes nothing, and Use another account (“Dùng tài khoản khác”) a
ghost pill, 12 px apart; the last signs out and returns to the request after
sign-in. When the request cannot be read, the error has a Try again button (“Thử
lại”) that reads it once more.

The app approval page at `/authorize/app` uses the same card. Continue is the
main pill, Use another account outline, and Cancel ghost
([flow](../mobile-auth.md#sign-in-flow)). An account without a name shows its
email alone. When the browser reports Android through User-Agent Client Hints,
the page asks for the version before it reads the request. The `platform`
parameter does not matter, since the app that started the flow chooses it. Below
Android 12, the page shows one error notice, no button, and sends nothing,
because an unverified app can receive the app's link there: “Ứng dụng aboutme
cần Android 12 trở lên. Thiết bị này dùng phiên bản cũ hơn nên không thể đăng
nhập vào ứng dụng.” or “The aboutme app needs Android 12 or later. This device
runs an older version, so it cannot sign in to the app.” No button appears until
the answer arrives. A browser without `userAgentData`, without a version, or
that rejects the request proceeds. The page never reads the version from the
`User-Agent` string, which Chrome freezes.

### Another account

When the browser [changes account](../security.md) under a page that holds
unsaved work, a notice under the header, and one inside an open dialog, names
both accounts: “Thẻ này đang mở bằng tài khoản {email}, nhưng trình duyệt vừa
đăng nhập bằng {other}, nên chưa có gì được lưu. Để giữ nội dung đang viết, hãy
đăng nhập lại bằng {email} trong thẻ khác rồi tiếp tục ở đây. Tải lại trang sẽ
bỏ nội dung chưa lưu.” or “This tab is open as {email}, but the browser just
signed in as {other}, so nothing was saved. To keep what you wrote, sign in
again as {email} in another tab, then continue here. Reloading discards unsaved
work.” One place shows it at a time: a dialog or form that shows the notice
hides the one under the header. Open sign-in in another tab (“Mở trang đăng nhập
trong thẻ khác”) is the main pill, comes first and takes focus. Reload and
discard (“Tải lại và bỏ thay đổi”) is a destructive outline pill after it. The
notice scrolls to the middle of the page or dialog when it appears and after
each refused save, and focus returns to its first link unless the person is in a
text field. Save stays usable, because trying it is how the page learns that the
first account is back.

A page that held nothing reloads, then says: “Trình duyệt này đã chuyển sang tài
khoản {email}, nên trang đã tải lại. Thao tác bạn vừa làm, nếu có, chưa được
lưu.” or “This browser switched to {email}, so the page reloaded. If you were
doing something, it was not saved.” An email the page does not hold reads “tài
khoản khác” or “another account”.

### Resume list and editor

The resume list is a desk of up to three paper cards: one column, three from 768
px, with 24 px gaps and 32 px from 768 px. Each card is a `.paper-surface` sheet
at least 160 px high, so it stays white with neutral ink in dark theme. It lifts
4 px over 200 ms on hover unless reduced motion is set. The whole card opens the
editor. It shows the title, the relative updated time in paper-muted text, and a
public seal and link or the Draft mark at the bottom. An overflow menu at the
top right offers the [twin action](#language-twin) for a `vi` or `en` resume,
then Rename and Delete. Create resume, a large main pill with a plus icon in the
page header, is the one control that creates a new resume from blank, a sample,
or an import; the twin action copies an existing resume. The count, “2 / 3”,
sits beside it. Both are disabled at three resumes, where a line under the
header reads “Bạn đã có 3 CV. Hãy xóa một CV để tạo CV khác.” or “You have 3
resumes. Delete one to create another.”, and the twin action adds “Đã đủ 3 CV”
or “Resume limit reached (3)” under its name. A limit that disables or hides a
control always gives its reason in the control's place or beside it. Remaining
slots are 2 px dashed `--control` outlines with the sheet radius on a
transparent fill, reading Empty slot. The card menu follows the
[menu rule](typography-and-tokens.md#controls). For an empty list, the first
slot says “No resumes yet.” and how to start, and that three are allowed.

A rename or delete from the list goes through the same save queue as the editor.
While it is being saved, the card's mark reads “Đang lưu…” (“Saving…”). A rename
the queue still holds after a failure reads “Chưa lưu được tên.” (“Name not
saved.”) with Try again (“Thử lại”), which asks the queue to send it again; the
queue also keeps retrying on its own. Leaving the page warns while a rename or
delete is unsettled, as the editor does. Leaving anyway drops that unsent work
and stops the page's reads and writes, and the resume opens afresh next time.

The editor is a four-region workspace on the flat `--editor-canvas` fill, with
no canvas glows:

1. A 4 rem tool rail for Document, Structure, Design, Templates, Photo, and
   [Feedback](shared-review.md#owners-feedback-panel), with
   [History](resume-history.md) at its end. While change review is on,
   [Proposed changes](proposed-changes.md#entry-point-and-count) sits before
   History, and the publish dialog holds
   [the review setting](proposed-changes-surfaces.md#review-setting).
2. A 16.5 rem resume outline with Personal details, `--muted-foreground` section
   icons, a collapsible list, and Add section actions.
3. A preview region, at least 29.5 rem wide, holding the rendered sheet. The
   four columns fill exactly 72 rem at the default inspector width.
4. An inspector for details, sections, structure, customization, templates, and
   photo: 22 rem, or dragged to 48 rem above 72 rem width, kept per browser.

A project section's Add entry also offers library projects, and a linked entry
names its project ([projects workspace](projects.md#in-the-resume-editor)).

### Menu button

One 36 px circle at the end of the bar, 44 px to touch under `pointer: coarse`,
opens a menu under the [menu rule](typography-and-tokens.md#controls). Below 48
rem it shows the lucide `Menu` icon, because there it is the way to most places;
from 48 rem it shows `UserRound`. A visible word fits the shell at 320 px but
takes the last spare pixels of the editor's top bar, which holds the same
button, so the name is in `aria-label` and the tooltip: “Menu và tài khoản” or
“Menu and account”.

Signed in, the menu lists the person's own places first, so a new graduate on a
phone reads where to go before how to manage the account. Library and Community
are in it only below 640 px, where the bar hides them; there a separator sets
the three public places apart. From 640 px Guides ends the first group. A
separator always comes before the account group:

| Group      | Vietnamese                                          | English                                                     |
| ---------- | --------------------------------------------------- | ----------------------------------------------------------- |
| Own places | CV, Dự án, Nhật ký, Kỹ năng, Lượt xem, Góp ý đã gửi | Resumes, Projects, Tracks, Skills, Views, Feedback you sent |
| Public     | Thư viện, Cộng đồng, Cẩm nang                       | Library, Community, Guides                                  |
| Account    | Cài đặt, the theme switch, Đăng xuất                | Settings, the theme switch, Log out                         |

“Góp ý đã gửi” names the page it opens, because feedback a person receives is in
the editor of each resume.

A menu taller than the screen scrolls inside itself.

Signed out below 44 rem, the same button in the same place replaces the theme
button. It is named “Menu” and holds the create button's label and Sign in, with
the same targets as the bar's buttons, a separator, Library, Community and
Guides, a separator, and the theme switch. A page that needs a session leaves
the first group out. It does not move when the session check ends and it reads
no session. The item of the current page, or of the workspace the page belongs
to, has `aria-current="page"`, the `--accent` fill and weight 700.

### Tool rail

The rail, its tools and settings are on [their own page](tool-rail.md).

## Language twin

A language twin copies a `vi` resume into `en`, or `en` into `vi`, using the
[guide](../vietnam-tech-resumes.md). The owner or an agent rewrites prose. The
source stays unchanged. The twin action uses the menu rules above.

The browser reads the source and uses the existing create path, including its
server cap, authorization, validation, notices, and uncertain-create recovery
(Refresh list and Abandon, blocking further creates until resolved). Success
opens the editor. Creation binds to the initiating owner; an owner change or
leaving the list before dispatch cancels it. Session loss during the source read
opens sign-in. The twin gets new metadata and a transformed document copy:

| Field                      | Rule                                                                                                                                                                                                                          |
| -------------------------- | ----------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- |
| `metadata.lng`             | The other language.                                                                                                                                                                                                           |
| `metadata.title`           | Append “ · Tiếng Việt” or “ · English”; remove an existing suffix of either kind first and trim the base to fit 160 Unicode characters.                                                                                       |
| Section `displayName`      | Use the target heading from the guide's [table](../vietnam-tech-resumes.md#section-headings). Fill blank non-custom headings with their target defaults; leave blank custom headings alone. Preserve and flag other headings. |
| `customization.dateFormat` | `MM/YYYY` for Vietnamese, `Mon YYYY` for English ([dates](../vietnam-tech-resumes.md#dates)).                                                                                                                                 |
| `personalDetails.photo`    | Remove from every twin because its storage key belongs to the source and is forbidden in a create request.                                                                                                                    |
| Birth details              | For English, remove `custom` details labelled Ngày sinh, Năm sinh, Nam sinh, Date of birth, Birth date, Birth year, DOB, or Birthday, ignoring case and surrounding whitespace.                                               |
| Zalo details               | For English, remove `custom` details labelled Zalo, ignoring case and surrounding whitespace.                                                                                                                                 |
| Contact labels             | Keep every label the person wrote, since no rule can translate it. The checklist reminds of them, except a Zalo label.                                                                                                        |

Common source-heading aliases are allowed, but generated headings use only the
guide's table. The transform never adds a contact detail, entry, or section;
prose, entries, stored dates, layout, and other customization stay unchanged.
Headings and the title suffix follow
[resume language](../localization.md#resume-language).

The review checklist uses a bordered card, standard radius, 16 px padding, 12 px
bottom offset, 50vh maximum height, and scrolling. Below 640 px: 12 px side
margins, 32 rem maximum width; from 640 px: 24 rem wide, 16 px from the right.
At every width it sits above the preview and below dialogs, and up to 72 rem it
sits 12 px above the Edit and Preview tabs. Copy follows interface language;
checklist rows run from Sentences to Created.

| Element or condition                                  | Vietnamese interface                                                                                                                      | English interface                                                                                                                                           |
| ----------------------------------------------------- | ----------------------------------------------------------------------------------------------------------------------------------------- | ----------------------------------------------------------------------------------------------------------------------------------------------------------- |
| Twin action, English target                           | Tạo bản tiếng Anh                                                                                                                         | Create the English version                                                                                                                                  |
| Twin action, Vietnamese target                        | Tạo bản tiếng Việt                                                                                                                        | Create the Vietnamese version                                                                                                                               |
| Review checklist title                                | Xem lại bản ngôn ngữ kia                                                                                                                  | Review the other language                                                                                                                                   |
| Sentences, Vietnamese target                          | Viết lại câu bằng tiếng Việt. Giữ nguyên chức danh và tên công nghệ bằng tiếng Anh.                                                       | Rewrite the sentences in Vietnamese. Keep English job titles and technology names.                                                                          |
| Sentences, English target                             | Viết lại câu bằng tiếng Anh. Đừng dịch từng chữ chức danh và tên công nghệ.                                                               | Rewrite the sentences in English. Do not translate job titles and technology names word for word.                                                           |
| Numbers, Vietnamese target                            | Số liệu tiếng Việt dùng 10.000 và 1,9.                                                                                                    | Vietnamese numbers use 10.000 and 1,9.                                                                                                                      |
| Numbers, English target                               | Số liệu tiếng Anh dùng 10,000 và 1.9.                                                                                                     | English numbers use 10,000 and 1.9.                                                                                                                         |
| Photo removed, Vietnamese target                      | Ảnh chưa được sao chép. Thêm lại nếu nhà tuyển dụng trong nước cần ảnh.                                                                   | The photo was not copied. Add it again if a local employer expects one.                                                                                     |
| Photo removed, English target                         | Ảnh được bỏ ra. CV tiếng Anh cho công ty sản phẩm hoặc nhà tuyển dụng nước ngoài không dùng ảnh.                                          | The photo was left off. English resumes for product and foreign employers leave it out.                                                                     |
| Birth detail removed                                  | Ngày sinh đã được bỏ khỏi bản tiếng Anh.                                                                                                  | The birth date was left off the English copy.                                                                                                               |
| Zalo suggestion, every Vietnamese target              | Thêm Zalo nếu bạn dùng và muốn nhà tuyển dụng liên hệ qua đó.                                                                             | Add Zalo if you use it and want recruiters to contact you there.                                                                                            |
| Zalo detail removed                                   | Gợi ý Zalo đã được bỏ khỏi bản tiếng Anh.                                                                                                 | The Zalo hint was left off the English copy.                                                                                                                |
| Unrecognized heading retained                         | Một số tiêu đề mục không nằm trong danh sách chuẩn. Hãy đọc lại.                                                                          | Some section headings are outside the standard list. Read them again.                                                                                       |
| Contact label retained, Vietnamese target             | Nhãn của thông tin liên hệ được giữ nguyên. Đổi sang tiếng Việt nếu cần.                                                                  | Contact labels were kept as they are. Change them to Vietnamese if needed.                                                                                  |
| Contact label retained, English target                | Nhãn của thông tin liên hệ được giữ nguyên. Đổi sang tiếng Anh nếu cần.                                                                   | Contact labels were kept as they are. Change them to English if needed.                                                                                     |
| Created, always last                                  | CV này được tạo dưới dạng bản sao chưa công khai.                                                                                         | This resume was created as an unpublished copy.                                                                                                             |
| Agent with `resumes:write`                            | Trợ lý AI đã kết nối có thể viết lại câu. Trợ lý không thể đăng CV này.                                                                   | A connected AI assistant can rewrite the sentences. It cannot publish this copy.                                                                            |
| Otherwise, including failed grant read                | Sửa câu tại đây, hoặc kết nối một trợ lý AI rồi dán hướng dẫn.                                                                            | Edit the sentences here, or connect an AI assistant and paste the instructions.                                                                             |
| Link after that fallback, to `/app/settings/sessions` | Trợ lý AI đã kết nối                                                                                                                      | Connected AI assistants                                                                                                                                     |
| Copy button, then success                             | Sao chép hướng dẫn / Đã sao chép                                                                                                          | Copy instructions / Copied                                                                                                                                  |
| Outline dismiss button                                | Đã xem xong                                                                                                                               | Done reviewing                                                                                                                                              |
| Rewrite prompt                                        | `Viết lại CV "<title>" sang <language>. Giữ chức danh và tên công nghệ bằng tiếng Anh. Dùng cách viết số của ngôn ngữ đó. Không đăng CV.` | `Rewrite the resume "<title>" into <language>. Keep English job titles and technology names. Use that language's number format. Do not publish the resume.` |

Created describes a past event, never current publication state. The review
checklist stays in module memory for that resume until dismissal, reload, full
page load, or replacement by the next twin; it never reaches browser storage,
the document, or the server. Small buttons copy or dismiss. Copy includes only
the current title, target name (Tiếng Việt or English), and fixed instructions.
Clipboard failure reveals selectable prompt text inside the panel.

Tests prove:

- The twin action appears only for `vi` and `en`, names the target in both
  interface languages, and is disabled at three; Rename and Delete stay enabled.
- Each transform rule has triggering and non-triggering inputs; output validates
  against the current schema; source and preserved content stay unchanged; no
  contact, entry, or section is added; suffix replacement fits 160 characters.
- Through the list: success opens the editor and review checklist; uncertain
  creation exposes recovery and blocks creates; cap rejection shows its notice;
  owner change or leaving before dispatch cancels; session loss opens sign-in.
- Review checklist lines match notes; dismissal and reload remove it; the next
  twin replaces it; publishing keeps Created true; no browser storage writes.
- Copied text equals the prompt with only title, target name, and instructions;
  clipboard failure exposes it. Catalog parity and the localized-route literal
  guard cover twin copy; only target headings and title suffix enter the resume.
