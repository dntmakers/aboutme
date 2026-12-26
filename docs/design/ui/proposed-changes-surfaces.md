# Review on other screens

Where reviewed changes appear outside the editor's
[Proposed changes panel](proposed-changes.md): the resume list, the project
library, the publish dialog's review setting, the project editor, and the
connected AI assistants in Settings. Each shows only
[while the review flag is on](proposed-changes.md#when-it-shows). The
[change review design](../change-review.md#review) owns the rules.

## Resume list

A resume with changes waiting shows its count on its paper card
([resume list](shell-and-editor.md#authenticated-chrome-and-editor)), between
the updated time and the state mark:

- a link to `/app/resumes/{id}?panel=proposals`, which opens the editor on the
  panel: a 16 px `FileDiff` icon and `resumeList.pending(n)` at 14 px weight 600
  in `--link`, 6 px between them, underlined on hover and focus. On the paper
  surface `--link` is `#4336C9`, 8.05:1 on white in both themes;
- at least 32 px high, 44 px under `pointer: coarse`, so a thumb does not fall
  through to the card's own link. It sits above that link and is only as wide as
  its text, so the rest of the card still opens the editor as before;
- its name is `resumeList.pendingName(n, title)`. Above 99 it reads “99+”.

The count is `pendingChangeCount`: stored changes, pending and stale together.
The panel joins related changes into one card
([panel](proposed-changes.md#panel)), so this count can be higher than the
panel's. It arrives with the list read and changes when the list is read again;
the page opens no stream for it. With no changes waiting the card is unchanged.
A card that is saving, or whose rename is held, keeps the link.

## Project library

A library project with proposals waiting shows its count in its row
([project list](projects.md#project-list)), under the role line:

- a link to `/app/projects/{id}#project-proposals`: a 16 px `FileDiff` icon and
  `projects.pending(n)` at 14 px weight 600 in `--link`, underlined on hover and
  focus, above the row's own link, with the resume card's target sizes;
- its name is `projects.pendingName(n, name)`.

Below 640 px it keeps its place in the stacked row, after the role. The header
count “3 / 30” is unchanged.

## Review setting

The publish dialog
([shell](shell-and-editor.md#authenticated-chrome-and-editor)) gains one switch,
Review assistant changes, last in Publish options, after the showcase block,
under a `--border` top rule with 12 px above it. It is a `SwitchField` with
`name="assistantReview"` and `data-action="publish-assistant-review"`, on in the
main color.

- It shows the stored setting, on for every resume until the owner turns it off.
- Like PDF download, it is disabled until Public resume is on, and `needsPublic`
  then takes the place of its help text. Turning Public resume off never changes
  it, so a resume published again keeps the owner's choice.
- Its help text is `help`. While the review capability is off the dialog never
  sends the setting. Otherwise it is sent with the dialog's primary action, only
  when it differs from the stored value, and saved with the other options.
  Nothing is sent when the switch moves.
- When the owner moves it from on to off, a `--surface-mist` note with a 10 px
  radius appears under it: `offWarning`, then `offWaiting(n)` when changes wait.
  The note leaves when the switch goes back on. It is a note, not an alert: the
  choice is the owner's.

Turning it off while changes wait:

1. The waiting changes stay. Each keeps Accept, Reject or Dismiss and still
   expires on its own date. None is accepted or discarded by the setting.
2. From the save on, an assistant's write to this resume saves directly and is
   public at once, and the assistant can again upload a photo and delete the
   resume.
3. The panel says so above its cards with `reviewOffNote`
   ([panel](proposed-changes.md#panel)), and its empty state reads `emptyOff`
   with Open publish settings.
4. Turning it on again sends later writes to proposals. Changes that waited are
   checked for staleness as always, so a direct write made meanwhile to the same
   place leaves its card stale.

Turning review off or on needs no recent sign-in
([proposal contract](../proposal-contract.md#flag-and-setting)).

Unpublishing has the same effect as 1 and 2 while the resume stays unpublished,
and the panel reads `unpublishedNote`.

## Project editor

When a library project has proposals, `/app/projects/{id}`
([project editor](projects.md#project-editor)) shows a Proposed changes section
above Text, under the page's notices, with `id="project-proposals"`. The section
is absent when none wait. It has the section heading `title` at 20/1.4 weight
700 and one card per assistant, 12 px apart, built from the
[card forms](proposed-changes-cards.md#forms):

1. the meta line: a 16 px `Bot` icon, the assistant's name and the time, as on a
   resume card, then `expires(days)` or `expiresToday` and, when the assistant's
   grant no longer exists, “ · ” and `disconnected`;
2. the lead: `leadUpdate(name)` or `leadDelete(name)`, or
   `leadStale(name, kind)` on a stale card;
3. for an update, `changedFields(n)`, then one part per field that differs
   between the saved project and the proposed one, in the form's order:
   - Name, Role, Summary and Outcome as plain fields and Description as rich
     text, each headed by its language when the project has more than one
     (“Tiếng Việt · Mô tả”);
   - Dates, Repository link and Demo link as short rows;
   - Technologies as two tag lists, added tags as `ins` with the changed-block
     bar and removed tags as struck `del`, then a hidden `itemSummary`;
   - `languageAdded` with that language's fields as a field list,
     `languageRemoved` with the fields it deletes under the closed
     `languageRemovedShow` disclosure, since a project keeps no history to read
     them from later, and `defaultLanguage` as a short row. Fields that do not
     differ are not shown. The address (`projects.addressLabel`) is a short row
     too, since an update can rename the project and move its public address.
     The evidence is not part of a proposal;
4. for a pending delete, `projects.deleteLinked(count)` when resumes link the
   project;
5. the effect, weight 600: `publicEffect(n, titles)` naming the public resumes
   that show the project, `deleteEffect(n, titles)` for a delete, whose pages
   stop instead of changing, else `privateEffect`; then `noUndo` in muted text,
   and `several` when two or more cards are pending. A stale card leaves the
   effect out;
6. Accept (main pill) and Reject (outline pill), or Dismiss alone on a stale
   card, which reads `stale` with the proposed values under `staleShow`, or
   `staleUnreadable` when the server can no longer read the update.

New content shows in the
[source block](../proposal-sources.md#on-the-review-screen) between the fields
and the effect.

Deleting the project, by the owner or by an accepted proposal, closes its other
proposals.

The section reads its proposals with the page, after each of its own actions,
and after every save of the form. Loading shows one 96 px skeleton card; a
failed read shows an error `StatusBanner` with `loadFailed` and Try again, and
never blocks the form.

The section sits above the form, so a new version of the project never replaces
it. When focus goes to another card after an accept, the section's polite status
reads the banner's text.

While a card is pending, Accept is `aria-disabled`, described by
`acceptBlockedDirty`, while the form has unsaved changes or a save is in flight,
so the owner compares against what is saved. Pressing it then shows
`acceptBlockedDirty` under the card's buttons. Accept sends the proposal with
its sequence number, the project revision the page loaded, and a new idempotency
key. Accepting a delete opens the page's Delete confirmation, with its
reauthentication step ([project editor](projects.md#project-editor)); confirming
there sends the accept. Accepting an update that changes the address can answer
`403 reauth_required` and uses the same step as changing the address. That
dialog is titled `projects.proposalAddressTitle`, because confirming it applies
the whole proposal, and shows the locked address without its format hint.

| Outcome                      | What the page does                                                                                                                                                                                         |
| ---------------------------- | ---------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- |
| In flight                    | The pressed button reads `accepting`, `rejecting` or `dismissing`; the section's buttons and Save are disabled                                                                                             |
| Accepted update              | The form takes the returned project and its revision, the save state reads Saved, the card leaves, and a success `StatusBanner` reads `accepted` or `acceptedPublic(n)`                                    |
| Accepted delete              | The page returns to the list, which shows `deletedByAccept(name)` in a success `StatusBanner`                                                                                                              |
| Rejected or dismissed        | The card leaves; a polite status reads `rejected` or `dismissed`; the project and the form do not change                                                                                                   |
| `409 proposal_changed`       | Nothing is saved; the section reloads; the card shows `changed` with the `updatedTag`                                                                                                                      |
| `409 proposal_stale`         | Nothing is saved; the section reloads; the card turns stale and shows `staleNow`                                                                                                                           |
| Project revision mismatch    | The page reloads the project as for any save, then the section; the card shows `staleNow` if the proposal no longer applies                                                                                |
| `422 document_invalid`       | Nothing is saved; the card shows `invalid` and keeps both buttons. A project answer carries no issue paths                                                                                                 |
| `404 project_not_found`      | The proposal or project is missing: the section reloads and shows `gone`; a missing project shows the page's not-found panel. A closed, expired or decided proposal answers `409 proposal_changed` instead |
| `reauth_required`            | The Delete confirmation, or the change-address step for a rename, reauthenticates, with any second factor in a new tab, then repeats once                                                                  |
| Network failure or no answer | The card shows `network`; the pressed button reads Try again and resends the same request                                                                                                                  |
| Rate limited or unavailable  | The card shows `busy`; nothing is retried automatically                                                                                                                                                    |
| Session lost                 | The page's sign-in path; nothing is resent on its own                                                                                                                                                      |

After a card leaves, focus moves to the next card's first line, else the
section's banner, else the page heading. When the confirmation closes on a
failure the card shows, focus moves to the card's Accept, or to its first line
while Accept cannot be pressed. Alerts on a card are `role="alert"`. Cards use
the panel's card values: a 1 px `--border` edge, 10 px radius, 16 px padding, 12
px below 640 px, where Accept and Reject are 40 px high and share the row; they
are 44 px under `pointer: coarse`. In the 48 rem column Current and Proposed sit
side by side from 640 px and stack below it. Nothing overflows from 320 px.

## Connected AI assistants

Settings lists each assistant with its permissions, the dates it was connected
and last used in the browser's time zone, and one action. The visible label is
short, so its accessible name is `revokeName(name)` or `withdrawName(name)`, and
the confirmation names the assistant too. When the request fails, the dialog
stays open and shows `actionFailed` above its buttons, where the person is
looking.

Revoking an assistant withdraws its waiting proposals
([lifetime](../change-review.md#lifetime)). The revoke dialog in Settings says
so: `agentSettings.revokeDescription` becomes `revokeDescriptionReview`.

An assistant that disconnected itself stays listed while its proposals wait
(`connected: false`). The list holds at most 20: ten connected and ten
disconnected. A disconnected row differs in three ways:

- `disconnected` shows under the name at 14 px weight 600, with no icon or
  color;
- its button reads `withdraw`, and its dialog `withdrawTitle`,
  `withdrawDescription` and `withdraw`;
- confirming sends the same request as Revoke. On success, or when it was
  already gone, the list is read again and the row leaves.

When a row leaves this way or after a revoke, focus moves to the section
heading, because the button that opened the dialog is gone.

## Copy

`resumeList`, `projects`, `publish.review`, `agentSettings`, and a new
`projectProposals` catalog. `projectProposals` reuses `accept`, `reject`,
`dismiss`, their busy forms, `changed`, `gone`, `network`, `busy`, `failed`,
`staleShow`, `staleUnreadable` and `updatedTag` from `editorProposals`, and the
field labels of `projects`. English uses the singular for one.

| Key                                     | Vietnamese                                                                                                                                                               | English                                                                                                                                                                                        |
| --------------------------------------- | ------------------------------------------------------------------------------------------------------------------------------------------------------------------------ | ---------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- |
| `resumeList.pending(n)`                 | {n} thay đổi chờ xem lại                                                                                                                                                 | {n} changes to review                                                                                                                                                                          |
| `resumeList.pendingName(n, title)`      | {n} thay đổi chờ xem lại trong {title}                                                                                                                                   | {n} changes to review in {title}                                                                                                                                                               |
| `projects.pending(n)`                   | {n} đề xuất chờ xem lại                                                                                                                                                  | {n} proposals to review                                                                                                                                                                        |
| `projects.pendingName(n, name)`         | {n} đề xuất chờ xem lại cho {name}                                                                                                                                       | {n} proposals to review for {name}                                                                                                                                                             |
| `publish.review.label`                  | Xem lại thay đổi của trợ lý AI                                                                                                                                           | Review assistant changes                                                                                                                                                                       |
| `publish.review.help`                   | Thay đổi của trợ lý chờ bạn chấp nhận rồi mới lên trang công khai. Trợ lý cũng không tải ảnh lên hay xóa được CV này. Chỉnh sửa của bạn vẫn lưu ngay.                    | An AI assistant's changes reach the public page only after you accept them. Assistants also can't upload a photo or delete this resume. Your own edits still save at once.                     |
| `publish.review.needsPublic`            | Chỉ áp dụng khi bật CV công khai. Với bản nháp, trợ lý lưu thay đổi trực tiếp.                                                                                           | Applies only while Public resume is on. On a draft, AI assistants save changes directly.                                                                                                       |
| `publish.issue.disabled`                | Một tùy chọn vừa thay đổi hiện không dùng được. Tải lại trang rồi thử lại.                                                                                               | An option you changed is not available right now. Reload the page and try again.                                                                                                               |
| `publish.review.offWarning`             | Khi tắt, trợ lý lưu thay đổi thẳng lên CV đang công khai và người xem thấy ngay. Trợ lý cũng có thể đổi ảnh hoặc xóa CV này.                                             | With this off, an AI assistant saves changes straight to the public resume, and visitors see them at once. An assistant can also replace the photo or delete this resume.                      |
| `publish.review.offWaiting(n)`          | {n} thay đổi đang chờ vẫn ở lại để bạn xem. Chúng không tự được chấp nhận.                                                                                               | {n} waiting changes stay for you to review. They are not accepted for you.                                                                                                                     |
| `agentSettings.title`                   | Trợ lý AI đã kết nối                                                                                                                                                     | Connected AI assistants                                                                                                                                                                        |
| `agentSettings.loading`                 | Đang tải trợ lý AI đã kết nối…                                                                                                                                           | Loading connected AI assistants…                                                                                                                                                               |
| `agentSettings.unavailable`             | Không tải được danh sách trợ lý AI đã kết nối. Hãy thử lại.                                                                                                              | Couldn't load your connected AI assistants. Try again.                                                                                                                                         |
| `agentSettings.emptyTitle`              | Chưa có trợ lý AI nào được kết nối.                                                                                                                                      | No connected AI assistants.                                                                                                                                                                    |
| `agentSettings.emptyDescription`        | Trợ lý kết nối qua MCP sau khi bạn cấp quyền.                                                                                                                            | An assistant connects through MCP after you approve access.                                                                                                                                    |
| `agentSettings.neverUsed`               | Chưa từng dùng                                                                                                                                                           | Never used                                                                                                                                                                                     |
| `agentSettings.revokeName(name)`        | Thu hồi quyền truy cập của {name}                                                                                                                                        | Revoke {name}'s access                                                                                                                                                                         |
| `agentSettings.revokeDescription(name)` | Thu hồi quyền truy cập của {name}?                                                                                                                                       | Revoke {name}'s access?                                                                                                                                                                        |
| `agentSettings.actionFailed`            | Chưa thực hiện được. Hãy thử lại.                                                                                                                                        | That didn't work. Try again.                                                                                                                                                                   |
| `agentSettings.revokeDescriptionReview` | Thu hồi quyền truy cập của {name}? Các thay đổi trợ lý đã đề xuất và còn chờ bạn xem lại sẽ bị hủy.                                                                      | Revoke {name}'s access? Changes it proposed that still wait for your review are discarded.                                                                                                     |
| `agentSettings.disconnected`            | Đã ngắt kết nối, còn thay đổi đang chờ                                                                                                                                   | Disconnected, changes waiting                                                                                                                                                                  |
| `agentSettings.lookFirst`               | Xem các thay đổi này trong [CV] hoặc [Dự án] trước khi hủy.                                                                                                              | Look at them in [Resumes] or [Projects] before you withdraw them.                                                                                                                              |
| `agentSettings.withdraw`                | Hủy các thay đổi                                                                                                                                                         | Withdraw changes                                                                                                                                                                               |
| `agentSettings.withdrawName(name)`      | Hủy các thay đổi của {name}                                                                                                                                              | Withdraw changes from {name}                                                                                                                                                                   |
| `agentSettings.withdrawTitle`           | Hủy các thay đổi đang chờ?                                                                                                                                               | Withdraw the waiting changes?                                                                                                                                                                  |
| `agentSettings.withdrawDescription`     | {name} đã tự ngắt kết nối. Nếu muốn giữ thay đổi nào, hãy mở CV hoặc dự án để chấp nhận trước. Hủy ở đây sẽ bỏ mọi thay đổi còn chờ và đưa trợ lý ra khỏi danh sách này. | {name} disconnected itself. To keep a waiting change, open the resume or project and accept it first. Withdrawing here discards every waiting change and removes the assistant from this list. |
| `title`                                 | Thay đổi được đề xuất                                                                                                                                                    | Proposed changes                                                                                                                                                                               |
| `leadUpdate(name)`                      | {name} đề xuất sửa dự án này. Dự án giữ nguyên cho đến khi bạn chấp nhận.                                                                                                | {name} proposed changes to this project. It stays as it is until you accept.                                                                                                                   |
| `leadDelete(name)`                      | {name} đề xuất xóa dự án này. Dự án vẫn còn cho đến khi bạn chấp nhận.                                                                                                   | {name} proposed deleting this project. It stays until you accept.                                                                                                                              |
| `leadStale(name, kind)`                 | {name} đã đề xuất sửa dự án này. · {name} đã đề xuất xóa dự án này.                                                                                                      | {name} proposed changes to this project. · {name} proposed deleting this project.                                                                                                              |
| `changedFields(n)`                      | {n} trường thay đổi                                                                                                                                                      | {n} fields change                                                                                                                                                                              |
| `languageAdded(language)`               | Thêm ngôn ngữ {language}                                                                                                                                                 | Add the language {language}                                                                                                                                                                    |
| `languageRemoved(language)`             | Bỏ ngôn ngữ {language} và toàn bộ nội dung bằng ngôn ngữ này                                                                                                             | Remove {language} and its text                                                                                                                                                                 |
| `languageRemovedShow`                   | Xem nội dung sẽ bị xóa                                                                                                                                                   | Show the text to be deleted                                                                                                                                                                    |
| `defaultLanguage`                       | Ngôn ngữ mặc định                                                                                                                                                        | Default language                                                                                                                                                                               |
| `deleteEffect(n, titles)`               | Dự án đang hiện trên {n} CV công khai ({titles}). Khi bạn chấp nhận, trang dự án ở đó ngừng hoạt động ngay.                                                              | This project is shown on {n} public resumes ({titles}). When you accept, its pages there stop working at once.                                                                                 |
| `publicEffect(n, titles)`               | Dự án đang hiện trên {n} CV công khai ({titles}). Khi bạn chấp nhận, trang dự án ở các CV đó đổi ngay.                                                                   | This project is shown on {n} public resumes ({titles}). When you accept, its page on them changes at once.                                                                                     |
| `privateEffect`                         | Dự án chưa hiện trên CV công khai nào, nên chỉ bạn thấy thay đổi.                                                                                                        | No public resume shows this project, so only you see the change.                                                                                                                               |
| `noUndo`                                | Dự án không có lịch sử phiên bản, nên hãy đọc kỹ trước khi chấp nhận.                                                                                                    | Projects keep no version history, so read this carefully before you accept.                                                                                                                    |
| `several`                               | Chấp nhận một đề xuất sẽ làm các đề xuất khác cho dự án này không còn áp dụng được.                                                                                      | Accepting one proposal makes the others for this project no longer apply.                                                                                                                      |
| `acceptBlockedDirty`                    | Hãy lưu hoặc bỏ các thay đổi của bạn trước khi chấp nhận.                                                                                                                | Save or discard your own changes before accepting.                                                                                                                                             |
| `projects.proposalAddressTitle`         | Xác nhận chấp nhận đề xuất và đổi địa chỉ                                                                                                                                | Confirm the proposal and the address change                                                                                                                                                    |
| `stale`, `staleNow`                     | Không còn áp dụng được: dự án đã thay đổi sau khi trợ lý đề xuất. · Chưa chấp nhận được: dự án đã thay đổi sau khi trợ lý đề xuất. Bạn có thể bỏ qua đề xuất này.        | No longer applies: the project changed after the assistant proposed this. · Couldn't accept: the project changed after the assistant proposed this. You can dismiss it.                        |
| `accepted`, `acceptedPublic(n)`         | Đã chấp nhận. Dự án đã được cập nhật. · Đã chấp nhận. Dự án đã được cập nhật, và {n} CV công khai đang hiển thị nội dung mới.                                            | Accepted. The project is updated. · Accepted. The project is updated, and {n} public resumes now show it.                                                                                      |
| `deletedByAccept(name)`                 | Đã xóa dự án “{name}” theo đề xuất bạn đã chấp nhận.                                                                                                                     | Accepted the proposal and deleted “{name}”.                                                                                                                                                    |
| `rejected`, `dismissed`                 | Đã từ chối đề xuất. Dự án không thay đổi. · Đã bỏ qua đề xuất không còn áp dụng được.                                                                                    | Rejected the proposal. The project didn't change. · Dismissed the proposal that no longer applied.                                                                                             |
| `invalid`                               | Chưa chấp nhận được đề xuất này: nếu áp dụng, dự án sẽ thiếu thông tin bắt buộc hoặc vượt giới hạn cho phép. Dự án không thay đổi.                                       | This proposal can't be accepted: the project would be missing a required field or go over a limit. The project didn't change.                                                                  |
| `loadFailed`                            | Không tải được các đề xuất cho dự án này.                                                                                                                                | Couldn't load the proposals for this project.                                                                                                                                                  |

## Data these screens read

By meaning; the [proposal contract](../proposal-contract.md) names them:

- each resume list item's `pendingChangeCount` and each project list item's
  `pendingProposalCount`;
- the resume's review setting in its metadata, and a publish write that takes
  it;
- for a project: its waiting proposals, each with an identifier, the assistant's
  copied display name, a sequence number, the time, whether it is pending or
  stale, whether it updates or deletes, and for an update the whole proposed
  project;
- accept and reject for one project proposal; accept takes the project revision
  and returns the saved project, or completes the delete under the
  reauthentication a delete needs.

## Components

| File                                           | Holds                                                  |
| ---------------------------------------------- | ------------------------------------------------------ |
| `components/editor/list/ResumePendingMark.vue` | The resume card's count link                           |
| `components/editor/PublishReview.vue`          | The switch, its help and the turning-off note          |
| `components/projects/ProjectProposals.vue`     | The section, its banners and states                    |
| `components/projects/ProjectProposalCard.vue`  | One proposal's lead, parts, effect and actions         |
| `components/projects/projectReview.ts`         | Joins the section to the project page and its editor   |
| `composables/useProjectProposals.ts`           | Read, action, confirmation and focus state             |
| `components/projects/projectProposalParts.ts`  | The saved and proposed project compared field by field |
| `composables/projectProposalsApi.ts`           | List, accept and reject requests and their outcomes    |
| `i18n/project-proposals.ts`                    | The `projectProposals` catalog                         |

The project list's link is a few lines in `ProjectList.vue`. The cards reuse
`ProposalValuePair`, `ProposalRichText`, `ProposalShortRow` and `ProposalObject`
from the [panel's components](proposed-changes-layout.md#components), so
`pages/app/projects/[id].vue` gains only the section's mount and a second
release dialog, which confirms a proposed delete and reauthenticates a proposed
address.

## Decisions

1. The counts are links to where the decision is made, not badges on the shell's
   navigation. The list a person already reads is enough, and the header stays
   as it is at every width.
2. The list counts do not update live. The lists open no stream today, and the
   editor, where the count matters, has the live one.
3. The review switch is disabled until Public resume is on, like its neighbours,
   because it has no effect before; it sits last because it concerns assistants,
   not visitors.
4. Turning review off shows a note and no confirmation dialog. The dialog's
   primary action already confirms the whole form, and the note names what
   changes.
5. A project's proposals are reviewed in the project editor, above the form
   ([change review](../change-review.md#library-project-proposals)), and Accept
   waits until the form is saved, so the comparison is against what readers see.
6. Accepting a delete goes through the page's own Delete confirmation, so one
   dialog and one reauthentication step cover both ways of deleting a project.
