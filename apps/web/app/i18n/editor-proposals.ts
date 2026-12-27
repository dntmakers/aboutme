import type { WorkspaceCopy } from './workspace';

export type EditorProposalsCopy = {
  readonly toolName: (n: number) => string;
  readonly count: (n: number) => string;
  readonly countName: (n: number) => string;
  readonly publicNote: (link: string) => string;
  readonly privateNote: string;
  readonly reviewOffNote: string;
  readonly unpublishedNote: string;
  readonly acceptBlocked: string;
  readonly offlineBlocked: string;
  readonly groupLabel: (name: string) => string;
  readonly assistantUnnamed: string;
  readonly groupCount: (n: number) => string;
  readonly expires: (days: number) => string;
  readonly expiresToday: string;
  readonly disconnected: string;
  readonly acceptAll: string;
  readonly rejectAll: string;
  readonly moreCards: (n: number) => string;
  readonly retention: string;
  readonly arrived: (n: number, name: string) => string;
  readonly withdrawn: string;
  readonly loading: string;
  readonly loadFailed: string;
  readonly offline: (time: string) => string;
  readonly emptyTitle: string;
  readonly emptyOn: string;
  readonly emptyUnpublished: string;
  readonly emptyOff: string;
  readonly openPublish: string;
  readonly titleEntry: (section: string, entry: string) => string;
  readonly titleMetadata: string;
  readonly titleSeveral: string;
  readonly entryUntitled: string;
  readonly updatedTag: string;
  readonly current: string;
  readonly proposed: string;
  readonly becomes: string;
  readonly empty: string;
  readonly default: string;
  readonly projectIsLinked: string;
  readonly projectNotLinked: string;
  readonly shown: string;
  readonly hidden: string;
  readonly newEntry: string;
  readonly deletedEntry: string;
  readonly deleteEntryNote: string;
  readonly newSection: string;
  readonly deletedSection: string;
  readonly deleteSectionNote: (n: number) => string;
  readonly sectionEntries: (n: number) => string;
  readonly entryDetails: string;
  readonly placement: string;
  readonly position: (n: number, total: number) => string;
  readonly movedFrom: (n: number) => string;
  readonly movedFromColumn: (column: string, n: number) => string;
  readonly photoCrop: string;
  readonly photoDelete: string;
  readonly noCrop: string;
  readonly noPhoto: string;
  readonly photoUnavailable: string;
  readonly photoLoadFailed: string;
  readonly photoDeleteNote: string;
  readonly projectLink: (project: string) => string;
  readonly projectRefresh: (project: string) => string;
  readonly projectRefreshNote: string;
  readonly projectContent: string;
  readonly projectPinned: (time: string) => string;
  readonly projectLinkPublic: string;
  readonly projectChecking: string;
  readonly showMore: string;
  readonly showLess: string;
  readonly marksBelow: string;
  readonly moreParts: (n: number) => string;
  readonly marksSkipped: string;
  readonly markSummary: (added: number, removed: number) => string;
  readonly blockSummary: (
    changed: number,
    added: number,
    removed: number,
  ) => string;
  readonly itemSummary: (
    added: number,
    changed: number,
    removed: number,
  ) => string;
  readonly stale: string;
  readonly staleShow: string;
  readonly staleUnreadable: string;
  readonly stalePartUnreadable: string;
  readonly openEntry: string;
  readonly openSection: string;
  readonly entryWaiting: string;
  readonly personalWaiting: string;
  readonly showChange: string;
  readonly accept: string;
  readonly reject: string;
  readonly dismiss: string;
  readonly accepting: string;
  readonly rejecting: string;
  readonly dismissing: string;
  readonly cancel: string;
  readonly acceptAllTitle: (n: number, name: string) => string;
  readonly acceptAllPublic: (link: string) => string;
  readonly acceptAllPrivate: string;
  readonly acceptAllStale: (n: number) => string;
  readonly acceptAllUnsourced: (n: number) => string;
  readonly acceptAllShared: (names: readonly string[]) => string;
  readonly undoNote: string;
  readonly rejectAllTitle: (n: number, name: string) => string;
  readonly rejectAllBody: string;
  readonly acceptedPrivate: (n: number) => string;
  readonly acceptedPublic: (n: number, link: string) => string;
  readonly openHistory: string;
  readonly rejected: (n: number) => string;
  readonly dismissed: string;
  readonly changed: string;
  readonly changedAll: string;
  readonly staleNow: string;
  readonly staleAll: (n: number) => string;
  readonly revisionChanged: string;
  readonly invalid: string;
  readonly invalidAll: string;
  readonly projectLinked: string;
  readonly projectLinkedAll: string;
  readonly gone: string;
  readonly network: string;
  readonly busy: string;
  readonly failed: string;
};

function quoted(names: readonly string[]): string {
  return names.map((name) => `“${name}”`).join(', ');
}

function counted(n: number, one: string, many: string): string {
  return n === 1 ? `1 ${one}` : `${n} ${many}`;
}

function listed(
  start: string,
  parts: readonly (readonly [number, string])[],
  and: string,
  none: string,
): string {
  const said = parts.filter(([n]) => n > 0).map(([, text]) => text);
  const last = said.pop();
  if (last === undefined) return none;
  return said.length === 0
    ? `${start}${last}.`
    : `${start}${said.join(', ')}${and}${last}.`;
}

export const editorProposalsCopy: WorkspaceCopy<EditorProposalsCopy> = {
  vi: {
    toolName: (n) => `Thay đổi được đề xuất, ${n} đang chờ`,
    count: (n) => `${n} đang chờ`,
    countName: (n) => `${n} thay đổi đang chờ bạn xem lại`,
    publicNote: (link) =>
      'Chỉ khi bạn chấp nhận, thay đổi của trợ lý AI mới vào CV và hiện ngay '
      + 'tại '
      + `${link}.`,
    privateNote: 'Chỉ khi bạn chấp nhận, thay đổi của trợ lý AI mới vào CV. CV '
      + 'chưa công khai, nên chỉ bạn thấy.',
    reviewOffNote: 'Bạn đã tắt xem lại cho CV này, nên trợ lý AI lưu thay '
      + 'đổi mới trực tiếp. Các thay đổi dưới đây vẫn chờ bạn quyết định.',
    unpublishedNote: 'CV này không còn công khai, nên trợ lý AI lưu thay đổi '
      + 'mới trực tiếp. Các thay đổi dưới đây vẫn chờ bạn quyết định.',
    acceptBlocked: 'Chờ CV lưu xong rồi mới chấp nhận được. Nếu có thông báo '
      + 'ở trên hoặc một ô bạn điền chưa xong, hãy xử lý trước.',
    offlineBlocked: 'Bạn đang ngoại tuyến. Hãy kết nối lại để chấp nhận hoặc '
      + 'từ chối.',
    groupLabel: (name) => `Thay đổi do ${name} đề xuất`,
    assistantUnnamed: 'Một trợ lý AI',
    groupCount: (n) => `${n} thay đổi`,
    expires: (days) => `Hết hạn sau ${days} ngày`,
    expiresToday: 'Hết hạn hôm nay',
    disconnected: 'Trợ lý AI này không còn kết nối với tài khoản của bạn.',
    acceptAll: 'Chấp nhận tất cả',
    rejectAll: 'Từ chối tất cả',
    moreCards: (n) => `Hiện thêm ${n} thay đổi`,
    retention: 'Thay đổi bạn chưa quyết định sẽ tự hết hạn sau 14 ngày, tính '
      + 'từ lúc trợ lý bắt đầu đợt đề xuất này.',
    arrived: (n, name) => `${name} vừa đề xuất ${n} thay đổi mới.`,
    withdrawn: 'Trợ lý đã rút lại một thay đổi.',
    loading: 'Đang tải các thay đổi được đề xuất',
    loadFailed: 'Không tải được các thay đổi được đề xuất.',
    offline: (time) =>
      `Bạn đang ngoại tuyến. Đây là danh sách tải lúc ${time}. Hãy kết nối `
      + 'lại để chấp nhận hoặc từ chối.',
    emptyTitle: 'Không có thay đổi nào chờ xem lại',
    emptyOn: 'Khi một trợ lý AI sửa CV này, thay đổi sẽ nằm ở đây chờ bạn '
      + 'chấp nhận.',
    emptyUnpublished: 'CV này chưa công khai, nên trợ lý AI lưu thay đổi '
      + 'trực tiếp. Sau khi bạn xuất bản, thay đổi của trợ lý sẽ chờ ở đây.',
    emptyOff: 'Bạn đã tắt Xem lại thay đổi của trợ lý AI cho CV này, nên trợ '
      + 'lý lưu thay đổi thẳng lên CV đang công khai.',
    openPublish: 'Mở cài đặt xuất bản',
    titleEntry: (section, entry) => `${section} › ${entry}`,
    titleMetadata: 'Tên và ngôn ngữ CV',
    titleSeveral: 'Nhiều phần của CV',
    entryUntitled: 'Mục chưa có tiêu đề',
    updatedTag: 'Vừa cập nhật',
    current: 'Hiện tại',
    proposed: 'Đề xuất',
    becomes: 'thành',
    empty: 'Trống',
    default: 'Mặc định',
    projectIsLinked: 'Có gắn dự án',
    projectNotLinked: 'Không gắn dự án',
    shown: 'Hiện',
    hidden: 'Ẩn',
    newEntry: 'Mục mới',
    deletedEntry: 'Mục sẽ bị xóa',
    deleteEntryNote: 'Mục này sẽ bị xóa khỏi CV.',
    newSection: 'Phần mới',
    deletedSection: 'Phần sẽ bị xóa',
    deleteSectionNote: (n) => (n === 0
      ? 'Phần này sẽ bị xóa khỏi CV.'
      : `Phần này và ${n} mục trong đó sẽ bị xóa khỏi CV.`),
    sectionEntries: (n) => `${n} mục`,
    entryDetails: 'Xem chi tiết',
    placement: 'Vị trí các phần',
    position: (n, total) => `Vị trí ${n} trong ${total} mục`,
    movedFrom: (n) => `trước đây ở vị trí ${n}`,
    movedFromColumn: (column, n) => `trước đây ở ${column}, vị trí ${n}`,
    photoCrop: 'Vùng cắt ảnh',
    photoDelete: 'Xóa ảnh',
    noCrop: 'Không cắt',
    noPhoto: 'Không có ảnh',
    photoUnavailable: 'Không tải được ảnh để so sánh. Nếu bạn chấp nhận, '
      + 'vùng cắt vẫn thay đổi.',
    photoLoadFailed: 'Không tải được ảnh hiện tại.',
    photoDeleteNote: 'Ảnh sẽ bị gỡ khỏi CV. Muốn dùng ảnh khác, bạn tải lên '
      + 'trong mục Ảnh.',
    projectLink: (project) => `Thêm dự án “${project}” vào CV`,
    projectRefresh: (project) =>
      `Lấy lại nội dung từ dự án “${project}”`,
    projectRefreshNote: 'Tiêu đề, phụ đề, liên kết, thời gian và mô tả của '
      + 'mục được thay bằng nội dung của dự án.',
    projectContent: 'Nội dung trang dự án',
    projectPinned: (time) => `Theo bản dự án lưu lúc ${time}.`,
    projectLinkPublic:
      'Khi bạn chấp nhận, trang dự án này công khai cùng CV.',
    projectChecking: 'Đang kiểm tra dự án có hiện trên CV công khai khác của '
      + 'bạn không. Kiểm tra xong bạn mới chấp nhận được.',
    showMore: 'Hiện thêm',
    showLess: 'Thu gọn',
    marksBelow: 'còn thay đổi bên dưới',
    moreParts: (n) => `Hiện thêm ${n} chỗ thay đổi`,
    marksSkipped: 'Nội dung quá dài nên chỗ khác nhau không được đánh dấu. '
      + 'Hãy đọc cả hai bản.',
    markSummary: (added, removed) =>
      `Đề xuất thêm ${added} từ và bỏ ${removed} từ.`,
    blockSummary: (changed, added, removed) =>
      `Đề xuất sửa ${changed} đoạn, thêm ${added} đoạn và bỏ ${removed} đoạn.`,
    itemSummary: (added, changed, removed) => listed('Đề xuất ', [
      [added, `thêm ${added} mục`],
      [changed, `sửa ${changed} mục`],
      [removed, `bỏ ${removed} mục`],
    ], ' và ', 'Đề xuất chỉ đổi thứ tự.'),
    stale: 'Không còn áp dụng được: CV hoặc dự án liên quan đã thay đổi sau '
      + 'khi trợ lý AI đề xuất.',
    staleShow: 'Xem nội dung đã đề xuất',
    staleUnreadable: 'Không còn đọc được nội dung đã đề xuất.',
    stalePartUnreadable: 'Một phần nội dung đã đề xuất không còn đọc được.',
    openEntry: 'Mở mục này',
    openSection: 'Mở phần này',
    entryWaiting: 'Mục này có thay đổi chờ xem lại. Nếu bạn sửa trước, thay '
      + 'đổi đó có thể không còn áp dụng được.',
    personalWaiting: 'Thông tin cá nhân có thay đổi chờ xem lại. Nếu bạn sửa '
      + 'trước, thay đổi đó có thể không còn áp dụng được.',
    showChange: 'Xem thay đổi',
    accept: 'Chấp nhận',
    reject: 'Từ chối',
    dismiss: 'Bỏ qua',
    accepting: 'Đang chấp nhận…',
    rejecting: 'Đang từ chối…',
    dismissing: 'Đang bỏ qua…',
    cancel: 'Hủy',
    acceptAllTitle: (n, name) => `Chấp nhận ${n} thay đổi của ${name}?`,
    acceptAllPublic: (link) =>
      `CV này đang công khai. Người mở ${link} sẽ thấy các thay đổi này ngay `
      + 'khi bạn chấp nhận.',
    acceptAllPrivate:
      'CV này chưa công khai, nên chỉ bạn thấy các thay đổi.',
    acceptAllStale: (n) =>
      `${n} thay đổi không còn áp dụng được sẽ ở lại để bạn bỏ qua.`,
    acceptAllUnsourced: (n) =>
      `${n} thay đổi trong số này thêm nội dung mà trợ lý chưa nêu nguồn.`,
    acceptAllShared: (names) =>
      `Dự án ${quoted(names)} đã hiển thị trên một CV công khai khác.`,
    undoNote: 'CV hiện tại được lưu vào Lịch sử trước, nên bạn có thể khôi '
      + 'phục.',
    rejectAllTitle: (n, name) => `Từ chối ${n} thay đổi của ${name}?`,
    rejectAllBody: 'Các thay đổi này sẽ bị bỏ, kể cả những thay đổi không còn '
      + 'áp dụng được. Bạn không lấy lại được chúng, nhưng trợ lý có thể đề '
      + 'xuất lại. CV không thay đổi.',
    acceptedPrivate: (n) =>
      `Đã chấp nhận ${n} thay đổi. Bản trước đó đã được lưu vào Lịch sử.`,
    acceptedPublic: (n, link) =>
      `Đã chấp nhận ${n} thay đổi, và ${link} đang hiển thị nội dung mới. `
      + 'Bản trước đó đã được lưu vào Lịch sử.',
    openHistory: 'Mở Lịch sử',
    rejected: (n) => `Đã từ chối ${n} thay đổi. CV không thay đổi.`,
    dismissed: 'Đã bỏ qua thay đổi không còn áp dụng được.',
    changed: 'Trợ lý vừa cập nhật thay đổi này. Hãy đọc nội dung mới rồi '
      + 'quyết định lại.',
    changedAll: 'Trợ lý vừa cập nhật một số thay đổi, nên chưa có gì được '
      + 'thực hiện. Hãy đọc các thay đổi có nhãn Vừa cập nhật rồi thử lại.',
    staleNow: 'Chưa chấp nhận được: CV đã thay đổi sau khi trợ lý đề xuất. '
      + 'Bạn có thể bỏ qua thay đổi này.',
    staleAll: (n) =>
      `Chưa có gì được chấp nhận vì ${n} thay đổi không còn áp dụng được. `
      + 'Chọn Chấp nhận tất cả lần nữa để chấp nhận những thay đổi còn lại.',
    revisionChanged: 'CV vừa thay đổi ở nơi khác, và trình chỉnh sửa đã tải '
      + 'bản mới nhất. Hãy xem lại rồi chấp nhận lần nữa.',
    invalid: 'Chưa chấp nhận được thay đổi này: nếu áp dụng, CV sẽ thiếu '
      + 'thông tin bắt buộc hoặc vượt giới hạn cho phép. CV không thay đổi.',
    invalidAll: 'Chưa chấp nhận được tất cả cùng lúc: nếu áp dụng, CV sẽ '
      + 'thiếu thông tin bắt buộc hoặc vượt giới hạn cho phép. Hãy chấp nhận '
      + 'từng thay đổi để tìm thay đổi bị chặn. CV không thay đổi.',
    projectLinked: 'Dự án này đã được gắn ở một mục khác trong CV. Hãy từ '
      + 'chối thay đổi này, hoặc xóa mục kia trước.',
    projectLinkedAll: 'Chưa có gì được chấp nhận vì một dự án đã được gắn ở '
      + 'mục khác trong CV. Hãy chấp nhận từng thay đổi để tìm thay đổi bị '
      + 'chặn.',
    gone: 'Thay đổi này không còn nữa. Có thể nó đã hết hạn, đã được xử lý ở '
      + 'thẻ khác, hoặc bạn đã thu hồi quyền của trợ lý.',
    network: 'Chưa xác nhận được vì lỗi kết nối. Hãy thử lại; thay đổi sẽ '
      + 'không bị áp dụng hai lần.',
    busy: 'Hệ thống đang bận. Hãy thử lại sau ít phút.',
    failed: 'Chưa thực hiện được. CV không thay đổi.',
  },
  en: {
    toolName: (n) => `Proposed changes, ${n} waiting`,
    count: (n) => `${n} waiting`,
    countName: (n) => (n === 1
      ? '1 change waiting for your review'
      : `${n} changes waiting for your review`),
    publicNote: (link) =>
      'The AI assistant\'s changes reach your resume only when you accept '
      + 'them. Accepted changes show at '
      + `${link} at once.`,
    privateNote: 'The AI assistant\'s changes reach your resume only when you '
      + 'accept them. This resume isn\'t public, so only you see it.',
    reviewOffNote: 'Review is off for this resume, so assistants save new '
      + 'changes directly. The changes below still wait for your decision.',
    unpublishedNote: 'This resume is no longer public, so assistants save new '
      + 'changes directly. The changes below still wait for your decision.',
    acceptBlocked: 'You can accept once the resume is saved. If a notice '
      + 'shows above, or you left a field half filled in, finish that first.',
    offlineBlocked: 'You\'re offline. Reconnect to accept or reject.',
    groupLabel: (name) => `Changes proposed by ${name}`,
    assistantUnnamed: 'An AI assistant',
    groupCount: (n) => counted(n, 'change', 'changes'),
    expires: (days) => `Expires in ${counted(days, 'day', 'days')}`,
    expiresToday: 'Expires today',
    disconnected: 'This AI assistant is no longer connected to your account.',
    acceptAll: 'Accept all',
    rejectAll: 'Reject all',
    moreCards: (n) => `Show ${counted(n, 'more change', 'more changes')}`,
    retention: 'Changes you haven\'t decided expire 14 days after the '
      + 'assistant began this set of proposals.',
    arrived: (n, name) =>
      `${name} just proposed ${counted(n, 'new change', 'new changes')}.`,
    withdrawn: 'The assistant withdrew a change.',
    loading: 'Loading proposed changes',
    loadFailed: 'Couldn\'t load the proposed changes.',
    offline: (time) =>
      `You're offline. This is the list as loaded at ${time}. Reconnect to `
      + 'accept or reject.',
    emptyTitle: 'No changes to review',
    emptyOn: 'When an AI assistant edits this resume, its changes wait here '
      + 'until you accept them.',
    emptyUnpublished: 'This resume isn\'t public, so assistants save changes '
      + 'directly. After you publish it, their changes wait here.',
    emptyOff: 'You turned off Review assistant changes for this resume, so '
      + 'assistants save changes straight to the public resume.',
    openPublish: 'Open publish settings',
    titleEntry: (section, entry) => `${section} › ${entry}`,
    titleMetadata: 'Resume title and language',
    titleSeveral: 'Several parts of the resume',
    entryUntitled: 'Untitled entry',
    updatedTag: 'Updated',
    current: 'Current',
    proposed: 'Proposed',
    becomes: 'becomes',
    empty: 'Empty',
    default: 'Default',
    projectIsLinked: 'Linked to a project',
    projectNotLinked: 'Not linked to a project',
    shown: 'Shown',
    hidden: 'Hidden',
    newEntry: 'New entry',
    deletedEntry: 'Entry to delete',
    deleteEntryNote: 'This entry is deleted from the resume.',
    newSection: 'New section',
    deletedSection: 'Section to delete',
    deleteSectionNote: (n) => (n === 0
      ? 'This section is deleted from the resume.'
      : `This section and its ${counted(n, 'entry', 'entries')} are deleted `
        + 'from the resume.'),
    sectionEntries: (n) => counted(n, 'entry', 'entries'),
    entryDetails: 'Show details',
    placement: 'Section placement',
    position: (n, total) => `Position ${n} of ${total}`,
    movedFrom: (n) => `was at position ${n}`,
    movedFromColumn: (column, n) => `was in ${column}, position ${n}`,
    photoCrop: 'Photo crop',
    photoDelete: 'Remove the photo',
    noCrop: 'No crop',
    noPhoto: 'No photo',
    photoUnavailable: 'The photo couldn\'t be loaded to compare. The crop '
      + 'still changes if you accept.',
    photoLoadFailed: 'The current photo couldn\'t be loaded.',
    photoDeleteNote: 'The photo is removed from the resume. To use another, '
      + 'upload it in Photo.',
    projectLink: (project) => `Add the project “${project}” to the resume`,
    projectRefresh: (project) => `Refresh from the project “${project}”`,
    projectRefreshNote: 'The entry\'s title, subtitle, link, dates and '
      + 'description are replaced with the project\'s text.',
    projectContent: 'Project page content',
    projectPinned: (time) => `From the project as saved at ${time}.`,
    projectLinkPublic: 'When you accept, this project page becomes public '
      + 'with the resume.',
    projectChecking: 'Checking whether your other public resumes show the '
      + 'project. You can accept when the check ends.',
    showMore: 'Show more',
    showLess: 'Show less',
    marksBelow: 'more changes below',
    moreParts: (n) => `Show ${counted(n, 'more part', 'more parts')}`,
    marksSkipped: 'This text is too long to mark the differences. Read both '
      + 'versions.',
    markSummary: (added, removed) =>
      `The proposal adds ${counted(added, 'word', 'words')} and removes `
      + `${removed}.`,
    blockSummary: (changed, added, removed) =>
      `The proposal changes ${counted(changed, 'block', 'blocks')}, adds `
      + `${added} and removes ${removed}.`,
    itemSummary: (added, changed, removed) => listed('The proposal ', [
      [added, `adds ${counted(added, 'item', 'items')}`],
      [changed, `changes ${counted(changed, 'item', 'items')}`],
      [removed, `removes ${counted(removed, 'item', 'items')}`],
    ], ' and ', 'The proposal only changes the order.'),
    stale: 'No longer applies: the resume or a linked project changed after '
      + 'the AI assistant proposed this.',
    staleShow: 'Show what was proposed',
    staleUnreadable: 'What was proposed can no longer be read.',
    stalePartUnreadable: 'Part of what was proposed can no longer be read.',
    openEntry: 'Open this entry',
    openSection: 'Open this section',
    entryWaiting: 'This entry has a change waiting for your review. If you '
      + 'edit it first, that change may no longer apply.',
    personalWaiting: 'Your personal details have a change waiting for your '
      + 'review. If you edit them first, that change may no longer apply.',
    showChange: 'Show the change',
    accept: 'Accept',
    reject: 'Reject',
    dismiss: 'Dismiss',
    accepting: 'Accepting…',
    rejecting: 'Rejecting…',
    dismissing: 'Dismissing…',
    cancel: 'Cancel',
    acceptAllTitle: (n, name) =>
      `Accept ${counted(n, 'change', 'changes')} from ${name}?`,
    acceptAllPublic: (link) =>
      `This resume is public. Anyone who opens ${link} sees these changes as `
      + 'soon as you accept them.',
    acceptAllPrivate:
      'This resume isn\'t public, so only you see the changes.',
    acceptAllStale: (n) =>
      `${counted(n, 'change that no longer applies stays',
        'changes that no longer apply stay')} for you to dismiss.`,
    acceptAllUnsourced: (n) =>
      `${n} of these changes ${n === 1 ? 'adds' : 'add'} content with no `
      + 'source named.',
    acceptAllShared: (names) => names.length === 1
      ? `${quoted(names)} is already shown on another public resume.`
      : `${quoted(names)} are already shown on other public resumes.`,
    undoNote: 'The current resume is saved to History first, so you can '
      + 'restore it.',
    rejectAllTitle: (n, name) =>
      `Reject ${counted(n, 'change', 'changes')} from ${name}?`,
    rejectAllBody: 'These changes are discarded, including any that no longer '
      + 'apply. You can\'t get them back, but the assistant can propose them '
      + 'again. Your resume doesn\'t change.',
    acceptedPrivate: (n) =>
      `Accepted ${counted(n, 'change', 'changes')}. The version before them `
      + 'is saved in History.',
    acceptedPublic: (n, link) =>
      `Accepted ${counted(n, 'change', 'changes')}, and ${link} now shows `
      + 'them. The version before them is saved in History.',
    openHistory: 'Open History',
    rejected: (n) =>
      `Rejected ${counted(n, 'change', 'changes')}. Your resume didn't change.`,
    dismissed: 'Dismissed the change that no longer applied.',
    changed: 'The assistant just updated this change. Read the new version, '
      + 'then decide again.',
    changedAll: 'The assistant just updated some changes, so nothing was done. '
      + 'Read the ones tagged Updated, then try again.',
    staleNow: 'Couldn\'t accept: the resume changed after the assistant '
      + 'proposed this. You can dismiss it.',
    staleAll: (n) =>
      `Nothing was accepted because ${counted(n, 'change no longer applies',
        'changes no longer apply')}. Choose Accept all again to accept the `
        + 'rest.',
    revisionChanged: 'The resume just changed elsewhere, and the editor now '
      + 'has the latest version. Check again, then accept.',
    invalid: 'This change can\'t be accepted: the resume would be missing a '
      + 'required field or go over a limit. Your resume didn\'t change.',
    invalidAll: 'These can\'t all be accepted together: the resume would be '
      + 'missing a required field or go over a limit. Accept them one by one '
      + 'to find the blocked change. Your resume didn\'t change.',
    projectLinked: 'This project is already linked in another entry on this '
      + 'resume. Reject this change, or delete the other entry first.',
    projectLinkedAll: 'Nothing was accepted because one project is already '
      + 'linked in another entry on this resume. Accept the changes one by one '
      + 'to find the blocked one.',
    gone: 'This change is gone. It may have expired, been decided in another '
      + 'tab, or been withdrawn when you revoked the assistant.',
    network: 'We couldn\'t confirm this because of a connection problem. Try '
      + 'again; it won\'t be applied twice.',
    busy: 'The service is busy. Try again in a few minutes.',
    failed: 'That didn\'t work. Nothing changed.',
  },
};
