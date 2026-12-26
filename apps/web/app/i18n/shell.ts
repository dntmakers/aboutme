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
  readonly accountChanged: (email: string | null) => string;
  readonly accountChangedHeld: (
    own: string | null,
    other: string | null,
  ) => string;
  readonly accountChangedTitle: string;
  readonly openSignIn: string;
  readonly reload: string;
  readonly discardTitle: string;
  readonly discard: string;
  readonly keepEditing: string;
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
    feedback: 'Góp ý đã gửi',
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
    accountChanged: (email) =>
      `Trình duyệt này đã chuyển sang tài khoản ${email ?? 'khác'}, nên trang `
      + 'đã tải lại. Thao tác bạn vừa làm, nếu có, chưa được lưu.',
    accountChangedHeld: (own, other) =>
      `Thẻ này đang mở bằng tài khoản ${own ?? 'ban đầu'}, nhưng trình duyệt `
      + `vừa đăng nhập bằng ${other ?? 'tài khoản khác'}, nên chưa có gì được `
      + 'lưu. Để giữ nội dung đang viết, hãy đăng nhập lại bằng '
      + `${own ?? 'tài khoản ban đầu'} trong thẻ khác rồi tiếp tục ở đây. `
      + 'Tải lại trang sẽ bỏ nội dung chưa lưu.',
    accountChangedTitle: 'Trình duyệt đã chuyển sang tài khoản khác',
    openSignIn: 'Mở trang đăng nhập trong thẻ khác',
    reload: 'Tải lại và bỏ thay đổi',
    discardTitle: 'Bỏ thay đổi chưa lưu?',
    discard: 'Bỏ thay đổi',
    keepEditing: 'Tiếp tục sửa',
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
    feedback: 'Feedback you sent',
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
    accountChanged: (email) =>
      `This browser switched to ${email ?? 'another account'}, so the page `
      + 'reloaded. If you were doing something, it was not saved.',
    accountChangedHeld: (own, other) =>
      `This tab is open as ${own ?? 'the first account'}, but the browser `
      + `just signed in as ${other ?? 'another account'}, so nothing was `
      + 'saved. To keep what you wrote, sign in again as '
      + `${own ?? 'the first account'} in another tab, then continue here. `
      + 'Reloading discards unsaved work.',
    accountChangedTitle: 'This browser switched accounts',
    openSignIn: 'Open sign-in in another tab',
    reload: 'Reload and discard',
    discardTitle: 'Discard unsaved changes?',
    discard: 'Discard',
    keepEditing: 'Keep editing',
  },
};
