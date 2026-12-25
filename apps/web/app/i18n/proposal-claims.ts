import type { ClaimSourceKind } from '../editor/proposals/types';
import type { WorkspaceCopy } from './workspace';

type ProposalClaimsCopy = {
  readonly heading: string;
  readonly unsourced: string;
  readonly summary: (count: number) => string;
  readonly source: Readonly<
    Record<ClaimSourceKind, (note: string) => string>
  >;
  readonly more: (count: number) => string;
};

export const proposalClaimsCopy: WorkspaceCopy<ProposalClaimsCopy> = {
  vi: {
    heading: 'Nội dung mới',
    unsourced: 'Chưa có nguồn',
    summary: (count) => `${count} thay đổi có nội dung mới chưa có nguồn. `
      + 'Hãy kiểm tra trước khi chấp nhận.',
    source: {
      owner_statement: () =>
        'Nguồn trợ lý nêu: bạn nói trong cuộc trò chuyện',
      owner_document: (note) =>
        `Nguồn trợ lý nêu: tài liệu bạn đưa, “${note}”`,
      resume: (note) => `Nguồn trợ lý nêu: CV khác của bạn, “${note}”`,
      library_project: (note) =>
        `Nguồn trợ lý nêu: dự án “${note}” trong thư viện`,
    },
    more: (count) => `Xem thêm ${count} mục`,
  },
  en: {
    heading: 'New content',
    unsourced: 'No source',
    summary: (count) => (count === 1
      ? '1 change adds content with no source. '
      + 'Check them before you accept.'
      : `${count} changes add content with no source. `
        + 'Check them before you accept.'),
    source: {
      owner_statement: () =>
        'Source named by the assistant: you said it in the chat',
      owner_document: (note) =>
        `Source named by the assistant: a document you gave, “${note}”`,
      resume: (note) =>
        `Source named by the assistant: another resume of yours, “${note}”`,
      library_project: (note) =>
        `Source named by the assistant: library project “${note}”`,
    },
    more: (count) => `Show ${count} more`,
  },
};
