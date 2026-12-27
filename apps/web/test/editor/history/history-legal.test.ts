import { describe, expect, it } from 'vitest';

import { legalCopy } from '../../../app/i18n/legal';

function sections(locale: 'en' | 'vi', page: 'privacy' | 'terms') {
  return legalCopy[locale][page].sections.flatMap(
    (section: { paragraphs?: readonly string[] }) => section.paragraphs ?? [],
  );
}

describe('history legal copy', () => {
  it('dates each notice by its last change', () => {
    expect(legalCopy.en.privacyUpdated).toBe('Last updated December 27, 2026');
    expect(legalCopy.en.termsUpdated).toBe('Last updated December 27, 2026');
    const vi = 'Cập nhật lần cuối ngày';
    expect(legalCopy.vi.privacyUpdated).toBe(`${vi} 27/12/2026`);
    expect(legalCopy.vi.termsUpdated).toBe(`${vi} 27/12/2026`);
  });

  it('states the 30 day history in the privacy notice', () => {
    expect(sections('en', 'privacy').join('\n')).toContain(
      'We keep your account, resumes, photos, projects, and tracks until you '
      + 'delete them or your account. Each resume also keeps earlier versions '
      + 'of its text, contact details, layout, title, and language for up to '
      + '30 days, so you can restore them. Text you remove from a resume stays '
      + 'in those versions until they are 30 days old or you delete the '
      + 'resume\'s history in the editor. Deleting a resume or your account '
      + 'deletes its history. The export includes your account profile, your '
      + 'resumes with their history and photos, the projects in your library, '
      + 'your tracks, your GitHub connection, the feedback you sent and '
      + 'received, records of feedback deleted in the last 7 days, and the '
      + 'people you blocked.',
    );
    expect(sections('vi', 'privacy').join('\n')).toContain(
      'Chúng tôi giữ tài khoản, CV, ảnh, dự án và nhật ký của bạn cho đến khi '
      + 'bạn xóa chúng hoặc xóa tài khoản. Mỗi CV còn giữ các phiên bản trước '
      + 'của nội dung, thông tin liên hệ, bố cục, tiêu đề và ngôn ngữ trong '
      + 'tối đa 30 ngày để bạn có thể khôi phục. Nội dung bạn xóa khỏi CV vẫn '
      + 'nằm trong các phiên bản đó cho đến khi chúng đủ 30 ngày hoặc bạn xóa '
      + 'lịch sử của CV trong trình chỉnh sửa. Xóa CV hoặc tài khoản sẽ xóa '
      + 'lịch sử của CV. Bản xuất gồm hồ sơ tài khoản, các CV kèm lịch sử và '
      + 'ảnh, dự án trong thư viện, nhật ký, kết nối GitHub, các góp ý bạn đã '
      + 'gửi và đã nhận, bản ghi về góp ý bị xóa trong 7 ngày gần nhất, và '
      + 'danh sách người bạn đã chặn.',
    );
  });

  it('keeps history out of the content permission end', () => {
    expect(sections('en', 'terms').join('\n')).toContain(
      'This permission ends when you delete the content, except for earlier '
      + 'versions in a resume\'s history until they are 30 days old or you '
      + 'delete that history, and backup copies until they expire.',
    );
    expect(sections('vi', 'terms').join('\n')).toContain(
      'Quyền này chấm dứt khi bạn xóa nội dung, trừ các phiên bản trước '
      + 'trong lịch sử CV cho đến khi chúng đủ 30 ngày hoặc bạn xóa lịch sử '
      + 'đó, và các bản sao lưu cho đến khi chúng hết hạn.',
    );
  });
});
