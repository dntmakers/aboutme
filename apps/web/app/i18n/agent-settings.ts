import type { AgentGrantScope } from '../composables/agentGrants';
import type { WorkspaceCopy } from './workspace';

type AgentSettingsCopy = {
  readonly title: string;
  readonly localeLabel: string;
  readonly loading: string;
  readonly unavailable: string;
  readonly retry: string;
  readonly emptyTitle: string;
  readonly emptyDescription: string;
  readonly guideLink: string;
  readonly clientHost: (host: string) => string;
  readonly scopes: Record<AgentGrantScope, string>;
  readonly created: string;
  readonly lastUsed: string;
  readonly neverUsed: string;
  readonly disconnected: string;
  readonly lookFirst: {
    readonly before: string;
    readonly resumes: string;
    readonly between: string;
    readonly projects: string;
    readonly after: string;
  };
  readonly revoke: string;
  readonly revokeTitle: string;
  readonly revokeName: (name: string) => string;
  readonly revokeDescription: (name: string) => string;
  readonly revokeDescriptionReview: (name: string) => string;
  readonly actionFailed: string;
  readonly revokeConfirm: string;
  readonly withdraw: string;
  readonly withdrawName: (name: string) => string;
  readonly withdrawTitle: string;
  readonly withdrawDescription: (name: string) => string;
  readonly cancel: string;
};

export const agentSettingsCopy: WorkspaceCopy<AgentSettingsCopy> = {
  vi: {
    title: 'Trợ lý AI đã kết nối',
    localeLabel: 'Ngôn ngữ',
    loading: 'Đang tải trợ lý AI đã kết nối…',
    unavailable:
      'Không tải được danh sách trợ lý AI đã kết nối. Hãy thử lại.',
    retry: 'Thử lại',
    emptyTitle: 'Chưa có trợ lý AI nào được kết nối.',
    emptyDescription: 'Trợ lý sẽ hiện ở đây sau khi bạn kết nối và cấp '
      + 'quyền.',
    guideLink: 'Xem cách kết nối trợ lý AI',
    clientHost: (host) => ` (${host})`,
    scopes: {
      'resumes:read': 'Đọc CV',
      'resumes:write': 'Chỉnh sửa CV',
      'projects:read': 'Đọc dự án',
      'projects:write': 'Chỉnh sửa dự án',
      'tracks:read': 'Đọc nhật ký',
      'tracks:write': 'Chỉnh sửa nhật ký',
    },
    created: 'Đã tạo ngày',
    lastUsed: 'Dùng lần cuối vào',
    neverUsed: 'Chưa từng dùng',
    disconnected: 'Đã ngắt kết nối, còn thay đổi đang chờ',
    lookFirst: {
      before: 'Xem các thay đổi này trong ',
      resumes: 'CV',
      between: ' hoặc ',
      projects: 'Dự án',
      after: ' trước khi hủy.',
    },
    revoke: 'Thu hồi',
    revokeTitle: 'Thu hồi quyền truy cập',
    revokeName: (name) => `Thu hồi quyền truy cập của ${name}`,
    revokeDescription: (name) => `Thu hồi quyền truy cập của ${name}?`,
    revokeDescriptionReview: (name) =>
      `Thu hồi quyền truy cập của ${name}? Các thay đổi trợ lý đã đề xuất và `
      + 'còn chờ bạn xem lại sẽ bị hủy.',
    actionFailed: 'Chưa thực hiện được. Hãy thử lại.',
    revokeConfirm: 'Thu hồi quyền truy cập',
    withdraw: 'Hủy các thay đổi',
    withdrawName: (name) => `Hủy các thay đổi của ${name}`,
    withdrawTitle: 'Hủy các thay đổi đang chờ?',
    withdrawDescription: (name) =>
      `${name} đã tự ngắt kết nối. Nếu muốn giữ thay đổi nào, hãy mở CV hoặc `
      + 'dự án để chấp nhận trước. Hủy ở đây sẽ bỏ mọi thay đổi còn chờ và '
      + 'đưa trợ lý ra khỏi danh sách này.',
    cancel: 'Hủy',
  },
  en: {
    title: 'Connected AI assistants',
    localeLabel: 'Language',
    loading: 'Loading connected AI assistants…',
    unavailable: 'Couldn\'t load your connected AI assistants. Try again.',
    retry: 'Retry',
    emptyTitle: 'No connected AI assistants.',
    emptyDescription:
      'An assistant appears here after you connect it and approve access.',
    guideLink: 'See how to connect an AI assistant',
    clientHost: (host) => ` (${host})`,
    scopes: {
      'resumes:read': 'Read resumes',
      'resumes:write': 'Write resumes',
      'projects:read': 'Read projects',
      'projects:write': 'Write projects',
      'tracks:read': 'Read tracks',
      'tracks:write': 'Write tracks',
    },
    created: 'Created',
    lastUsed: 'Last used',
    neverUsed: 'Never used',
    disconnected: 'Disconnected, changes waiting',
    lookFirst: {
      before: 'Look at them in ',
      resumes: 'Resumes',
      between: ' or ',
      projects: 'Projects',
      after: ' before you withdraw them.',
    },
    revoke: 'Revoke',
    revokeTitle: 'Revoke access',
    revokeName: (name) => `Revoke ${name}'s access`,
    revokeDescription: (name) => `Revoke ${name}'s access?`,
    revokeDescriptionReview: (name) =>
      `Revoke ${name}'s access? Changes it proposed that still wait for your `
      + 'review are discarded.',
    actionFailed: 'That didn\'t work. Try again.',
    revokeConfirm: 'Revoke access',
    withdraw: 'Withdraw changes',
    withdrawName: (name) => `Withdraw changes from ${name}`,
    withdrawTitle: 'Withdraw the waiting changes?',
    withdrawDescription: (name) =>
      `${name} disconnected itself. To keep a waiting change, open the resume `
      + 'or project and accept it first. '
      + 'Withdrawing here discards every waiting change and removes the '
      + 'assistant from this list.',
    cancel: 'Cancel',
  },
};
