import { type LegalCopy, type LegalSection, legalCopy } from './legal';
import type { Locale } from './locale';

interface Replacement {
  readonly heading: string;
  readonly change: (section: LegalSection) => LegalSection;
}

interface ReviewText {
  readonly privacyUpdatedReview: string;
  readonly termsUpdatedReview: string;
  readonly privacy: readonly Replacement[];
  readonly terms: readonly Replacement[];
}

function paragraphs(
  change: (text: string) => string,
): Replacement['change'] {
  return (section) => ({
    ...section,
    paragraphs: section.paragraphs?.map(change),
  });
}

const reviewText: Record<Locale, ReviewText> = {
  vi: {
    privacyUpdatedReview: 'Cập nhật lần cuối ngày 25/12/2026',
    termsUpdatedReview: 'Cập nhật lần cuối ngày 25/12/2026',
    privacy: [
      {
        heading: 'Trợ lý AI được kết nối',
        change: (section) => ({
          ...section,
          paragraphs: [
            'Trợ lý AI bạn kết nối chỉ làm được những gì bạn cho phép: đọc '
            + 'CV, và nếu bạn cấp quyền ghi, tạo, sửa hoặc xóa CV và ảnh. Trợ '
            + 'lý không thể xuất bản hay hủy xuất bản CV. Mọi CV đang công '
            + 'khai đều được bật xem lại, trừ khi bạn tắt: thay đổi của trợ '
            + 'lý được lưu thành đề xuất và chỉ vào CV khi bạn chấp nhận '
            + 'trong trình chỉnh sửa, và trợ lý không tải ảnh lên hay xóa được '
            + 'CV đó. Trợ lý vẫn thay đổi được ngay những thứ sau: CV chưa '
            + 'công khai, kể cả xóa CV đó; CV công khai mà bạn đã tắt xem '
            + 'lại, và nếu trợ lý xóa CV này thì đường dẫn của nó ngừng hoạt '
            + 'động; và dự án trong thư viện không hiện trên CV nào có bật '
            + 'xem lại.',
            'Chúng tôi giữ một đề xuất tối đa 14 ngày kể từ thay đổi đầu tiên '
            + 'của nó, rồi xóa nội dung đề xuất. Kết quả của đề xuất (đã chấp '
            + 'nhận, bị từ chối, hết hạn hoặc bị hủy), không kèm nội dung, '
            + 'được giữ thêm 7 ngày để trợ lý đọc. Mỗi đề xuất đang chờ còn '
            + 'giữ nguồn mà trợ lý nêu cho nội dung mới, gồm loại nguồn và '
            + 'một tên ngắn; dữ liệu này bị xóa cùng nội dung đề xuất. Thu '
            + 'hồi quyền của một trợ '
            + 'lý sẽ hủy các đề xuất còn chờ của trợ lý đó; xóa CV hoặc tài '
            + 'khoản sẽ xóa các đề xuất của chúng. Trợ lý không đọc được lịch '
            + 'sử CV hay đề xuất của trợ lý khác. Nội dung trợ lý đọc được sẽ '
            + 'đến dịch vụ AI mà bạn chọn, có thể ở ngoài Việt Nam. Bạn là '
            + 'người quyết định việc chuyển dữ liệu này. Bạn có thể thu hồi '
            + 'quyền bất cứ lúc nào trong Cài đặt.',
          ],
        }),
      },
      {
        heading: 'Quyền kiểm soát của bạn',
        change: paragraphs((text) => text.replace(
          'Bản xuất gồm hồ sơ, các CV cùng lịch sử của chúng, và ảnh trong '
          + 'CV của bạn.',
          'Bản xuất gồm hồ sơ, các CV cùng lịch sử và các đề xuất còn chờ '
          + 'của chúng, và ảnh trong CV của bạn.',
        )),
      },
    ],
    terms: [
      {
        heading: 'Nội dung của bạn',
        change: paragraphs((text) => text.replace(
          'ví dụ khi bạn xuất bản CV.',
          'ví dụ khi bạn xuất bản CV. Nội dung một trợ lý AI đề xuất cho CV '
          + 'của bạn được lưu theo cùng quyền này trong lúc chờ bạn quyết '
          + 'định, tối đa 14 ngày.',
        )),
      },
    ],
  },
  en: {
    privacyUpdatedReview: 'Last updated December 25, 2026',
    termsUpdatedReview: 'Last updated December 25, 2026',
    privacy: [
      {
        heading: 'Connected AI assistants',
        change: (section) => ({
          ...section,
          paragraphs: [
            'An AI assistant you connect can do only what you allow: read '
            + 'your resumes and, with write access, create, edit, or delete '
            + 'resumes and photos. It cannot publish or unpublish. Review is '
            + 'on for every published resume unless you turn it off: the '
            + 'assistant\'s changes are stored as proposals and reach the '
            + 'resume only when you accept them in the editor, and the '
            + 'assistant cannot upload a photo to that resume or delete it. '
            + 'An assistant can still change these at once: an unpublished '
            + 'resume, including deleting it; a published resume where you '
            + 'turned review off, where deleting it takes its link down; and '
            + 'a library project that no resume with review on shows.',
            'We keep a proposal for up to 14 days from its first change, '
            + 'then delete its content. Its outcome (accepted, rejected, '
            + 'expired, or withdrawn), without the content, is kept for 7 '
            + 'more days so the assistant can read it. Each pending proposal '
            + 'also keeps the source the assistant named for new content, as '
            + 'a kind and a short name; it is deleted with the proposed text. '
            + 'Revoking an assistant discards its waiting proposals, and '
            + 'deleting a resume or your account deletes its proposals. An '
            + 'assistant cannot read a resume\'s history or another '
            + 'assistant\'s proposals. Content the assistant reads goes to '
            + 'the AI service you chose, which may be outside Vietnam. You '
            + 'decide this transfer. You can revoke access at any time in '
            + 'Settings.',
          ],
        }),
      },
      {
        heading: 'Your controls',
        change: paragraphs((text) => text.replace(
          'The export includes your profile, your resumes with their '
          + 'history, and resume photos.',
          'The export includes your profile, your resumes with their history '
          + 'and waiting proposals, and resume photos.',
        )),
      },
    ],
    terms: [
      {
        heading: 'Your content',
        change: paragraphs((text) => text.replace(
          'for example by publishing a resume.',
          'for example by publishing a resume. Text an AI assistant '
          + 'proposes for your resume is stored under the same permission '
          + 'while it waits for your decision, for up to 14 days.',
        )),
      },
    ],
  },
};

function replaced(
  sections: readonly LegalSection[],
  replacements: readonly Replacement[],
): readonly LegalSection[] {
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
      sections: replaced(copy.privacy.sections, review.privacy),
    },
    terms: {
      ...copy.terms,
      sections: replaced(copy.terms.sections, review.terms),
    },
  };
}
