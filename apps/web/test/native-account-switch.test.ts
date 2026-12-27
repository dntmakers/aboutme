import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest';
import {
  mockNuxtImport,
  mountSuspended,
  registerEndpoint,
} from '@nuxt/test-utils/runtime';
import { setResponseStatus } from 'h3';
import AuthorizeAppPage from '../app/pages/authorize-app.vue';
import {
  browser,
  loadNewPage,
  resetBrowser,
  serveMe,
  serveWrite,
} from './support/account';
import { registerCapabilities } from './support/capabilities';
import { setSiteLocale } from './support/locale';
import { settle } from './support/settle';

const reload = vi.hoisted(() => vi.fn());
registerCapabilities();
mockNuxtImport('navigateTo', () => vi.fn());
mockNuxtImport('reloadNuxtApp', () => reload);
serveMe();

const endpoint = '/api/v1/auth/native/authorization';
const token = 'A'.repeat(43);
const query = new URLSearchParams({
  client_id: 'vn.aboutme.app',
  redirect_uri: `${window.location.origin}/oauth/native/callback`,
  response_type: 'code',
  code_challenge: token,
  code_challenge_method: 'S256',
  state: token,
  platform: 'android',
  purpose: 'sign_in',
  lang: 'en',
});

let page: Awaited<ReturnType<typeof mountSuspended>> | undefined;

async function openApproval() {
  registerEndpoint(endpoint, {
    method: 'GET',
    handler: () => ({
      data: { platform: 'android', purpose: 'sign_in', reauthRequired: false },
    }),
  });
  serveWrite(endpoint);
  const wrapper = await mountSuspended(AuthorizeAppPage, {
    route: `/authorize/app?${query}`,
  });
  page = wrapper;
  await vi.waitFor(() => expect(
    wrapper.find('[data-testid="authorize-app-form"]').exists(),
  ).toBe(true));
  return wrapper;
}

async function decide(
  wrapper: Awaited<ReturnType<typeof openApproval>>,
  decision: 'approve' | 'deny',
): Promise<void> {
  if (decision === 'approve') {
    await wrapper.get('[data-testid="authorize-app-form"]').trigger('submit');
  } else {
    await wrapper.get('[data-decision="deny"]').trigger('click');
  }
  await settle();
}

const accountText = (
  wrapper: Awaited<ReturnType<typeof openApproval>>,
): string => wrapper.get('[data-testid="authorize-app-account"]').text();

beforeEach(() => {
  setSiteLocale('en');
  resetBrowser();
  reload.mockClear();
  vi.mocked(navigateTo).mockClear();
});

afterEach(() => page?.unmount());

describe('an account switch on the app approval page', () => {
  it.each(['approve', 'deny'] as const)(
    'sends no %s once the browser holds another account',
    async (decision) => {
      const wrapper = await openApproval();
      expect(accountText(wrapper)).toContain('ada@example.com');
      browser.account = 'bob';

      await decide(wrapper, decision);

      expect(browser.sent).toEqual([]);
      expect(reload).toHaveBeenCalledOnce();
      expect(vi.mocked(navigateTo)).not.toHaveBeenCalled();
      expect(wrapper.find('[data-testid="authorize-app-error"]').exists())
        .toBe(false);
      expect(wrapper.get('[data-decision="approve"]').attributes('disabled'))
        .toBeDefined();
    });

  it('sends one app approval and then shows the new account', async () => {
    const wrapper = await openApproval();
    browser.beforeWrite = () => {
      browser.account = 'bob';
    };

    await decide(wrapper, 'approve');

    expect(browser.sent).toEqual(['csrf-ada-1']);
    expect(browser.accepted).toEqual([]);
    expect(reload).toHaveBeenCalledOnce();
    expect(wrapper.find('[data-testid="authorize-app-error"]').exists())
      .toBe(false);
    expect(vi.mocked(navigateTo)).not.toHaveBeenCalled();

    wrapper.unmount();
    loadNewPage();
    expect(accountText(await openApproval())).toContain('bob@example.com');
    expect(browser.sent).toHaveLength(1);
  });

  it('never repeats an approval the server refused', async () => {
    const wrapper = await openApproval();
    browser.beforeWrite = () => {
      browser.generation = 2;
    };

    await decide(wrapper, 'approve');

    expect(browser.sent).toEqual(['csrf-ada-1']);
    expect(accountText(wrapper)).toContain('ada@example.com');
    expect(vi.mocked(navigateTo)).not.toHaveBeenCalled();
  });

  it('does not report a failed sign-out for another account', async () => {
    const wrapper = await openApproval();
    serveWrite('/api/v1/auth/logout');
    browser.beforeWrite = () => {
      browser.account = 'bob';
    };

    await wrapper.get('[data-testid="authorize-app-other-account"]')
      .trigger('click');
    await settle();

    expect(browser.accepted).toEqual([]);
    expect(reload).toHaveBeenCalledOnce();
    expect(wrapper.find('[data-testid="authorize-app-sign-out-error"]')
      .exists()).toBe(false);
    expect(vi.mocked(navigateTo)).not.toHaveBeenCalled();
  });

  it('returns to this request after signing in when the session ended',
    async () => {
      const wrapper = await openApproval();
      registerEndpoint('/api/v1/auth/logout', {
        method: 'POST',
        handler: (event) => {
          browser.account = null;
          setResponseStatus(event, 403);
          return { error: { code: 'csrf_rejected', message: 'x' } };
        },
      });

      await wrapper.get('[data-testid="authorize-app-other-account"]')
        .trigger('click');
      await settle();

      expect(vi.mocked(navigateTo)).toHaveBeenLastCalledWith(
        expect.stringMatching(/^\/login\?next=%2Fauthorize%2Fapp/u),
        { external: true },
      );
    });
});
