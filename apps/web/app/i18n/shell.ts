import type { Locale } from './locale';

export type ShellCopy = {
  readonly primaryNavigation: string;
  readonly signIn: string;
  readonly createAccount: string;
  readonly createResume: string;
  readonly openSource: string;
  readonly templates: string;
  readonly community: string;
  readonly guide: string;
  readonly resumes: string;
  readonly projects: string;
  readonly skills: string;
  readonly tracks: string;
  readonly views: string;
  readonly feedback: string;
  readonly settings: string;
  readonly localeLabel: string;
  readonly menu: string;
  readonly accountMenu: string;
  readonly logout: string;
  readonly lightMode: string;
  readonly darkMode: string;
  readonly switchToLight: string;
  readonly switchToDark: string;
  readonly lightTheme: string;
  readonly darkTheme: string;
  readonly accountChanged: string;
  readonly accountChangedHeld: string;
  readonly reload: string;
};

export const shellCopy: Record<Locale, ShellCopy> = {
  vi: {
    primaryNavigation: 'Điều hướng chính',
    signIn: 'Đăng nhập',
    createAccount: 'Tạo tài khoản',
    createResume: 'Tạo CV của bạn',
    openSource: 'Mã nguồn mở',
    templates: 'Thư viện',
    community: 'Cộng đồng',
    guide: 'Cẩm nang',
    resumes: 'CV',
    projects: 'Dự án',
    skills: 'Kỹ năng',
    tracks: 'Nhật ký',
    views: 'Lượt xem',
    feedback: 'Góp ý',
    settings: 'Cài đặt',
    localeLabel: 'Ngôn ngữ',
    menu: 'Menu',
    accountMenu: 'Menu và tài khoản',
    logout: 'Đăng xuất',
    lightMode: 'Chế độ sáng',
    darkMode: 'Chế độ tối',
    switchToLight: 'Chuyển sang chế độ sáng',
    switchToDark: 'Chuyển sang chế độ tối',
    lightTheme: 'Chế độ sáng',
    darkTheme: 'Chế độ tối',
    accountChanged:
      'Trình duyệt này đang đăng nhập bằng một tài khoản khác. '
      + 'Chưa có gì được lưu, và tài khoản đó vẫn đăng nhập '
      + 'cho đến khi bạn đăng xuất.',
    reload: 'Tải lại trang',
    accountChangedHeld:
      'Trình duyệt này đang đăng nhập bằng một tài khoản khác nên chưa có '
      + 'gì được lưu. Tải lại trang sẽ bỏ các thay đổi chưa lưu. Để giữ lại, '
      + 'hãy đăng nhập lại bằng tài khoản ban đầu rồi tiếp tục ở đây.',
  },
  en: {
    primaryNavigation: 'Primary navigation',
    signIn: 'Sign in',
    createAccount: 'Create account',
    createResume: 'Create your resume',
    openSource: 'Open source',
    templates: 'Library',
    community: 'Community',
    guide: 'Guides',
    resumes: 'Resumes',
    projects: 'Projects',
    skills: 'Skills',
    tracks: 'Tracks',
    views: 'Views',
    feedback: 'Feedback',
    settings: 'Settings',
    localeLabel: 'Language',
    menu: 'Menu',
    accountMenu: 'Menu and account',
    logout: 'Log out',
    lightMode: 'Light mode',
    darkMode: 'Dark mode',
    switchToLight: 'Switch to light theme',
    switchToDark: 'Switch to dark theme',
    lightTheme: 'Light theme',
    darkTheme: 'Dark theme',
    accountChanged:
      'This browser is now signed in with another account. Nothing was saved, '
      + 'and that account stays signed in until you log out.',
    reload: 'Reload the page',
    accountChangedHeld:
      'This browser is now signed in with another account, so nothing was '
      + 'saved. Reloading the page discards your unsaved changes. To keep '
      + 'them, sign in again with the first account, then continue here.',
  },
};
