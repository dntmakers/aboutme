import type { ProposalSource } from '../editor/proposals/types';
import type { WorkspaceCopy } from './workspace';

type ProposalClaimsCopy = {
  readonly heading: string;
  readonly unsourced: string;
  readonly check: string;
  readonly count: (count: number) => string;
  readonly source: Readonly<Record<ProposalSource['kind'], {
    readonly before: string;
    readonly after: string;
  }>>;
  readonly more: (count: number) => string;
};

export const proposalClaimsCopy: WorkspaceCopy<ProposalClaimsCopy> = {
  vi: {
    heading: 'Nội dung mới từ trợ lý AI',
    unsourced: 'Trợ lý chưa nêu nguồn',
    check: 'Hãy kiểm tra xem có đúng với bạn không trước khi chấp nhận.',
    count: (count) => `${count} thay đổi chưa nêu nguồn`,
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
    heading: 'New content from the AI assistant',
    unsourced: 'No source named',
    check: 'Check that it is true for you before you accept.',
    count: (count) => (count === 1
      ? '1 change with no source named'
      : `${count} changes with no source named`),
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
