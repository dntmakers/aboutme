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
  clearNuxtState('aboutme-account-changed');
});

describe('the notice after the signed-in account changed', () => {
  it.each([
    ['vi', 'Chưa có gì được lưu'],
    ['en', 'Nothing was saved'],
  ] as const)('shows once after the reload in %s', async (locale, text) => {
    setSiteLocale(locale);
    sessionStorage.setItem('aboutme.accountChanged', '1');

    const wrapper = await mountSuspended(AppRoot, { route: '/terms' });
    await flushPromises();

    expect(wrapper.get(notice).text()).toContain(text);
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
