import type { WorkspaceCopy } from './workspace';

export type SharedReviewCopy = {
  readonly publicLink: string;
  readonly title: (name: string) => string;
  readonly lead: string;
  readonly viewPublic: string;
  readonly tabsLabel: string;
  readonly tabResume: string;
  readonly resumeUnavailable: string;
  readonly loading: string;
  readonly name: string;
  readonly nameHint: string;
  readonly overall: string;
  readonly overallHint: string;
  readonly commentsTitle: string;
  readonly part: string;
  readonly partChoose: string;
  readonly comment: string;
  readonly commentLabel: (n: number) => string;
  readonly addComment: string;
  readonly removeComment: (n: number) => string;
  readonly commentRemoved: string;
  readonly undo: string;
  readonly commentsFull: string;
  readonly partGone: (type: string) => string;
  readonly oneEntry: string;
  readonly resolved: string;
  readonly resolvedHint: string;
  readonly privacyNote: string;
  readonly send: string;
  readonly sending: string;
  readonly save: string;
  readonly sent: string;
  readonly updated: string;
  readonly savedAt: (time: string) => string;
  readonly expiresAt: (date: string) => string;
  readonly unavailableTitle: string;
  readonly unavailableBody: string;
  readonly ownTitle: string;
  readonly ownBody: string;
  readonly ownOpen: string;
  readonly loadFailed: string;
  readonly fixErrors: string;
  readonly required: string;
  readonly emptyReview: string;
  readonly choosePart: string;
  readonly partMissing: string;
  readonly tooLong: (max: number) => string;
  readonly tooLarge: string;
  readonly noLinks: string;
  readonly badCharacters: string;
  readonly changed: string;
  readonly loadSaved: string;
  readonly keepMine: string;
  readonly loadSavedConfirm: string;
  readonly closedWhileWriting: string;
  readonly accountFull: string;
  readonly dailyLimit: string;
  readonly busy: string;
  readonly network: string;
  readonly failed: string;
  readonly sessionEnded: string;
  readonly delete: string;
  readonly deleteTitle: string;
  readonly deleteOwnBody: string;
  readonly deleted: string;
  readonly written: string;
  readonly writtenLead: string;
  readonly edit: string;
  readonly rowDetail: (n: number, d: number, time: string) => string;
  readonly rowComments: string;
  readonly closed: string;
  readonly writtenEmptyTitle: string;
  readonly writtenEmptyBody: string;
  readonly tool: string;
  readonly toolUnseen: (n: number) => string;
  readonly panelLead: string;
  readonly panelClosed: string;
  readonly openPublish: string;
  readonly panelFull: string;
  readonly badgeNew: string;
  readonly badgeEdited: string;
  readonly overallLabel: string;
  readonly openPart: (part: string) => string;
  readonly actionOn: (action: string, subject: string) => string;
  readonly markDone: string;
  readonly reopen: string;
  readonly menuLabel: (name: string) => string;
  readonly report: string;
  readonly reportTitle: string;
  readonly reportBody: string;
  readonly reportTo: string;
  readonly copyAddress: string;
  readonly reportId: string;
  readonly copyId: string;
  readonly openEmail: string;
  readonly deleteReceivedBody: string;
  readonly block: string;
  readonly blockTitle: (name: string) => string;
  readonly blockBody: string;
  readonly blocked: (name: string) => string;
  readonly blockedTitle: (n: number) => string;
  readonly unblock: string;
  readonly unblocked: (name: string) => string;
  readonly blockLimit: string;
  readonly actionFailed: string;
  readonly reviewChanged: string;
  readonly reviewGone: string;
  readonly retention: string;
  readonly removedTitle: (count: number) => string;
  readonly removedLead: string;
  readonly removedByWriter: (time: string) => string;
  readonly removedByOwner: (time: string) => string;
  readonly emptyTitle: string;
  readonly emptyOpen: string;
  readonly copyLink: string;
  readonly cardNew: (n: number) => string;
};

export const sharedReviewCopy: WorkspaceCopy<SharedReviewCopy> = {
  vi: {
    publicLink: 'Góp ý',
    title: (name) => `Góp ý cho CV của ${name}`,
    lead: 'Chỉ bạn và chủ CV đọc được góp ý này, trừ khi chủ CV báo cáo vi '
      + 'phạm.',
    viewPublic: 'Xem CV công khai',
    tabsLabel: 'CV và góp ý',
    tabResume: 'CV',
    resumeUnavailable: 'Không hiển thị được CV ở đây. Hãy mở CV công khai '
      + 'trong thẻ mới. Góp ý bạn đang viết vẫn còn ở trang này.',
    loading: 'Đang tải góp ý…',
    name: 'Tên của bạn',
    nameHint: 'Chủ CV sẽ thấy tên này. Họ không thấy email của bạn.',
    overall: 'Nhận xét chung',
    overallHint:
      'Không bắt buộc. Điều gì đang tốt, điều gì nên sửa trước?',
    commentsTitle: 'Nhận xét từng phần',
    part: 'Phần của CV',
    partChoose: 'Chọn một phần',
    comment: 'Nhận xét',
    commentLabel: (n) => `Nhận xét ${n}`,
    addComment: 'Thêm nhận xét',
    removeComment: (n) => `Bỏ nhận xét ${n}`,
    commentRemoved: 'Đã bỏ một nhận xét.',
    undo: 'Hoàn tác',
    commentsFull: 'Mỗi góp ý có tối đa 20 nhận xét.',
    partGone: (type) => `${type} (không còn hiển thị trên CV)`,
    oneEntry: '(một mục)',
    resolved: 'Đã xử lý',
    resolvedHint:
      'Nếu bạn lưu thay đổi này, nhận xét sẽ trở lại trạng thái chưa xử lý.',
    privacyNote: 'Viết văn bản thường, không kèm đường dẫn. Góp ý được giữ '
      + 'tối đa 180 ngày kể từ lần lưu cuối.',
    send: 'Gửi góp ý',
    sending: 'Đang gửi…',
    save: 'Lưu thay đổi',
    sent: 'Đã gửi góp ý. Bạn có thể xóa bất cứ lúc nào, và sửa khi CV này còn '
      + 'nhận góp ý.',
    updated: 'Đã lưu thay đổi.',
    savedAt: (time) => `Đã lưu ${time}`,
    expiresAt: (date) => `Tự xóa ngày ${date}`,
    unavailableTitle: 'CV này không nhận góp ý',
    unavailableBody: 'CV có thể đã ngừng công khai, đã đổi địa chỉ, hoặc chủ '
      + 'CV không nhận thêm góp ý.',
    ownTitle: 'Đây là CV của bạn',
    ownBody: 'Người khác dùng trang này để góp ý cho bạn. Bạn đọc góp ý trong '
      + 'trình chỉnh sửa.',
    ownOpen: 'Mở danh sách CV',
    loadFailed: 'Không tải được góp ý.',
    fixErrors: 'Hãy sửa các mục được đánh dấu rồi gửi lại.',
    required: 'Hãy viết nội dung cho mục này.',
    emptyReview: 'Hãy viết nhận xét chung hoặc nhận xét cho ít nhất một '
      + 'phần.',
    choosePart: 'Hãy chọn phần CV mà nhận xét này nói đến.',
    partMissing: 'Phần này không còn trên CV. Hãy chọn phần khác.',
    tooLong: (max) => `Tối đa ${max} ký tự.`,
    tooLarge: 'Góp ý quá dài. Hãy rút gọn một vài nhận xét.',
    noLinks: 'Góp ý không được chứa đường dẫn. Hãy bỏ phần có “://” hoặc '
      + '“www.”.',
    badCharacters: 'Đoạn này còn ký tự ẩn, thường do dán từ nơi khác. Hãy '
      + 'xóa đoạn vừa dán và gõ lại.',
    changed: 'Góp ý này vừa được lưu ở nơi khác.',
    loadSaved: 'Tải bản đã lưu',
    keepMine: 'Giữ bản này',
    loadSavedConfirm: 'Nội dung bạn đang viết ở đây sẽ mất.',
    closedWhileWriting: 'CV này vừa ngừng nhận góp ý, nên góp ý chưa được '
      + 'gửi. Bạn vẫn có thể sao chép nội dung đã viết.',
    accountFull: 'Bạn đang có 50 góp ý, mức tối đa. Hãy xóa bớt góp ý cũ.',
    dailyLimit:
      'Bạn đã góp ý cho 10 CV trong 24 giờ qua. Hãy quay lại sau.',
    busy: 'Bạn thao tác quá nhanh. Hãy thử lại sau ít phút.',
    network: 'Chưa xác nhận được việc gửi vì lỗi kết nối. Hãy thử lại; góp ý '
      + 'sẽ không bị gửi hai lần.',
    failed: 'Chưa gửi được góp ý. Hãy thử lại.',
    sessionEnded:
      'Phiên của bạn đã kết thúc. Đăng nhập trong thẻ mới, rồi quay lại đây '
      + 'và gửi.',
    delete: 'Xóa toàn bộ góp ý',
    deleteTitle: 'Xóa toàn bộ góp ý này?',
    deleteOwnBody:
      'Góp ý sẽ biến mất với cả bạn và chủ CV, và không thể khôi phục.',
    deleted: 'Đã xóa góp ý.',
    written: 'Góp ý đã gửi',
    writtenLead: 'Góp ý bạn đã viết cho CV của người khác. Góp ý người khác '
      + 'gửi cho bạn nằm trong trình chỉnh sửa của từng CV.',
    edit: 'Sửa góp ý',
    rowDetail: (n, d, time) =>
      `${n} nhận xét, ${d} đã xử lý · lưu ${time}`,
    rowComments: 'Nhận xét của bạn',
    closed: 'Ngừng nhận góp ý',
    writtenEmptyTitle: 'Bạn chưa gửi góp ý nào',
    writtenEmptyBody: 'Khi xem một CV công khai có nút Góp ý, bạn có thể viết '
      + 'cho chủ CV ở đó.',
    tool: 'Góp ý',
    toolUnseen: (n) => `Góp ý, ${n} mới`,
    panelLead: 'Chỉ bạn và người viết đọc được, trừ khi bạn báo cáo vi phạm. '
      + 'Tên do người viết tự nhập, chưa được xác minh.',
    panelClosed: 'CV này đang không nhận góp ý mới.',
    openPublish: 'Mở phần xuất bản',
    panelFull: 'Đã đủ 50 góp ý. Hãy xóa bớt để nhận thêm.',
    badgeNew: 'Mới',
    badgeEdited: 'Đã sửa',
    overallLabel: 'Nhận xét chung',
    openPart: (part) => `Mở ${part}`,
    actionOn: (action, subject) => `${action}: ${subject}`,
    markDone: 'Đánh dấu đã xử lý',
    reopen: 'Mở lại',
    menuLabel: (name) => `Thao tác với góp ý của ${name}`,
    report: 'Báo cáo',
    reportTitle: 'Báo cáo góp ý',
    reportBody: 'Hãy gửi email cho chúng tôi, cho biết có vấn đề gì và kèm '
      + 'ảnh chụp màn hình góp ý, vì người viết có thể sửa hoặc xóa góp ý. '
      + 'Đừng xóa góp ý trước khi chúng tôi trả lời, vì chúng tôi cần kiểm '
      + 'tra bản gốc. Với góp ý khiếm nhã hoặc spam, bạn có thể tự xóa và '
      + 'chặn ngay.',
    reportTo: 'Gửi tới',
    copyAddress: 'Sao chép địa chỉ',
    reportId: 'Mã góp ý',
    copyId: 'Sao chép mã',
    openEmail: 'Mở email',
    deleteReceivedBody: 'Góp ý sẽ biến mất với cả bạn và người viết, và không '
      + 'thể khôi phục. Họ vẫn có thể góp ý lại.',
    block: 'Chặn người này',
    blockTitle: (name) => `Chặn ${name}?`,
    blockBody: 'Mọi góp ý của người này trên tất cả CV của bạn sẽ bị xóa, và '
      + 'tài khoản này không thể góp ý cho bạn nữa. Họ không nhận được thông '
      + 'báo, nhưng có thể tự nhận ra.',
    blocked: (name) => `Đã chặn ${name}.`,
    blockedTitle: (n) => `Người đã chặn (${n})`,
    unblock: 'Bỏ chặn',
    unblocked: (name) => `Đã bỏ chặn ${name}.`,
    blockLimit: 'Bạn đã chặn 200 người, mức tối đa. Hãy bỏ chặn bớt, hoặc tắt '
      + 'nhận góp ý.',
    actionFailed: 'Chưa thực hiện được. Hãy thử lại.',
    reviewChanged: 'Người viết vừa sửa góp ý này. Đây là bản mới nhất.',
    reviewGone: 'Góp ý này không còn nữa.',
    retention: 'Góp ý được giữ tối đa 180 ngày kể từ lần lưu cuối của người '
      + 'viết.',
    removedTitle: (count) => `Góp ý vừa bị xóa (${count})`,
    removedLead: 'Nội dung không còn nữa. Bạn vẫn có thể chặn người viết '
      + 'trong 7 ngày sau khi góp ý bị xóa.',
    removedByWriter: (time) => `Người viết đã xóa · ${time}`,
    removedByOwner: (time) => `Bạn đã xóa · ${time}`,
    emptyTitle: 'Chưa có góp ý nào',
    emptyOpen: 'Trang CV công khai có nút Góp ý. Gửi đường dẫn cho người bạn '
      + 'muốn hỏi ý kiến.',
    copyLink: 'Sao chép đường dẫn',
    cardNew: (n) => `${n} góp ý mới`,
  },
  en: {
    publicLink: 'Feedback',
    title: (name) => `Feedback on ${name}'s resume`,
    lead: 'Only you and the resume\'s owner can read this feedback, unless the '
      + 'owner reports it.',
    viewPublic: 'View the public resume',
    tabsLabel: 'Resume and feedback',
    tabResume: 'Resume',
    resumeUnavailable: 'The resume can\'t be shown here. Open the public '
      + 'resume in a new tab. The feedback you are writing stays on this page.',
    loading: 'Loading feedback…',
    name: 'Your name',
    nameHint: 'The owner sees this name. They don\'t see your email.',
    overall: 'Overall note',
    overallHint: 'Optional. What works well, and what should change first?',
    commentsTitle: 'Comments by part',
    part: 'Part of the resume',
    partChoose: 'Choose a part',
    comment: 'Comment',
    commentLabel: (n) => `Comment ${n}`,
    addComment: 'Add comment',
    removeComment: (n) => `Remove comment ${n}`,
    commentRemoved: 'Comment removed.',
    undo: 'Undo',
    commentsFull: 'You can add up to 20 comments.',
    partGone: (type) => `${type} (no longer shown on the resume)`,
    oneEntry: '(one entry)',
    resolved: 'Done',
    resolvedHint: 'Saving this change reopens the comment.',
    privacyNote: 'Plain text only, no links. Feedback is kept for up to 180 '
      + 'days after you last save it.',
    send: 'Send feedback',
    sending: 'Sending…',
    save: 'Save changes',
    sent: 'Feedback sent. You can delete it at any time, and edit it while '
      + 'this resume takes feedback.',
    updated: 'Changes saved.',
    savedAt: (time) => `Saved ${time}`,
    expiresAt: (date) => `Deletes itself on ${date}`,
    unavailableTitle: 'This resume isn\'t taking feedback',
    unavailableBody: 'It may no longer be public, its address may have '
      + 'changed, or its owner isn\'t taking more feedback.',
    ownTitle: 'This is your resume',
    ownBody: 'Other people use this page to send you feedback. You read it in '
      + 'the editor.',
    ownOpen: 'Open your resumes',
    loadFailed: 'Couldn\'t load feedback.',
    fixErrors: 'Fix the marked fields and send again.',
    required: 'Write something here.',
    emptyReview: 'Write at least one note or comment.',
    choosePart: 'Choose the part this comment is about.',
    partMissing: 'This part is no longer on the resume. Choose another one.',
    tooLong: (max) => `At most ${max} characters.`,
    tooLarge: 'This feedback is too long. Shorten some comments.',
    noLinks: 'Feedback can\'t hold links. Remove the part with “://” or '
      + '“www.”.',
    badCharacters: 'This text still holds a hidden character, usually from '
      + 'pasting. Delete the pasted part and type it again.',
    changed: 'This feedback was just saved somewhere else.',
    loadSaved: 'Load the saved version',
    keepMine: 'Keep mine',
    loadSavedConfirm: 'What you wrote here will be lost.',
    closedWhileWriting: 'This resume just stopped taking feedback, so yours '
      + 'wasn\'t sent. You can still copy what you wrote.',
    accountFull: 'You have 50 pieces of feedback, the most allowed. Delete an '
      + 'old one first.',
    dailyLimit: 'You\'ve sent feedback on 10 resumes in the last 24 hours. Try '
      + 'again later.',
    busy: 'Too many tries. Try again in a few minutes.',
    network: 'We couldn\'t confirm it was sent because of a connection '
      + 'problem. Try again; it won\'t be sent twice.',
    failed: 'Couldn\'t send your feedback. Try again.',
    sessionEnded: 'Your session ended. Sign in in a new tab, then '
      + 'come back and send.',
    delete: 'Delete all feedback',
    deleteTitle: 'Delete all of this feedback?',
    deleteOwnBody:
      'It disappears for both you and the resume\'s owner, and can\'t be '
      + 'restored.',
    deleted: 'Feedback deleted.',
    written: 'Feedback you sent',
    writtenLead: 'Feedback you wrote on other people\'s resumes. Feedback you '
      + 'receive is in the editor of each resume.',
    edit: 'Edit feedback',
    rowDetail: (n, d, time) =>
      `${n} ${n === 1 ? 'comment' : 'comments'}, ${d} done · saved ${time}`,
    rowComments: 'Your comments',
    closed: 'Closed',
    writtenEmptyTitle: 'You haven\'t sent any feedback',
    writtenEmptyBody: 'When a public resume has a Feedback button, you can '
      + 'write to its owner there.',
    tool: 'Feedback',
    toolUnseen: (n) => `Feedback, ${n} new`,
    panelLead: 'Only you and the writer can read this, unless you report it. '
      + 'Writers type their own names; we don\'t verify them.',
    panelClosed: 'This resume isn\'t taking new feedback.',
    openPublish: 'Open publish settings',
    panelFull: 'You have 50 pieces of feedback. Delete some to receive more.',
    badgeNew: 'New',
    badgeEdited: 'Edited',
    overallLabel: 'Overall note',
    openPart: (part) => `Open ${part}`,
    actionOn: (action, subject) => `${action}: ${subject}`,
    markDone: 'Mark as done',
    reopen: 'Reopen',
    menuLabel: (name) => `Actions for feedback from ${name}`,
    report: 'Report',
    reportTitle: 'Report feedback',
    reportBody: 'Email us, say what is wrong and attach a screenshot of the '
      + 'feedback, because the writer can edit or delete it. Keep the '
      + 'feedback until we answer, because we check the original. For rude or '
      + 'spam feedback, you can delete it and block the writer right away.',
    reportTo: 'Send to',
    copyAddress: 'Copy address',
    reportId: 'Feedback ID',
    copyId: 'Copy ID',
    openEmail: 'Open email',
    deleteReceivedBody: 'It disappears for both you and the writer, and can\'t '
      + 'be restored. They can still write again.',
    block: 'Block this person',
    blockTitle: (name) => `Block ${name}?`,
    blockBody: 'All feedback from this person on all your resumes is deleted, '
      + 'and this account can\'t send you feedback again. We don\'t tell them, '
      + 'but they may notice.',
    blocked: (name) => `${name} is blocked.`,
    blockedTitle: (n) => `Blocked people (${n})`,
    unblock: 'Unblock',
    unblocked: (name) => `${name} is unblocked.`,
    blockLimit: 'You\'ve blocked 200 people, the most allowed. '
      + 'Unblock someone, or turn feedback off.',
    actionFailed: 'That didn\'t work. Try again.',
    reviewChanged:
      'The writer just edited this feedback. This is the latest version.',
    reviewGone: 'This feedback is gone.',
    retention: 'Feedback is kept for up to 180 days after the writer last '
      + 'saved it.',
    removedTitle: (count) => `Recently deleted feedback (${count})`,
    removedLead: 'The text is gone. You can still block the writer for 7 days '
      + 'after the feedback was deleted.',
    removedByWriter: (time) => `Deleted by the writer · ${time}`,
    removedByOwner: (time) => `Deleted by you · ${time}`,
    emptyTitle: 'No feedback yet',
    emptyOpen: 'Your public page has a Feedback button. Send the '
      + 'link to people whose opinion you want.',
    copyLink: 'Copy link',
    cardNew: (n) => `${n} new feedback ${n === 1 ? 'item' : 'items'}`,
  },
};
