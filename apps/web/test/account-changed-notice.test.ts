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
registerEndpoint('/api/v1/me', (event) => {
  setResponseStatus(event, 401);
  return { error: { code: 'session_required', message: 'x' } };
});

const notice = '[data-testid="account-changed-notice"]';

beforeEach(() => {
  sessionStorage.clear();
  clearNuxtState(['aboutme-account-pin', 'aboutme-account-seen']);
});

describe('the notice after the signed-in account changed', () => {
  it.each([
    ['vi', ['Chưa có gì được lưu', 'đang đăng nhập bằng một tài khoản khác']],
    ['en', ['Nothing was saved', 'now signed in with another account']],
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

  it('stays hidden on an ordinary load', async () => {
    const wrapper = await mountSuspended(AppRoot, { route: '/terms' });
    await flushPromises();

    expect(wrapper.find(notice).exists()).toBe(false);
    wrapper.unmount();
  });
});
