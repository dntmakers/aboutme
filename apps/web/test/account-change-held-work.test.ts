import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest';
import {
  mockNuxtImport,
  mountSuspended,
} from '@nuxt/test-utils/runtime';
import { flushPromises } from '@vue/test-utils';
import { defineComponent, h } from 'vue';
import AppRoot from '../app/app.vue';
import HeldWorkNotice from '../app/components/app/HeldWorkNotice.vue';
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
const signIn = '[data-testid="account-changed-sign-in"]';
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
    ['en', 'Reload and discard'],
    ['vi', 'Tải lại và bỏ thay đổi'],
  ] as const)('focuses the way that keeps the work in %s', async (
    locale, label,
  ) => {
    setSiteLocale(locale);

    const { app } = await switchAccount();

    expect(reload).not.toHaveBeenCalled();
    const keep = app.get(signIn);
    expect(document.activeElement).toBe(keep.element);
    expect(keep.attributes()).toMatchObject({
      href: '/login', target: '_blank', rel: 'noopener noreferrer',
    });
    expect(keep.element.compareDocumentPosition(app.get(button).element)
      & Node.DOCUMENT_POSITION_FOLLOWING).toBeTruthy();
    expect(app.get(button).text()).toBe(label);

    await app.get(button).trigger('click');
    expect(reload).toHaveBeenCalledOnce();
  });

  it.each([
    ['en', 'discards unsaved work', 'sign in again as ada@example.com'],
    ['vi', 'sẽ bỏ nội dung chưa lưu', 'đăng nhập lại bằng ada@example.com'],
  ] as const)('says what keeps and loses the held edits in %s', async (
    locale, lose, keep,
  ) => {
    setSiteLocale(locale);

    const { app } = await switchAccount();

    expect(app.get(notice).text()).toContain(lose);
    expect(app.get(notice).text()).toContain(keep);
    expect(app.get(notice).text()).toContain('bob@example.com');
  });

  it('leaves the message to a dialog that shows it', async () => {
    setSiteLocale('en');
    const { app } = await switchAccount();
    expect(app.find(notice).exists()).toBe(true);
    const dialog = await mountSuspended(HeldWorkNotice);
    await flushPromises();
    expect(app.find(notice).exists()).toBe(false);
    dialog.unmount();
    await flushPromises();
    expect(app.find(notice).exists()).toBe(true);
  });

  it('stops naming the other account once it signed out', async () => {
    setSiteLocale('en');
    const { app, page } = await switchAccount();
    browser.account = null;
    await page.vm.auth.refresh();
    await flushPromises();

    expect(app.get(notice).text()).not.toContain('bob@example.com');
    expect(app.get(notice).text()).toContain('another account');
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
