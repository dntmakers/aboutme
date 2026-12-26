import { beforeEach, describe, expect, it, vi } from 'vitest';
import {
  mockNuxtImport,
  mountSuspended,
  registerEndpoint,
} from '@nuxt/test-utils/runtime';
import { flushPromises } from '@vue/test-utils';
import { setResponseStatus } from 'h3';
import AppRoot from '../app/app.vue';
import { registerCapabilities } from './support/capabilities';
import { setSiteLocale } from './support/locale';

registerCapabilities();
mockNuxtImport('navigateTo', () => vi.fn());
let email: string | null = null;
registerEndpoint('/api/v1/me', (event) => {
  if (email === null) {
    setResponseStatus(event, 401);
    return { error: { code: 'session_required', message: 'x' } };
  }
  return {
    data: {
      user: {
        id: 'bob', email, name: 'Bob', avatarKey: null, hasPassword: true,
      },
      csrfToken: 'csrf',
      identities: [],
    },
  };
});

const notice = '[data-testid="account-changed-notice"]';

beforeEach(() => {
  sessionStorage.clear();
  email = null;
  clearNuxtData();
  clearNuxtState([
    'aboutme-account-pin', 'aboutme-account-seen',
    'aboutme-account-pin-email', 'aboutme-account-seen-email',
  ]);
});

describe('the notice after the signed-in account changed', () => {
  it.each([
    ['vi', ['đã chuyển sang tài khoản khác', 'nên trang đã tải lại']],
    ['en', ['switched to another account', 'so the page reloaded']],
  ] as const)('shows once after the reload in %s', async (locale, texts) => {
    setSiteLocale(locale);
    sessionStorage.setItem('aboutme.accountChanged', '1');

    const wrapper = await mountSuspended(AppRoot, {
      route: '/terms',
      attachTo: document.body,
    });
    await flushPromises();

    for (const text of texts) {
      expect(wrapper.get(notice).text()).toContain(text);
    }
    expect(document.activeElement).toBe(wrapper.get(notice).element);
    expect(sessionStorage.getItem('aboutme.accountChanged')).toBeNull();
    wrapper.unmount();
  });

  it.each([
    ['vi', 'đã chuyển sang tài khoản bob@example.com'],
    ['en', 'switched to bob@example.com'],
  ] as const)('names the account that is signed in now in %s', async (
    locale, text,
  ) => {
    setSiteLocale(locale);
    email = 'bob@example.com';
    sessionStorage.setItem('aboutme.accountChanged', '1');

    const wrapper = await mountSuspended(AppRoot, { route: '/terms' });
    await vi.waitFor(() => {
      expect(wrapper.get(notice).text()).toContain(text);
    });
    expect(wrapper.find('[data-testid="account-changed-reload"]').exists())
      .toBe(false);
    wrapper.unmount();
  });

  it('stays hidden on an ordinary load', async () => {
    const wrapper = await mountSuspended(AppRoot, { route: '/terms' });
    await flushPromises();

    expect(wrapper.find(notice).exists()).toBe(false);
    wrapper.unmount();
  });
});
