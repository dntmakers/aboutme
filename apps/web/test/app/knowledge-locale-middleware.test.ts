import { beforeEach, describe, expect, it } from 'vitest';
import type { RouteLocationNormalized } from 'vue-router';

import middleware from '../../app/middleware/knowledge-locale.global';
import { setSiteLocale } from '../support/locale';

function route(path: string): RouteLocationNormalized {
  return { path, fullPath: path } as unknown as RouteLocationNormalized;
}

async function go(from: string, to: string): Promise<void> {
  await useNuxtApp().runWithContext(() => middleware(route(to), route(from)));
}

describe('language of the page after a guide', () => {
  beforeEach(() => setSiteLocale(undefined));

  it.each([
    '/guide/mcp', '/templates', '/app/resumes', '/showcase', '/login', '/',
  ])('keeps English from an English guide to %s', async (to) => {
    await go('/guide/en/ats-basics', to);
    expect(useLocale().locale.value).toBe('en');
    expect(document.cookie).toContain('aboutme-locale=en');
  });

  it('keeps Vietnamese from a Vietnamese guide', async () => {
    setSiteLocale('en');
    await go('/guide', '/templates');
    expect(useLocale().locale.value).toBe('vi');
    expect(document.cookie).toContain('aboutme-locale=vi');
  });

  it.each([
    ['/', '/guide/en'],
    ['/guide/en', '/guide/en/ats-basics'],
    ['/guide/en/ats-basics', '/guide/en/ats-basics'],
    ['/templates', '/showcase'],
  ])('sets no cookie from %s to %s', async (from, to) => {
    await go(from, to);
    expect(document.cookie).not.toMatch(/aboutme-locale=(?:vi|en)/u);
  });
});
