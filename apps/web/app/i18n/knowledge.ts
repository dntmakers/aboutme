import type { KnowledgeGroup } from '../knowledge/types';
import type { Locale } from './locale';
import { pageTitle } from './meta';

export type KnowledgeProductLink
  = 'resume-language' | 'english-terms' | 'ats-basics' | 'projects-as-proof';

export interface KnowledgeCopy {
  readonly pageTitle: string;
  readonly index: {
    readonly heading: string;
    readonly lead: string;
  };
  readonly groups: Readonly<Record<KnowledgeGroup, string>>;
  readonly mcpCard: {
    readonly title: string;
    readonly summary: string;
  };
  readonly closing: {
    readonly heading: string;
    readonly create: string;
    readonly templates: string;
  };
  readonly breadcrumbName: string;
  readonly indexLink: string;
  readonly updated: {
    readonly pattern: string;
    readonly dateLocale: string;
    readonly dateOptions: Readonly<Intl.DateTimeFormatOptions>;
  };
  readonly contents: string;
  readonly note: string;
  readonly verdicts: {
    readonly good: string;
    readonly avoid: string;
  };
  readonly actions: string;
  readonly sources: string;
  readonly more: {
    readonly heading: string;
    readonly all: string;
  };
  readonly productLinks: Readonly<Record<KnowledgeProductLink, string>>;
}

export const knowledgeCopy: Record<Locale, KnowledgeCopy> = {
  vi: {
    pageTitle: pageTitle('Cẩm nang'),
    index: {
      heading: 'Cẩm nang cho người mới vào nghề',
      lead: 'Cách viết CV IT ở Việt Nam, từ mục đầu tiên đến dự án có bằng '
        + 'chứng. Viết cho sinh viên mới ra trường và lập trình viên mới đi '
        + 'làm.',
    },
    groups: {
      write: 'Viết CV',
      start: 'Mới vào nghề',
      grow: 'Tiến bộ mỗi ngày',
    },
    mcpCard: {
      title: 'Kết nối trợ lý AI của bạn',
      summary: 'Để Claude hoặc trợ lý khác đọc và sửa CV ngay trong tài khoản '
        + 'của bạn. Việc xuất bản vẫn do bạn quyết định.',
    },
    closing: {
      heading: 'Sẵn sàng viết CV?',
      create: 'Tạo CV của bạn',
      templates: 'Xem mẫu CV',
    },
    breadcrumbName: 'Đường dẫn',
    indexLink: 'Cẩm nang',
    updated: {
      pattern: 'Cập nhật {date}',
      dateLocale: 'vi-VN',
      dateOptions: { day: '2-digit', month: '2-digit', year: 'numeric' },
    },
    contents: 'Trong bài này',
    note: 'Lưu ý',
    verdicts: { good: 'Nên viết', avoid: 'Nên tránh' },
    actions: 'Làm ngay trên aboutme.vn',
    sources: 'Nguồn',
    more: { heading: 'Bài khác trong nhóm', all: 'Tất cả bài viết' },
    productLinks: {
      'resume-language': 'Nên chọn tiếng Việt hay tiếng Anh?',
      'english-terms': 'Thuật ngữ nào nên giữ tiếng Anh?',
      'ats-basics': 'Cách viết CV để ATS đọc được',
      'projects-as-proof': 'Cách viết dự án để người đọc kiểm tra được',
    },
  },
  en: {
    pageTitle: pageTitle('Guides'),
    index: {
      heading: 'Guides for starting out in tech',
      lead: 'How to write a tech resume in Vietnam, from the first section to '
        + 'projects with proof. For new graduates and junior developers.',
    },
    groups: {
      write: 'Write your resume',
      start: 'Starting out',
      grow: 'Keep growing',
    },
    mcpCard: {
      title: 'Connect your AI assistant',
      summary: 'Let Claude or another assistant read and edit the resumes in '
        + 'your account. Publishing stays with you.',
    },
    closing: {
      heading: 'Ready to write your resume?',
      create: 'Create your resume',
      templates: 'See templates',
    },
    breadcrumbName: 'Breadcrumb',
    indexLink: 'Guides',
    updated: {
      pattern: 'Updated {date}',
      dateLocale: 'en-US',
      dateOptions: { month: 'short', day: 'numeric', year: 'numeric' },
    },
    contents: 'In this article',
    note: 'Note',
    verdicts: { good: 'Good', avoid: 'Avoid' },
    actions: 'Try it on aboutme.vn',
    sources: 'Sources',
    more: { heading: 'More in this group', all: 'All guides' },
    productLinks: {
      'resume-language': 'Should I choose Vietnamese or English?',
      'english-terms': 'Which terms stay in English?',
      'ats-basics': 'How to write a resume an ATS can read',
      'projects-as-proof': 'How to write a project a reader can check',
    },
  },
};

export function updatedLine(locale: Locale, date: string): string {
  const { pattern, dateLocale, dateOptions } = knowledgeCopy[locale].updated;
  const formatted = new Intl.DateTimeFormat(
    dateLocale, { ...dateOptions, timeZone: 'UTC' },
  ).format(new Date(`${date}T00:00:00Z`));
  return pattern.replace('{date}', formatted);
}
