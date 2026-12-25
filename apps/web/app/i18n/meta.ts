import { knowledgePaths } from '../knowledge/paths';
import type { Locale } from './locale';
import type { WorkspaceCopy } from './workspace';

export const siteName = 'aboutme.vn';
export const siteOrigin = 'https://aboutme.vn';
export const ogImageUrl: Record<Locale, string> = {
  vi: `${siteOrigin}/og-image-v8.jpg`,
  en: `${siteOrigin}/og-image-v7-en.jpg`,
};

const indexablePaths: ReadonlySet<string> = new Set([
  '/',
  '/privacy',
  '/terms',
  '/verify',
  '/guide/mcp',
  ...knowledgePaths,
]);

const GALLERY_PATH = /^\/templates(?:\/[a-z0-9]+(?:-[a-z0-9]+)*)?$/u;

export function isIndexablePath(path: string): boolean {
  return indexablePaths.has(path) || GALLERY_PATH.test(path);
}

export function pageTitle(name: string): string {
  return `${name} · ${siteName}`;
}

type WorkspaceTitles = {
  readonly resumes: string;
  readonly newResume: string;
  readonly editor: string;
  readonly settings: string;
  readonly authorize: string;
  readonly authorizeApp: string;
  readonly views: string;
  readonly projects: string;
  readonly skills: string;
  readonly tracks: string;
};

export const workspaceTitles: WorkspaceCopy<WorkspaceTitles> = {
  vi: {
    resumes: pageTitle('CV'),
    newResume: pageTitle('Tạo CV'),
    editor: pageTitle('CV'),
    settings: pageTitle('Cài đặt'),
    authorize: pageTitle('Cấp quyền cho trợ lý AI'),
    authorizeApp: pageTitle('Tiếp tục vào ứng dụng'),
    views: pageTitle('Lượt xem'),
    projects: pageTitle('Dự án'),
    skills: pageTitle('Kỹ năng'),
    tracks: pageTitle('Nhật ký'),
  },
  en: {
    resumes: pageTitle('Resumes'),
    newResume: pageTitle('New resume'),
    editor: pageTitle('Resume'),
    settings: pageTitle('Settings'),
    authorize: pageTitle('Authorize an AI assistant'),
    authorizeApp: pageTitle('Continue to the app'),
    views: pageTitle('Views'),
    projects: pageTitle('Projects'),
    skills: pageTitle('Skills'),
    tracks: pageTitle('Tracks'),
  },
};

export const homeTitle: Record<Locale, string> = {
  vi: 'aboutme.vn · CV miễn phí, riêng tư đến khi bạn muốn',
  en: 'aboutme.vn · Free resumes, private until you choose',
};

export const ogLocales: Record<Locale, string> = {
  vi: 'vi_VN',
  en: 'en_US',
};
