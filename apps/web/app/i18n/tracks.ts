import type { TrackKind } from '../components/tracks/trackDocument';
import type { Locale } from './locale';

export interface TracksCopy {
  readonly title: string;
  readonly lead: string;
  readonly count: (total: number, limit: number) => string;
  readonly newEntry: string;
  readonly limitReached: (limit: number) => string;
  readonly kinds: Readonly<Record<TrackKind, string>>;
  readonly kindLabel: string;
  readonly allKinds: string;
  readonly technologyFilter: string;
  readonly allTechnologies: string;
  readonly projectFilter: string;
  readonly allProjects: string;
  readonly search: string;
  readonly showResults: string;
  readonly listLabel: (month: string) => string;
  readonly moreTechnologies: (count: number) => string;
  readonly moreLinks: (count: number) => string;
  readonly byAssistant: string;
  readonly options: (title: string) => string;
  readonly edit: string;
  readonly startProject: string;
  readonly projectLimit: (limit: number) => string;
  readonly addToProject: string;
  readonly noProjects: string;
  readonly delete: string;
  readonly showMore: string;
  readonly loading: string;
  readonly empty: string;
  readonly emptyLead: string;
  readonly readArticle: string;
  readonly noMatch: string;
  readonly clearFilters: string;
  readonly loadFailed: string;
  readonly retry: string;
  readonly saved: string;
  readonly savedOutside: string;
  readonly deleted: string;
  readonly newTitle: string;
  readonly editTitle: string;
  readonly close: string;
  readonly date: string;
  readonly dateInvalid: (latest: string) => string;
  readonly kind: string;
  readonly entryTitle: string;
  readonly titleHint: string;
  readonly titleRequired: string;
  readonly tooLong: (limit: number) => string;
  readonly hiddenCharacters: string;
  readonly counter: (count: number, limit: number) => string;
  readonly body: string;
  readonly bodyHint: string;
  readonly bodyNearLimit: string;
  readonly bodyOverLimit: string;
  readonly links: string;
  readonly linkAddress: (row: number) => string;
  readonly linkLabel: (row: number) => string;
  readonly removeLink: (row: number) => string;
  readonly addLink: string;
  readonly linkInvalid: string;
  readonly linkRequired: string;
  readonly linkIncomplete: string;
  readonly linkTooLong: (limit: number) => string;
  readonly linksFull: (limit: number) => string;
  readonly project: string;
  readonly noProject: string;
  readonly save: string;
  readonly cancel: string;
  readonly deleteEntry: string;
  readonly editedByAssistant: (time: string) => string;
  readonly changedElsewhere: string;
  readonly reload: string;
  readonly checkFields: string;
  readonly gone: string;
  readonly projectGone: string;
  readonly full: string;
  readonly tryAgain: string;
  readonly sessionLost: string;
  readonly otherAccount: string;
  readonly deleteTitle: string;
  readonly deleteBody: (title: string) => string;
  readonly startTitle: string;
  readonly startDescription: string;
  readonly projectName: string;
  readonly useText: string;
  readonly repositoryLink: string;
  readonly demoLink: string;
  readonly noLink: string;
  readonly createProject: string;
  readonly startLinkFailed: (name: string) => string;
  readonly startLimit: (limit: number) => string;
  readonly startInvalid: string;
  readonly linkAgain: string;
  readonly addTitle: string;
  readonly addAction: string;
  readonly chooseProject: string;
  readonly alreadyLinked: string;
  readonly projectsFailed: string;
  readonly resumesChecking: string;
  readonly resumesFailed: string;
  readonly addMissing: (list: string) => string;
  readonly appendText: string;
  readonly descriptionLanguage: string;
  readonly technologiesFull: (limit: number) => string;
  readonly descriptionFull: string;
  readonly publicResumes: (count: number) => string;
  readonly added: (name: string) => string;
  readonly addChanged: string;
  readonly addLinkFailed: string;
  readonly linkProjectGone: string;
  readonly relatedTitle: string;
  readonly seeAll: string;
  readonly noRelated: string;
  readonly relatedFailed: string;
}

const viNumber = new Intl.NumberFormat('vi-VN');
const enNumber = new Intl.NumberFormat('en-US');

export const tracksCopy: Readonly<Record<Locale, TracksCopy>> = {
  vi: {
    title: 'Nhật ký',
    lead: 'Ghi lại việc bạn học và làm. Chỉ mình bạn xem được.',
    count: (total, limit) =>
      `${viNumber.format(total)} / ${viNumber.format(limit)}`,
    newEntry: 'Thêm mục',
    limitReached: (limit) =>
      `Đã đạt giới hạn ${viNumber.format(limit)} mục. `
      + 'Xóa bớt mục cũ để thêm mục mới.',
    kinds: {
      learning: 'Học',
      work: 'Công việc',
      project: 'Dự án',
      achievement: 'Thành tích',
      note: 'Ghi chú',
    },
    kindLabel: 'Loại',
    allKinds: 'Tất cả',
    technologyFilter: 'Công nghệ',
    allTechnologies: 'Tất cả công nghệ',
    projectFilter: 'Dự án',
    allProjects: 'Tất cả dự án',
    search: 'Tìm trong nhật ký',
    showResults: 'Xem kết quả',
    listLabel: (month) => `Các mục ${month}`,
    moreTechnologies: (count) => `+${count}`,
    moreLinks: (count) => `+${count}`,
    byAssistant: 'Trợ lý viết',
    options: (title) => `Tùy chọn cho “${title}”`,
    edit: 'Sửa',
    startProject: 'Tạo dự án từ mục này',
    projectLimit: (limit) => `Đã đủ ${limit} dự án`,
    addToProject: 'Thêm vào dự án',
    noProjects: 'Chưa có dự án nào',
    delete: 'Xóa',
    showMore: 'Xem thêm',
    loading: 'Đang tải…',
    empty: 'Chưa có mục nào.',
    emptyLead: 'Mỗi ngày viết vài dòng về điều bạn học hoặc làm. Sau này '
      + 'bạn sẽ có sẵn chất liệu để viết CV và dự án.',
    readArticle: 'Đọc cách ghi nhật ký',
    noMatch: 'Không có mục nào khớp bộ lọc.',
    clearFilters: 'Xóa bộ lọc',
    loadFailed: 'Không tải được nhật ký.',
    retry: 'Thử lại',
    saved: 'Đã lưu mục.',
    savedOutside: 'Đã lưu mục. Mục này không khớp bộ lọc bạn đang chọn.',
    deleted: 'Đã xóa mục.',
    newTitle: 'Thêm mục',
    editTitle: 'Sửa mục',
    close: 'Đóng',
    date: 'Ngày',
    dateInvalid: (latest) => `Chọn ngày từ 01/01/1970 đến ${latest}.`,
    kind: 'Loại',
    entryTitle: 'Tiêu đề',
    titleHint: 'Ví dụ: Học xong phần index trong PostgreSQL',
    titleRequired: 'Hãy nhập tiêu đề.',
    tooLong: (limit) => `Tối đa ${limit} ký tự.`,
    hiddenCharacters:
      'Có ký tự ẩn không dùng được, thường do dán từ nơi khác. '
      + 'Hãy xóa rồi gõ lại.',
    counter: (count, limit) => `${count} / ${limit}`,
    body: 'Nội dung',
    bodyHint: 'Văn bản thuần. Xuống dòng được giữ nguyên.',
    bodyNearLimit: 'Sắp đạt giới hạn độ dài.',
    bodyOverLimit: 'Nội dung dài quá giới hạn.',
    links: 'Liên kết',
    linkAddress: (row) => `Liên kết ${row}`,
    linkLabel: (row) => `Tên hiển thị ${row}`,
    removeLink: (row) => `Xóa liên kết ${row}`,
    addLink: 'Thêm liên kết',
    linkInvalid: 'Liên kết phải bắt đầu bằng https://',
    linkRequired: 'Hãy nhập địa chỉ cho liên kết này.',
    linkIncomplete:
      'Địa chỉ này chưa đủ, hoặc có dấu cách hay ký tự lạ.',
    linkTooLong: (limit) =>
      `Địa chỉ dài quá ${viNumber.format(limit)} byte.`,
    linksFull: (limit) => `Mỗi mục có tối đa ${limit} liên kết.`,
    project: 'Dự án',
    noProject: 'Không gắn dự án',
    save: 'Lưu',
    cancel: 'Hủy',
    deleteEntry: 'Xóa mục',
    editedByAssistant: (time) => `Trợ lý AI sửa mục này lần cuối, ${time}.`,
    changedElsewhere: 'Mục này đã thay đổi ở nơi khác.',
    reload: 'Tải lại',
    checkFields: 'Không thể lưu mục này. Hãy kiểm tra các trường rồi thử lại.',
    gone: 'Mục này không còn tồn tại.',
    projectGone:
      'Dự án đã bị xóa. Lưu lại để giữ mục không gắn dự án.',
    full: 'Nhật ký đã đầy. Xóa hoặc rút gọn mục cũ để thêm mục mới.',
    tryAgain: 'Chưa lưu được. Thử lại sau ít phút.',
    sessionLost: 'Phiên đăng nhập đã kết thúc. Hãy đăng nhập lại.',
    otherAccount:
      'Không lưu được vì trình duyệt này đã đăng nhập tài khoản khác.',
    deleteTitle: 'Xóa mục này?',
    deleteBody: (title) => `“${title}” sẽ bị xóa ngay và không khôi phục được.`,
    startTitle: 'Tạo dự án từ mục này',
    startDescription:
      'Bạn có thể sửa trước khi tạo. Dự án mới chưa hiển thị trên CV nào.',
    projectName: 'Tên dự án',
    useText: 'Dùng nội dung mục làm mô tả',
    repositoryLink: 'Liên kết mã nguồn',
    demoLink: 'Liên kết demo',
    noLink: 'Không có',
    createProject: 'Tạo dự án',
    startLinkFailed: (name) =>
      `Đã tạo dự án “${name}”, nhưng chưa gắn được mục này.`,
    startLimit: (limit) => `Đã đủ ${limit} dự án.`,
    startInvalid:
      'Không thể tạo dự án này. Hãy kiểm tra các '
      + 'trường rồi thử lại.',
    linkAgain: 'Gắn lại',
    addTitle: 'Thêm vào dự án',
    addAction: 'Thêm vào dự án',
    chooseProject: 'Chọn một dự án',
    alreadyLinked: 'Mục này đã gắn với dự án này.',
    projectsFailed: 'Không tải được danh sách dự án.',
    resumesChecking: 'Đang kiểm tra dự án này có trên CV công khai nào không…',
    resumesFailed: 'Chưa kiểm tra được dự án này có trên CV công khai nào '
      + 'không. Hãy thử lại, hoặc bỏ chọn các ô ở trên để chỉ gắn mục.',
    addMissing: (list) => `Thêm công nghệ còn thiếu: ${list}`,
    appendText: 'Thêm nội dung mục vào cuối phần mô tả',
    descriptionLanguage: 'Ngôn ngữ mô tả',
    technologiesFull: (limit) => `Dự án đã đủ ${limit} công nghệ.`,
    descriptionFull: 'Mô tả sẽ dài quá giới hạn.',
    publicResumes: (count) =>
      `Dự án này đang hiển thị trên ${count} CV công khai. `
      + 'Thay đổi sẽ hiện ngay trên trang dự án.',
    added: (name) => `Đã gắn mục với dự án “${name}”.`,
    addChanged: 'Dự án vừa thay đổi. Kiểm tra lại rồi thử lại.',
    addLinkFailed: 'Đã cập nhật dự án, nhưng chưa gắn được mục này.',
    linkProjectGone: 'Dự án đó đã bị xóa nên chưa gắn được mục này.',
    relatedTitle: 'Nhật ký liên quan',
    seeAll: 'Xem tất cả trong Nhật ký',
    noRelated: 'Chưa có mục nhật ký nào gắn với dự án này.',
    relatedFailed: 'Không tải được nhật ký liên quan.',
  },
  en: {
    title: 'Tracks',
    lead: 'A record of what you learn and do. Only you can read it.',
    count: (total, limit) =>
      `${enNumber.format(total)} / ${enNumber.format(limit)}`,
    newEntry: 'New entry',
    limitReached: (limit) =>
      `You have reached the limit of ${enNumber.format(limit)} entries. `
      + 'Delete old entries to add new ones.',
    kinds: {
      learning: 'Learning',
      work: 'Work',
      project: 'Project',
      achievement: 'Achievement',
      note: 'Note',
    },
    kindLabel: 'Kind',
    allKinds: 'All',
    technologyFilter: 'Technology',
    allTechnologies: 'All technologies',
    projectFilter: 'Project',
    allProjects: 'All projects',
    search: 'Search your tracks',
    showResults: 'Show results',
    listLabel: (month) => `Entries of ${month}`,
    moreTechnologies: (count) => `+${count}`,
    moreLinks: (count) => `+${count}`,
    byAssistant: 'By an assistant',
    options: (title) => `Options for “${title}”`,
    edit: 'Edit',
    startProject: 'Start a project from this entry',
    projectLimit: (limit) => `Project limit reached (${limit})`,
    addToProject: 'Add to a project',
    noProjects: 'No projects yet',
    delete: 'Delete',
    showMore: 'Show more',
    loading: 'Loading…',
    empty: 'No entries yet.',
    emptyLead: 'Write a few lines each day about what you learned or did. '
      + 'Later you will have the material for your resume and projects.',
    readArticle: 'Read how to keep a record',
    noMatch: 'No entries match these filters.',
    clearFilters: 'Clear filters',
    loadFailed: 'Could not load your tracks.',
    retry: 'Retry',
    saved: 'Entry saved.',
    savedOutside: 'Entry saved. It does not match the filters you chose.',
    deleted: 'Entry deleted.',
    newTitle: 'New entry',
    editTitle: 'Edit entry',
    close: 'Close',
    date: 'Date',
    dateInvalid: (latest) => `Choose a date from Jan 1, 1970 to ${latest}.`,
    kind: 'Kind',
    entryTitle: 'Title',
    titleHint: 'Example: Finished the indexing chapter of PostgreSQL',
    titleRequired: 'Enter a title.',
    tooLong: (limit) => `Use at most ${limit} characters.`,
    hiddenCharacters:
      'There is a hidden character here, often from pasted text. '
      + 'Delete it and type again.',
    counter: (count, limit) => `${count} / ${limit}`,
    body: 'Details',
    bodyHint: 'Plain text. Line breaks are kept.',
    bodyNearLimit: 'Close to the length limit.',
    bodyOverLimit: 'The text is over the length limit.',
    links: 'Links',
    linkAddress: (row) => `Link ${row}`,
    linkLabel: (row) => `Label ${row}`,
    removeLink: (row) => `Remove link ${row}`,
    addLink: 'Add link',
    linkInvalid: 'A link must start with https://',
    linkRequired: 'Enter an address for this link.',
    linkIncomplete:
      'This address is not complete or has a space or an unusual character.',
    linkTooLong: (limit) =>
      `The address is longer than ${enNumber.format(limit)} bytes.`,
    linksFull: (limit) => `An entry holds at most ${limit} links.`,
    project: 'Project',
    noProject: 'No project',
    save: 'Save',
    cancel: 'Cancel',
    deleteEntry: 'Delete entry',
    editedByAssistant: (time) =>
      `An AI assistant last edited this entry, ${time}.`,
    changedElsewhere: 'This entry changed somewhere else.',
    reload: 'Reload',
    checkFields:
      'This entry could not be saved. Check the '
      + 'fields and try again.',
    gone: 'This entry no longer exists.',
    projectGone:
      'That project was deleted. Save again to keep the entry without a '
      + 'project.',
    full:
      'Your tracks are full. Delete or shorten old '
      + 'entries to add new ones.',
    tryAgain: 'Could not save. Try again in a moment.',
    sessionLost: 'Your session ended. Sign in again.',
    otherAccount:
      'You cannot save here because this browser signed in to another '
      + 'account.',
    deleteTitle: 'Delete this entry?',
    deleteBody: (title) =>
      `“${title}” will be deleted at once and cannot be restored.`,
    startTitle: 'Start a project from this entry',
    startDescription: 'Edit anything before you create it. The new project '
      + 'is not shown on any resume yet.',
    projectName: 'Project name',
    useText: 'Use the entry text as the description',
    repositoryLink: 'Repository link',
    demoLink: 'Demo link',
    noLink: 'None',
    createProject: 'Create project',
    startLinkFailed: (name) =>
      `The project “${name}” was created, but this entry could not be `
      + 'linked to it.',
    startLimit: (limit) => `You have reached the limit of ${limit} projects.`,
    startInvalid:
      'This project could not be created. Check the fields and try again.',
    linkAgain: 'Link again',
    addTitle: 'Add to a project',
    addAction: 'Add to project',
    chooseProject: 'Choose a project',
    alreadyLinked: 'This entry is already linked to this project.',
    projectsFailed: 'Could not load your projects.',
    resumesChecking: 'Checking which public resumes show this project…',
    resumesFailed: 'Could not check which public resumes show this project. '
      + 'Try again, or clear the boxes above to only link the entry.',
    addMissing: (list) => `Add missing technologies: ${list}`,
    appendText: 'Append the entry text to the description',
    descriptionLanguage: 'Description language',
    technologiesFull: (limit) =>
      `The project already has ${limit} technologies.`,
    descriptionFull: 'The description would pass its limit.',
    publicResumes: (count) => count === 1
      ? 'This project is shown on 1 public resume. The change appears on its '
      + 'project page at once.'
      : `This project is shown on ${count} public resumes. The change appears `
        + 'on its project page at once.',
    added: (name) => `Entry linked to “${name}”.`,
    addChanged: 'The project just changed. Check and try again.',
    addLinkFailed:
      'The project was updated, but this entry could not be linked to it.',
    linkProjectGone:
      'That project was deleted, so the entry was not linked.',
    relatedTitle: 'Related tracks',
    seeAll: 'See all in Tracks',
    noRelated: 'No track entries are linked to this project.',
    relatedFailed: 'Could not load related tracks.',
  },
};
