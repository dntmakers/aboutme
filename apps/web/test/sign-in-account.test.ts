import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest';
import {
  mockNuxtImport,
  mountSuspended,
  registerEndpoint,
} from '@nuxt/test-utils/runtime';
import { flushPromises } from '@vue/test-utils';
import { setResponseStatus } from 'h3';
import { defineComponent, h } from 'vue';
import LoginPage from '../app/pages/login.vue';
import SecondFactorPage from '../app/pages/login/second-factor.vue';
import { browser, resetBrowser, serveMe, serveWrite } from './support/account';
import { registerCapabilities } from './support/capabilities';
import { setSiteLocale } from './support/locale';

const reload = vi.hoisted(() => vi.fn());
mockNuxtImport('navigateTo', () => vi.fn());
mockNuxtImport('reloadNuxtApp', () => reload);
registerCapabilities();
serveMe();
serveWrite('/api/v1/after-sign-in');

function signInAsBob(path: string): void {
  registerEndpoint(path, {
    method: 'POST',
    handler: (event) => {
      browser.account = 'bob';
      setResponseStatus(event, 204);
      return null;
    },
  });
}

const Probe = defineComponent({
  setup() {
    return { auth: useAuth() };
  },
  render: () => h('div'),
});

const mounted: { unmount: () => void }[] = [];

async function staleAda() {
  const probe = await mountSuspended(Probe);
  mounted.push(probe);
  await probe.vm.auth.refresh();
  await flushPromises();
  expect(probe.vm.auth.user.value?.id).toBe('ada');
  return probe.vm.auth;
}

async function expectBobCanWrite(
  auth: Awaited<ReturnType<typeof staleAda>>,
): Promise<void> {
  await vi.waitFor(() => expect(auth.user.value?.id).toBe('bob'));
  await auth.mutate('/api/v1/after-sign-in', { method: 'POST' });
  expect(browser.sent).toEqual(['csrf-bob-1']);
  expect(reload).not.toHaveBeenCalled();
}

beforeEach(() => {
  setSiteLocale('en');
  resetBrowser();
  reload.mockClear();
  vi.mocked(navigateTo).mockClear();
});

afterEach(() => {
  for (const wrapper of mounted.splice(0)) wrapper.unmount();
});

describe('signing in over another account\'s data', () => {
  it('adopts the account that signed in with a password', async () => {
    const auth = await staleAda();
    signInAsBob('/api/v1/auth/password/login');
    const page = await mountSuspended(LoginPage, { route: '/login' });
    mounted.push(page);

    await page.get('#login-email').setValue('bob@example.com');
    await page.get('#login-password').setValue('a long enough password');
    await page.get('form').trigger('submit');
    await vi.waitFor(() => expect(navigateTo).toHaveBeenCalled());

    await expectBobCanWrite(auth);
  });

  it('adopts the account that passed the second factor', async () => {
    const auth = await staleAda();
    registerEndpoint('/api/v1/auth/second-factor', () => ({
      data: {
        purpose: 'login',
        methods: ['totp'],
        expiresAt: '2099-01-01T00:00:00Z',
        returnPath: '/app/resumes',
        csrfToken: 'A'.repeat(43),
      },
    }));
    signInAsBob('/api/v1/auth/second-factor/totp/verify');
    const page = await mountSuspended(SecondFactorPage, {
      route: '/login/second-factor',
    });
    mounted.push(page);
    await vi.waitFor(() => expect(page.find('form').exists()).toBe(true));

    await page.get('form input').setValue('123456');
    await page.get('form').trigger('submit');
    await vi.waitFor(() => expect(navigateTo).toHaveBeenCalled());

    await expectBobCanWrite(auth);
  });
});
