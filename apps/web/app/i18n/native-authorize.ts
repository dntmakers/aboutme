import type { NativePurpose } from '../utils/nativeApp';
import type { WorkspaceCopy } from './workspace';

type NativeAuthorizeCopy = {
  readonly title: string;
  readonly lead: Readonly<Record<NativePurpose, string>>;
  readonly account: string;
  readonly loading: string;
  readonly approve: string;
  readonly working: string;
  readonly returning: string;
  readonly otherAccount: string;
  readonly cancel: string;
  readonly retry: string;
  readonly invalid: string;
  readonly off: string;
  readonly rateLimited: string;
  readonly unavailable: string;
  readonly signOutFailed: string;
  readonly changed: string;
  readonly oldAndroid: string;
};

export const nativeAuthorizeCopy: WorkspaceCopy<NativeAuthorizeCopy> = {
  vi: {
    title: 'Tiếp tục vào ứng dụng aboutme',
    lead: {
      sign_in: 'Ứng dụng sẽ đăng nhập vào tài khoản này.',
      reauth: 'Ứng dụng cần xác nhận đúng là bạn trước khi làm tiếp.',
    },
    account: 'Tài khoản',
    loading: 'Đang tải yêu cầu đăng nhập…',
    approve: 'Tiếp tục',
    working: 'Đang xử lý…',
    returning: 'Đang quay lại ứng dụng…',
    otherAccount: 'Dùng tài khoản khác',
    cancel: 'Hủy',
    retry: 'Thử lại',
    invalid: 'Yêu cầu đăng nhập này không hợp lệ. '
      + 'Hãy mở ứng dụng aboutme và đăng nhập lại.',
    off: 'Máy chủ này chưa bật đăng nhập cho ứng dụng.',
    rateLimited: 'Bạn thử quá nhiều lần. Hãy thử lại sau.',
    unavailable: 'Không thể tiếp tục đăng nhập. Hãy thử lại.',
    signOutFailed: 'Không thể đăng xuất tài khoản này. Hãy thử lại.',
    changed: 'Phiên đăng nhập đã thay đổi. '
      + 'Hãy kiểm tra tài khoản rồi chọn lại.',
    oldAndroid: 'Ứng dụng aboutme cần Android 12 trở lên. '
      + 'Thiết bị này dùng phiên bản cũ hơn nên không thể đăng nhập vào '
      + 'ứng dụng.',
  },
  en: {
    title: 'Continue to the aboutme app',
    lead: {
      sign_in: 'The app will be signed in to this account.',
      reauth: 'The app needs to confirm it\'s you before it goes on.',
    },
    account: 'Account',
    loading: 'Loading the sign-in request…',
    approve: 'Continue',
    working: 'Working…',
    returning: 'Returning to the app…',
    otherAccount: 'Use another account',
    cancel: 'Cancel',
    retry: 'Try again',
    invalid: 'This sign-in request is not valid. '
      + 'Open the aboutme app and sign in again.',
    off: 'This server has not turned on sign-in for the app.',
    rateLimited: 'Too many attempts. Try again later.',
    unavailable: 'Unable to continue signing in. Please try again.',
    signOutFailed: 'Could not sign this account out. Try again.',
    changed: 'Your sign-in changed. Check the account, then choose again.',
    oldAndroid: 'The aboutme app needs Android 12 or later. '
      + 'This device runs an older version, so it cannot sign in to the app.',
  },
};
