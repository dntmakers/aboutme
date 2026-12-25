# Mobile app copy: content

Status: Accepted (2026-12-25) and built; not yet checked on a device. Part of
the [mobile app copy](mobile-app-copy.md): Resume details, Personal details,
entries, text and the photo. The [rules](mobile-app-copy.md#rules) apply to
every row.

## Personal details and entries

### Same as the web: `editorFieldsCopy` in `editor-fields.ts`, prefix `fields`

`fieldsLevelsSkill0` to `5` and `fieldsLevelsLanguage0` to `5` are the six
stored levels in order.

| Key                                     | Vietnamese                                                 | English                                                         |
| --------------------------------------- | ---------------------------------------------------------- | --------------------------------------------------------------- |
| `fieldsPersonalTitle`                   | Thông tin cá nhân                                          | Personal details                                                |
| `fieldsPersonalFullName`                | Họ và tên                                                  | Full name                                                       |
| `fieldsPersonalHeadline`                | Tiêu đề                                                    | Headline                                                        |
| `fieldsPersonalContactDetails`          | Thông tin liên hệ                                          | Contact details                                                 |
| `fieldsPersonalContactDetail`           | Thông tin liên hệ                                          | Contact detail                                                  |
| `fieldsPersonalType`                    | Loại                                                       | Type                                                            |
| `fieldsPersonalValue`                   | Giá trị                                                    | Value                                                           |
| `fieldsPersonalLabel`                   | Nhãn                                                       | Label                                                           |
| `fieldsPersonalShowAs`                  | Hiển thị                                                   | Show as                                                         |
| `fieldsPersonalAddDetail`               | Thêm thông tin                                             | Add detail                                                      |
| `fieldsPersonalRemoveContactList`       | Xóa danh sách liên hệ                                      | Remove contact list                                             |
| `fieldsPersonalContactLimit`            | Bạn có thể thêm tối đa 16 thông tin liên hệ.               | You can add up to 16 contact details.                           |
| `fieldsPersonalUrlError`                | Dùng URL https:// viết thường.                             | Use a lowercase https:// URL.                                   |
| `fieldsPersonalMoreOptions`             | Tùy chọn khác cho thông tin liên hệ                        | More options for contact detail                                 |
| `fieldsPersonalSetLabel`                | Đặt nhãn…                                                  | Set label…                                                      |
| `fieldsPersonalHideDetail`              | Ẩn thông tin này                                           | Hide this detail                                                |
| `fieldsPersonalMoveUp`                  | Di chuyển lên                                              | Move up                                                         |
| `fieldsPersonalMoveDown`                | Di chuyển xuống                                            | Move down                                                       |
| `fieldsPersonalRemoveDetail`            | Xóa thông tin                                              | Remove detail                                                   |
| `fieldsPersonalShortAddress`            | Địa chỉ ngắn                                               | Short address                                                   |
| `fieldsPersonalFullAddress`             | Địa chỉ đầy đủ                                             | Full address                                                    |
| `fieldsPersonalLabelDisplay`            | Nhãn                                                       | Label                                                           |
| `fieldsPersonalLabelHint`               | Hiển thị nhãn bạn đặt; nếu chưa đặt thì hiển thị tên loại. | Shows the label you set, or the type's name when there is none. |
| `fieldsPersonalEmail`                   | Email                                                      | Email                                                           |
| `fieldsPersonalPhone`                   | Điện thoại                                                 | Phone                                                           |
| `fieldsPersonalLocation`                | Địa điểm                                                   | Location                                                        |
| `fieldsPersonalWebsite`                 | Trang web                                                  | Website                                                         |
| `fieldsPersonalLinkedin`                | LinkedIn                                                   | LinkedIn                                                        |
| `fieldsPersonalGithub`                  | GitHub                                                     | GitHub                                                          |
| `fieldsPersonalTwitter`                 | X (Twitter)                                                | X (Twitter)                                                     |
| `fieldsPersonalCustom`                  | Tùy chỉnh                                                  | Custom                                                          |
| `fieldsLanguageResumeLanguage`          | Ngôn ngữ CV                                                | Resume language                                                 |
| `fieldsLanguageHint`                    | Ngôn ngữ CV của bạn được viết bằng.                        | The language your resume is written in.                         |
| `fieldsLanguageCode`                    | Mã ngôn ngữ                                                | Language code                                                   |
| `fieldsLanguageOther`                   | Khác…                                                      | Other…                                                          |
| `fieldsLanguageUnset`                   | Chưa đặt                                                   | Not set                                                         |
| `fieldsLanguageCodeHint`                | Nhập mã ngôn ngữ, ví dụ fr hoặc zh-Hant.                   | Enter a language code, such as fr or zh-Hant.                   |
| `fieldsLanguageCodeError`               | Nhập mã ngôn ngữ hợp lệ, ví dụ fr hoặc zh-Hant.            | Enter a valid language code, such as fr or zh-Hant.             |
| `fieldsDatesStartDate`                  | Ngày bắt đầu                                               | Start date                                                      |
| `fieldsDatesEndDate`                    | Ngày kết thúc                                              | End date                                                        |
| `fieldsDatesDateRange`                  | Khoảng thời gian                                           | Date range                                                      |
| `fieldsDatesStartYear`                  | Năm bắt đầu                                                | Start year                                                      |
| `fieldsDatesStartMonth`                 | Tháng bắt đầu                                              | Start month                                                     |
| `fieldsDatesEndYear`                    | Năm kết thúc                                               | End year                                                        |
| `fieldsDatesEndMonth`                   | Tháng kết thúc                                             | End month                                                       |
| `fieldsDatesYear`                       | Năm                                                        | Year                                                            |
| `fieldsDatesMonth`                      | Tháng                                                      | Month                                                           |
| `fieldsDatesPresent`                    | Hiện tại                                                   | Present                                                         |
| `fieldsDatesRemove`                     | Xóa ngày                                                   | Remove date                                                     |
| `fieldsDatesInvalidYearMonth`           | Nhập năm và tháng hợp lệ.                                  | Enter a valid year and month.                                   |
| `fieldsDatesInvalidStart`               | Nhập ngày bắt đầu hợp lệ.                                  | Enter a valid start date.                                       |
| `fieldsDatesMissingEnd`                 | Thêm ngày kết thúc hoặc chọn Hiện tại để lưu ngày này.     | Add an end date or tick Present to save this date.              |
| `fieldsDatesOrder`                      | Ngày bắt đầu không được sau ngày kết thúc.                 | Start date must not be after end date.                          |
| `fieldsLinksInvalid`                    | Nhập liên kết https://, hoặc địa chỉ mailto: hay tel:.     | Enter an https:// link, or a mailto: or tel: address.           |
| `fieldsEntryCardHidden`                 | Ẩn                                                         | Hidden                                                          |
| `fieldsEntryCardMoveUp`                 | Di chuyển mục lên                                          | Move entry up                                                   |
| `fieldsEntryCardMoveDown`               | Di chuyển mục xuống                                        | Move entry down                                                 |
| `fieldsEntryCardDelete`                 | Xóa mục                                                    | Delete entry                                                    |
| `fieldsEntryCardLibraryMark`            | Từ thư viện dự án                                          | From the project library                                        |
| `fieldsSectionAddEntry`                 | Thêm mục                                                   | Add entry                                                       |
| `fieldsSectionIssues`                   | Vấn đề của phần                                            | Section issues                                                  |
| `fieldsSectionDeleteEntry`              | Xóa mục                                                    | Delete entry                                                    |
| `fieldsSectionDeleteDescription(entry)` | Xóa {entry}?                                               | Delete {entry}?                                                 |
| `fieldsSectionDelete`                   | Xóa                                                        | Delete                                                          |
| `fieldsSectionEntryChanged`             | Mục đã thay đổi. Mở lại xác nhận xóa.                      | Entry changed. Reopen delete confirmation.                      |
| `fieldsSectionTooLong`                  | Giá trị này quá dài.                                       | This value is too long.                                         |
| `fieldsSectionTooMany`                  | Phần này có quá nhiều mục.                                 | There are too many entries in this section.                     |
| `fieldsSectionRichTextTooLong`          | Văn bản có định dạng quá dài.                              | Rich text is too long.                                          |
| `fieldsSectionFormat`                   | Nhập giá trị theo định dạng yêu cầu.                       | Enter a value in the required format.                           |
| `fieldsSectionGeneric`                  | Giá trị này cần được kiểm tra.                             | This value needs attention.                                     |
| `fieldsLevelsUnset`                     | Chưa đặt                                                   | Not set                                                         |
| `fieldsLevelsSkill0`                    | Không có                                                   | None                                                            |
| `fieldsLevelsSkill1`                    | Mới bắt đầu                                                | Beginner                                                        |
| `fieldsLevelsSkill2`                    | Cơ bản                                                     | Basic                                                           |
| `fieldsLevelsSkill3`                    | Trung cấp                                                  | Intermediate                                                    |
| `fieldsLevelsSkill4`                    | Nâng cao                                                   | Advanced                                                        |
| `fieldsLevelsSkill5`                    | Chuyên gia                                                 | Expert                                                          |
| `fieldsLevelsLanguage0`                 | Không có                                                   | None                                                            |
| `fieldsLevelsLanguage1`                 | Sơ cấp                                                     | Elementary                                                      |
| `fieldsLevelsLanguage2`                 | Làm việc hạn chế                                           | Limited working                                                 |
| `fieldsLevelsLanguage3`                 | Làm việc chuyên nghiệp                                     | Professional working                                            |
| `fieldsLevelsLanguage4`                 | Thành thạo                                                 | Full professional                                               |
| `fieldsLevelsLanguage5`                 | Bản ngữ hoặc song ngữ                                      | Native or bilingual                                             |
| `fieldsEntryProfileText`                | Nội dung hồ sơ                                             | Profile text                                                    |
| `fieldsEntryWorkJobTitle`               | Chức danh                                                  | Job title                                                       |
| `fieldsEntryWorkEmployer`               | Công ty                                                    | Employer                                                        |
| `fieldsEntryWorkEmployerLink`           | Liên kết công ty                                           | Employer link                                                   |
| `fieldsEntryWorkCity`                   | Thành phố                                                  | City                                                            |
| `fieldsEntryWorkCountry`                | Quốc gia                                                   | Country                                                         |
| `fieldsEntryWorkDescription`            | Mô tả công việc                                            | Work description                                                |
| `fieldsEntryEducationDegree`            | Bằng cấp                                                   | Degree                                                          |
| `fieldsEntryEducationSchool`            | Trường                                                     | School                                                          |
| `fieldsEntryEducationSchoolLink`        | Liên kết trường                                            | School link                                                     |
| `fieldsEntryEducationCity`              | Thành phố                                                  | City                                                            |
| `fieldsEntryEducationCountry`           | Quốc gia                                                   | Country                                                         |
| `fieldsEntryEducationDescription`       | Mô tả học vấn                                              | Education description                                           |
| `fieldsEntrySkillName`                  | Tên                                                        | Name                                                            |
| `fieldsEntrySkillLevel`                 | Cấp độ                                                     | Level                                                           |
| `fieldsEntrySkillInfoHtml`              | Thông tin kỹ năng                                          | Skill information                                               |
| `fieldsEntryLanguageName`               | Tên                                                        | Name                                                            |
| `fieldsEntryLanguageLevel`              | Cấp độ                                                     | Level                                                           |
| `fieldsEntryCertificateTitle`           | Tiêu đề                                                    | Title                                                           |
| `fieldsEntryCertificateTitleLink`       | Liên kết tiêu đề                                           | Title link                                                      |
| `fieldsEntryCertificateIssuer`          | Tổ chức cấp                                                | Issuer                                                          |
| `fieldsEntryCertificateDate`            | Ngày                                                       | Date                                                            |
| `fieldsEntryCertificateDescription`     | Mô tả chứng chỉ                                            | Certificate description                                         |
| `fieldsEntryProjectTitle`               | Tiêu đề                                                    | Title                                                           |
| `fieldsEntryProjectSubtitle`            | Phụ đề                                                     | Subtitle                                                        |
| `fieldsEntryProjectLink`                | Liên kết dự án                                             | Project link                                                    |
| `fieldsEntryProjectDescription`         | Mô tả dự án                                                | Project description                                             |
| `fieldsEntryCustomTitle`                | Tiêu đề                                                    | Title                                                           |
| `fieldsEntryCustomTitleLink`            | Liên kết tiêu đề                                           | Title link                                                      |
| `fieldsEntryCustomSubtitle`             | Phụ đề                                                     | Subtitle                                                        |
| `fieldsEntryCustomCity`                 | Thành phố                                                  | City                                                            |
| `fieldsEntryCustomDescription`          | Mô tả tùy chỉnh                                            | Custom description                                              |

### Project entries, same as the web: `editorFieldsCopy.projectLinks`, prefix `fields`

| Key                                          | Vietnamese                                                                                 | English                                                                                                                |
| -------------------------------------------- | ------------------------------------------------------------------------------------------ | ---------------------------------------------------------------------------------------------------------------------- |
| `fieldsProjectLinksBlankEntry`               | Mục trống                                                                                  | Blank entry                                                                                                            |
| `fieldsProjectLinksFromProjects`             | Từ dự án của bạn                                                                           | From your projects                                                                                                     |
| `fieldsProjectLinksOpenProjects`             | Mở Dự án                                                                                   | Open Projects                                                                                                          |
| `fieldsProjectLinksAdding`                   | Đang thêm dự án…                                                                           | Adding the project…                                                                                                    |
| `fieldsProjectLinksNotAdded`                 | Chưa thêm được dự án. Hãy thử lại.                                                         | The project could not be added. Try again.                                                                             |
| `fieldsProjectLinksRefresh`                  | Làm mới từ thư viện                                                                        | Refresh from library                                                                                                   |
| `fieldsProjectLinksRefreshQuestion`          | Thay nội dung mục bằng nội dung hiện tại của dự án?                                        | Replace this entry's text with the project's current text?                                                             |
| `fieldsProjectLinksReplace`                  | Thay nội dung                                                                              | Replace text                                                                                                           |
| `fieldsProjectLinksOpenProject`              | Mở dự án                                                                                   | Open project                                                                                                           |
| `fieldsProjectLinksSharedPublic`             | Dự án này đã hiển thị trên một CV công khai khác.                                          | This project is already shown on another public resume.                                                                |
| `fieldsProjectLinksSharedReader`             | Người đọc cả hai CV có thể nhận ra chúng thuộc về cùng một người.                          | A reader of both can tell they belong to the same person.                                                              |
| `fieldsProjectLinksAddAnyway`                | Vẫn thêm                                                                                   | Add anyway                                                                                                             |
| `fieldsProjectLinksChangedElsewhere`         | Mục đã thay đổi ở nơi khác. Hãy làm mới lại nếu bạn vẫn muốn.                              | This entry changed elsewhere. Refresh again if you still want to.                                                      |
| `fieldsProjectLinksNote(name)`               | Mục này lấy từ dự án {name}. Nội dung ở đây là của riêng CV này.                           | This entry comes from the project {name}. The text here belongs to this resume.                                        |
| `fieldsProjectLinksPageUses(language)`       | Trang dự án dùng {language}                                                                | Project page uses {language}                                                                                           |
| `fieldsProjectLinksLinkToProject`            | Gắn với dự án                                                                              | Link to a project                                                                                                      |
| `fieldsProjectLinksSaveToProjects`           | Lưu vào Dự án                                                                              | Save to my projects                                                                                                    |
| `fieldsProjectLinksDuplicateQuestion(title)` | CV này đã có mục “{title}”. Gắn mục đó với dự án, hay thêm mục mới?                        | This resume already has an entry “{title}”. Link that entry to the project, or add a new one?                          |
| `fieldsProjectLinksLinkThatEntry`            | Gắn mục đó                                                                                 | Link that entry                                                                                                        |
| `fieldsProjectLinksAddNewEntry`              | Thêm mục mới                                                                               | Add a new entry                                                                                                        |
| `fieldsProjectLinksLinkingEntry`             | Đang gắn mục với dự án…                                                                    | Linking the entry to the project…                                                                                      |
| `fieldsProjectLinksEntryNotLinked`           | Chưa gắn được mục với dự án. Hãy thử lại.                                                  | The entry could not be linked to the project. Try again.                                                               |
| `fieldsProjectLinksSaving`                   | Đang lưu vào Dự án…                                                                        | Saving to your projects…                                                                                               |
| `fieldsProjectLinksSaved`                    | Đã lưu vào Dự án.                                                                          | Saved to your projects.                                                                                                |
| `fieldsProjectLinksSavedNotLinked`           | Dự án đã được lưu nhưng chưa gắn được với mục này. Hãy bấm “Gắn với dự án”.                | The project was saved, but this entry could not be linked to it. Use Link to a project.                                |
| `fieldsProjectLinksSaveFailed`               | Chưa lưu được vào Dự án. Hãy thử lại.                                                      | Could not save to your projects. Try again.                                                                            |
| `fieldsProjectLinksSaveNeedsTitle(limit)`    | Để lưu thành dự án, mục cần có tiêu đề; tiêu đề và phụ đề tối đa {limit} ký tự mỗi trường. | To save it as a project, the entry needs a title, and its title and subtitle can have at most {limit} characters each. |

### App only

| Key                       | Vietnamese                                               | English                                                 |
| ------------------------- | -------------------------------------------------------- | ------------------------------------------------------- |
| `entryHideSwitch`         | Ẩn mục này khỏi CV                                       | Hide this entry from the resume                         |
| `entryDeletePublic(link)` | CV đang công khai. Mục này sẽ biến mất khỏi {link} ngay. | This resume is public. The entry leaves {link} at once. |
| `entryRefreshPublic`      | CV đang công khai. Nội dung mới hiển thị ngay.           | This resume is public. The new text shows at once.      |
| `entryGoneTitle`          | Mục này không còn nữa                                    | This entry no longer exists                             |
| `entryGoneBody`           | Có thể mục đã bị xóa ở nơi khác.                         | It may have been deleted elsewhere.                     |
| `personalHeadlineExample` | Ví dụ: Backend Engineer                                  | Example: Backend Engineer                               |

## Text

### Same as the web: `editorControlsCopy.richText` in `editor-controls.ts`, prefix `richText`

| Key                   | Vietnamese                      | English            |
| --------------------- | ------------------------------- | ------------------ |
| `richTextToolbar`     | Điều khiển văn bản có định dạng | Rich-text controls |
| `richTextEditorLabel` | Văn bản có định dạng            | Rich text          |
| `richTextParagraph`   | Đoạn văn                        | Paragraph          |
| `richTextLineBreak`   | Ngắt dòng                       | Line break         |
| `richTextBold`        | Đậm                             | Bold               |
| `richTextItalic`      | Nghiêng                         | Italic             |
| `richTextUnderline`   | Gạch chân                       | Underline          |
| `richTextOrderedList` | Danh sách có thứ tự             | Ordered list       |
| `richTextBulletList`  | Danh sách dấu đầu dòng          | Bullet list        |
| `richTextLink`        | Liên kết                        | Link               |
| `richTextLinkUrl`     | URL liên kết                    | Link URL           |
| `richTextUnlink`      | Bỏ liên kết                     | Unlink             |

### App only

| Key                 | Vietnamese                                                                                               | English                                                                                                |
| ------------------- | -------------------------------------------------------------------------------------------------------- | ------------------------------------------------------------------------------------------------------ |
| `textLinkApply`     | Gắn liên kết                                                                                             | Add link                                                                                               |
| `textReadOnlyTitle` | Chưa sửa được văn bản này trong ứng dụng                                                                 | This text can't be edited in the app yet                                                               |
| `textReadOnlyBody`  | Văn bản có định dạng mà ứng dụng chưa hỗ trợ. Hãy sửa trên web để không mất định dạng.                   | It has formatting the app doesn't support. Edit it on the web so nothing is lost.                      |
| `textEditOnWeb`     | Sửa trên web                                                                                             | Edit on the web                                                                                        |
| `textTooLongTitle`  | Văn bản quá dài nên chưa được lưu                                                                        | The text is too long to save                                                                           |
| `textTooLongBody`   | Nếu thoát bây giờ, phần bạn viết từ lần lưu gần nhất sẽ mất. Hãy rút gọn, hoặc sao chép trước khi thoát. | If you leave now, what you wrote since the last save is lost. Shorten it, or copy it before you leave. |
| `textCopyAll`       | Sao chép toàn bộ                                                                                         | Copy all of it                                                                                         |
| `textDiscard`       | Bỏ phần chưa lưu                                                                                         | Discard the unsaved part                                                                               |

## Photo

### Same as the web: `editorControlsCopy.controls` in `editor-controls.ts`, prefix `controls`

`{wait}` in the two status rows is a `controlsTryAgainLater` sentence.

| Key                                    | Vietnamese                                                         | English                                                     |
| -------------------------------------- | ------------------------------------------------------------------ | ----------------------------------------------------------- |
| `controlsPhoto`                        | Ảnh                                                                | Photo                                                       |
| `controlsNoPhoto`                      | Chưa có ảnh.                                                       | No photo has been added.                                    |
| `controlsUploadPhoto`                  | Tải ảnh lên                                                        | Upload photo                                                |
| `controlsReplacePhoto`                 | Thay ảnh                                                           | Replace photo                                               |
| `controlsSelectPhoto`                  | Chọn ảnh thay thế                                                  | Select a replacement photo                                  |
| `controlsPhotoUploadHint`              | JPEG hoặc PNG, tối đa 2 MB.                                        | JPEG or PNG, up to 2 MB.                                    |
| `controlsPhotoUploading`               | Đang tải ảnh lên.                                                  | Uploading photo.                                            |
| `controlsImageType`                    | Chọn ảnh JPEG hoặc PNG.                                            | Choose a JPEG or PNG image.                                 |
| `controlsImageLarge`                   | Ảnh này vượt quá kích thước cho phép.                              | This image exceeds the allowed size.                        |
| `controlsImageInvalid`                 | Không thể dùng ảnh này.                                            | This image could not be used.                               |
| `controlsPhotoPreview`                 | Bản xem trước ảnh được cho phép.                                   | Authorized photo preview.                                   |
| `controlsPhotoPreviewLoading`          | Đang tải bản xem trước ảnh.                                        | Photo preview is loading.                                   |
| `controlsPhotoPreviewUnavailable`      | Không có bản xem trước ảnh.                                        | Photo preview is unavailable.                               |
| `controlsCropPhoto`                    | Cắt ảnh                                                            | Crop photo                                                  |
| `controlsCropPosition`                 | Vị trí cắt                                                         | Crop position                                               |
| `controlsZoom`                         | Thu phóng                                                          | Zoom                                                        |
| `controlsSaveCrop`                     | Lưu ảnh cắt                                                        | Save crop                                                   |
| `controlsClearCrop`                    | Xóa ảnh cắt                                                        | Clear crop                                                  |
| `controlsCropInvalid`                  | Nhập vùng cắt trong phạm vi ảnh.                                   | Enter a crop within the image bounds.                       |
| `controlsReopenCrop`                   | Mở lại vùng cắt                                                    | Reopen crop                                                 |
| `controlsPhotoChangedCrop`             | Ảnh đã thay đổi. Mở lại vùng cắt theo ảnh hiện tại.                | The photo changed. Reopen crop against the current photo.   |
| `controlsDeletePhoto`                  | Xóa ảnh                                                            | Delete photo                                                |
| `controlsDeletePhotoTitle`             | Xóa ảnh                                                            | Delete photo                                                |
| `controlsDeletePhotoDescription`       | Xóa ảnh hiện tại?                                                  | Delete the current photo?                                   |
| `controlsPhotoChanged`                 | Ảnh đã thay đổi. Mở lại thao tác xóa và xác nhận lại.              | This photo changed. Reopen deletion and confirm again.      |
| `controlsPhotoPrecondition`            | Ảnh đã thay đổi. Làm mới và thử lại.                               | The photo changed. Refresh and try again.                   |
| `controlsOpaquePhoto`                  | Không thể xác nhận việc tải ảnh có thay đổi ảnh của bạn hay không. | We could not confirm whether the upload changed your photo. |
| `controlsObservedChanged`              | Ảnh đã thấy đã thay đổi.                                           | The observed photo changed.                                 |
| `controlsObservedUnchanged`            | Ảnh đã thấy không thay đổi.                                        | The observed photo is unchanged.                            |
| `controlsObservedUnavailable`          | Không có ảnh đã thấy.                                              | The observed photo is unavailable.                          |
| `controlsKeepObservedPhoto`            | Giữ ảnh đã thấy                                                    | Keep observed photo                                         |
| `controlsReplaceObservedPhoto`         | Thay ảnh                                                           | Replace photo                                               |
| `controlsPhotoRequestAttention`        | Yêu cầu ảnh cần được xem lại.                                      | The photo request needs attention.                          |
| `controlsPhotoRequestUnknown`          | Không thể xác nhận yêu cầu ảnh.                                    | We could not confirm the photo request.                     |
| `controlsPhotoRetry`                   | Thử lại yêu cầu ảnh                                                | Retry photo request                                         |
| `controlsPhotoStatusBusy(wait)`        | Đang xử lý ảnh. {wait}                                             | Photo processing is busy. {wait}                            |
| `controlsPhotoStatusRateLimited(wait)` | Có quá nhiều yêu cầu ảnh. {wait}                                   | Too many photo requests. {wait}                             |

### App only

| Key                  | Vietnamese                                                               | English                                                                   |
| -------------------- | ------------------------------------------------------------------------ | ------------------------------------------------------------------------- |
| `photoCropHintTouch` | Kéo để chọn phần hiển thị trên CV, chụm hai ngón để thu phóng.           | Drag to choose the part shown on the resume, and pinch to zoom.           |
| `photoNudgeUp`       | Dịch lên                                                                 | Move up                                                                   |
| `photoNudgeDown`     | Dịch xuống                                                               | Move down                                                                 |
| `photoNudgeLeft`     | Dịch sang trái                                                           | Move left                                                                 |
| `photoNudgeRight`    | Dịch sang phải                                                           | Move right                                                                |
| `photoPublicNote`    | CV đang công khai nên ảnh mới hiển thị ngay khi tải lên.                 | This resume is public, so a new photo shows as soon as it uploads.        |
| `photoDeletePublic`  | CV đang công khai. Ảnh sẽ biến mất khỏi trang công khai ngay.            | This resume is public. The photo leaves the public page at once.          |
| `photoBlocked`       | Chờ các thay đổi của bạn được lưu, hoặc giải quyết chúng, rồi thử lại.   | Wait until your changes are saved, or resolve them, then try again.       |
| `photoCropLater`     | Ảnh đã được tải lên nhưng chưa mở được phần cắt. Bạn có thể cắt ảnh sau. | The photo is uploaded, but the crop couldn't open. You can crop it later. |
