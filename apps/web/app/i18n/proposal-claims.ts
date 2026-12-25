import type { ProposalSource } from '../editor/proposals/types';
import type { WorkspaceCopy } from './workspace';

type ProposalClaimsCopy = {
  readonly heading: string;
  readonly unsourced: string;
  readonly summary: (count: number) => string;
  readonly source: Readonly<Record<ProposalSource['kind'], {
    readonly before: string;
    readonly after: string;
  }>>;
  readonly more: (count: number) => string;
};

export const proposalClaimsCopy: WorkspaceCopy<ProposalClaimsCopy> = {
  vi: {
    heading: 'Nội dung mới',
    unsourced: 'Chưa có nguồn',
    summary: (count) => `${count} thay đổi có nội dung mới chưa có nguồn. `
      + 'Hãy kiểm tra trước khi chấp nhận.',
    source: {
      owner_statement: {
        before: 'Nguồn trợ lý nêu: bạn nói trong cuộc trò chuyện', after: '',
      },
      owner_document: {
        before: 'Nguồn trợ lý nêu: tài liệu bạn đưa, “', after: '”',
      },
      resume: { before: 'Nguồn trợ lý nêu: CV khác của bạn, “', after: '”' },
      library_project: {
        before: 'Nguồn trợ lý nêu: dự án “', after: '” trong thư viện',
      },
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
      owner_statement: {
        before: 'Source named by the assistant: you said it in the chat',
        after: '',
      },
      owner_document: {
        before: 'Source named by the assistant: a document you gave, “',
        after: '”',
      },
      resume: {
        before: 'Source named by the assistant: another resume of yours, “',
        after: '”',
      },
      library_project: {
        before: 'Source named by the assistant: library project “',
        after: '”',
      },
    },
    more: (count) => `Show ${count} more`,
  },
};
