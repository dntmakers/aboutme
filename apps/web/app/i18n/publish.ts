import type {
  FaviconEmojiIssue,
  PublicTitleIssue,
} from '../editor/publicPageMeta';
import type { ShowcaseRole } from '../lib/showcaseContract';
import { showcaseCopy } from './showcase';
import type { WorkspaceCopy } from './workspace';

type PublishBlockedReason
  = | 'not-loaded'
    | 'saving'
    | 'conflict'
    | 'session-lost'
    | 'issue'
    | 'partial-template'
    | 'opaque-photo'
    | 'read-required';

type PublishIssueCode
  = | 'required_for_live'
    | 'requires_live'
    | 'invalid_format'
    | 'reserved'
    | 'required'
    | 'visible_entry_required'
    | 'disabled';

type PublishFailureCode
  = | 'provider_disabled'
    | 'provider_unavailable'
    | 'csrf_rejected'
    | 'save_failed';

export type PublishPageCopy = {
  readonly legend: string;
  readonly title: string;
  readonly titleHint: (count: number, maximum: number) => string;
  readonly emoji: string;
  readonly emojiHint: string;
  readonly suggestedIcons: string;
  readonly useIcon: (icon: string) => string;
  readonly removeIcon: string;
  readonly tabPreview: string;
  readonly titleError: Readonly<Record<PublicTitleIssue, string>> & {
    readonly generic: string;
  };
  readonly emojiError: Readonly<Record<FaviconEmojiIssue, string>> & {
    readonly generic: string;
  };
};

type PublishPreviewCopy = {
  readonly heading: string;
  readonly caption: string;
};

type PublishShowcaseCopy = {
  readonly label: string;
  readonly help: string;
  readonly needsPublic: string;
  readonly needsOpenView: string;
  readonly roleLabel: string;
  readonly roleHint: string;
  readonly noRole: string;
  readonly roles: Readonly<Record<ShowcaseRole, string>>;
  readonly listed: string;
  readonly listedLink: string;
  readonly issueOpenView: string;
};

type PublishFeedbackSwitchCopy = {
  readonly label: string;
  readonly help: string;
  readonly needsPublic: string;
  readonly needsOpenView: string;
  readonly offKeeps: string;
};

export type PublishCopy = {
  readonly title: string;
  readonly description: string;
  readonly slug: string;
  readonly slugError: string;
  readonly options: string;
  readonly live: string;
  readonly liveHelp: string;
  readonly download: string;
  readonly downloadHelp: string;
  readonly discovery: string;
  readonly discoveryHelp: string;
  readonly discoveryOffForSignIn: string;
  readonly signInToView: string;
  readonly signInToViewHelp: string;
  readonly feedback: PublishFeedbackSwitchCopy;
  readonly showcase: PublishShowcaseCopy;
  readonly publish: string;
  readonly update: string;
  readonly unpublish: string;
  readonly cancel: string;
  readonly retry: string;
  readonly publishing: string;
  readonly currentPassword: string;
  readonly passwordAction: string;
  readonly providerContinue: string;
  readonly providerStart: string;
  readonly providerRetryAction: string;
  readonly providerLink: string;
  readonly providerReturn: string;
  readonly providerRetry: string;
  readonly wrongPassword: string;
  readonly reauthRateLimited: string;
  readonly reauthUnavailable: string;
  readonly secondFactorIntro: string;
  readonly secondFactorLink: string;
  readonly secondFactorContinue: string;
  readonly secondFactorIncomplete: string;
  readonly blocked: Readonly<Record<PublishBlockedReason, string>>;
  readonly issue: Readonly<Record<PublishIssueCode, string>>;
  readonly invalid: string;
  readonly slugTaken: string;
  readonly stale: string;
  readonly rateLimited: string;
  readonly unknown: string;
  readonly sessionLost: string;
  readonly failed: Readonly<Record<PublishFailureCode, string>> & {
    readonly generic: string;
  };
  readonly published: string;
  readonly private: string;
  readonly copyLink: string;
  readonly copied: string;
  readonly copyFailed: string;
  readonly page: PublishPageCopy;
  readonly preview: PublishPreviewCopy;
  readonly review: {
    readonly label: string;
    readonly help: string;
    readonly needsPublic: string;
    readonly offWarning: string;
    readonly offWaiting: (count: number) => string;
  };
};

export const publishCopy: WorkspaceCopy<PublishCopy> = {
  vi: {
    title: 'Xuất bản CV',
    description: 'Chọn cách chia sẻ CV này công khai.',
    slug: 'Đường dẫn',
    slugError:
      'Dùng 4–30 ký tự: chữ thường không dấu, chữ số, và một dấu gạch nối giữa '
      + 'các từ.',
    options: 'Tùy chọn xuất bản',
    live: 'CV công khai',
    liveHelp:
      'CV công khai được gửi trực tiếp từ máy chủ của chúng tôi '
      + 'tại Việt Nam.',
    download: 'Tải PDF',
    downloadHelp:
      'Khách truy cập có thể tải PDF. Bạn thì luôn tải được PDF của mình.',
    discovery: 'Hiện trên công cụ tìm kiếm và AI',
    discoveryHelp:
      'Cho phép công cụ tìm kiếm như Google và công cụ trả lời AI '
      + 'tìm thấy và dùng lại nội dung CV công khai.',
    discoveryOffForSignIn: 'Tắt vì CV yêu cầu đăng nhập để xem.',
    signInToView: 'Yêu cầu đăng nhập để xem',
    signInToViewHelp:
      'Người xem đăng nhập bằng Google hoặc LinkedIn. Bạn không thấy họ là ai.',
    feedback: {
      label: 'Nhận góp ý',
      help: 'Trang CV công khai sẽ có nút Góp ý. Ai có tài khoản aboutme cũng '
        + 'gửi được góp ý riêng cho bạn; góp ý không hiện công khai.',
      needsPublic: 'Bật CV công khai để nhận góp ý.',
      needsOpenView: 'Không dùng được khi bật Yêu cầu đăng nhập để xem.',
      offKeeps: 'Góp ý đã nhận vẫn được giữ trong trình chỉnh sửa.',
    },
    showcase: {
      label: 'Hiện trong trang Cộng đồng',
      help:
        'Hiện ảnh xem trước, mẫu, ngôn ngữ và vị trí của CV này tại '
        + 'aboutme.vn/showcase. Ai cũng xem được trang đó.',
      needsPublic: 'Bật CV công khai để hiện trong trang Cộng đồng.',
      needsOpenView: 'Không dùng được khi bật Yêu cầu đăng nhập để xem.',
      roleLabel: 'Vị trí hiển thị',
      roleHint: 'Tùy chọn. Giúp người xem lọc theo vị trí.',
      noRole: 'Không chọn',
      roles: showcaseCopy.vi.roles,
      listed: 'Đang hiện trong trang Cộng đồng.',
      listedLink: 'Xem trang Cộng đồng',
      issueOpenView: 'Tùy chọn này cần tắt Yêu cầu đăng nhập để xem.',
    },
    publish: 'Xuất bản',
    update: 'Cập nhật xuất bản',
    unpublish: 'Hủy xuất bản',
    cancel: 'Hủy',
    retry: 'Thử xuất bản lại',
    publishing: 'Đang xuất bản…',
    currentPassword: 'Mật khẩu hiện tại',
    passwordAction: 'Xác thực lại và xuất bản',
    providerContinue: 'Tiếp tục với nhà cung cấp đã liên kết để xác thực lại.',
    providerStart: 'Bắt đầu xác thực lại với nhà cung cấp',
    providerRetryAction: 'Thử xác thực lại với nhà cung cấp',
    providerLink: 'Tiếp tục xác thực lại trong thẻ mới',
    providerReturn:
      'Hoàn tất xác thực lại trong thẻ mới, quay lại trình chỉnh sửa '
      + 'rồi chọn Thử xuất bản lại.',
    providerRetry: 'Thử xuất bản lại',
    wrongPassword: 'Mật khẩu không được chấp nhận. Hãy thử lại.',
    reauthRateLimited: 'Xác thực lại đang bị giới hạn. Hãy thử lại sau.',
    reauthUnavailable: 'Không thể xác thực lại. Hãy thử lại sau.',
    secondFactorIntro:
      'Tài khoản của bạn có bước xác minh thứ hai. Hoàn tất bước đó trong thẻ '
      + 'mới, rồi quay lại đây.',
    secondFactorLink: 'Mở bước xác minh',
    secondFactorContinue: 'Tiếp tục',
    secondFactorIncomplete: 'Bước xác minh thứ hai chưa hoàn tất.',
    blocked: {
      'not-loaded': 'CV vẫn đang tải. Chưa thể bắt đầu xuất bản.',
      'saving': 'Hãy chờ lưu xong các thay đổi mới nhất rồi xuất bản.',
      'conflict': 'Hãy xử lý chỗ xung đột trong CV trước khi xuất bản.',
      'session-lost':
        'Phiên của bạn đã kết thúc. Đăng nhập lại trước khi xuất bản.',
      'issue': 'Hãy sửa các mục đang báo lỗi trong CV trước khi xuất bản.',
      'partial-template': 'Việc đổi mẫu CV chưa xong. Hãy hoàn tất trước khi '
        + 'xuất bản.',
      'opaque-photo': 'Hãy xem lại thay đổi ảnh trước khi xuất bản.',
      'read-required': 'Hãy tải lại CV trước khi xuất bản.',
    },
    issue: {
      required_for_live: 'Thiếu trường bắt buộc để xuất bản.',
      requires_live: 'Tùy chọn này cần bật CV công khai.',
      invalid_format: 'Định dạng đường dẫn không hợp lệ.',
      reserved: 'Đường dẫn này đã được dành riêng.',
      required: 'Thiếu trường bắt buộc.',
      visible_entry_required: 'Hãy thêm ít nhất một mục đang hiện trong CV '
        + 'trước khi xuất bản.',
      disabled:
        'Một tùy chọn vừa thay đổi hiện không dùng được. '
        + 'Tải lại trang rồi thử lại.',
    },
    invalid: 'Không thể xuất bản CV.',
    slugTaken: 'Đường dẫn công khai này đã được dùng. Chọn đường dẫn khác.',
    stale:
      'CV đã thay đổi ở nơi khác. Xem phiên bản mới nhất trước khi '
      + 'xuất bản lại.',
    rateLimited: 'Tạm thời không thể xuất bản. Hãy thử lại sau.',
    unknown:
      'Chưa xác nhận được kết quả xuất bản. Hãy chọn Thử xuất bản lại để kiểm '
      + 'tra; làm lại bước này không gây lỗi.',
    sessionLost: 'Phiên của bạn đã kết thúc. Đăng nhập lại trước khi xuất bản.',
    failed: {
      provider_disabled:
        'Không có phương thức xác thực lại được hỗ trợ. Không thể xuất bản.',
      provider_unavailable:
        'Không có phương thức xác thực lại được hỗ trợ. Không thể xuất bản.',
      csrf_rejected:
        'Không thể xác minh thao tác này. Làm mới phiên rồi thử lại.',
      save_failed: 'Không thể lưu CV trước khi xuất bản. Hãy thử lại.',
      generic: 'Xuất bản không thành công. Hãy thử lại.',
    },
    published: 'Đã xuất bản thành công.',
    private: 'CV đang ở chế độ riêng tư.',
    copyLink: 'Sao chép liên kết',
    copied: 'Đã sao chép',
    copyFailed: 'Sao chép không thành công. Chọn liên kết để sao chép.',
    page: {
      legend: 'Thẻ trình duyệt',
      title: 'Tiêu đề trang',
      titleHint: (count, maximum) => `Tùy chọn. ${count}/${maximum} ký tự.`,
      emoji: 'Biểu tượng thẻ',
      emojiHint:
        'Tùy chọn. Một biểu tượng cảm xúc, để trống để dùng biểu tượng '
        + 'aboutme.vn.',
      suggestedIcons: 'Biểu tượng thẻ gợi ý',
      useIcon: (icon) => `Dùng ${icon}`,
      removeIcon: 'Xóa biểu tượng',
      tabPreview: 'Thẻ trình duyệt sẽ hiển thị như sau',
      titleError: {
        invalid_characters: 'Xóa ký tự ẩn hoặc ký tự điều khiển.',
        too_long: 'Dùng tối đa 70 ký tự.',
        generic: 'Kiểm tra tiêu đề trang.',
      },
      emojiError: {
        invalid_emoji: 'Nhập đúng một biểu tượng cảm xúc.',
        generic: 'Kiểm tra biểu tượng thẻ.',
      },
    },
    review: {
      label: 'Xem lại thay đổi của trợ lý AI',
      help: 'Thay đổi của trợ lý chờ bạn chấp nhận rồi mới lên trang công '
        + 'khai. Trợ lý cũng không tải ảnh lên hay xóa được CV này. Chỉnh sửa '
        + 'của bạn vẫn lưu ngay.',
      needsPublic: 'Chỉ áp dụng khi bật CV công khai. Với bản nháp, trợ lý '
        + 'lưu thay đổi trực tiếp.',
      offWarning: 'Khi tắt, trợ lý lưu thay đổi thẳng lên CV đang công khai '
        + 'và người xem thấy ngay. Trợ lý cũng có thể đổi ảnh hoặc xóa CV này.',
      offWaiting: (count) => `${count} thay đổi đang chờ vẫn ở lại để bạn xem. `
        + 'Chúng không tự được chấp nhận.',
    },
    preview: {
      heading: 'Xem trước khi chia sẻ CV',
      caption:
        'Ứng dụng chat và mạng xã hội hiển thị thẻ như thế này. '
        + 'Mỗi ứng dụng có thể cắt ảnh khác nhau.',
    },
  },
  en: {
    title: 'Publish resume',
    description: 'Choose how this resume is shared publicly.',
    slug: 'Slug',
    slugError:
      'Use 4–30 characters: lowercase letters without accents, numbers, and '
      + 'single hyphens between words.',
    options: 'Publish options',
    live: 'Public resume',
    liveHelp:
      'Public resumes are delivered directly from our host in Vietnam.',
    download: 'PDF download',
    downloadHelp:
      'Whether visitors can download the PDF. You can always export your own.',
    discovery: 'Show in search engines and AI',
    discoveryHelp:
      'Lets search engines such as Google and AI answer tools find and '
      + 'reuse the content of your public resume.',
    discoveryOffForSignIn: 'Off because this resume requires sign-in to view.',
    signInToView: 'Require sign-in to view',
    signInToViewHelp:
      'Viewers sign in with Google or LinkedIn. You do not see who they are.',
    feedback: {
      label: 'Accept feedback',
      help: 'Your public page shows a Feedback button. Anyone with an aboutme '
        + 'account can send you private feedback; it never appears publicly.',
      needsPublic: 'Turn on Public resume to accept feedback.',
      needsOpenView: 'Not available while Require sign-in to view is on.',
      offKeeps: 'Feedback you already received stays in the editor.',
    },
    showcase: {
      label: 'Show in the community showcase',
      help:
        'Shows this resume\'s preview image, template, language, and role '
        + 'at aboutme.vn/showcase. Anyone can see that page.',
      needsPublic:
        'Turn on Public resume to show it in the community showcase.',
      needsOpenView: 'Not available while Require sign-in to view is on.',
      roleLabel: 'Role shown',
      roleHint: 'Optional. Lets visitors filter by role.',
      noRole: 'None',
      roles: showcaseCopy.en.roles,
      listed: 'Shown in the community showcase.',
      listedLink: 'View the showcase',
      issueOpenView: 'This option needs Require sign-in to view off.',
    },
    publish: 'Publish',
    update: 'Update publication',
    unpublish: 'Unpublish',
    cancel: 'Cancel',
    retry: 'Retry publish',
    publishing: 'Publishing…',
    currentPassword: 'Current password',
    passwordAction: 'Reauthenticate and publish',
    providerContinue: 'Continue with your linked provider to reauthenticate.',
    providerStart: 'Start provider reauthentication',
    providerRetryAction: 'Try provider reauthentication again',
    providerLink: 'Continue reauthentication in a new tab',
    providerReturn:
      'Finish reauthentication in the new tab, return to the editor, '
      + 'and choose Retry publish.',
    providerRetry: 'Retry publish',
    wrongPassword: 'That password was not accepted. Try again.',
    reauthRateLimited:
      'Reauthentication is temporarily rate limited. Try again shortly.',
    reauthUnavailable: 'Reauthentication is unavailable. Try again later.',
    secondFactorIntro:
      'Your account has a second verification step. Complete it in the '
      + 'new tab, then come back here.',
    secondFactorLink: 'Open verification step',
    secondFactorContinue: 'Continue',
    secondFactorIncomplete:
      'The second verification step is not complete yet.',
    blocked: {
      'not-loaded': 'The resume is still loading. Publishing cannot start yet.',
      'saving': 'Save the latest resume changes before publishing.',
      'conflict': 'Resolve the resume conflict before publishing.',
      'session-lost': 'Your session ended. Sign in again before publishing.',
      'issue': 'Resolve the current resume issues before publishing.',
      'partial-template':
        'Finish recovering the template changes before publishing.',
      'opaque-photo': 'Resolve the photo change before publishing.',
      'read-required': 'Refresh the complete resume before publishing.',
    },
    issue: {
      required_for_live: 'A required field is missing for publication.',
      requires_live: 'This option requires Public resume.',
      invalid_format: 'The slug format is invalid.',
      reserved: 'That slug is reserved.',
      required: 'A required field is missing.',
      visible_entry_required: 'Add a visible resume entry before publishing.',
      disabled:
        'An option you changed is not available right now. '
        + 'Reload the page and try again.',
    },
    invalid: 'The resume cannot be published.',
    slugTaken: 'That public slug is already in use. Choose another slug.',
    stale:
      'The resume changed elsewhere. Review the latest version before '
      + 'publishing again.',
    rateLimited: 'Publishing is temporarily unavailable. Try again shortly.',
    unknown: 'We could not confirm publication. Retry publish to check safely.',
    sessionLost: 'Your session ended. Sign in again before publishing.',
    failed: {
      provider_disabled:
        'No supported reauthentication method is available. '
        + 'Publishing is unavailable.',
      provider_unavailable:
        'No supported reauthentication method is available. '
        + 'Publishing is unavailable.',
      csrf_rejected:
        'We could not verify this action. Refresh your session and try again.',
      save_failed: 'We could not save the resume before publishing. Try again.',
      generic: 'Publishing failed. Try again.',
    },
    published: 'Published successfully.',
    private: 'Resume is private.',
    copyLink: 'Copy link',
    copied: 'Copied',
    copyFailed: 'Copy failed. Select the link to copy it.',
    page: {
      legend: 'Browser tab',
      title: 'Page title',
      titleHint: (count, maximum) =>
        `Optional. ${count}/${maximum} characters.`,
      emoji: 'Tab icon',
      emojiHint: 'Optional. One emoji; leave empty for the aboutme.vn icon.',
      suggestedIcons: 'Suggested tab icons',
      useIcon: (icon) => `Use ${icon}`,
      removeIcon: 'Remove icon',
      tabPreview: 'How the browser tab will look',
      titleError: {
        invalid_characters: 'Remove hidden or control characters.',
        too_long: 'Use 70 characters or fewer.',
        generic: 'Check the page title.',
      },
      emojiError: {
        invalid_emoji: 'Enter exactly one emoji.',
        generic: 'Check the tab icon.',
      },
    },
    review: {
      label: 'Review assistant changes',
      help: 'An AI assistant\'s changes reach the public page only after you '
        + 'accept them. Assistants also can\'t upload a photo or delete this '
        + 'resume. Your own edits still save at once.',
      needsPublic: 'Applies only while Public resume is on. On a draft, AI '
        + 'assistants save changes directly.',
      offWarning: 'With this off, an AI assistant saves changes straight to '
        + 'the public resume, and visitors see them at once. An assistant can '
        + 'also replace the photo or delete this resume.',
      offWaiting: (count) => count === 1
        ? '1 waiting change stays for you to review. It is not accepted '
        + 'for you.'
        : `${count} waiting changes stay for you to review. They are not `
          + 'accepted for you.',
    },
    preview: {
      heading: 'Preview when your resume is shared',
      caption:
        'Chat apps and social networks show a card like this. '
        + 'Each app may crop it.',
    },
  },
};
