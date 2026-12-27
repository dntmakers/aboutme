import { mockNuxtImport } from '@nuxt/test-utils/runtime';
import { afterEach, describe, expect, it, vi } from 'vitest';
import { createSSRApp, ref, type Component } from 'vue';
import { renderToString } from 'vue/server-renderer';

import ReviewPage from '../../app/pages/app/review/[slug].vue';
import ReviewsPage from '../../app/pages/app/reviews.vue';

mockNuxtImport('useAuth', () => () => ({
  user: ref({ id: 'user-1', name: 'Reader' }),
  csrfToken: ref('token'),
  authState: ref('authenticated'),
  refresh: async () => {},
  recheckAccount: () => null,
}));

afterEach(() => vi.unstubAllGlobals());

async function serverRender(page: Component) {
  const request = vi.fn(async () => {
    throw new Error('a request during server rendering');
  });
  vi.stubGlobal('fetch', request);
  vi.stubGlobal('$fetch', request);
  const nuxt = useNuxtApp().vueApp;
  const app = createSSRApp(page);
  Object.assign(app.config.globalProperties, nuxt.config.globalProperties);
  app._context.provides = Object.create(nuxt._context.provides);
  app._context.components = nuxt._context.components;
  app._context.directives = nuxt._context.directives;
  const html = await renderToString(app);
  return { html, request };
}

describe('shared review pages on the server', () => {
  it.each([
    ['my feedback', ReviewsPage, 'reviews-loading'],
    ['review a resume', ReviewPage, 'review-loading'],
  ])('%s renders a placeholder and asks for nothing', async (
    _name,
    page,
    placeholder,
  ) => {
    const { html, request } = await serverRender(page);
    expect(html).toContain(`data-testid="${placeholder}"`);
    expect(request).not.toHaveBeenCalled();
  });
});
