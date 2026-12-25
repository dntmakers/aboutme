import type { WorkspaceCopy } from './workspace';

type ProjectProposalsCopy = {
  readonly title: string;
  readonly leadUpdate: (name: string) => string;
  readonly leadDelete: (name: string) => string;
  readonly changedFields: (count: number) => string;
  readonly languageAdded: (language: string) => string;
  readonly languageRemoved: (language: string) => string;
  readonly defaultLanguage: string;
  readonly deletePages: string;
  readonly publicEffect: (
    count: number, titles: readonly string[],
  ) => string;
  readonly privateEffect: string;
  readonly noUndo: string;
  readonly several: string;
  readonly acceptBlockedDirty: string;
  readonly stale: string;
  readonly staleNow: string;
  readonly accepted: string;
  readonly acceptedPublic: (count: number) => string;
  readonly deletedByAccept: (name: string) => string;
  readonly rejected: string;
  readonly dismissed: string;
  readonly invalid: string;
  readonly loadFailed: string;
};

const quoted = (titles: readonly string[]): string =>
  titles.map((title) => `“${title}”`).join(', ');

export const projectProposalsCopy: WorkspaceCopy<ProjectProposalsCopy> = {
  vi: {
    title: 'Thay đổi được đề xuất',
    leadUpdate: (name) => `${name} đề xuất sửa dự án này. Dự án giữ nguyên `
      + 'cho đến khi bạn chấp nhận.',
    leadDelete: (name) => `${name} đề xuất xóa dự án này. Dự án vẫn còn cho `
      + 'đến khi bạn chấp nhận.',
    changedFields: (count) => `${count} trường thay đổi`,
    languageAdded: (language) => `Thêm ngôn ngữ ${language}`,
    languageRemoved: (language) =>
      `Bỏ ngôn ngữ ${language} cùng nội dung của nó`,
    defaultLanguage: 'Ngôn ngữ mặc định',
    deletePages: 'Các trang dự án công khai của nó sẽ ngừng hoạt động.',
    publicEffect: (count, titles) => `Dự án đang hiện trên ${count} CV công `
      + `khai (${quoted(titles)}). Khi bạn chấp nhận, trang dự án ở các CV `
      + 'đó đổi ngay.',
    privateEffect:
      'Dự án chưa hiện trên CV công khai nào, nên chỉ bạn thấy thay đổi.',
    noUndo: 'Dự án không có lịch sử phiên bản, nên hãy đọc kỹ trước khi '
      + 'chấp nhận.',
    several: 'Chấp nhận một đề xuất sẽ làm các đề xuất khác cho dự án này '
      + 'không còn áp dụng được.',
    acceptBlockedDirty:
      'Hãy lưu hoặc bỏ các thay đổi của bạn trước khi chấp nhận.',
    stale: 'Không còn áp dụng được: dự án đã thay đổi sau khi trợ lý đề xuất.',
    staleNow: 'Chưa chấp nhận được: dự án đã thay đổi sau khi trợ lý đề xuất. '
      + 'Bạn có thể bỏ qua đề xuất này.',
    accepted: 'Đã chấp nhận. Dự án đã được cập nhật.',
    acceptedPublic: (count) => 'Đã chấp nhận. Dự án đã được cập nhật, và '
      + `${count} CV công khai đang hiển thị nội dung mới.`,
    deletedByAccept: (name) =>
      `Đã xóa dự án ${name} theo đề xuất bạn chấp nhận.`,
    rejected: 'Đã từ chối đề xuất. Dự án không thay đổi.',
    dismissed: 'Đã bỏ qua đề xuất không còn áp dụng được.',
    invalid: 'Không thể chấp nhận vì dự án sau thay đổi không đạt các kiểm '
      + 'tra hiện tại. Dự án không thay đổi.',
    loadFailed: 'Không tải được các đề xuất cho dự án này.',
  },
  en: {
    title: 'Proposed changes',
    leadUpdate: (name) => `${name} proposed changes to this project. It stays `
      + 'as it is until you accept.',
    leadDelete: (name) =>
      `${name} proposed deleting this project. It stays until you accept.`,
    changedFields: (count) => count === 1
      ? '1 field changes'
      : `${count} fields change`,
    languageAdded: (language) => `Add the language ${language}`,
    languageRemoved: (language) =>
      `Remove the language ${language} and its text`,
    defaultLanguage: 'Default language',
    deletePages: 'Its public project pages stop working.',
    publicEffect: (count, titles) => count === 1
      ? `This project is shown on 1 public resume (${quoted(titles)}). When `
      + 'you accept, its page on it changes at once.'
      : `This project is shown on ${count} public resumes (${quoted(titles)}).`
        + ' When you accept, its page on them changes at once.',
    privateEffect:
      'No public resume shows this project, so only you see the change.',
    noUndo: 'Projects keep no version history, so read this carefully before '
      + 'you accept.',
    several: 'Accepting one proposal makes the others for this project no '
      + 'longer apply.',
    acceptBlockedDirty: 'Save or discard your own changes before accepting.',
    stale: 'No longer applies: the project changed after the assistant '
      + 'proposed this.',
    staleNow: 'Couldn\'t accept: the project changed after the assistant '
      + 'proposed this. You can dismiss it.',
    accepted: 'Accepted. The project is updated.',
    acceptedPublic: (count) => count === 1
      ? 'Accepted. The project is updated, and 1 public resume now shows it.'
      : `Accepted. The project is updated, and ${count} public resumes now `
        + 'show it.',
    deletedByAccept: (name) =>
      `Deleted the project ${name}, as the proposal you accepted asked.`,
    rejected: 'Rejected the proposal. The project didn\'t change.',
    dismissed: 'Dismissed the proposal that no longer applied.',
    invalid: 'This can\'t be accepted because the project wouldn\'t pass the '
      + 'current checks with it. Nothing changed.',
    loadFailed: 'Couldn\'t load the proposals for this project.',
  },
};
