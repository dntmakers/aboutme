import { beforeEach, describe, expect, it, vi } from 'vitest';
import {
  mockNuxtImport,
  mountSuspended,
  registerEndpoint,
} from '@nuxt/test-utils/runtime';
import { flushPromises } from '@vue/test-utils';
import SessionsPage from '../app/pages/app/settings/sessions.vue';
import { browser, resetBrowser, serveMe, serveWrite } from './support/account';
import { registerCapabilities } from './support/capabilities';
import { setSiteLocale } from './support/locale';

const reload = vi.hoisted(() => vi.fn());
mockNuxtImport('navigateTo', () => vi.fn());
mockNuxtImport('reloadNuxtApp', () => reload);
serveMe();
serveWrite('/api/v1/auth/google/start');
registerEndpoint('/api/v1/sessions', () => ({ data: [] }));

beforeEach(() => {
  setSiteLocale('en');
  resetBrowser();
  reload.mockClear();
});

describe('settings after another tab signed in', () => {
  it('does not link a provider to the new account', async () => {
    registerCapabilities({
      providerLogin: true,
      agentAccess: false,
      providers: ['google'],
    });
    const wrapper = await mountSuspended(SessionsPage, {
      props: { now: new Date('2026-09-04T12:00:00Z') },
      route: '/app/settings/sessions',
    });
    await vi.waitFor(() => expect(
      wrapper.find('[data-testid="add-provider-button"]').exists(),
    ).toBe(true));
    await flushPromises();
    browser.account = 'bob';

    await wrapper.get('[data-testid="add-provider-button"]').trigger('click');
    await vi.waitFor(() => expect(
      wrapper.findAll('button').some((b) => b.text() === 'Link Google'),
    ).toBe(true));
    await wrapper.findAll('button')
      .find((b) => b.text() === 'Link Google')!.trigger('click');
    await new Promise((resolve) => setTimeout(resolve, 200));

    expect(browser.sent).toEqual([]);
    expect(reload).toHaveBeenCalledOnce();
  });
});
