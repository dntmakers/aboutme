import type { OAuthConsentScope } from '../composables/useOAuthConsent';
import type { WorkspaceCopy } from './workspace';

type ConsentCopy = {
  readonly title: string;
  readonly allowClient: (clientName: string, access: string) => string;
  readonly clientRequestBefore: string;
  readonly clientRequest: (access: string) => string;
  readonly hostRequestAfter: (access: string) => string;
  readonly access: (scopes: readonly OAuthConsentScope[]) => string;
  readonly projectsPublicAtOnce: string;
  readonly reviewNote: string;
  readonly projectsReview: string;
  readonly tracksToProvider: string;
  readonly selfNamedBefore: string;
  readonly selfNamedAfter: string;
  readonly loopbackWarning: string;
  readonly loading: string;
  readonly invalid: string;
  readonly unavailable: string;
  readonly reauthRequired: string;
  readonly restartRequired: string;
  readonly signInAgain: string;
  readonly returnToHost: (host: string) => string;
  readonly returnToLoopback: string;
  readonly loopbackAddress: string;
  readonly agentLimit: {
    readonly before: string;
    readonly settingsLabel: string;
    readonly after: string;
  };
  readonly requestedPermissions: string;
  readonly scopes: Record<
    OAuthConsentScope,
    { readonly name: string; readonly description: string }
  >;
  readonly approve: string;
  readonly working: string;
  readonly signedInAs: string;
  readonly otherAccount: string;
  readonly signOutFailed: string;
  readonly revokeNote: string;
  readonly retry: string;
  readonly deny: string;
};

type Family = 'resumes' | 'projects' | 'tracks';

const FAMILIES: readonly Family[] = ['resumes', 'projects', 'tracks'];

function requested(scopes: readonly OAuthConsentScope[]): {
  readonly read: readonly Family[];
  readonly edit: readonly Family[];
} {
  const edit = FAMILIES.filter((family) => scopes.includes(`${family}:write`));
  return {
    edit,
    read: FAMILIES.filter((family) => !edit.includes(family)
      && scopes.includes(`${family}:read`)),
  };
}

const vietnameseNames: Record<Family, string> = {
  resumes: 'CV',
  projects: 'dự án',
  tracks: 'nhật ký',
};

function vietnameseAccess(scopes: readonly OAuthConsentScope[]): string {
  const list = (families: readonly Family[]): string => {
    const names = families.map((family) => vietnameseNames[family]);
    const last = names.pop() ?? '';
    return names.length === 0 ? last : `${names.join(', ')} và ${last}`;
  };
  const { edit, read } = requested(scopes);
  const parts = [
    ...(read.length > 0 ? [`đọc ${list(read)}`] : []),
    ...(edit.length > 0 ? [`chỉnh sửa ${list(edit)}`] : []),
  ];
  const joint = read.length + edit.length > 2 ? ', ' : ' và ';
  return `${parts.join(joint)} của bạn`;
}

function englishAccess(scopes: readonly OAuthConsentScope[]): string {
  const list = (families: readonly Family[]): string => {
    if (families.length < 3) return families.join(' and ');
    return `${families.slice(0, -1).join(', ')}, and ${families.at(-1)}`;
  };
  const { edit, read } = requested(scopes);
  const parts = [
    ...(read.length > 0 ? [`read your ${list(read)}`] : []),
    ...(edit.length > 0 ? [`edit your ${list(edit)}`] : []),
  ];
  return parts.join(read.length + edit.length > 2 ? ', and ' : ' and ');
}

export const consentCopy: WorkspaceCopy<ConsentCopy> = {
  vi: {
    title: 'Cấp quyền cho trợ lý AI',
    allowClient: (clientName, access) => `Cho phép ${clientName} ${access}?`,
    clientRequestBefore: 'Trợ lý AI',
    clientRequest: (access) => `đang yêu cầu quyền ${access}.`,
    hostRequestAfter: (access) => ` muốn ${access}.`,
    access: vietnameseAccess,
    reviewNote: 'Với CV đang công khai, thay đổi của trợ lý này chờ bạn '
      + 'chấp nhận trong trình chỉnh sửa rồi mới được lưu, và trợ lý không '
      + 'xóa được CV đó. Với CV chưa công khai, hoặc CV công khai mà bạn đã '
      + 'tắt xem lại, thay đổi được lưu ngay, kể cả khi trợ lý xóa CV.',
    projectsReview: 'Thay đổi trên một dự án đang hiện trên CV có bật xem lại '
      + 'cũng chờ bạn chấp nhận. Nếu dự án chỉ hiện trên CV công khai đã tắt '
      + 'xem lại, thay đổi sẽ công khai ngay.',
    projectsPublicAtOnce:
      'Thay đổi trên một dự án đang hiện trên CV đã xuất bản '
      + 'sẽ công khai ngay.',
    tracksToProvider:
      'Nội dung trợ lý đọc sẽ được gửi tới nhà cung cấp của trợ lý.',
    selfNamedBefore: 'Trợ lý AI tự gọi là “',
    selfNamedAfter: '”.',
    loopbackWarning:
      'Chỉ cho phép nếu bạn vừa bắt đầu đăng nhập '
      + 'từ một trợ lý trên thiết bị này.',
    loading: 'Đang tải yêu cầu cấp quyền…',
    invalid: 'Yêu cầu cấp quyền này đã hết hạn hoặc không hợp lệ. '
      + 'Hãy bắt đầu lại từ trợ lý của bạn.',
    unavailable: 'Không thể tải yêu cầu cấp quyền. Hãy thử lại.',
    reauthRequired: 'Để cấp quyền truy cập, bạn cần đăng nhập lại. '
      + 'Sau đó, bạn sẽ quay lại yêu cầu này.',
    restartRequired:
      'Hãy đăng nhập lại, sau đó bắt đầu lại yêu cầu cấp quyền '
      + 'từ trợ lý của bạn.',
    signInAgain: 'Đăng nhập lại',
    returnToHost: (host) => `Sau khi cho phép, bạn sẽ quay lại ${host}.`,
    returnToLoopback:
      'Sau khi cho phép, bạn quay lại trợ lý đang chạy trên thiết bị này.',
    loopbackAddress: 'Địa chỉ trên thiết bị này:',
    agentLimit: {
      before: 'Bạn đã có 10 trợ lý AI được kết nối. Thu hồi một trợ lý trong ',
      settingsLabel: 'Cài đặt',
      after: ' rồi thử lại.',
    },
    requestedPermissions: 'Quyền được yêu cầu',
    scopes: {
      'resumes:read': {
        name: 'Đọc CV',
        description: 'Xem CV của bạn.',
      },
      'resumes:write': {
        name: 'Chỉnh sửa CV',
        description: 'Tạo, sửa và xóa CV của bạn.',
      },
      'projects:read': {
        name: 'Đọc dự án',
        description: 'Xem các dự án trong thư viện của bạn.',
      },
      'projects:write': {
        name: 'Chỉnh sửa dự án',
        description: 'Tạo, sửa và xóa dự án trong thư viện của bạn.',
      },
      'tracks:read': {
        name: 'Đọc nhật ký',
        description: 'Xem mọi mục trong nhật ký riêng tư của bạn.',
      },
      'tracks:write': {
        name: 'Chỉnh sửa nhật ký',
        description: 'Thêm, sửa và xóa mục nhật ký của bạn.',
      },
    },
    approve: 'Cho phép',
    working: 'Đang xử lý…',
    signedInAs: 'Đang đăng nhập bằng',
    otherAccount: 'Dùng tài khoản khác',
    signOutFailed: 'Không thể đăng xuất tài khoản này. Hãy thử lại.',
    revokeNote:
      'Bạn có thể thu hồi quyền này bất cứ lúc nào trong Cài đặt.',
    retry: 'Thử lại',
    deny: 'Từ chối',
  },
  en: {
    title: 'Authorize an AI assistant',
    allowClient: (clientName, access) => `Allow ${clientName} to ${access}?`,
    clientRequestBefore: 'The AI assistant',
    clientRequest: (access) => `is asking to ${access}.`,
    hostRequestAfter: (access) => ` wants to ${access}.`,
    access: englishAccess,
    reviewNote: 'On a published resume, this assistant\'s changes wait until '
      + 'you accept them in the editor, and it cannot delete that resume. '
      + 'On an unpublished resume, or one where you turned review off, '
      + 'changes are saved at once, deletions included.',
    projectsReview: 'A change to a project shown on a resume with review on '
      + 'also waits until you accept it. If only published resumes with review '
      + 'off show the project, the change is public at once.',
    projectsPublicAtOnce:
      'A change to a project shown on a published resume is public at once.',
    tracksToProvider: 'What the assistant reads goes to its provider.',
    selfNamedBefore: 'The AI assistant calls itself “',
    selfNamedAfter: '”.',
    loopbackWarning:
      'Allow only if you just started this sign-in '
      + 'from an assistant on this device.',
    loading: 'Loading authorization…',
    invalid: 'This authorization request has expired or is invalid. '
      + 'Start again from your assistant.',
    unavailable: 'Unable to load authorization. Please try again.',
    reauthRequired: 'Sign in again to allow access. '
      + 'You will return to this request afterward.',
    restartRequired:
      'Sign in again, then start authorization again from your assistant.',
    signInAgain: 'Sign in again',
    returnToHost: (host) => `After you allow, you return to ${host}.`,
    returnToLoopback:
      'After you allow, you return to the assistant running on this device.',
    loopbackAddress: 'Address on this device:',
    agentLimit: {
      before: 'You already have 10 connected AI assistants. Revoke one in ',
      settingsLabel: 'Settings',
      after: ', then try again.',
    },
    requestedPermissions: 'Requested permissions',
    scopes: {
      'resumes:read': {
        name: 'Read resumes',
        description: 'View your resumes.',
      },
      'resumes:write': {
        name: 'Write resumes',
        description: 'Create, edit, and delete your resumes.',
      },
      'projects:read': {
        name: 'Read projects',
        description: 'View the projects in your library.',
      },
      'projects:write': {
        name: 'Write projects',
        description: 'Create, edit, and delete projects in your library.',
      },
      'tracks:read': {
        name: 'Read tracks',
        description: 'View every entry in your private tracks.',
      },
      'tracks:write': {
        name: 'Write tracks',
        description: 'Add, edit, and delete your track entries.',
      },
    },
    approve: 'Allow',
    working: 'Working…',
    signedInAs: 'Signed in as',
    otherAccount: 'Use another account',
    signOutFailed: 'Could not sign this account out. Try again.',
    revokeNote: 'You can revoke this access at any time in Settings.',
    retry: 'Try again',
    deny: 'Deny',
  },
};
