import { describe, expect, it } from 'vitest';

import { hasSiteFooter } from '../../app/components/app/footerRoutes';
import { isLocalizedPath } from '../../app/i18n/locale';
import { isIndexablePath } from '../../app/i18n/meta';
import {
  knowledgeAddress,
  knowledgeIndexPath,
  knowledgeLocale,
  knowledgePath,
  knowledgePaths,
  publishedArticles,
} from '../../app/knowledge/paths';

describe('knowledge addresses', () => {
  it('builds the address of each language', () => {
    expect(knowledgeIndexPath('vi')).toBe('/guide');
    expect(knowledgeIndexPath('en')).toBe('/guide/en');
    expect(knowledgePath('ats-basics', 'vi')).toBe('/guide/ats-basics');
    expect(knowledgePath('ats-basics', 'en')).toBe('/guide/en/ats-basics');
  });

  it('lists the index pair and then each published pair', () => {
    expect(knowledgePaths).toEqual([
      '/guide',
      '/guide/en',
      ...publishedArticles.flatMap(({ slug }) =>
        [`/guide/${slug}`, `/guide/en/${slug}`]),
    ]);
  });

  it('reads the language from the address', () => {
    expect(knowledgeLocale('/guide')).toBe('vi');
    expect(knowledgeLocale('/guide/en/')).toBe('en');
    expect(knowledgeLocale('/guide/ats-basics')).toBe('vi');
    expect(knowledgeAddress('/guide/en/ats-basics')).toEqual({
      locale: 'en',
      alternates: {
        vi: '/guide/ats-basics',
        en: '/guide/en/ats-basics',
      },
    });
  });

  it.each([
    '/guide/mcp',
    '/guide/en/mcp',
    '/guide/en/en',
    '/guide/not-an-article',
    '/guide/ATS-basics',
    '/guide/ats-basics/more',
    '/guides',
    '/',
  ])('treats %s as no Knowledge page', (path) => {
    expect(knowledgeLocale(path)).toBeNull();
  });

  it('keeps the MCP guide a localized path', () => {
    expect(isLocalizedPath('/guide/mcp')).toBe(true);
    expect(isLocalizedPath('/guide')).toBe(false);
  });

  it('indexes and ends with the footer exactly the published pages', () => {
    for (const path of knowledgePaths) {
      expect(isIndexablePath(path), path).toBe(true);
      expect(hasSiteFooter(path), path).toBe(true);
    }
    expect(isIndexablePath('/guide/not-an-article')).toBe(false);
    expect(hasSiteFooter('/guide/unknown')).toBe(false);
  });
});
