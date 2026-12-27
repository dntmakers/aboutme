import { type LegalCopy, type LegalSection, legalCopy } from './legal';
import type { Locale } from './locale';

export interface Replacement {
  readonly heading: string;
  readonly change: (section: LegalSection) => LegalSection;
}

interface ReviewText {
  readonly privacyUpdatedReview: string;
  readonly termsUpdatedReview: string;
  readonly privacy: readonly Replacement[];
  readonly terms: readonly Replacement[];
}

export function swapOnce(
  section: LegalSection,
  from: string,
  to: string,
): LegalSection {
  const paragraphs = section.paragraphs ?? [];
  const found = paragraphs.join('\n').split(from).length - 1;
  if (found !== 1) {
    throw new Error(`${section.heading}: ${found} matches of "${from}"`);
  }
  return {
    ...section,
    paragraphs: paragraphs.map((text) => text.replace(from, () => to)),
  };
}

function swap(from: string, to: string): Replacement['change'] {
  return (section) => swapOnce(section, from, to);
}

const reviewText: Record<Locale, ReviewText> = {
  vi: {
    privacyUpdatedReview: 'Cập nhật lần cuối ngày 27/12/2026',
    termsUpdatedReview: 'Cập nhật lần cuối ngày 27/12/2026',
    privacy: [
      {
        heading: 'Trợ lý AI đã kết nối',
        change: (section) => ({
          ...section,
          paragraphs: [
            'Trợ lý bạn kết nối chỉ làm được những gì bạn cho phép: đọc CV '
            + 'hoặc dự án trong thư viện, và, nếu bạn cấp quyền chỉnh sửa, '
            + 'tạo, sửa hoặc xóa CV, ảnh và dự án. Trợ lý không thể xuất bản '
            + 'hay hủy xuất bản CV. Mọi CV đang công khai đều được bật xem '
            + 'lại, trừ khi bạn tắt. Khi xem lại đang bật, thay đổi của trợ lý '
            + 'trên CV đó, hoặc trên dự án gắn với CV đó (kể cả ở mục đang ẩn '
            + 'hoặc trong đề xuất đang chờ), được lưu thành đề xuất và chỉ có '
            + 'hiệu lực khi bạn chấp nhận. Trợ lý cũng không '
            + 'tải ảnh lên hay xóa được CV đó. Trợ lý vẫn thay đổi được ngay '
            + 'những thứ sau: CV chưa công khai, kể cả xóa CV đó; CV công khai '
            + 'mà bạn đã tắt xem lại, và nếu trợ lý xóa CV này thì đường dẫn '
            + 'của nó ngừng hoạt động; và dự án trong thư viện chưa gắn với CV '
            + 'nào có bật xem lại, cũng không nằm trong đề xuất đang chờ của '
            + 'CV đó.',
            'Chúng tôi giữ một đề xuất tối đa 14 ngày kể từ thay đổi đầu tiên '
            + 'của nó, rồi xóa nội dung đề xuất. Kết quả của đề xuất (đã chấp '
            + 'nhận, bị từ chối, đã bỏ qua, hết hạn hoặc bị hủy), không kèm '
            + 'nội dung, '
            + 'được giữ thêm 7 ngày để trợ lý đọc. Mỗi đề xuất đang chờ còn '
            + 'giữ nguồn mà trợ lý nêu cho nội dung mới, gồm loại nguồn và một '
            + 'tên ngắn; dữ liệu này bị xóa cùng nội dung đề xuất. Thu hồi '
            + 'quyền của một trợ lý sẽ hủy các đề xuất đang chờ của trợ lý đó; '
            + 'xóa một dự án trong thư viện sẽ hủy các đề xuất đang chờ cho dự '
            + 'án đó; xóa CV hoặc tài khoản sẽ xóa các đề xuất của chúng. Trợ '
            + 'lý không đọc được lịch sử CV hay đề xuất của trợ lý khác. Nội '
            + 'dung trợ lý đọc được sẽ đến dịch vụ AI mà bạn chọn, có thể ở '
            + 'ngoài Việt Nam. Bạn là người quyết định việc chuyển dữ liệu '
            + 'này. Bạn có thể thu hồi quyền bất cứ lúc nào trong Cài đặt.',
          ],
        }),
      },
      {
        heading: 'Quyền kiểm soát của bạn',
        change: swap(
          'dự án trong thư viện, nhật ký, kết nối GitHub,',
          'dự án trong thư viện, các đề xuất đang chờ cho CV và dự án, nhật '
          + 'ký, kết nối GitHub,',
        ),
      },
    ],
    terms: [
      {
        heading: 'Nội dung của bạn',
        change: swap(
          'ví dụ khi bạn xuất bản CV.',
          'ví dụ khi bạn xuất bản CV. Nội dung một trợ lý đề xuất cho CV '
          + 'hoặc dự án của bạn được lưu theo cùng quyền này trong lúc chờ '
          + 'bạn quyết định, tối đa 14 ngày.',
        ),
      },
    ],
  },
  en: {
    privacyUpdatedReview: 'Last updated December 27, 2026',
    termsUpdatedReview: 'Last updated December 27, 2026',
    privacy: [
      {
        heading: 'Connected AI assistants',
        change: (section) => ({
          ...section,
          paragraphs: [
            'An AI assistant you connect can do only what you allow: read your '
            + 'resumes or the projects in your library and, with write access, '
            + 'create, edit, or delete resumes, photos, and projects. It '
            + 'cannot publish or unpublish. Review is on for every published '
            + 'resume unless you turn it off. While review is on, the '
            + 'assistant\'s changes to that resume, or to a project linked to '
            + 'it (including in a hidden entry or a waiting proposal), '
            + 'are stored as proposals and take effect only when you accept '
            + 'them. The assistant also cannot delete that resume or upload a '
            + 'photo to it. An assistant can still change these at once: an '
            + 'unpublished resume, including deleting it; a published resume '
            + 'where you turned review off, where deleting it takes its link '
            + 'down; and a library project that is not linked to a resume '
            + 'with review on or to its waiting proposals.',
            'We keep a proposal for up to 14 days from its first change, then '
            + 'delete its content. Its outcome (accepted, rejected, dismissed, '
            + 'expired, or withdrawn), without the content, is kept for 7 more '
            + 'days so '
            + 'the assistant can read it. Each pending proposal also keeps the '
            + 'source the assistant named for new content, as a kind and a '
            + 'short name; it is deleted with the proposed text. Revoking an '
            + 'assistant discards its waiting proposals; deleting a library '
            + 'project discards the proposals waiting for it; and deleting a '
            + 'resume or your account deletes its proposals. An assistant '
            + 'cannot read a resume\'s history or another assistant\'s '
            + 'proposals. Content the assistant reads goes to the AI service '
            + 'you chose, which may be outside Vietnam. You decide this '
            + 'transfer. You can revoke access at any time in Settings.',
          ],
        }),
      },
      {
        heading: 'Your controls',
        change: swap(
          'the projects in your library, your tracks, your GitHub connection,',
          'the projects in your library, the proposals waiting for your '
          + 'resumes and projects, your tracks, your GitHub connection,',
        ),
      },
    ],
    terms: [
      {
        heading: 'Your content',
        change: swap(
          'for example by publishing a resume.',
          'for example by publishing a resume. Text an assistant proposes '
          + 'for your resume or project is stored under the same permission '
          + 'while it waits for your decision, for up to 14 days.',
        ),
      },
    ],
  },
};

export function replaceSections(
  sections: readonly LegalSection[],
  replacements: readonly Replacement[],
): readonly LegalSection[] {
  for (const { heading } of replacements) {
    if (sections.filter((item) => item.heading === heading).length !== 1) {
      throw new Error(`no single legal section "${heading}"`);
    }
  }
  return sections.map((section) => replacements
    .find((item) => item.heading === section.heading)
    ?.change(section) ?? section);
}

export function legalView(locale: Locale, reviewing: boolean): LegalCopy {
  const copy = legalCopy[locale];
  if (!reviewing) return copy;
  const review = reviewText[locale];
  return {
    ...copy,
    privacyUpdated: review.privacyUpdatedReview,
    termsUpdated: review.termsUpdatedReview,
    privacy: {
      ...copy.privacy,
      sections: replaceSections(copy.privacy.sections, review.privacy),
    },
    terms: {
      ...copy.terms,
      sections: replaceSections(copy.terms.sections, review.terms),
    },
  };
}
