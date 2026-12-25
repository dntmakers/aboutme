import { beforeEach, describe, expect, it, vi } from 'vitest';
import {
  mockNuxtImport,
  mountSuspended,
  registerEndpoint,
} from '@nuxt/test-utils/runtime';
import { setResponseStatus } from 'h3';
import AuthorizeAppPage from '../app/pages/authorize-app.vue';
import { registerCapabilities } from './support/capabilities';
import { setSiteLocale } from './support/locale';
import { settle } from './support/settle';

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

describe('an account switch just before an app approval', () => {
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
    await settle();

    await wrapper.get('[data-testid="authorize-app-form"]').trigger('submit');
    await settle();

    expect(tokens).toEqual(['csrf-ada']);
    expect(wrapper.get('[data-testid="authorize-app-account"]').text())
      .toContain('bob@example.com');
    expect(wrapper.find('[data-testid="authorize-app-changed"]').exists())
      .toBe(true);
    expect(vi.mocked(navigateTo)).not.toHaveBeenCalled();
  });
});
