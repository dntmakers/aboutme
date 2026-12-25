import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest';
import {
  mockNuxtImport,
  mountSuspended,
  registerEndpoint,
} from '@nuxt/test-utils/runtime';
import AuthorizeAppPage from '../app/pages/authorize-app.vue';
import { NativeAuthorizationFailure }
  from '../app/composables/useNativeAuthorization';
import {
  authPath,
  isIosAppFlow,
  parseNativeAuthorizeQuery,
} from '../app/utils/nativeApp';
import { loadNewPage } from './support/account';
import { registerCapabilities } from './support/capabilities';
import { setSiteLocale } from './support/locale';
import { settle } from './support/settle';

registerCapabilities();
const reload = vi.hoisted(() => vi.fn());
mockNuxtImport('navigateTo', () => vi.fn());
mockNuxtImport('reloadNuxtApp', () => reload);

const mocks = vi.hoisted(() => ({ get: vi.fn(), decide: vi.fn() }));
vi.mock(
  '../app/composables/useNativeAuthorization',
  async (importOriginal) => ({
    ...await importOriginal<
      typeof import('../app/composables/useNativeAuthorization')
    >(),
    useNativeAuthorization: () => mocks,
  }),
);

let userId = 'user-1';
let userName: string | null = 'Demo User';

registerEndpoint('/api/v1/me', () => ({
  data: {
    user: {
      id: userId,
      email: 'demo@example.com',
      name: userName,
      avatarKey: null,
      hasPassword: true,
    },
    csrfToken: 'test-csrf-token',
    identities: [],
  },
}));

const token = 'A'.repeat(43);
const origin = window.location.origin;
const query = {
  client_id: 'vn.aboutme.app',
  redirect_uri: `${origin}/oauth/native/callback`,
  response_type: 'code',
  code_challenge: token,
  code_challenge_method: 'S256',
  state: token,
  platform: 'android',
  purpose: 'sign_in',
  lang: 'en',
};

function route(overrides: Partial<typeof query> = {}): string {
  return `/authorize/app?${new URLSearchParams({ ...query, ...overrides })}`;
}

beforeEach(() => {
  setSiteLocale('en');
  userId = 'user-1';
  userName = 'Demo User';
  loadNewPage();
  reload.mockClear();
  vi.mocked(navigateTo).mockClear();
  mocks.get.mockReset();
  mocks.decide.mockReset();
  mocks.get.mockResolvedValue({
    platform: 'android', purpose: 'sign_in', reauthRequired: false,
  });
  mocks.decide.mockResolvedValue({
    redirectTo: `${origin}/oauth/native/callback?code=x`,
  });
});

async function mount(path = route()) {
  const wrapper = await mountSuspended(AuthorizeAppPage, { route: path });
  await settle();
  return wrapper;
}

describe('parseNativeAuthorizeQuery', () => {
  it('accepts the contract query and the development redirect', () => {
    expect(parseNativeAuthorizeQuery(query, origin)).not.toBeNull();
    expect(parseNativeAuthorizeQuery({
      ...query,
      redirect_uri: 'vn.aboutme.app.dev:/oauth/native/callback',
    }, origin)).not.toBeNull();
  });

  it.each([
    ['client_id', 'other'],
    ['redirect_uri', 'https://evil.example/oauth/native/callback'],
    ['response_type', 'token'],
    ['code_challenge', 'short'],
    ['code_challenge_method', 'plain'],
    ['state', `${token}=`],
    ['platform', 'web'],
    ['purpose', 'link'],
    ['lang', 'fr'],
  ])('rejects an invalid %s', (key, value) => {
    expect(parseNativeAuthorizeQuery({ ...query, [key]: value }, origin))
      .toBeNull();
  });

  it('rejects missing, repeated and unknown parameters', () => {
    const { state: _state, ...missing } = query;
    expect(parseNativeAuthorizeQuery(missing, origin)).toBeNull();
    expect(parseNativeAuthorizeQuery(
      { ...query, state: [token, token] }, origin,
    )).toBeNull();
    expect(parseNativeAuthorizeQuery({ ...query, scope: 'x' }, origin))
      .toBeNull();
  });
});

describe('iOS app sign-in links', () => {
  it('reads the flow from app=ios or the next path', () => {
    expect(isIosAppFlow({ app: 'ios' })).toBe(true);
    expect(isIosAppFlow({ next: route({ platform: 'ios' }) })).toBe(true);
    expect(isIosAppFlow({ next: route() })).toBe(false);
    expect(isIosAppFlow({})).toBe(false);
  });

  it('builds sign-in paths', () => {
    expect(authPath('/login', null, false)).toBe('/login');
    expect(authPath('/login', '/a?b=c', true))
      .toBe('/login?app=ios&next=%2Fa%3Fb%3Dc');
  });
});

describe('/authorize/app', () => {
  for (const language of ['vi', 'en'] as const) {
    it(`shows the account and waits for Continue in ${language}`, async () => {
      setSiteLocale(language);
      const wrapper = await mount();

      expect(wrapper.get('h1').text()).toBe(language === 'vi'
        ? 'Tiếp tục vào ứng dụng aboutme'
        : 'Continue to the aboutme app');
      const account = wrapper.get('[data-testid="authorize-app-account"]');
      expect(account.text()).toContain('Demo User');
      expect(account.text()).toContain('demo@example.com');
      expect(mocks.decide).not.toHaveBeenCalled();
      expect(vi.mocked(navigateTo)).not.toHaveBeenCalled();
    });
  }

  it('approves and follows the returned address', async () => {
    const wrapper = await mount();
    await wrapper.get('[data-testid="authorize-app-form"]').trigger('submit');
    await settle();

    expect(mocks.decide).toHaveBeenCalledWith(
      expect.objectContaining({ platform: 'android' }),
      'approve',
      'test-csrf-token',
    );
    expect(vi.mocked(navigateTo)).toHaveBeenCalledWith(
      `${origin}/oauth/native/callback?code=x`, { external: true },
    );
    expect(wrapper.find('[data-testid="authorize-app-returning"]').exists())
      .toBe(true);
  });

  it('does not approve after the signed-in account changes', async () => {
    const wrapper = await mount();
    userId = 'user-2';
    await wrapper.get('[data-testid="authorize-app-form"]').trigger('submit');
    await settle();

    expect(mocks.decide).not.toHaveBeenCalled();
    expect(reload).toHaveBeenCalledOnce();
  });

  it('sends a deny decision on Cancel', async () => {
    const wrapper = await mount();
    await wrapper.get('[data-decision="deny"]').trigger('click');
    await settle();

    expect(mocks.decide).toHaveBeenCalledWith(
      expect.anything(), 'deny', 'test-csrf-token',
    );
  });

  it('shows an error and never redirects for a bad query', async () => {
    const wrapper = await mount(route({ platform: 'web' }));

    expect(wrapper.get('[data-testid="authorize-app-error"]').text())
      .toContain('not valid');
    expect(mocks.get).not.toHaveBeenCalled();
    expect(vi.mocked(navigateTo)).not.toHaveBeenCalled();
  });

  it.each(['session-required', 'reauth'] as const)(
    'signs in first when %s, with the iOS variant', async (cause) => {
      if (cause === 'reauth') {
        mocks.get.mockResolvedValue({
          platform: 'ios', purpose: 'sign_in', reauthRequired: true,
        });
      } else {
        mocks.get.mockRejectedValue(
          new NativeAuthorizationFailure('session-required'),
        );
      }
      await mount(route({ platform: 'ios' }));

      expect(vi.mocked(navigateTo)).toHaveBeenCalledWith(
        expect.stringMatching(/^\/login\?app=ios&next=%2Fauthorize%2Fapp/u),
      );
    },
  );

  it.each([
    ['off', 'has not turned on', false],
    ['rate-limited', 'Too many attempts', true],
    ['unavailable', 'Unable to continue', true],
  ] as const)('shows the %s state', async (kind, text, retry) => {
    mocks.get.mockRejectedValue(new NativeAuthorizationFailure(kind));
    const wrapper = await mount();

    expect(wrapper.get('[data-testid="authorize-app-error"]').text())
      .toContain(text);
    expect(wrapper.find('[data-testid="authorize-app-retry"]').exists())
      .toBe(retry);
  });
});

describe('/authorize/app on Android', () => {
  const ask = vi.fn();

  function hints(version: Promise<string>, system = 'Android'): void {
    ask.mockReset();
    ask.mockImplementation(async () => ({ platformVersion: await version }));
    Object.defineProperty(navigator, 'userAgentData', {
      configurable: true,
      value: { platform: system, getHighEntropyValues: ask },
    });
  }

  afterEach(() => {
    Reflect.deleteProperty(navigator, 'userAgentData');
  });

  for (const language of ['vi', 'en'] as const) {
    it(`refuses Android 11 and sends nothing in ${language}`, async () => {
      setSiteLocale(language);
      hints(Promise.resolve('11.0.0'));
      const wrapper = await mount(route({ lang: language }));

      expect(ask).toHaveBeenCalledWith(['platformVersion']);
      expect(wrapper.get('[data-testid="authorize-app-error"]').text())
        .toContain(language === 'vi'
          ? 'cần Android 12 trở lên'
          : 'needs Android 12 or later');
      expect(wrapper.find('[data-testid="authorize-app-form"]').exists())
        .toBe(false);
      expect(wrapper.findAll('button')).toHaveLength(0);
      expect(mocks.decide).not.toHaveBeenCalled();
      expect(vi.mocked(navigateTo)).not.toHaveBeenCalled();
    });
  }

  it('offers no button while the version is unknown', async () => {
    hints(new Promise(() => {}));
    const wrapper = await mount();

    expect(wrapper.findAll('button')).toHaveLength(0);
    expect(mocks.decide).not.toHaveBeenCalled();
  });

  it.each([
    ['version 12', () => hints(Promise.resolve('12.0.0'))],
    ['version 15', () => hints(Promise.resolve('15'))],
    ['an empty version', () => hints(Promise.resolve(''))],
    ['a rejected request', () => {
      const rejected = Promise.reject(new Error('denied'));
      rejected.catch(() => {});
      hints(rejected);
    }],
    ['no userAgentData', () => {}],
  ] as const)('proceeds with %s', async (_name, arrange) => {
    arrange();
    const wrapper = await mount();
    await wrapper.get('[data-testid="authorize-app-form"]').trigger('submit');
    await settle();

    expect(mocks.decide).toHaveBeenCalledTimes(1);
  });

  it('refuses Android 11 whatever platform the request names', async () => {
    hints(Promise.resolve('11.0.0'));
    const wrapper = await mount(route({ platform: 'ios' }));

    expect(wrapper.get('[data-testid="authorize-app-error"]').text())
      .toContain('needs Android 12 or later');
    expect(wrapper.findAll('button')).toHaveLength(0);
    expect(mocks.decide).not.toHaveBeenCalled();
    expect(vi.mocked(navigateTo)).not.toHaveBeenCalled();
  });

  it('proceeds on a non-Android browser without asking', async () => {
    hints(Promise.resolve('11.0.0'), 'Windows');
    const wrapper = await mount();

    expect(ask).not.toHaveBeenCalled();
    expect(wrapper.find('[data-testid="authorize-app-form"]').exists())
      .toBe(true);
  });
});

describe('an account without a name', () => {
  it('shows its email alone', async () => {
    userName = null;
    const wrapper = await mount();
    const rows = wrapper.findAll('[data-testid="authorize-app-account"] dd');
    expect(rows.map((row) => row.text())).toEqual(['demo@example.com']);
    expect(rows[0]!.classes()).toContain('font-medium');
  });

  it('has 44 px actions on a coarse pointer', async () => {
    const wrapper = await mount();
    for (const action of wrapper.findAll('form button')) {
      expect(action.classes()).toContain('pointer-coarse:min-h-11');
    }
  });
});
