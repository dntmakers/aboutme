import { beforeEach, describe, expect, it, vi } from 'vitest';
import {
  mockNuxtImport,
  mountSuspended,
  registerEndpoint,
} from '@nuxt/test-utils/runtime';
import { flushPromises } from '@vue/test-utils';
import { setResponseStatus } from 'h3';
import AuthorizeAppPage from '../app/pages/authorize-app.vue';
import AuthorizePage from '../app/pages/authorize.vue';
import { registerCapabilities } from './support/capabilities';
import { setSiteLocale } from './support/locale';

registerCapabilities();
mockNuxtImport('navigateTo', () => vi.fn());

let account = 'ada';
let tokens: unknown[] = [];

registerEndpoint('/api/v1/me', () => ({
  data: {
    user: {
      id: account,
      email: `${account}@example.com`,
      name: account,
      avatarKey: null,
      hasPassword: true,
    },
    csrfToken: `csrf-${account}`,
    identities: [],
  },
}));

function rejectAfterSwitch(path: string): void {
  registerEndpoint(path, {
    method: 'POST',
    handler: (event) => {
      tokens.push(Object.entries(event.node.req.headers).find(
        ([name]) => name.toLowerCase() === 'x-csrf-token',
      )?.[1]);
      account = 'bob';
      setResponseStatus(event, 403);
      return { error: { code: 'csrf_rejected', message: 'x' } };
    },
  });
}

const token = 'A'.repeat(43);

beforeEach(() => {
  setSiteLocale('en');
  account = 'ada';
  tokens = [];
  vi.mocked(navigateTo).mockClear();
});

describe('an account switch just before a decision is sent', () => {
  it('sends one app approval and then shows the new account', async () => {
    registerEndpoint('/api/v1/auth/native/authorization', {
      method: 'GET',
      handler: () => ({
        data: {
          platform: 'android', purpose: 'sign_in', reauthRequired: false,
        },
      }),
    });
    rejectAfterSwitch('/api/v1/auth/native/authorization');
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
    const wrapper = await mountSuspended(AuthorizeAppPage, {
      route: `/authorize/app?${query}`,
    });
    await flushPromises();

    await wrapper.get('[data-testid="authorize-app-form"]').trigger('submit');
    await flushPromises();

    expect(tokens).toEqual(['csrf-ada']);
    expect(wrapper.get('[data-testid="authorize-app-account"]').text())
      .toContain('bob@example.com');
    expect(wrapper.find('[data-testid="authorize-app-changed"]').exists())
      .toBe(true);
    expect(vi.mocked(navigateTo)).not.toHaveBeenCalled();
  });

  it('sends one assistant consent and then names the new account', async () => {
    registerEndpoint('/api/v1/oauth/consent', {
      method: 'GET',
      handler: () => ({
        data: {
          clientName: 'Resume agent', clientKind: 'dcr', clientHost: null,
          scopes: ['resumes:read'],
        },
      }),
    });
    rejectAfterSwitch('/api/v1/oauth/consent');
    const query = new URLSearchParams({
      client_id: '018f5b6a-9a3e-7c21-8b1e-000000000001',
      redirect_uri: 'https://agent.example/callback',
      response_type: 'code',
      scope: 'resumes:read',
      code_challenge: token,
      code_challenge_method: 'S256',
    });
    const wrapper = await mountSuspended(AuthorizePage, {
      route: `/authorize?${query}`,
    });
    await flushPromises();

    await wrapper.get('[data-testid="consent-form"]').trigger('submit');
    await flushPromises();

    expect(tokens).toEqual(['csrf-ada']);
    expect(wrapper.get('[data-testid="consent-account-changed"]').text())
      .toContain('bob@example.com');
    expect(vi.mocked(navigateTo)).not.toHaveBeenCalled();
  });
});
