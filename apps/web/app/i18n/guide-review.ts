import { type GuideCopy, type GuideInline, guideCopy } from './guide';
import type { Locale } from './locale';

type GuideLine = readonly GuideInline[];

export type GuideView = Omit<GuideCopy, 'canCannot' | 'tryRequest'> & {
  readonly canCannot: Omit<GuideCopy['canCannot'], 'can'> & {
    readonly can: readonly (string | GuideLine)[];
  };
  readonly tryRequest: Omit<GuideCopy['tryRequest'], 'after'> & {
    readonly after: GuideLine;
  };
};

const t = (text: string): GuideInline => ({ kind: 'text', text });
const b = (text: string): GuideInline => ({ kind: 'strong', text });
const settings = (text: string): GuideInline => ({
  kind: 'link', text, href: '/app/settings/sessions', external: false,
});

interface ReviewText {
  readonly edit: string;
  readonly photo: string;
  readonly remove: string;
  readonly projects: GuideLine;
  readonly ownProposals: string;
  readonly cannotDecide: string;
  readonly after: GuideLine;
  readonly revoke: GuideLine;
  readonly reviewPoint: GuideLine;
  readonly pair: GuideCopy['troubleshooting']['pairs'][number];
}

const reviewText: Record<Locale, ReviewText> = {
  vi: {
    edit: 'Sửa nội dung, các mục, bố cục, thông tin cá nhân và giao diện. Với '
      + 'CV đang công khai có bật xem lại, thay đổi chờ bạn chấp nhận.',
    photo: 'Tải lên, cắt hoặc xóa ảnh chân dung. Với CV đang công khai có bật '
      + 'xem lại, việc cắt và xóa ảnh chờ bạn chấp nhận, còn tải ảnh lên thì '
      + 'bạn tự làm trong trình chỉnh sửa.',
    remove: 'Xóa CV chưa công khai. CV đang công khai thì chỉ bạn xóa được, '
      + 'trừ khi bạn đã tắt xem lại cho CV đó; khi ấy trợ lý xóa được và đường '
      + 'dẫn công khai cũng bị gỡ.',
    projects: [
      t('Đọc và chỉnh sửa dự án trong thư viện, và gắn dự án vào CV. Dự án '
        + 'đang hiện trên CV có bật xem lại thì trợ lý không sửa hay xóa được; '
        + 'bạn sửa trong mục '),
      b('Dự án'), t('.'),
    ],
    ownProposals: 'Xem những thay đổi chính nó đã đề xuất và biết bạn chấp '
      + 'nhận hay từ chối.',
    cannotDecide: 'Tự chấp nhận thay đổi nó đề xuất, tắt chế độ xem lại, hay '
      + 'xem và khôi phục lịch sử CV.',
    after: [
      t('Với CV đang công khai có bật xem lại, mở trình chỉnh sửa và chọn '),
      b('Thay đổi được đề xuất'),
      t(' để chấp nhận hoặc từ chối từng thay đổi; trang công khai chỉ đổi sau '
        + 'khi bạn chấp nhận. Với CV chưa xuất bản, thay đổi được lưu ngay, và '
        + 'bạn tự xuất bản khi sẵn sàng.'),
    ],
    revoke: [
      t('Thu hồi bất cứ lúc nào trong '), settings('Cài đặt'),
      t(' > Tác nhân đã kết nối. Yêu cầu tiếp theo của trợ lý sẽ bị từ chối; '
        + 'các thay đổi đã lưu vẫn còn, còn các thay đổi đang chờ bạn xem lại '
        + 'sẽ bị hủy.'),
    ],
    reviewPoint: [
      t('Xem lại thay đổi của trợ lý AI được bật sẵn cho mọi CV và có hiệu '
        + 'lực khi CV công khai. Bạn bật hoặc tắt cho từng CV trong hộp '
        + 'thoại '),
      b('Xuất bản'), t('; trợ lý không đổi được cài đặt này.'),
    ],
    pair: {
      question: 'Trợ lý báo thay đổi đang chờ, hoặc không tải được ảnh, không '
        + 'xóa được CV.',
      answer: [
        t('CV đó đang công khai và có bật xem lại. Mở CV trong trình chỉnh sửa '
          + 'và chọn '),
        b('Thay đổi được đề xuất'),
        t(' để chấp nhận hoặc từ chối. Việc tải ảnh lên và xóa CV thì bạn tự '
          + 'làm trong trình chỉnh sửa.'),
      ],
    },
  },
  en: {
    edit: 'Edit content, sections, layout, personal details, and styling. On a '
      + 'published resume with review on, the changes wait until you accept '
      + 'them.',
    photo: 'Upload, crop, or remove the photo. On a published resume with '
      + 'review on, a crop or removal waits until you accept it, and you '
      + 'upload a photo yourself in the editor.',
    remove: 'Delete an unpublished resume. Only you can delete a published '
      + 'one, unless you turned review off for it; then the assistant can, and '
      + 'its public link comes down.',
    projects: [
      t('Read and edit the projects in your library and link them to your '
        + 'resumes. It can\'t edit or delete a project shown on a resume with '
        + 'review on; you edit it in '),
      b('Projects'), t('.'),
    ],
    ownProposals: 'See the changes it proposed itself and whether you accepted '
      + 'or rejected them.',
    cannotDecide: 'Accept its own proposed changes, turn review off, or read '
      + 'or restore your resume history.',
    after: [
      t('For a published resume with review on, open the editor and choose '),
      b('Proposed changes'),
      t(' to accept or reject each change; the public page changes only after '
        + 'you accept. For an unpublished resume, changes are saved at once, '
        + 'and you publish it yourself when you are ready.'),
    ],
    revoke: [
      t('Revoke any time in '), settings('Settings'),
      t(' > Connected agents. The assistant\'s next request is refused; '
        + 'changes it already saved stay, and changes still waiting for your '
        + 'review are discarded.'),
    ],
    reviewPoint: [
      t('Review of assistant changes is on for every resume and takes effect '
        + 'while the resume is public. You turn it on or off for each resume '
        + 'in the '),
      b('Publish'), t(' dialog; an assistant cannot change it.'),
    ],
    pair: {
      question: 'The assistant says its changes are waiting, or it cannot '
        + 'upload a photo or delete a resume.',
      answer: [
        t('That resume is published with review on. Open it in the editor and '
          + 'choose '),
        b('Proposed changes'),
        t(' to accept or reject. Upload a photo or delete the resume yourself '
          + 'in the editor.'),
      ],
    },
  },
};

export function guideView(locale: Locale, reviewing: boolean): GuideView {
  const copy = guideCopy[locale];
  if (!reviewing) {
    return {
      ...copy,
      tryRequest: { ...copy.tryRequest, after: [t(copy.tryRequest.after)] },
    };
  }
  const review = reviewText[locale];
  const [list, create] = copy.canCannot.can;
  return {
    ...copy,
    canCannot: {
      ...copy.canCannot,
      can: [
        list ?? '',
        create ?? '',
        review.edit,
        review.photo,
        review.remove,
        review.projects,
        review.ownProposals,
      ],
      cannot: [...copy.canCannot.cannot, review.cannotDecide],
    },
    tryRequest: { ...copy.tryRequest, after: review.after },
    privacy: {
      ...copy.privacy,
      points: [
        ...copy.privacy.points.slice(0, 4),
        review.revoke,
        review.reviewPoint,
      ],
    },
    troubleshooting: {
      ...copy.troubleshooting,
      pairs: [...copy.troubleshooting.pairs, review.pair],
    },
  };
}
