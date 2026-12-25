# Mobile app copy

Status: Accepted (2026-12-25) and built; not yet checked on a device. Every
string the [mobile app](mobile-app.md) shows, one key per row, in Vietnamese and
English. The rows of these five pages are the whole content of
`lib/l10n/app_vi.arb` and `app_en.arb`; an implementer reads no web code to
build them.

| Page                                  | Holds                                                                                  |
| ------------------------------------- | -------------------------------------------------------------------------------------- |
| This page                             | The rules, common words, navigation, state marks, start, session, sharing and settings |
| [Resumes](mobile-app-copy-resume.md)  | The resume list, New resume, the Resume screen, sections, arranging and conflicts      |
| [Content](mobile-app-copy-content.md) | Personal details, entries, text and the photo                                          |
| [Publish](mobile-app-copy-publish.md) | Publish, history, views and proposed changes on a resume                               |
| [Library](mobile-app-copy-library.md) | Projects, proposed changes to a project, and tracks                                    |

## Rules

- Keys are camelCase and unique across the five pages. Names in parentheses
  after a key are its placeholders: a count is an `int`, everything else a
  `String` shown as text, never as markup.
- English counts use the ICU plural form written in the cell. Vietnamese has one
  form.
- These stay as they are in both languages: aboutme, aboutme.vn, CV in
  Vietnamese, PDF, SEO, GEO, MCP, GitHub, LinkedIn, App Store, Google Play, the
  interface language names Tiếng Việt and English with their short forms VI and
  EN, the typed word `DELETE`, and the platform names in Views (Facebook,
  LinkedIn, X, Telegram, WhatsApp, Slack, Discord, Skype, Viber, Zalo).
- The server's `message` is never shown; an unknown code reads `commonError`.
- The screens name a control by its English label. Its key is the row with that
  English text.
- A table headed “Same as the web” holds sentences the web interface also shows,
  so both say the same thing. Its key is the prefix in the heading followed by
  the web key path in PascalCase: `resumeListCopy.renameTitle` is
  `listRenameTitle`. A test compares each such row with the web catalog named in
  the heading once that catalog exists; the catalogs for proposed changes and
  tracks are designed and not built, and their rows come from the designs the
  headings link.
- A table headed “App only” holds sentences the web does not have.
- Cancel, Close, Done, Back, Save, Delete and Try again are always the `common`
  rows, whatever screen shows them.

### Numbers, dates and names

- Counts are formatted with `NumberFormat` in the interface language: 1.000 in
  Vietnamese, 1,000 in English.
- `{time}` is an absolute time in the device time zone: `HH:mm, d thg M` (14:05,
  21 thg 11) or `MMM d, h:mm a` (Nov 21, 2:05 PM), with the year added outside
  the current year, as [History](resume-history.md) sets it.
- A relative time uses the `listRelativeTime` rows: just now under a minute,
  whole minutes under an hour, whole hours under a day, whole days under seven
  days, then the date in UTC. `listRelativeTimeDate` takes the month as a number
  in Vietnamese and as Jan to Dec in English.
- Views formats a day as day and short month (21 thg 11, Nov 21), adds the year
  in the chart's row list, and a month as “tháng 11 năm 2026” or “Nov 2026”, all
  in UTC.
- Tracks heads a month “Tháng 12, 2026” or “December 2026” and dates a row
  “26/12 · T7” or “Dec 26 · Sat” from the calendar date's parts, never through a
  time zone. Vietnamese weekdays read CN, T2, T3, T4, T5, T6, T7.
- A project language reads Tiếng Việt for `vi`, English for `en`, and its code
  otherwise, in both interface languages.

## Common

### App only

| Key                      | Vietnamese                                             | English                                                                                     |
| ------------------------ | ------------------------------------------------------ | ------------------------------------------------------------------------------------------- |
| `commonCancel`           | Hủy                                                    | Cancel                                                                                      |
| `commonClose`            | Đóng                                                   | Close                                                                                       |
| `commonDone`             | Xong                                                   | Done                                                                                        |
| `commonBack`             | Quay lại                                               | Back                                                                                        |
| `commonSave`             | Lưu                                                    | Save                                                                                        |
| `commonDelete`           | Xóa                                                    | Delete                                                                                      |
| `commonTryAgain`         | Thử lại                                                | Try again                                                                                   |
| `commonMore`             | Thao tác khác                                          | More actions                                                                                |
| `commonLoading`          | Đang tải…                                              | Loading…                                                                                    |
| `commonError`            | Đã xảy ra lỗi. Hãy thử lại.                            | Something went wrong. Try again.                                                            |
| `commonBusy(seconds)`    | Hệ thống đang bận. Hãy thử lại sau {seconds} giây.     | The service is busy. Try again in {seconds, plural, =1{1 second} other{{seconds} seconds}}. |
| `commonBusySoon`         | Hệ thống đang bận. Hãy thử lại sau ít phút.            | The service is busy. Try again in a few minutes.                                            |
| `commonOffline`          | Không có kết nối. Thay đổi được giữ trên thiết bị này. | No connection. Your changes are kept on this device.                                        |
| `commonBackOnline`       | Đã có kết nối trở lại.                                 | Back online.                                                                                |
| `commonNeedsConnection`  | Thao tác này cần kết nối mạng.                         | This needs a connection.                                                                    |
| `commonFixFields`        | Sửa các trường được đánh dấu để tiếp tục.              | Fix the marked fields to continue.                                                          |
| `commonNothingChanged`   | Chưa có gì thay đổi.                                   | Nothing has changed yet.                                                                    |
| `commonOpensBrowser`     | Mở trong trình duyệt                                   | Opens in your browser                                                                       |
| `commonCopied`           | Đã sao chép                                            | Copied                                                                                      |
| `commonRequired`         | bắt buộc                                               | required                                                                                    |
| `commonSheetHandle`      | Kéo để đổi cỡ hoặc đóng                                | Drag to resize or close                                                                     |
| `commonSaveState(state)` | Trạng thái lưu: {state}                                | Save state: {state}                                                                         |

## Navigation and state marks

### Same as the web: `shellCopy` in `shell.ts`, prefix `shell`

| Key                      | Vietnamese       | English            |
| ------------------------ | ---------------- | ------------------ |
| `shellPrimaryNavigation` | Điều hướng chính | Primary navigation |
| `shellResumes`           | CV               | Resumes            |
| `shellProjects`          | Dự án            | Projects           |
| `shellViews`             | Lượt xem         | Views              |
| `shellSettings`          | Cài đặt          | Settings           |
| `shellLocaleLabel`       | Ngôn ngữ         | Language           |
| `shellLogout`            | Đăng xuất        | Log out            |

### Same as the web: `workspaceCopy` in `workspace.ts`, prefix `state`

The bar label for Tracks is `tracksTitle` on the
[library page](mobile-app-copy-library.md#tracks). `{link}` in `statePublicAt`
is the slug with its leading slash.

| Key                   | Vietnamese                     | English                    |
| --------------------- | ------------------------------ | -------------------------- |
| `stateSaved`          | Đã lưu                         | Saved                      |
| `stateUnsaved`        | Chưa lưu                       | Unsaved                    |
| `stateRetrying`       | Chưa lưu, đang thử lại         | Not saved, retrying        |
| `stateSaving`         | Đang lưu…                      | Saving…                    |
| `stateFailed`         | Lưu không thành công           | Save failed                |
| `stateDraft`          | Bản nháp                       | Draft                      |
| `statePublicAt(link)` | Công khai tại aboutme.vn{link} | Public at aboutme.vn{link} |

### App only

| Key               | Vietnamese                     | English                           |
| ----------------- | ------------------------------ | --------------------------------- |
| `statePublicNote` | Thay đổi hiển thị ngay khi lưu | Changes show as soon as they save |
| `stateDraftNote`  | Chỉ mình bạn thấy              | Only you can see it               |

## Start, update and session

### App only

| Key                       | Vietnamese                                                                                                   | English                                                                                                                                               |
| ------------------------- | ------------------------------------------------------------------------------------------------------------ | ----------------------------------------------------------------------------------------------------------------------------------------------------- |
| `startStatement`          | CV của bạn luôn riêng tư cho đến khi bạn xuất bản.                                                           | Your resume stays private until you publish it.                                                                                                       |
| `startLead`               | Viết, xem lại và chia sẻ CV ngay trên điện thoại.                                                            | Write, check and share your resume from your phone.                                                                                                   |
| `startSignIn`             | Đăng nhập                                                                                                    | Sign in                                                                                                                                               |
| `startCreateAccount`      | Tạo tài khoản                                                                                                | Create account                                                                                                                                        |
| `startBrowserNote`        | Trình duyệt sẽ mở aboutme.vn để bạn đăng nhập. Ứng dụng không bao giờ thấy mật khẩu của bạn.                 | Your browser opens aboutme.vn to sign you in. The app never sees your password.                                                                       |
| `startCreateNote`         | Sau khi tạo tài khoản trên web, hãy quay lại đây và chọn Đăng nhập.                                          | After you create your account on the web, come back here and choose Sign in.                                                                          |
| `startWaiting`            | Đang chờ bạn đăng nhập trong trình duyệt…                                                                    | Waiting for you to sign in in the browser…                                                                                                            |
| `startCancelled`          | Bạn chưa đăng nhập.                                                                                          | You didn't sign in.                                                                                                                                   |
| `startFailed`             | Chưa đăng nhập được. Hãy thử lại.                                                                            | Couldn't sign you in. Try again.                                                                                                                      |
| `startOffline`            | Cần kết nối mạng để đăng nhập.                                                                               | You need a connection to sign in.                                                                                                                     |
| `startUnavailable`        | Máy chủ này chưa hỗ trợ ứng dụng.                                                                            | This server doesn't support the app yet.                                                                                                              |
| `startTerms`              | Điều khoản                                                                                                   | Terms                                                                                                                                                 |
| `startPrivacy`            | Quyền riêng tư                                                                                               | Privacy                                                                                                                                               |
| `updateTitle`             | Hãy cập nhật ứng dụng                                                                                        | Update the app                                                                                                                                        |
| `updateBody`              | Phiên bản này không còn dùng được với aboutme.vn. Hãy cập nhật để tiếp tục.                                  | This version no longer works with aboutme.vn. Update to continue.                                                                                     |
| `updateOpenAppStore`      | Mở App Store                                                                                                 | Open the App Store                                                                                                                                    |
| `updateOpenPlay`          | Mở Google Play                                                                                               | Open Google Play                                                                                                                                      |
| `updateUnsentTitle`       | Bạn còn thay đổi chưa gửi                                                                                    | You have unsent changes                                                                                                                               |
| `updateUnsentBody`        | Các thay đổi này vẫn ở trên thiết bị. Bạn có thể sao chép nội dung để giữ lại.                               | They are still on this device. You can copy the text to keep it.                                                                                      |
| `updateCopyUnsent`        | Sao chép nội dung chưa gửi                                                                                   | Copy unsent text                                                                                                                                      |
| `sessionTitle`            | Đăng nhập lại để tiếp tục                                                                                    | Sign in again to continue                                                                                                                             |
| `sessionBody`             | Phiên đăng nhập trên thiết bị này đã kết thúc.                                                               | Your session on this device has ended.                                                                                                                |
| `sessionKept`             | Thay đổi chưa gửi vẫn được giữ ở đây.                                                                        | Unsent changes are still kept here.                                                                                                                   |
| `sessionOtherTitle`       | Đây là một tài khoản khác                                                                                    | This is a different account                                                                                                                           |
| `sessionOtherBody(count)` | Thiết bị này còn thay đổi chưa gửi của tài khoản trước trong {count} CV. Nếu tiếp tục, chúng sẽ bị xóa.      | This device holds unsent changes from the earlier account in {count, plural, =1{1 resume} other{{count} resumes}}. If you continue, they are deleted. |
| `sessionOtherProjects(n)` | Thiết bị này còn thay đổi chưa gửi của tài khoản trước trong {n} dự án. Nếu tiếp tục, chúng sẽ bị xóa.       | This device holds unsent changes from the earlier account in {n, plural, =1{1 project} other{{n} projects}}. If you continue, they are deleted.       |
| `sessionOtherTracks(n)`   | Thiết bị này còn {n} mục nhật ký chưa gửi của tài khoản trước. Nếu tiếp tục, chúng sẽ bị xóa.                | This device holds {n, plural, =1{1 unsent track entry} other{{n} unsent track entries}} from the earlier account. If you continue, they are deleted.  |
| `sessionOtherBack`        | Đăng nhập tài khoản trước                                                                                    | Sign in to the earlier account                                                                                                                        |
| `sessionOtherDiscard`     | Xóa và tiếp tục                                                                                              | Delete and continue                                                                                                                                   |
| `reauthTitle`             | Xác nhận đây là bạn                                                                                          | Confirm it's you                                                                                                                                      |
| `reauthBody`              | Thao tác này cần bạn đăng nhập lại. Trình duyệt sẽ mở aboutme.vn; khi bạn quay lại, thao tác sẽ tự hoàn tất. | This needs you to sign in again. Your browser opens aboutme.vn, and the action finishes by itself when you come back.                                 |
| `reauthContinue`          | Mở trình duyệt                                                                                               | Open browser                                                                                                                                          |
| `reauthWrongAccount`      | Bạn đã đăng nhập bằng tài khoản khác trong trình duyệt. Hãy thử lại với tài khoản này.                       | You signed in to a different account in the browser. Try again with this account.                                                                     |
| `reauthFailed`            | Chưa xác nhận được. Hãy thử lại.                                                                             | Couldn't confirm. Try again.                                                                                                                          |

## Sharing

### App only

Copy link is `publishCopyLink` on the
[publish page](mobile-app-copy-publish.md#publish).

| Key                      | Vietnamese                                                                       | English                                                                                  |
| ------------------------ | -------------------------------------------------------------------------------- | ---------------------------------------------------------------------------------------- |
| `listShare`              | Chia sẻ                                                                          | Share                                                                                    |
| `shareTitle`             | Chia sẻ CV                                                                       | Share resume                                                                             |
| `shareOpenPage`          | Mở trang công khai                                                               | Open the public page                                                                     |
| `shareLinkCopied`        | Đã sao chép liên kết                                                             | Link copied                                                                              |
| `shareLink`              | Chia sẻ liên kết                                                                 | Share the link                                                                           |
| `sharePdf`               | Chia sẻ PDF                                                                      | Share the PDF                                                                            |
| `sharePreparingPdf`      | Đang chuẩn bị PDF…                                                               | Preparing the PDF…                                                                       |
| `sharePdfFailed`         | Chưa tạo được PDF. Hãy thử lại.                                                  | Couldn't make the PDF. Try again.                                                        |
| `sharePdfSave`           | Lưu PDF vào máy                                                                  | Save PDF to this phone                                                                   |
| `sharePdfSaveDone`       | Đã lưu PDF.                                                                      | PDF saved.                                                                               |
| `sharePdfSaveFailed`     | Chưa lưu được PDF. Hãy thử lại hoặc chọn nơi khác.                               | Couldn't save the PDF. Try again or choose another place.                                |
| `sharePdfNotLatestTitle` | PDF chưa có thay đổi mới nhất                                                    | The PDF doesn't have your latest edits                                                   |
| `sharePdfNotLatestBody`  | Một số thay đổi chưa được lưu. Bạn có thể chia sẻ bản đã lưu, hoặc chờ lưu xong. | Some changes aren't saved yet. You can share the saved version, or wait until they save. |
| `sharePdfSaved`          | Chia sẻ bản đã lưu                                                               | Share the saved version                                                                  |
| `shareNotPublicTitle`    | CV này chưa công khai                                                            | This resume isn't public                                                                 |
| `shareNotPublicBody`     | Chưa có liên kết để chia sẻ. Bạn vẫn có thể gửi PDF.                             | There is no link to share yet. You can still send the PDF.                               |
| `shareDraftPdfNote`      | Người nhận tệp PDF đọc được nội dung dù CV chưa công khai.                       | Whoever gets the PDF can read it, even though the resume isn't public.                   |
| `shareSignInNote`        | Người xem phải đăng nhập mới xem được trang này.                                 | Viewers must sign in to see this page.                                                   |
| `shareGoPublish`         | Mở phần xuất bản                                                                 | Open publish settings                                                                    |

## Settings

### App only

| Key                         | Vietnamese                                                                                                                   | English                                                                                                                   |
| --------------------------- | ---------------------------------------------------------------------------------------------------------------------------- | ------------------------------------------------------------------------------------------------------------------------- |
| `settingsAccount`           | Tài khoản                                                                                                                    | Account                                                                                                                   |
| `settingsDisplay`           | Hiển thị                                                                                                                     | Display                                                                                                                   |
| `settingsLanguageNote`      | Chỉ đổi ngôn ngữ của ứng dụng, không đổi ngôn ngữ CV.                                                                        | Changes the app's language only, not your resumes'.                                                                       |
| `settingsTheme`             | Giao diện                                                                                                                    | Theme                                                                                                                     |
| `settingsThemeSystem`       | Theo thiết bị                                                                                                                | Match device                                                                                                              |
| `settingsThemeLight`        | Sáng                                                                                                                         | Light                                                                                                                     |
| `settingsThemeDark`         | Tối                                                                                                                          | Dark                                                                                                                      |
| `settingsSecurity`          | Bảo mật                                                                                                                      | Security                                                                                                                  |
| `settingsSecurityOnWeb`     | Mật khẩu, xác minh hai bước và phương thức đăng nhập                                                                         | Password, two-step verification and sign-in methods                                                                       |
| `settingsSecurityOnWebNote` | Đổi trên web, vì các cài đặt này quyết định cách mọi thiết bị đăng nhập.                                                     | Change these on the web, because they decide how every device signs in.                                                   |
| `settingsAssistants`        | Trợ lý AI                                                                                                                    | AI assistants                                                                                                             |
| `settingsExportNote`        | Tệp dữ liệu được tạo trên web.                                                                                               | The data file is made on the web.                                                                                         |
| `settingsAbout`             | Giới thiệu và giấy phép                                                                                                      | About and licences                                                                                                        |
| `signOutTitle`              | Đăng xuất khỏi ứng dụng?                                                                                                     | Sign out of the app?                                                                                                      |
| `signOutBody`               | Dữ liệu CV lưu trên thiết bị này sẽ bị xóa. CV của bạn vẫn còn trên aboutme.vn.                                              | The resume data kept on this device is removed. Your resumes stay on aboutme.vn.                                          |
| `signOutUnsent(count)`      | {count} CV còn thay đổi chưa gửi. Nếu đăng xuất, các thay đổi đó sẽ mất.                                                     | {count, plural, =1{1 resume has} other{{count} resumes have}} unsent changes. If you sign out, they are lost.             |
| `signOutUnsentProjects(n)`  | {n} dự án còn thay đổi chưa gửi. Nếu đăng xuất, các thay đổi đó sẽ mất.                                                      | {n, plural, =1{1 project has} other{{n} projects have}} unsent changes. If you sign out, they are lost.                   |
| `signOutUnsentTracks(n)`    | {n} mục nhật ký chưa được gửi. Nếu đăng xuất, các mục đó sẽ mất.                                                             | {n, plural, =1{1 track entry has} other{{n} track entries have}} not been sent. If you sign out, they are lost.           |
| `signOutStay`               | Ở lại                                                                                                                        | Stay                                                                                                                      |
| `signOutBrowserNote`        | Trình duyệt trên thiết bị này có thể vẫn đang đăng nhập aboutme.vn.                                                          | The browser on this device may still be signed in to aboutme.vn.                                                          |
| `signOutManageOnWeb`        | Quản lý thiết bị trên web                                                                                                    | Manage devices on the web                                                                                                 |
| `signOutOfflineNote`        | Bạn đang không có kết nối, nên phiên trên máy chủ sẽ tự hết hạn. Bạn cũng có thể kết thúc nó từ danh sách thiết bị trên web. | You're offline, so the session on the server ends by its own expiry. You can also end it from the device list on the web. |
| `signOutKeptOnDevice`       | Thiết bị này chưa xóa được thông tin đăng nhập đã lưu. Ứng dụng sẽ không dùng lại và sẽ thử xóa khi mở lần sau.              | This device couldn't delete the stored sign-in. The app won't use it again and tries to delete it the next time it opens. |

### Devices, same as the web: `settingsCopy` in `settings.ts`, prefix `devices`

| Key                                   | Vietnamese                                     | English                                   |
| ------------------------------------- | ---------------------------------------------- | ----------------------------------------- |
| `devicesDevices`                      | Thiết bị đã đăng nhập                          | Signed-in devices                         |
| `devicesUnknownDevice`                | Thiết bị không xác định                        | Unknown device                            |
| `devicesUserAgentUnknown`             | Trình duyệt không xác định                     | Unknown browser                           |
| `devicesUserAgentOn(browser, system)` | {browser} trên {system}                        | {browser} on {system}                     |
| `devicesCurrentDevice`                | Thiết bị này                                   | This device                               |
| `devicesLastSeen(time)`               | Hoạt động lần cuối {time}                      | Last seen {time}                          |
| `devicesLogOut`                       | Đăng xuất                                      | Log out                                   |
| `devicesLogOutEverywhere`             | Đăng xuất khỏi mọi nơi                         | Log out everywhere                        |
| `devicesRevokeFailed`                 | Không thể thu hồi phiên đó. Hãy thử lại.       | Could not revoke that session. Try again. |
| `devicesLogOutEverywhereFailed`       | Không thể đăng xuất khỏi mọi nơi. Hãy thử lại. | Could not log out everywhere. Try again.  |

### Devices, app only

| Key                    | Vietnamese                                                        | English                                                  |
| ---------------------- | ----------------------------------------------------------------- | -------------------------------------------------------- |
| `devicesApp(platform)` | Ứng dụng aboutme trên {platform}                                  | aboutme app on {platform}                                |
| `devicesEndThisTitle`  | Đăng xuất thiết bị này?                                           | Sign out this device?                                    |
| `devicesEndAllTitle`   | Đăng xuất khỏi mọi nơi?                                           | Log out everywhere?                                      |
| `devicesEndAllBody`    | Mọi trình duyệt và ứng dụng, kể cả ứng dụng này, sẽ bị đăng xuất. | Every browser and app, this one included, is signed out. |
| `devicesEnded`         | Đã đăng xuất thiết bị đó.                                         | That device was signed out.                              |
| `devicesLoadFailed`    | Không tải được danh sách thiết bị.                                | Couldn't load your devices.                              |

### Connected agents, same as the web: `agentSettingsCopy` in `agent-settings.ts`, prefix `agents`

The two track permissions come from the [tracks page design](tracks.md#consent),
and `agentsRevokeDescriptionReview` from
[review on other screens](proposed-changes-surfaces.md#connected-ai-assistants).

| Key                             | Vietnamese                                                                                                                                                                           | English                                                                                                                                                                                                       |
| ------------------------------- | ------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------ | ------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- |
| `agentsTitle`                   | Trợ lý AI đã kết nối                                                                                                                                                                 | Connected AI assistants                                                                                                                                                                                       |
| `agentsLoading`                 | Đang tải trợ lý AI đã kết nối…                                                                                                                                                       | Loading connected AI assistants…                                                                                                                                                                              |
| `agentsUnavailable`             | Không tải được danh sách trợ lý AI đã kết nối. Hãy thử lại.                                                                                                                          | Couldn't load your connected AI assistants. Try again.                                                                                                                                                        |
| `agentsEmptyTitle`              | Chưa có trợ lý AI nào được kết nối.                                                                                                                                                  | No connected AI assistants.                                                                                                                                                                                   |
| `agentsEmptyDescription`        | Trợ lý AI kết nối qua MCP sau khi bạn cấp quyền.                                                                                                                                     | AI assistants connect through MCP after you approve access.                                                                                                                                                   |
| `agentsGuideLink`               | Xem cách kết nối trợ lý AI                                                                                                                                                           | See how to connect an AI assistant                                                                                                                                                                            |
| `agentsScopesResumesRead`       | Đọc CV                                                                                                                                                                               | Read resumes                                                                                                                                                                                                  |
| `agentsScopesResumesWrite`      | Chỉnh sửa CV                                                                                                                                                                         | Write resumes                                                                                                                                                                                                 |
| `agentsScopesProjectsRead`      | Đọc dự án                                                                                                                                                                            | Read projects                                                                                                                                                                                                 |
| `agentsScopesProjectsWrite`     | Chỉnh sửa dự án                                                                                                                                                                      | Write projects                                                                                                                                                                                                |
| `agentsScopesTracksRead`        | Đọc nhật ký                                                                                                                                                                          | Read tracks                                                                                                                                                                                                   |
| `agentsScopesTracksWrite`       | Chỉnh sửa nhật ký                                                                                                                                                                    | Write tracks                                                                                                                                                                                                  |
| `agentsCreated`                 | Đã tạo ngày                                                                                                                                                                          | Created                                                                                                                                                                                                       |
| `agentsLastUsed`                | Dùng lần cuối vào                                                                                                                                                                    | Last used                                                                                                                                                                                                     |
| `agentsNeverUsed`               | Chưa từng dùng                                                                                                                                                                       | Last used Never                                                                                                                                                                                               |
| `agentsRevoke`                  | Thu hồi                                                                                                                                                                              | Revoke                                                                                                                                                                                                        |
| `agentsRevokeTitle`             | Thu hồi quyền truy cập                                                                                                                                                               | Revoke access                                                                                                                                                                                                 |
| `agentsRevokeDescription`       | Thu hồi quyền truy cập của trợ lý AI này?                                                                                                                                            | Revoke this assistant's access?                                                                                                                                                                               |
| `agentsRevokeDescriptionReview` | Thu hồi quyền truy cập của trợ lý AI này? Các thay đổi trợ lý đã đề xuất và còn chờ bạn xem lại sẽ bị hủy.                                                                           | Revoke this assistant's access? Changes it proposed that still wait for your review are discarded.                                                                                                            |
| `agentsRevokeConfirm`           | Thu hồi quyền truy cập                                                                                                                                                               | Revoke access                                                                                                                                                                                                 |
| `agentsDisconnected`            | Đã ngắt kết nối, còn thay đổi đang chờ                                                                                                                                               | Disconnected, changes waiting                                                                                                                                                                                 |
| `agentsWithdraw`                | Hủy các thay đổi                                                                                                                                                                     | Withdraw changes                                                                                                                                                                                              |
| `agentsWithdrawTitle`           | Hủy các thay đổi đang chờ?                                                                                                                                                           | Withdraw the waiting changes?                                                                                                                                                                                 |
| `agentsWithdrawDescription`     | Trợ lý AI này đã tự ngắt kết nối. Nếu muốn giữ lại thay đổi nào, hãy mở CV hoặc dự án để chấp nhận trước; hủy ở đây sẽ xóa mọi thay đổi còn chờ và đưa trợ lý ra khỏi danh sách này. | This assistant disconnected itself. If you want to keep any waiting changes, open the resume or project to accept them first; withdrawing here discards all of them and removes the assistant from this list. |

### Connected agents, app only

| Key                | Vietnamese | English  |
| ------------------ | ---------- | -------- |
| `agentsHost(host)` | ({host})   | ({host}) |

### Privacy and account deletion, same as the web: `privacySettingsCopy` in `privacy-settings.ts`, prefix `privacy`

| Key                                 | Vietnamese                                                                                                           | English                                                                                                       |
| ----------------------------------- | -------------------------------------------------------------------------------------------------------------------- | ------------------------------------------------------------------------------------------------------------- |
| `privacyTitle`                      | Quyền riêng tư                                                                                                       | Privacy                                                                                                       |
| `privacyExportTitle`                | Tải dữ liệu của bạn                                                                                                  | Download your data                                                                                            |
| `privacyDeleteTitle`                | Xóa tài khoản                                                                                                        | Delete account                                                                                                |
| `privacyDeleteDescription`          | Thao tác này xóa vĩnh viễn tài khoản và CV của bạn.                                                                  | This permanently deletes your account and resumes.                                                            |
| `privacyDeleteAction`               | Xóa tài khoản của tôi                                                                                                | Delete my account                                                                                             |
| `privacyDeleteDialogTitle`          | Xóa tài khoản của bạn?                                                                                               | Delete your account?                                                                                          |
| `privacyDeletionDisclosure`         | Quyền truy cập kết thúc ngay. Mục tiêu là xóa tệp riêng tư trong vòng 24 giờ. Bản sao lưu hết hạn theo lịch 30 ngày. | Access ends immediately. Private-media removal targets 24 hours. Backup copies expire on the 30-day schedule. |
| `privacyDeleteConfirmInput`         | Nhập DELETE để xóa vĩnh viễn tài khoản của bạn                                                                       | Type DELETE to permanently delete your account                                                                |
| `privacyDeleteErrorSessionRequired` | Phiên đăng nhập đã kết thúc. Hãy đăng nhập lại.                                                                      | Your session ended. Sign in again.                                                                            |
| `privacyDeleteErrorAccountChanged`  | Tài khoản của bạn đã thay đổi. Hãy xem lại rồi thử lại.                                                              | Your account changed. Review it and try again.                                                                |
| `privacyDeleteErrorRateLimited`     | Bạn đã thử quá nhiều lần. Hãy thử lại sau.                                                                           | Too many attempts. Try again later.                                                                           |
| `privacyDeleteErrorUnavailable`     | Không thể xóa tài khoản lúc này. Hãy thử lại.                                                                        | Account deletion is temporarily unavailable. Try again.                                                       |
| `privacyChecking`                   | Đang kiểm tra…                                                                                                       | Checking…                                                                                                     |

### Account deletion and about, app only

| Key                            | Vietnamese                                           | English                                        |
| ------------------------------ | ---------------------------------------------------- | ---------------------------------------------- |
| `deleteAccountUnsent`          | Thay đổi chưa gửi trên thiết bị này cũng bị xóa.     | Unsent changes on this device are deleted too. |
| `deleteAccountDoneTitle`       | Tài khoản đã được xóa                                | Your account is deleted                        |
| `deleteAccountDoneAction`      | Về màn hình bắt đầu                                  | Back to start                                  |
| `aboutVersion(version, build)` | Phiên bản {version} ({build})                        | Version {version} ({build})                    |
| `aboutFree`                    | aboutme miễn phí và là mã nguồn mở.                  | aboutme is free and open source.               |
| `aboutNoTracking`              | Ứng dụng không có quảng cáo, phân tích hay theo dõi. | The app has no ads, analytics or tracking.     |
| `aboutSource`                  | Mã nguồn (AGPL-3.0)                                  | Source code (AGPL-3.0)                         |
| `aboutLicences`                | Giấy phép phần mềm và phông chữ                      | Software and font licences                     |
