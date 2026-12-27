# Mobile app copy: resumes

Status: Accepted (2026-12-25) and built; not yet checked on a device. Part of
the [mobile app copy](mobile-app-copy.md): the resume list, New resume, the
Resume screen, sections, arranging and conflicts. The
[rules](mobile-app-copy.md#rules) apply to every row.

## Resumes

### Same as the web: `resumeListCopy` in `resume-list.ts`, prefix `list`

`listPending` and `listPendingName` come from
[review on other screens](proposed-changes-surfaces.md#resume-list); above 99
the count reads “99+”.

| Key                                      | Vietnamese                                                   | English                                                             |
| ---------------------------------------- | ------------------------------------------------------------ | ------------------------------------------------------------------- |
| `listLoading`                            | Đang tải CV.                                                 | Loading resumes.                                                    |
| `listUnavailable`                        | CV hiện không khả dụng. Hãy thử lại.                         | Resumes are unavailable. Try again.                                 |
| `listTitle`                              | CV                                                           | Resumes                                                             |
| `listCreate`                             | Tạo CV                                                       | Create resume                                                       |
| `listListLabel`                          | CV của bạn                                                   | Your resumes                                                        |
| `listUpdated(time)`                      | Cập nhật {time}                                              | Updated {time}                                                      |
| `listMoreActions(title)`                 | Thao tác khác cho {title}                                    | More actions for {title}                                            |
| `listRename(title)`                      | Đổi tên {title}                                              | Rename {title}                                                      |
| `listDelete(title)`                      | Xóa {title}                                                  | Delete {title}                                                      |
| `listRenameAction`                       | Đổi tên                                                      | Rename                                                              |
| `listEmpty`                              | Chưa có CV.                                                  | No resumes yet.                                                     |
| `listEmptyHelp`                          | Dùng Tạo CV để bắt đầu. Bạn có thể giữ tối đa ba CV.         | Use Create resume to start one. You can keep up to three.           |
| `listEmptySlot`                          | Chỗ trống                                                    | Empty slot                                                          |
| `listResumeCap`                          | Bạn đã đạt giới hạn số CV.                                   | You have reached the resume limit.                                  |
| `listResumeChanged`                      | CV này đã thay đổi. Hãy mở lại phần xóa và xác nhận tên mới. | This resume changed. Reopen deletion and confirm its current title. |
| `listRenameHeld`                         | Chưa lưu được tên.                                           | Name not saved.                                                     |
| `listRenameTitle`                        | Đổi tên CV                                                   | Rename resume                                                       |
| `listRenameDescription`                  | Nhập tên CV mới.                                             | Enter the new resume title.                                         |
| `listRenameFieldLabel`                   | Tên CV                                                       | Title                                                               |
| `listDeleteTitle`                        | Xóa CV                                                       | Delete resume                                                       |
| `listDeleteDescriptionGeneric`           | Thao tác này sẽ xóa CV vĩnh viễn.                            | This permanently deletes the resume.                                |
| `listDeleteDescription(title)`           | Xóa “{title}”? Thao tác này sẽ xóa CV vĩnh viễn.             | Delete "{title}"? This permanently deletes the resume.              |
| `listDeleteInput`                        | Nhập DELETE để xác nhận                                      | Type DELETE to confirm                                              |
| `listRelativeTimeJustNow`                | vừa xong                                                     | just now                                                            |
| `listRelativeTimeMinutes(count)`         | {count} phút trước                                           | {count, plural, =1{1 minute} other{{count} minutes}} ago            |
| `listRelativeTimeHours(count)`           | {count} giờ trước                                            | {count, plural, =1{1 hour} other{{count} hours}} ago                |
| `listRelativeTimeDays(count)`            | {count} ngày trước                                           | {count, plural, =1{1 day} other{{count} days}} ago                  |
| `listRelativeTimeDate(day, month, year)` | {day} thg {month} {year}                                     | {day} {month} {year}                                                |
| `listPending(n)`                         | {n} thay đổi chờ xem lại                                     | {n, plural, =1{1 change} other{{n} changes}} to review              |
| `listPendingName(n, title)`              | {n} thay đổi chờ xem lại trong {title}                       | {n, plural, =1{1 change} other{{n} changes}} to review in {title}   |

### App only

| Key                      | Vietnamese                                                 | English                                                                      |
| ------------------------ | ---------------------------------------------------------- | ---------------------------------------------------------------------------- |
| `listMoreOnWeb`          | Tạo từ mẫu, CV mẫu hoặc LinkedIn                           | Start from a template, a sample or LinkedIn                                  |
| `listMoreOnWebNote`      | Các cách tạo này có trên web.                              | These ways to start are on the web.                                          |
| `listTwinOnWeb`          | Tạo bản ngôn ngữ khác trên web                             | Create the other language version on the web                                 |
| `listNotCached`          | Cần kết nối mạng để mở CV này lần đầu trên thiết bị.       | You need a connection to open this resume on this device for the first time. |
| `listDeletePublic(link)` | CV này đang công khai. Liên kết {link} sẽ ngừng hoạt động. | This resume is public. The link {link} stops working.                        |

## New resume

### Same as the web: `resumeCreateCopy` in `resume-create.ts`, prefix `create`

| Key                       | Vietnamese                                                                      | English                                                                                       |
| ------------------------- | ------------------------------------------------------------------------------- | --------------------------------------------------------------------------------------------- |
| `createTitle`             | Tên CV                                                                          | Title                                                                                         |
| `createTitleRequired`     | Nhập tên CV.                                                                    | Enter a title.                                                                                |
| `createCap(cap)`          | Bạn đã có {cap} CV. Hãy xóa một CV để tạo CV khác.                              | You have {cap} resumes. Delete one to create another.                                         |
| `createCreateFailed`      | Không thể tạo CV. Hãy thử lại.                                                  | Could not create the resume. Try again.                                                       |
| `createRetryLater`        | Hãy chờ rồi thử lại.                                                            | Please wait, then try again.                                                                  |
| `createCreating`          | Đang tạo…                                                                       | Creating…                                                                                     |
| `createUncertain`         | Không thể xác nhận CV đã được tạo. Hãy kiểm tra danh sách CV trước khi thử lại. | We could not confirm whether this resume was created. Check your resumes before trying again. |
| `createRefreshList`       | Tải lại danh sách                                                               | Refresh list                                                                                  |
| `createAbandon`           | Bỏ qua                                                                          | Abandon                                                                                       |
| `createResumeLanguage`    | Ngôn ngữ CV                                                                     | Resume language                                                                               |
| `createBlankLanguageHint` | Ngôn ngữ CV được viết bằng.                                                     | The language your resume is written in.                                                       |
| `createLanguageNameVi`    | Tiếng Việt                                                                      | Vietnamese                                                                                    |
| `createLanguageNameEn`    | Tiếng Anh                                                                       | English                                                                                       |
| `createLanguageOther`     | Ngôn ngữ khác…                                                                  | Other…                                                                                        |
| `createLanguageCode`      | Mã ngôn ngữ                                                                     | Language code                                                                                 |
| `createLanguageHint`      | Mã ngôn ngữ, ví dụ fr hoặc zh-Hant.                                             | A language code, such as fr or zh-Hant.                                                       |
| `createLanguageError`     | Nhập mã ngôn ngữ, như fr hoặc zh-Hant.                                          | Enter a language code, such as fr or zh-Hant.                                                 |

### App only

| Key        | Vietnamese                        | English                                |
| ---------- | --------------------------------- | -------------------------------------- |
| `newTitle` | CV mới                            | New resume                             |
| `newLead`  | CV mới bắt đầu trống và riêng tư. | A new resume starts blank and private. |

## Resume screen

### Same as the web: `editorShellCopy` in `editor-shell.ts`, prefix `editor`

`editorStructure`, `editorDesign` and `editorPhoto` are titles of proposed
change cards. `editorProposals` comes from the
[proposed changes copy](proposed-changes-copy.md).

| Key                                     | Vietnamese                                                                 | English                                                               |
| --------------------------------------- | -------------------------------------------------------------------------- | --------------------------------------------------------------------- |
| `editorLoadingEditor`                   | Đang tải trình chỉnh sửa                                                   | Loading editor                                                        |
| `editorResumeUnavailable`               | Không có CV                                                                | Resume unavailable                                                    |
| `editorResumeUnavailableDescription`    | Không thể mở CV này.                                                       | This resume is not available.                                         |
| `editorBackToResumes`                   | Quay lại CV                                                                | Back to resumes                                                       |
| `editorEditorUnavailable`               | Không thể mở trình chỉnh sửa                                               | Editor unavailable                                                    |
| `editorEditorUnavailableDescription`    | Không thể mở CV này. Hãy thử lại.                                          | We could not open this resume. Try again.                             |
| `editorPublish`                         | Xuất bản                                                                   | Publish                                                               |
| `editorPersonalDetails`                 | Thông tin cá nhân                                                          | Personal details                                                      |
| `editorStructure`                       | Cấu trúc                                                                   | Structure                                                             |
| `editorDesign`                          | Thiết kế                                                                   | Design                                                                |
| `editorPhoto`                           | Ảnh                                                                        | Photo                                                                 |
| `editorHistory`                         | Lịch sử                                                                    | History                                                               |
| `editorProposals`                       | Thay đổi được đề xuất                                                      | Proposed changes                                                      |
| `editorAddSection`                      | Thêm phần                                                                  | Add section                                                           |
| `editorResumeOutline`                   | Dàn ý CV                                                                   | Resume outline                                                        |
| `editorEdit`                            | Chỉnh sửa                                                                  | Edit                                                                  |
| `editorPreview`                         | Xem trước                                                                  | Preview                                                               |
| `editorEditorView`                      | Chế độ chỉnh sửa                                                           | Editor view                                                           |
| `editorCheckFields`                     | Kiểm tra các trường này                                                    | Check these fields                                                    |
| `editorIssueRequired`                   | Thêm giá trị bắt buộc.                                                     | Add the required value.                                               |
| `editorIssueLimit`                      | Giá trị này vượt quá giới hạn cho phép.                                    | This value is over the allowed limit.                                 |
| `editorIssueFormat`                     | Kiểm tra giá trị này rồi thử lại.                                          | Check this value and try again.                                       |
| `editorIssueGeneric`                    | Giá trị này cần được kiểm tra.                                             | This value needs attention.                                           |
| `editorConflictTitle`                   | Xem lại thay đổi                                                           | Review changes                                                        |
| `editorConflictDescription`             | Phần này đã thay đổi ở nơi khác. Hãy xem bản mới nhất trước khi lưu.       | This part changed elsewhere. Review the latest version before saving. |
| `editorUnknownWriteTitle`               | Thay đổi gần nhất chưa được lưu                                            | Your latest change isn't saved yet                                    |
| `editorRetryNow`                        | Thử lại ngay                                                               | Retry now                                                             |
| `editorStaleWriteTitle`                 | Thay đổi của bạn liên tục gặp chỉnh sửa mới hơn                            | Your change keeps meeting newer edits                                 |
| `editorStaleWriteDescription`           | CV này đang được thay đổi ở nơi khác. Thay đổi của bạn vẫn được giữ ở đây. | This resume is being changed elsewhere. Your change is kept here.     |
| `editorAcceptLatest`                    | Chấp nhận bản mới nhất                                                     | Accept latest                                                         |
| `editorConflictControlApplyField`       | Áp dụng giá trị của tôi                                                    | Apply my value                                                        |
| `editorConflictControlSelectEntry`      | Chọn mục khác                                                              | Select another entry                                                  |
| `editorConflictControlRecreateEntry`    | Tạo lại mục                                                                | Recreate entry                                                        |
| `editorConflictControlReopenEntryOrder` | Mở lại thứ tự mục                                                          | Reopen entry order                                                    |
| `editorConflictControlReopenPlacement`  | Mở lại vị trí                                                              | Reopen placement                                                      |
| `editorConflictControlReopenCrop`       | Mở lại cắt ảnh                                                             | Reopen crop                                                           |
| `editorConflictControlConfirmDeletion`  | Xác nhận xóa lại                                                           | Confirm deletion again                                                |
| `editorConflictControlReviewPhoto`      | Xem lại thay đổi ảnh                                                       | Review photo changes                                                  |
| `editorPreviewLabel`                    | Bản xem trước CV                                                           | Resume preview                                                        |
| `editorPreviewUnavailable`              | Bản xem trước tạm thời không khả dụng. Bản chỉnh sửa của bạn vẫn an toàn.  | Preview is temporarily unavailable. Your edits are still safe.        |
| `editorPageCount(count)`                | {count} trang                                                              | {count, plural, =1{1 page} other{{count} pages}}                      |
| `editorZoomOut`                         | Thu nhỏ                                                                    | Zoom out                                                              |
| `editorZoomIn`                          | Phóng to                                                                   | Zoom in                                                               |

### App only

| Key                           | Vietnamese                                                                                     | English                                                                                             |
| ----------------------------- | ---------------------------------------------------------------------------------------------- | --------------------------------------------------------------------------------------------------- |
| `resumeDetails`               | Tên và ngôn ngữ CV                                                                             | Name and resume language                                                                            |
| `resumeArrange`               | Sắp xếp các phần                                                                               | Arrange sections                                                                                    |
| `resumeDesignOnWeb`           | Mẫu và thiết kế                                                                                | Templates and design                                                                                |
| `resumeDesignOnWebNote`       | Chọn mẫu, phông chữ, màu và khoảng cách trên web, nơi bạn thấy trang CV khi chỉnh.             | Choose the template, fonts, colors and spacing on the web, where you see the page as you change it. |
| `resumeEntries(count)`        | {count} mục                                                                                    | {count, plural, =1{1 entry} other{{count} entries}}                                                 |
| `resumeNoEntries`             | Chưa có mục                                                                                    | No entries yet                                                                                      |
| `resumeHiddenCount(count)`    | {count} mục đang ẩn                                                                            | {count} hidden                                                                                      |
| `resumeReview`                | Xem lại                                                                                        | Review                                                                                              |
| `resumeConflictBanner(count)` | {count} thay đổi cần bạn xem lại                                                               | {count, plural, =1{1 change needs} other{{count} changes need}} your review                         |
| `resumeHeldBody`              | Không kết nối được với máy chủ. Thay đổi được giữ trên thiết bị này và sẽ được gửi lại.        | We couldn't reach the server. Your change is kept on this device and will be sent again.            |
| `resumeJournalFull`           | Thiết bị đang giữ quá nhiều thay đổi chưa gửi. Hãy kết nối mạng để lưu trước khi sửa tiếp.     | This device is holding too many unsent changes. Connect to save them before you edit more.          |
| `resumeJournalUnreadable`     | Không đọc được các thay đổi chưa gửi trên thiết bị này. CV đã được tải lại từ máy chủ.         | The unsent changes on this device couldn't be read. The resume was loaded again from the server.    |
| `unreadableKept`              | Bạn có thể sao chép phần còn lại dưới dạng văn bản. Khi đóng thông báo này, phần đó sẽ bị xóa. | You can copy what is left as text. Closing this notice deletes it.                                  |
| `resumeGoneTitle`             | CV này không còn nữa                                                                           | This resume no longer exists                                                                        |
| `resumeGoneBody`              | Thiết bị này còn giữ nội dung bạn chưa gửi. Hãy sao chép nếu bạn muốn giữ lại.                 | This device still holds text you hadn't sent. Copy it if you want to keep it.                       |
| `resumeGoneCopy`              | Sao chép nội dung                                                                              | Copy the text                                                                                       |
| `resumeGoneDiscard`           | Bỏ nội dung này                                                                                | Discard this text                                                                                   |
| `previewLoading`              | Đang tạo bản xem trước…                                                                        | Preparing the preview…                                                                              |
| `previewNotLatest`            | Bản xem trước chưa có các thay đổi mới nhất.                                                   | The preview doesn't include your latest edits yet.                                                  |
| `previewOfflineKept`          | Đang xem bản PDF gần nhất mà thiết bị còn giữ.                                                 | Showing the last PDF kept on this device.                                                           |
| `previewOfflineNone`          | Cần kết nối mạng để tạo bản xem trước.                                                         | You need a connection to make the preview.                                                          |
| `previewPage(page, total)`    | Trang {page} trên {total}                                                                      | Page {page} of {total}                                                                              |
| `previewPageHint`             | Nội dung trang có ở phần Chỉnh sửa dưới dạng văn bản.                                          | The page's content is in Edit as text.                                                              |
| `previewOpen(page)`           | Mở trang {page} toàn màn hình                                                                  | Open page {page} full screen                                                                        |
| `previewNext`                 | Trang sau                                                                                      | Next page                                                                                           |
| `previewPrevious`             | Trang trước                                                                                    | Previous page                                                                                       |

## Sections and arranging

### Same as the web: `editorSectionsCopy` in `editor-sections.ts`, prefix `sections`

`{number}` in `sectionsEntry` counts from 1.

| Key                               | Vietnamese           | English         |
| --------------------------------- | -------------------- | --------------- |
| `sectionsEntry(number)`           | Mục {number}         | Entry {number}  |
| `sectionsSectionTypesProfile`     | Hồ sơ                | Profile         |
| `sectionsSectionTypesWork`        | Kinh nghiệm làm việc | Work experience |
| `sectionsSectionTypesEducation`   | Học vấn              | Education       |
| `sectionsSectionTypesSkill`       | Kỹ năng              | Skills          |
| `sectionsSectionTypesLanguage`    | Ngôn ngữ             | Languages       |
| `sectionsSectionTypesCertificate` | Chứng chỉ            | Certifications  |
| `sectionsSectionTypesProject`     | Dự án                | Projects        |
| `sectionsSectionTypesCustom`      | Phần tùy chỉnh       | Custom section  |

### Same as the web: `editorControlsCopy.controls` in `editor-controls.ts`, prefix `controls`

The photo rows of this group are on the
[content page](mobile-app-copy-content.md#photo).

| Key                                     | Vietnamese                                                    | English                                                                              |
| --------------------------------------- | ------------------------------------------------------------- | ------------------------------------------------------------------------------------ |
| `controlsAddSection`                    | Thêm phần                                                     | Add section                                                                          |
| `controlsAddSectionTitle`               | Thêm phần                                                     | Add a section                                                                        |
| `controlsSectionType`                   | Loại phần                                                     | Section type                                                                         |
| `controlsSectionTypeProfile`            | Hồ sơ                                                         | Profile                                                                              |
| `controlsSectionTypeWork`               | Kinh nghiệm làm việc                                          | Work                                                                                 |
| `controlsSectionTypeEducation`          | Học vấn                                                       | Education                                                                            |
| `controlsSectionTypeSkill`              | Kỹ năng                                                       | Skill                                                                                |
| `controlsSectionTypeLanguage`           | Ngôn ngữ                                                      | Language                                                                             |
| `controlsSectionTypeCertificate`        | Chứng chỉ                                                     | Certificate                                                                          |
| `controlsSectionTypeProject`            | Dự án                                                         | Project                                                                              |
| `controlsSectionTypeCustom`             | Tùy chỉnh                                                     | Custom                                                                               |
| `controlsColumn`                        | Cột                                                           | Column                                                                               |
| `controlsMain`                          | Chính                                                         | Main                                                                                 |
| `controlsSidebar`                       | Cột bên                                                       | Sidebar                                                                              |
| `controlsCreate`                        | Tạo                                                           | Create                                                                               |
| `controlsSectionCreateDuplicate`        | Phần này đã tồn tại. Chọn loại phần khác.                     | This section already exists. Choose another section type.                            |
| `controlsCustomSectionInvalidId`        | Không thể tạo phần tùy chỉnh vì mã được tạo không hợp lệ.     | Cannot create a custom section because its generated ID is invalid.                  |
| `controlsSectionName`                   | Tên phần                                                      | Section name                                                                         |
| `controlsSections`                      | Phần                                                          | Sections                                                                             |
| `controlsEntryOrder`                    | Thứ tự mục                                                    | Entry order                                                                          |
| `controlsMoveEntryUp`                   | Di chuyển mục lên                                             | Move entry up                                                                        |
| `controlsMoveEntryDown`                 | Di chuyển mục xuống                                           | Move entry down                                                                      |
| `controlsEntryOrderChanged`             | Thứ tự mục đã thay đổi. Mở lại thứ tự.                        | Entry order changed. Reopen order.                                                   |
| `controlsReopenOrder`                   | Mở lại thứ tự                                                 | Reopen order                                                                         |
| `controlsPlacement`                     | Điều khiển vị trí phần                                        | Section placement controls                                                           |
| `controlsMoveUp`                        | Di chuyển lên                                                 | Move up                                                                              |
| `controlsMoveDown`                      | Di chuyển xuống                                               | Move down                                                                            |
| `controlsMoveStart`                     | Chuyển lên đầu                                                | Move to start                                                                        |
| `controlsMoveMain`                      | Chuyển vào cột chính                                          | Move to main                                                                         |
| `controlsMoveSidebar`                   | Chuyển vào cột bên                                            | Move to sidebar                                                                      |
| `controlsMovedToMain(names)`            | Đã chuyển vào cột chính: {names}.                             | Moved to the main column: {names}.                                                   |
| `controlsMovedToSidebar(names)`         | Đã chuyển vào cột bên: {names}.                               | Moved to the sidebar: {names}.                                                       |
| `controlsSectionPlacementChanged`       | Vị trí phần đã thay đổi. Mở lại vị trí.                       | Section placement changed. Reopen placement.                                         |
| `controlsReopenPlacement`               | Mở lại vị trí                                                 | Reopen placement                                                                     |
| `controlsDeleteSection`                 | Xóa phần                                                      | Delete section                                                                       |
| `controlsDeleteSectionTitle`            | Xóa phần                                                      | Delete section                                                                       |
| `controlsDeleteSectionDescription(key)` | Thao tác này xóa vĩnh viễn {key} và các mục trong phần.       | This permanently deletes {key} and its entries.                                      |
| `controlsSectionChanged`                | Phần này đã thay đổi. Mở lại thao tác xóa và xác nhận lại.    | This section changed. Reopen deletion and confirm again.                             |
| `controlsSectionMissing`                | Phần này không còn tồn tại. Tạo phần mới hoặc chọn phần khác. | This section is no longer available. Create a new section or select another section. |
| `controlsSectionIssue`                  | Xem lại các điều khiển phần được đánh dấu.                    | Review the highlighted section controls.                                             |
| `controlsValidationAttention`           | Giá trị này cần được xem lại.                                 | This value needs attention.                                                          |
| `controlsValidationFormat`              | Nhập giá trị theo định dạng bắt buộc.                         | Enter a value in the required format.                                                |
| `controlsValidationRange`               | Nhập giá trị trong phạm vi cho phép.                          | Enter a value within the allowed range.                                              |
| `controlsTryAgainLater(seconds)`        | Thử lại sau {seconds} giây.                                   | Try again in {seconds} seconds.                                                      |
| `controlsTryAgainLaterUnknown`          | Vui lòng thử lại sau.                                         | Please try again later.                                                              |

### App only

| Key                                   | Vietnamese                                                | English                                                                  |
| ------------------------------------- | --------------------------------------------------------- | ------------------------------------------------------------------------ |
| `sectionEmpty`                        | Phần này chưa có mục nào.                                 | This section has no entries yet.                                         |
| `sectionHeadingHint(name)`            | Để trống để dùng tên mặc định “{name}”.                   | Leave empty to use the default name “{name}”.                            |
| `sectionDeletePublic(link)`           | CV đang công khai. Phần này sẽ biến mất khỏi {link} ngay. | This resume is public. The section leaves {link} at once.                |
| `reorderHandle(name)`                 | Kéo để đổi vị trí {name}                                  | Drag to move {name}                                                      |
| `reorderMoved(name, position, total)` | Đã chuyển {name} đến vị trí {position} trên {total}.      | Moved {name} to position {position} of {total}.                          |
| `arrangeLead`                         | Đổi thứ tự, cột và các phần của CV.                       | Change the order, column and sections of the resume.                     |
| `arrangeColumnsNote`                  | Số cột do mẫu quyết định. Đổi mẫu trên web.               | The template sets the number of columns. Change the template on the web. |
| `arrangeMainGroup`                    | Cột chính                                                 | Main column                                                              |
| `arrangeSidebarGroup`                 | Cột bên                                                   | Sidebar                                                                  |
| `arrangeEmptyGroup`                   | Chưa có phần nào trong cột này.                           | No sections in this column.                                              |

## Conflict

### App only

The title, the description, Accept latest and the control for each kind are
`editor` rows above.

| Key                           | Vietnamese                                | English                                |
| ----------------------------- | ----------------------------------------- | -------------------------------------- |
| `conflictLatest`              | Bản mới nhất                              | Latest version                         |
| `conflictYours`               | Của bạn                                   | Yours                                  |
| `conflictEmptyValue`          | (trống)                                   | (empty)                                |
| `conflictPager(index, total)` | Thay đổi {index} trên {total}             | Change {index} of {total}              |
| `conflictLater`               | Để sau                                    | Decide later                           |
| `conflictResolved`            | Đã giải quyết.                            | Resolved.                              |
| `conflictCopyYours`           | Sao chép nội dung của bạn                 | Copy your version                      |
| `conflictCopyAndOpen`         | Sao chép nội dung của bạn rồi mở phần này | Copy your version and open the section |
| `conflictCopied`              | Đã sao chép nội dung của bạn.             | Your version is copied.                |
