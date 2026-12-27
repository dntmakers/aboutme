import type { WorkspaceCopy } from './workspace';

type ProjectProposalsCopy = {
  readonly title: string;
  readonly leadUpdate: (name: string) => string;
  readonly leadDelete: (name: string) => string;
  readonly leadStale: (
    name: string, kind: 'update' | 'delete',
  ) => string;
  readonly changedFields: (count: number) => string;
  readonly languageAdded: (language: string) => string;
  readonly languageRemoved: (language: string) => string;
  readonly languageRemovedShow: string;
  readonly defaultLanguage: string;
  readonly deleteEffect: (
    count: number, titles: readonly string[],
  ) => string;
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
    leadStale: (name, kind) => kind === 'delete'
      ? `${name} đã đề xuất xóa dự án này.`
      : `${name} đã đề xuất sửa dự án này.`,
    changedFields: (count) => `${count} trường thay đổi`,
    languageAdded: (language) => `Thêm ngôn ngữ ${language}`,
    languageRemoved: (language) =>
      `Bỏ ngôn ngữ ${language} và toàn bộ nội dung bằng ngôn ngữ này`,
    languageRemovedShow: 'Xem nội dung sẽ bị xóa',
    defaultLanguage: 'Ngôn ngữ mặc định',
    deleteEffect: (count, titles) => `Dự án đang hiện trên ${count} CV công `
      + `khai (${quoted(titles)}). Khi bạn chấp nhận, trang dự án ở đó ngừng `
      + 'hoạt động ngay.',
    publicEffect: (count, titles) => `Dự án đang hiện trên ${count} CV công `
      + `khai (${quoted(titles)}). Khi bạn chấp nhận, trang dự án ở các CV `
      + 'đó đổi ngay.',
    privateEffect:
      'Dự án chưa hiện trên CV công khai nào, nên chỉ bạn thấy thay đổi.',
    noUndo: 'Dự án không có lịch sử phiên bản, nên hãy đọc kỹ đề xuất của '
      + 'trợ lý AI trước khi chấp nhận.',
    several: 'Chấp nhận một đề xuất sẽ làm các đề xuất khác cho dự án này '
      + 'không còn áp dụng được.',
    acceptBlockedDirty:
      'Hãy lưu hoặc bỏ các thay đổi của bạn trước khi chấp nhận.',
    stale: 'Không còn áp dụng được: dự án đã thay đổi sau khi trợ lý AI đề '
      + 'xuất.',
    staleNow: 'Chưa chấp nhận được: dự án đã thay đổi sau khi trợ lý AI đề '
      + 'xuất. Bạn có thể bỏ qua đề xuất này.',
    accepted: 'Đã chấp nhận. Dự án đã được cập nhật.',
    acceptedPublic: (count) => 'Đã chấp nhận. Dự án đã được cập nhật, và '
      + `${count} CV công khai đang hiển thị nội dung mới.`,
    deletedByAccept: (name) =>
      `Đã xóa dự án “${name}” theo đề xuất bạn đã chấp nhận.`,
    rejected: 'Đã từ chối đề xuất. Dự án không thay đổi.',
    dismissed: 'Đã bỏ qua đề xuất không còn áp dụng được.',
    invalid: 'Chưa chấp nhận được đề xuất này: nếu áp dụng, dự án sẽ thiếu '
      + 'thông tin bắt buộc hoặc vượt giới hạn cho phép. Dự án không thay đổi.',
    loadFailed: 'Không tải được các đề xuất cho dự án này.',
  },
  en: {
    title: 'Proposed changes',
    leadUpdate: (name) => `${name} proposed changes to this project. It stays `
      + 'as it is until you accept.',
    leadDelete: (name) =>
      `${name} proposed deleting this project. It stays until you accept.`,
    leadStale: (name, kind) => kind === 'delete'
      ? `${name} proposed deleting this project.`
      : `${name} proposed changes to this project.`,
    changedFields: (count) => count === 1
      ? '1 field changes'
      : `${count} fields change`,
    languageAdded: (language) => `Add the language ${language}`,
    languageRemoved: (language) =>
      `Remove ${language} and its text`,
    languageRemovedShow: 'Show the text to be deleted',
    defaultLanguage: 'Default language',
    deleteEffect: (count, titles) => count === 1
      ? `This project is shown on 1 public resume (${quoted(titles)}). When `
      + 'you accept, its page there stops working at once.'
      : `This project is shown on ${count} public resumes (${quoted(titles)}).`
        + ' When you accept, its pages there stop working at once.',
    publicEffect: (count, titles) => count === 1
      ? `This project is shown on 1 public resume (${quoted(titles)}). When `
      + 'you accept, its page on it changes at once.'
      : `This project is shown on ${count} public resumes (${quoted(titles)}).`
        + ' When you accept, its page on them changes at once.',
    privateEffect:
      'No public resume shows this project, so only you see the change.',
    noUndo: 'Projects keep no version history, so read the AI assistant\'s '
      + 'proposal carefully before you accept.',
    several: 'Accepting one proposal makes the others for this project no '
      + 'longer apply.',
    acceptBlockedDirty: 'Save or discard your own changes before accepting.',
    stale: 'No longer applies: the project changed after the AI assistant '
      + 'proposed this.',
    staleNow: 'Couldn\'t accept: the project changed after the AI assistant '
      + 'proposed this. You can dismiss it.',
    accepted: 'Accepted. The project is updated.',
    acceptedPublic: (count) => count === 1
      ? 'Accepted. The project is updated, and 1 public resume now shows it.'
      : `Accepted. The project is updated, and ${count} public resumes now `
        + 'show it.',
    deletedByAccept: (name) =>
      `Accepted the proposal and deleted “${name}”.`,
    rejected: 'Rejected the proposal. The project didn\'t change.',
    dismissed: 'Dismissed the proposal that no longer applied.',
    invalid: 'This proposal can\'t be accepted: the project would be missing '
      + 'a required field or go over a limit. The project didn\'t change.',
    loadFailed: 'Couldn\'t load the proposals for this project.',
  },
};
