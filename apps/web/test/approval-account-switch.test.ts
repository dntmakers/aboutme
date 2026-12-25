import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest';
import {
  mockNuxtImport,
  mountSuspended,
  registerEndpoint,
} from '@nuxt/test-utils/runtime';
import { flushPromises } from '@vue/test-utils';
import AuthorizePage from '../app/pages/authorize.vue';
import {
  browser,
  loadNewPage,
  resetBrowser,
  serveMe,
  serveWrite,
} from './support/account';
import { registerCapabilities } from './support/capabilities';
import { setSiteLocale } from './support/locale';

const reload = vi.hoisted(() => vi.fn());
registerCapabilities();
mockNuxtImport('navigateTo', () => vi.fn());
mockNuxtImport('reloadNuxtApp', () => reload);
serveMe();

const token = 'A'.repeat(43);
const query = new URLSearchParams({
  client_id: '018f5b6a-9a3e-7c21-8b1e-000000000001',
  redirect_uri: 'https://agent.example/callback',
  response_type: 'code',
  scope: 'resumes:read',
  code_challenge: token,
  code_challenge_method: 'S256',
});

let page: Awaited<ReturnType<typeof mountSuspended>> | undefined;

async function openConsent(locale: 'en' | 'vi' = 'en') {
  setSiteLocale(locale);
  registerEndpoint('/api/v1/oauth/consent', {
    method: 'GET',
    handler: () => ({
      data: {
        clientName: 'Resume agent', clientKind: 'dcr', clientHost: null,
        scopes: ['resumes:read'],
      },
    }),
  });
  serveWrite('/api/v1/oauth/consent');
  const wrapper = await mountSuspended(AuthorizePage, {
    route: `/authorize?${query}`,
  });
  page = wrapper;
  await vi.waitFor(() => expect(
    wrapper.find('[data-testid="consent-form"]').exists(),
  ).toBe(true));
  return wrapper;
}

async function decide(
  wrapper: Awaited<ReturnType<typeof openConsent>>,
  decision: 'approve' | 'deny',
): Promise<void> {
  if (decision === 'approve') {
    await wrapper.get('[data-testid="consent-form"]').trigger('submit');
  } else {
    await wrapper.get('[data-decision="deny"]').trigger('click');
  }
  await new Promise((resolve) => setTimeout(resolve, 200));
  await flushPromises();
}

beforeEach(() => {
  resetBrowser();
  reload.mockClear();
  vi.mocked(navigateTo).mockClear();
});

afterEach(() => page?.unmount());

describe('the account on the consent page', () => {
  it.each([
    ['en', 'Signed in as ada@example.com'],
    ['vi', 'Đang đăng nhập bằng ada@example.com'],
  ] as const)('is named beside the decision in %s', async (locale, text) => {
    const wrapper = await openConsent(locale);

    expect(wrapper.get('[data-testid="consent-account"]').text()).toBe(text);
  });

  it.each(['approve', 'deny'] as const)(
    'sends no %s once the browser holds another account',
    async (decision) => {
      const wrapper = await openConsent();
      browser.account = 'bob';

      await decide(wrapper, decision);

      expect(browser.sent).toEqual([]);
      expect(reload).toHaveBeenCalledOnce();
      expect(wrapper.text()).not.toContain('Your sign-in changed');
      expect(wrapper.get('[data-decision="approve"]').attributes('disabled'))
        .toBeDefined();
    });

  it('sends one decision when the switch happens during the send', async () => {
    const wrapper = await openConsent();
    browser.beforeWrite = () => {
      browser.account = 'bob';
    };

    await decide(wrapper, 'approve');

    expect(browser.sent).toEqual(['csrf-ada-1']);
    expect(browser.accepted).toEqual([]);
    expect(reload).toHaveBeenCalledOnce();
    expect(vi.mocked(navigateTo)).not.toHaveBeenCalled();
  });

  it('names the new account once the page has reloaded', async () => {
    const wrapper = await openConsent();
    browser.beforeWrite = () => {
      browser.account = 'bob';
    };
    await decide(wrapper, 'approve');
    wrapper.unmount();
    loadNewPage();

    const reloaded = await openConsent();

    expect(browser.sent).toEqual(['csrf-ada-1']);
    expect(reloaded.get('[data-testid="consent-account"]').text())
      .toContain('bob@example.com');
    expect(vi.mocked(navigateTo)).not.toHaveBeenCalled();
  });

  it('sends the refreshed token after a same-account rotation', async () => {
    const wrapper = await openConsent();
    browser.generation = 2;

    await decide(wrapper, 'approve');

    expect(browser.sent).toEqual(['csrf-ada-2']);
    expect(wrapper.text()).not.toContain('Your sign-in changed');
  });

  it('does not claim a change when /me cannot be read', async () => {
    const wrapper = await openConsent();
    browser.meFails = true;

    await decide(wrapper, 'approve');

    expect(browser.sent).toEqual([]);
    expect(reload).not.toHaveBeenCalled();
    expect(wrapper.text()).not.toContain('Your sign-in changed');
  });
});
