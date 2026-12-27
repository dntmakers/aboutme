import {
  mockNuxtImport,
  mountSuspended,
  registerEndpoint,
} from '@nuxt/test-utils/runtime';
import { flushPromises } from '@vue/test-utils';
import { setResponseStatus } from 'h3';
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest';

import AppRoot from '../../app/app.vue';
import { publishedArticles } from '../../app/knowledge/paths';
import { registerCapabilities } from '../support/capabilities';
import { setSiteLocale } from '../support/locale';
import { holdSignedOutRedirects } from '../support/signedOutRedirects';

vi.mock('../../app/knowledge/registry', async () => {
  const { default: sample } = await import('./fixtures/sampleArticle');
  return {
    articleModuleNames: [],
    articleLoader: () => () => Promise.resolve(sample),
  };
});
mockNuxtImport('navigateTo', () => vi.fn());
registerCapabilities({ providerLogin: false, agentAccess: false });
registerEndpoint('/api/v1/me', (event) => {
  setResponseStatus(event, 401);
  return { error: { code: 'session_required', message: 'Sign in.' } };
});

let current: Awaited<ReturnType<typeof mountSuspended>> | undefined;

async function visit(route: string) {
  current?.unmount();
  current = await mountSuspended(AppRoot, { route });
  await flushPromises();
  return current;
}

beforeEach(async () => {
  await clearError();
  setSiteLocale(undefined);
  clearNuxtData();
  holdSignedOutRedirects();
});

afterEach(async () => {
  current?.unmount();
  current = undefined;
  await clearError();
  setSiteLocale(undefined);
});

describe('knowledge pages', () => {
  for (const cookie of ['vi', 'en'] as const) {
    it.each([
      ['/guide', 'vi', 'Cẩm nang cho người mới vào nghề'],
      ['/guide/en', 'en', 'Guides for starting out in tech'],
      ['/guide/ats-basics', 'vi', 'ATS đọc được gì trong CV của bạn?'],
      ['/guide/en/ats-basics', 'en', 'What an ATS reads in your resume'],
    ])(`takes the language of %s from the address under ${cookie}`, async (
      route,
      language,
      heading,
    ) => {
      setSiteLocale(cookie);
      const wrapper = await visit(route);
      await vi.waitFor(() =>
        expect(document.documentElement.lang).toBe(language));
      expect(wrapper.get('h1').text()).toBe(heading);
      expect(document.cookie).toContain(`aboutme-locale=${cookie}`);
      const active = wrapper.get(
        '[data-testid="landing-locale"] [aria-current="page"]',
      );
      expect(active.attributes('hreflang')).toBe(language);
    });
  }

  it('links the toggle to the same page and writes the cookie', async () => {
    setSiteLocale('vi');
    const wrapper = await visit('/guide/ats-basics');
    const english = wrapper.get('[data-testid="landing-locale-en"]');
    expect(english.element.tagName).toBe('A');
    expect(english.attributes('href')).toBe('/guide/en/ats-basics');
    await english.trigger('click');
    expect(document.cookie).toContain('aboutme-locale=en');
  });

  it('shows a card per published article and the MCP guide', async () => {
    const wrapper = await visit('/guide');
    const cards = wrapper.findAll('[data-testid^="knowledge-card-"]')
      .map((card) => card.attributes('href'));
    expect(cards).toEqual([
      ...publishedArticles.map(({ slug }) => `/guide/${slug}`),
      '/guide/mcp',
    ]);
  });

  it('renders the article parts and every block', async () => {
    const wrapper = await visit('/guide/en/ats-basics');
    const main = wrapper.get('[data-testid="knowledge-article"]');
    expect(main.get('[data-testid="knowledge-toc"]').findAll('a')
      .map((link) => link.attributes('href')))
      .toEqual(['#first-part', '#second-part', '#third-part']);
    expect(main.findAll('figure').map(
      (figure) => figure.get('figcaption').text(),
    )).toEqual(['Good', 'Avoid']);
    const table = main.get('[data-testid="knowledge-table"]');
    expect(table.get('caption').text()).toBe('Headings');
    const names = table.findAll('th').map((cell) => cell.text());
    for (const row of table.findAll('tbody tr')) {
      expect(row.findAll('[data-column-name]').map((name) => name.text()))
        .toEqual(names);
      expect(row.findAll('[data-cell]')).toHaveLength(names.length);
    }
    expect(table.get('thead').classes()).toContain('max-[42rem]:hidden');
    expect(table.get('[data-column-name]').classes())
      .toContain('min-[42rem]:hidden');
    expect(main.get('aside').text()).toContain('Note');
    expect(main.get('[data-testid="knowledge-actions"]').findAll('a'))
      .toHaveLength(2);
    expect(main.get('[data-testid="knowledge-sources"] a')
      .attributes('rel')).toBe('noopener noreferrer');
    expect(main.get('[data-testid="knowledge-more"]').findAll('li'))
      .toHaveLength(5);
  });

  it.each([
    ['/guide/mcp', 'guide-mcp-page'],
    ['/guide/en', 'knowledge-index'],
  ])('serves the static page at %s', async (route, testId) => {
    const wrapper = await visit(route);
    expect(wrapper.find(`[data-testid="${testId}"]`).exists()).toBe(true);
  });

  it.each([
    '/guide/unknown',
    '/guide/not-an-article',
    '/guide/en/mcp',
    '/guide/en/en',
    '/guide/ATS-basics',
    '/guide/MCP',
    '/guide/ats-basics/more',
  ])('answers 404 at %s', async (route) => {
    await visit(route);
    expect(useError().value?.statusCode).toBe(404);
  });
});
