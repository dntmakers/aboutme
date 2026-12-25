import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest';
import {
  mockNuxtImport,
  mountSuspended,
} from '@nuxt/test-utils/runtime';
import { flushPromises } from '@vue/test-utils';
import { defineComponent, h } from 'vue';
import AppRoot from '../app/app.vue';
import {
  useLeaveGuard,
} from '../app/composables/useUnsavedNavigationGuard';
import { browser, resetBrowser, serveMe } from './support/account';
import { registerCapabilities } from './support/capabilities';
import { setSiteLocale } from './support/locale';

const reload = vi.hoisted(() => vi.fn());
registerCapabilities();
mockNuxtImport('navigateTo', () => vi.fn());
mockNuxtImport('reloadNuxtApp', () => reload);
serveMe();

const notice = '[data-testid="account-changed-notice"]';
const button = '[data-testid="account-changed-reload"]';
const mounted: { unmount: () => void }[] = [];
let held = true;

const Page = defineComponent({
  setup() {
    useLeaveGuard(() => held);
    return { auth: useAuth() };
  },
  render: () => h('div'),
});

async function switchAccount() {
  const app = await mountSuspended(AppRoot, {
    route: '/terms',
    attachTo: document.body,
  });
  const page = await mountSuspended(Page);
  mounted.push(app, page);
  await page.vm.auth.refresh();
  await flushPromises();
  browser.account = 'bob';
  await page.vm.auth.refresh();
  await flushPromises();
  return { app, page };
}

beforeEach(() => {
  held = true;
  resetBrowser();
  reload.mockClear();
});

afterEach(() => {
  for (const wrapper of mounted.splice(0)) wrapper.unmount();
});

describe('an account switch on a page with held work', () => {
  it.each([
    ['en', 'Reload the page'],
    ['vi', 'Tải lại trang'],
  ] as const)('shows the focused notice and waits in %s', async (
    locale, label,
  ) => {
    setSiteLocale(locale);

    const { app } = await switchAccount();

    expect(reload).not.toHaveBeenCalled();
    expect(document.activeElement).toBe(app.get(notice).element);
    expect(app.get(button).text()).toBe(label);

    await app.get(button).trigger('click');
    expect(reload).toHaveBeenCalledOnce();
  });

  it.each([
    ['en', 'discards your unsaved changes', 'sign in again'],
    ['vi', 'sẽ bỏ các thay đổi chưa lưu', 'đăng nhập lại'],
  ] as const)('says what keeps and loses the held edits in %s', async (
    locale, lose, keep,
  ) => {
    setSiteLocale(locale);

    const { app } = await switchAccount();

    expect(app.get(notice).text()).toContain(lose);
    expect(app.get(notice).text()).toContain(keep);
  });

  it('reloads once when the guard reports nothing held', async () => {
    held = false;

    await switchAccount();

    expect(reload).toHaveBeenCalledOnce();
  });

  it('forgets the guard of a page that was left', async () => {
    const left = await mountSuspended(Page);
    left.unmount();
    held = false;

    await switchAccount();

    expect(reload).toHaveBeenCalledOnce();
  });
});
