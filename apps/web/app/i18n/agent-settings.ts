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
  readonly revoke: string;
  readonly revokeTitle: string;
  readonly revokeDescription: string;
  readonly revokeDescriptionReview: string;
  readonly revokeConfirm: string;
  readonly withdraw: string;
  readonly withdrawTitle: string;
  readonly withdrawDescription: string;
  readonly cancel: string;
};

export const agentSettingsCopy: WorkspaceCopy<AgentSettingsCopy> = {
  vi: {
    title: 'Tác nhân đã kết nối',
    localeLabel: 'Ngôn ngữ',
    loading: 'Đang tải tác nhân đã kết nối…',
    unavailable: 'Không thể tải tác nhân đã kết nối. Hãy thử lại.',
    retry: 'Thử lại',
    emptyTitle: 'Chưa có tác nhân nào được kết nối.',
    emptyDescription: 'Tác nhân kết nối qua MCP sau khi bạn cấp quyền.',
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
    revoke: 'Thu hồi',
    revokeTitle: 'Thu hồi quyền truy cập',
    revokeDescription: 'Thu hồi quyền truy cập của tác nhân đã kết nối này?',
    revokeDescriptionReview: 'Thu hồi quyền truy cập của tác nhân đã kết '
      + 'nối này? Những thay đổi nó đã đề xuất và còn chờ bạn xem lại sẽ '
      + 'bị hủy.',
    revokeConfirm: 'Thu hồi quyền truy cập',
    withdraw: 'Hủy các thay đổi',
    withdrawTitle: 'Hủy các thay đổi đang chờ?',
    withdrawDescription: 'Tác nhân này đã tự ngắt kết nối. Những thay đổi nó '
      + 'đã đề xuất và còn chờ bạn xem lại sẽ bị hủy, và tác nhân sẽ không '
      + 'còn trong danh sách này.',
    cancel: 'Hủy',
  },
  en: {
    title: 'Connected agents',
    localeLabel: 'Language',
    loading: 'Loading connected agents…',
    unavailable: 'Connected agents are unavailable. Try again.',
    retry: 'Retry',
    emptyTitle: 'No connected agents.',
    emptyDescription: 'Agents connect through MCP after you approve access.',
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
    neverUsed: 'Last used Never',
    disconnected: 'Disconnected, changes waiting',
    revoke: 'Revoke',
    revokeTitle: 'Revoke access',
    revokeDescription: 'Revoke this connected agent\'s access?',
    revokeDescriptionReview: 'Revoke this connected agent\'s access? '
      + 'Changes it proposed that still wait for your review are '
      + 'discarded.',
    revokeConfirm: 'Revoke access',
    withdraw: 'Withdraw changes',
    withdrawTitle: 'Withdraw the waiting changes?',
    withdrawDescription: 'This agent disconnected itself. Changes it proposed '
      + 'that still wait for your review are discarded, and the agent leaves '
      + 'this list.',
    cancel: 'Cancel',
  },
};
