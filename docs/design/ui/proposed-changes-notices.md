# Review notices

The text that tells a person, before they connect an assistant and in the legal
pages, that assistant changes wait for review. It applies the
[change review design](../change-review.md#what-the-assistant-sees) to the
consent screen, the [MCP guide](../mcp-guide.md), the privacy notice and the
Terms. [MCP guide copy](../mcp-guide-copy.md) and the legal catalogs hold the
text shown while the review flag is off; this page holds what replaces it while
the flag is on, and nothing else on those pages changes.

## Reading the flag

- The consent screen reads the review capability with its consent request and
  shows the form when both have settled, so the text under the permissions never
  swaps after it is read.
- The guide, the privacy notice and the Terms are server-rendered and public.
  The web server picks the text during server render from its own runtime
  setting, `CHANGE_REVIEW_ENABLED`, the same name and value the Go server reads.
  The first HTML, a crawler and a reader without scripts all get the text that
  is true, and nothing swaps after load. Only the exact value `true` turns the
  flag-on text on; an unset, blank or other value shows the flag-off text.
- Moving to one of these pages inside the app reads `GET /capabilities` in the
  browser instead, with a 1 second deadline.
- After a server-rendered page hydrates, the browser reads `GET /capabilities`
  once and compares. When the two differ, the page keeps the server-rendered
  text and writes the fixed word `review-capability-mismatch` to the browser
  console, with nothing about the visitor.
- When a capability read fails, each page shows the flag-off text, or keeps the
  text the server rendered. The flag-off text says changes are public at once,
  which promises less than review gives, so the failure never overstates a
  protection.
- A locale toggle swaps language in place and reads nothing again.

## Consent screen

`/authorize` ([shell](shell-and-editor.md#authenticated-chrome-and-editor))
keeps its title, client lines, scope rows and buttons. Under the scope rows:

- `reviewNote` shows when the request includes `resumes:write`, as a paragraph
  in 14 px muted text with `data-testid="consent-review"`;
- `projectsReview` replaces `projectsPublicAtOnce` when the request includes
  `projects:write`.

Both sit above the buttons, 24 px from the scope rows and from each other, and
wrap at every width from 320 px.

| Key (`consent`)  | Vietnamese                                                                                                                                                                                                                                                | English                                                                                                                                                                                                                                  |
| ---------------- | --------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- | ---------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- |
| `reviewNote`     | Với CV đang công khai, thay đổi của trợ lý này chờ bạn chấp nhận trong trình chỉnh sửa rồi mới được lưu, và trợ lý không xóa được CV đó. Với CV chưa công khai, hoặc CV công khai mà bạn đã tắt xem lại, thay đổi được lưu ngay, kể cả khi trợ lý xóa CV. | On a published resume, this assistant's changes wait until you accept them in the editor, and it cannot delete that resume. On an unpublished resume, or one where you turned review off, changes are saved at once, deletions included. |
| `projectsReview` | Thay đổi trên một dự án đang hiện trên CV có bật xem lại cũng chờ bạn chấp nhận. Nếu dự án chỉ hiện trên CV công khai đã tắt xem lại, thay đổi sẽ công khai ngay.                                                                                         | A change to a project shown on a resume with review on also waits until you accept it. If only published resumes with review off show the project, the change is public at once.                                                         |

## MCP guide

The page, its layout and its other text stay as the
[guide design](../mcp-guide.md) has them. These keys of `guideCopy` take the
text below while the flag is on. Item numbers follow
[MCP guide copy](../mcp-guide-copy.md).

| Key                                 | Vietnamese                                                                                                                                                                                                                                                                    | English                                                                                                                                                                                                                                                                       |
| ----------------------------------- | ----------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- | ----------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- |
| `canCannot.can`, item 3             | Sửa nội dung, các mục, bố cục, thông tin cá nhân và giao diện. Với CV đang công khai có bật xem lại, thay đổi chờ bạn chấp nhận.                                                                                                                                              | Edit content, sections, layout, personal details, and styling. On a published resume with review on, the changes wait until you accept them.                                                                                                                                  |
| `canCannot.can`, item 4             | Tải lên, cắt hoặc xóa ảnh chân dung. Với CV đang công khai có bật xem lại, việc cắt và xóa ảnh chờ bạn chấp nhận, còn tải ảnh lên thì bạn tự làm trong trình chỉnh sửa.                                                                                                       | Upload, crop, or remove the photo. On a published resume with review on, a crop or removal waits until you accept it, and you upload a photo yourself in the editor.                                                                                                          |
| `canCannot.can`, item 5             | Xóa CV chưa công khai. CV đang công khai thì chỉ bạn xóa được, trừ khi bạn đã tắt xem lại cho CV đó; khi ấy trợ lý xóa được và đường dẫn công khai cũng bị gỡ.                                                                                                                | Delete an unpublished resume. Only you can delete a published one, unless you turned review off for it; then the assistant can, and its public link comes down.                                                                                                               |
| `canCannot.can`, item 6             | Đọc và chỉnh sửa dự án trong thư viện, và gắn dự án vào CV. Thay đổi trên một dự án đang hiện trên CV có bật xem lại sẽ chờ bạn chấp nhận.                                                                                                                                    | Read and edit the projects in your library and link them to your resumes. A change to a project shown on a resume with review on waits until you accept it.                                                                                                                   |
| `canCannot.can`, new item 7         | Xem những thay đổi do chính trợ lý đề xuất và biết bạn chấp nhận hay từ chối.                                                                                                                                                                                                 | See the changes it proposed itself and whether you accepted or rejected them.                                                                                                                                                                                                 |
| `canCannot.cannot`, new item 6      | Tự chấp nhận thay đổi của mình, tắt chế độ xem lại, hay xem và khôi phục lịch sử CV.                                                                                                                                                                                          | Accept its own proposed changes, turn review off, or read or restore your resume history.                                                                                                                                                                                     |
| `tryRequest.after`                  | Với CV đang công khai có bật xem lại, mở trình chỉnh sửa và chọn **Thay đổi được đề xuất** để chấp nhận hoặc từ chối từng thay đổi; trang công khai chỉ đổi sau khi bạn chấp nhận. Với CV chưa xuất bản, thay đổi được lưu ngay, và bạn tự xuất bản khi sẵn sàng.             | For a published resume with review on, open the editor and choose **Proposed changes** to accept or reject each change; the public page changes only after you accept. For an unpublished resume, changes are saved at once, and you publish it yourself when you are ready.  |
| `privacy.points`, item 5            | Thu hồi bất cứ lúc nào trong [Cài đặt] > Trợ lý AI đã kết nối. Yêu cầu tiếp theo của trợ lý sẽ bị từ chối; các thay đổi đã lưu vẫn còn, còn các thay đổi đang chờ bạn xem lại sẽ bị hủy.                                                                                      | Revoke any time in [Settings] > Connected AI assistants. The assistant's next request is refused; changes it already saved stay, and changes still waiting for your review are discarded.                                                                                     |
| `privacy.points`, new item 6        | Xem lại thay đổi của trợ lý AI được bật sẵn cho mọi CV và có hiệu lực khi CV công khai. Bạn bật hoặc tắt cho từng CV trong hộp thoại **Xuất bản**; trợ lý không đổi được cài đặt này.                                                                                         | Review of assistant changes is on for every resume and takes effect while the resume is public. You turn it on or off for each resume in the **Publish** dialog; an assistant cannot change it.                                                                               |
| `troubleshooting.pairs`, new pair 7 | Trợ lý báo thay đổi đang chờ, hoặc không tải được ảnh, không xóa được CV. / CV đó đang công khai và có bật xem lại. Mở CV trong trình chỉnh sửa và chọn **Thay đổi được đề xuất** để chấp nhận hoặc từ chối. Việc tải ảnh lên và xóa CV thì bạn tự làm trong trình chỉnh sửa. | The assistant says its changes are waiting, or it cannot upload a photo or delete a resume. / That resume is published with review on. Open it in the editor and choose **Proposed changes** to accept or reject. Upload a photo or delete the resume yourself in the editor. |

The later items of `canCannot.can` (guides, skills, interview practice) stay as
they are, after item 7. The new Can and Cannot items take the lists' existing
icons and spacing, and the new troubleshooting pair follows pair 6. With the
flag on the guide's claims rest on 31 tools, 30 with the flag off, and the
closed errors `owner_review_required` and `proposal_limit`
([change review](../change-review.md#what-the-assistant-sees)). The sitemap and
`llms.txt` entries do not change.

## Privacy notice

`legalCopy.privacy`, in the sections the
[history contract](../resume-history-contract.md#copy) last changed. While the
flag is on:

**Connected AI assistants** (“Trợ lý AI đã kết nối”) takes two paragraphs in
place of its one:

- EN, first: "An AI assistant you connect can do only what you allow: read your
  resumes or the projects in your library and, with write access, create, edit,
  or delete resumes, photos, and projects. It cannot publish or unpublish.
  Review is on for every published resume unless you turn it off. While review
  is on, the assistant's changes to that resume, or to a project linked to it
  (including in a hidden entry or a waiting proposal), are stored as proposals
  and take effect only when you accept them. The assistant also cannot delete
  that resume or upload a photo to it. An assistant can still change these at
  once: an unpublished resume, including deleting it; a published resume where
  you turned review off, where deleting it takes its link down; and a library
  project that is not linked to a resume with review on or to its waiting
  proposals."
- EN, second: "We keep a proposal for up to 14 days from its first change, then
  delete its content. Its outcome (accepted, rejected, dismissed, expired, or
  withdrawn), without the content, is kept for 7 more days so the assistant can
  read it. Each pending proposal also keeps the source the assistant named for
  new content, as a kind and a short name; it is deleted with the proposed text.
  Revoking an assistant discards its waiting proposals; deleting a library
  project discards the proposals waiting for it; and deleting a resume or your
  account deletes its proposals. An assistant cannot read a resume's history or
  another assistant's proposals. Content the assistant reads goes to the AI
  service you chose, which may be outside Vietnam. You decide this transfer. You
  can revoke access at any time in Settings."
- VI, first: "Trợ lý bạn kết nối chỉ làm được những gì bạn cho phép: đọc CV hoặc
  dự án trong thư viện, và, nếu bạn cấp quyền chỉnh sửa, tạo, sửa hoặc xóa CV,
  ảnh và dự án. Trợ lý không thể xuất bản hay hủy xuất bản CV. Mọi CV đang công
  khai đều được bật xem lại, trừ khi bạn tắt. Khi xem lại đang bật, thay đổi của
  trợ lý trên CV đó, hoặc trên dự án gắn với CV đó (kể cả ở mục đang ẩn hoặc
  trong đề xuất đang chờ), được lưu thành đề xuất và chỉ có hiệu lực khi bạn
  chấp nhận. Trợ lý cũng không tải ảnh lên hay xóa được CV đó. Trợ lý vẫn thay
  đổi được ngay những thứ sau: CV chưa công khai, kể cả xóa CV đó; CV công khai
  mà bạn đã tắt xem lại, và nếu trợ lý xóa CV này thì đường dẫn của nó ngừng
  hoạt động; và dự án trong thư viện chưa gắn với CV nào có bật xem lại, cũng
  không nằm trong đề xuất đang chờ của CV đó."
- VI, second: "Chúng tôi giữ một đề xuất tối đa 14 ngày kể từ thay đổi đầu tiên
  của nó, rồi xóa nội dung đề xuất. Kết quả của đề xuất (đã chấp nhận, bị từ
  chối, đã bỏ qua, hết hạn hoặc bị hủy), không kèm nội dung, được giữ thêm 7
  ngày để trợ lý đọc. Mỗi đề xuất đang chờ còn giữ nguồn mà trợ lý nêu cho nội
  dung mới, gồm loại nguồn và một tên ngắn; dữ liệu này bị xóa cùng nội dung đề
  xuất. Thu hồi quyền của một trợ lý sẽ hủy các đề xuất đang chờ của trợ lý đó;
  xóa một dự án trong thư viện sẽ hủy các đề xuất đang chờ cho dự án đó; xóa CV
  hoặc tài khoản sẽ xóa các đề xuất của chúng. Trợ lý không đọc được lịch sử CV
  hay đề xuất của trợ lý khác. Nội dung trợ lý đọc được sẽ đến dịch vụ AI mà bạn
  chọn, có thể ở ngoài Việt Nam. Bạn là người quyết định việc chuyển dữ liệu
  này. Bạn có thể thu hồi quyền bất cứ lúc nào trong Cài đặt."

**Your controls** (“Quyền kiểm soát của bạn”): the export sentence also names
the waiting proposals, after the library projects:

- EN: "the proposals waiting for your resumes and projects"
- VI: "các đề xuất đang chờ cho CV và dự án"

Each flag-on sentence that changes a flag-off one names the words it replaces.
The merge throws when a section or those words are not there exactly once, so a
later edit of the flag-off text fails a test instead of dropping the change.

The backup line in that section already covers proposals, since backups hold
every table.

## Terms

`legalCopy.terms`, **Your content** (“Nội dung của bạn”). While the flag is on,
this sentence follows the one that ends “for example by publishing a resume.”:

- EN: "Text an assistant proposes for your resume or project is stored under the
  same permission while it waits for your decision, for up to 14 days."
- VI: "Nội dung một trợ lý đề xuất cho CV hoặc dự án của bạn được lưu theo cùng
  quyền này trong lúc chờ bạn quyết định, tối đa 14 ngày."

## Dates and catalogs

The flag-on text has its own “last updated” dates, `privacyUpdatedReview` and
`termsUpdatedReview`, set to the release date of the version that ships review.
The flag-off dates stay as they are.

| File                                 | Holds                                                                 |
| ------------------------------------ | --------------------------------------------------------------------- |
| `i18n/legal-review.ts`               | The flag-on legal sections and dates in both languages, and the merge |
| `i18n/guide-review.ts`               | The flag-on guide keys in both languages, and the merge               |
| `composables/useReviewCapability.ts` | The flag during server render, the browser's read, and the comparison |
| `nuxt.config.ts`                     | `runtimeConfig.changeReview`, filled from `CHANGE_REVIEW_ENABLED`     |

`consent.ts` takes its two keys directly. Catalog parity covers the new files:
each holds the same keys in Vietnamese and English.

## Decisions

1. The public pages read the flag during server render, not in the browser. A
   swap after load would show a crawler and a slow reader the wrong text about
   who can change a public resume.
2. A failed flag read shows the flag-off text, which understates the protection.
3. The flag-on legal text carries the release date as its “last updated” date.
   The owner turns the flag on after the release is healthy
   ([release order](../change-review.md#release-order)), and a static page
   cannot know that day.
4. The consent note names the cases where a change is still saved at once. The
   person deciding to connect an assistant should not read review as covering
   every resume.
5. The guide says “Thay đổi được đề xuất” and “Xuất bản” as the editor shows
   them, in weight 600, like its other UI names.
6. The web server reads the flag as its own setting instead of asking the Go
   API. In production the web container cannot reach that API, and a render that
   waits on a second service adds a failure for one word of configuration. Each
   environment sets the value in one place that both servers read, so they
   differ only while one of them restarts or when a deployment file leaves one
   out. The browser's comparison makes that second case visible.
7. Nitro expands `CHANGE_REVIEW_ENABLED` when it starts, so turning the flag on
   needs a restart and no new image.
