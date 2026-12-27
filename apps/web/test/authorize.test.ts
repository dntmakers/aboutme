import { beforeEach, describe, expect, it, vi } from 'vitest';
import {
  mockNuxtImport,
  mountSuspended,
  registerEndpoint,
} from '@nuxt/test-utils/runtime';
import { setResponseStatus } from 'h3';
import AuthorizePage from '../app/pages/authorize.vue';
import LoginPage from '../app/pages/login.vue';
import { consentCopy } from '../app/i18n/consent';
import { OAuthConsentFailure } from '../app/composables/useOAuthConsent';
import { registerCapabilities } from './support/capabilities';
import { setSiteLocale } from './support/locale';
import { settle } from './support/settle';

beforeEach(() => setSiteLocale('en'));

mockNuxtImport('navigateTo', () => vi.fn());
registerCapabilities();
registerEndpoint('/api/v1/me', () => ({
  data: {
    user: {
      id: 'user-1',
      email: 'ada@example.com',
      name: 'Ada',
      avatarKey: null,
      hasPassword: true,
    },
    csrfToken: 'csrf-token',
    identities: [],
  },
}));

const review = vi.hoisted(() => ({ on: false, settled: true }));
vi.mock('../app/composables/useCapabilities', async (importOriginal) => {
  const original = await importOriginal<
    typeof import('../app/composables/useCapabilities')
  >();
  const { computed } = await import('vue');
  return {
    ...original,
    useCapabilities: () => ({
      ...original.useCapabilities(),
      changeReview: computed(() => review.on),
      resolved: computed(() => review.settled),
    }),
  };
});

const consentMocks = vi.hoisted(() => ({
  get: vi.fn(),
  decide: vi.fn(),
}));
vi.mock('../app/composables/useOAuthConsent', async (importOriginal) => ({
  OAuthConsentFailure: class OAuthConsentFailure extends Error {
    readonly kind: string;
    constructor(kind: string) {
      super(kind);
      this.kind = kind;
    }
  },
  canonicalScopeSet: (await importOriginal<
    typeof import('../app/composables/useOAuthConsent')
  >()).canonicalScopeSet,
  useOAuthConsent: () => consentMocks,
}));

const query = {
  client_id: '018f5b6a-9a3e-7c21-8b1e-000000000001',
  redirect_uri: 'https://agent.example/callback',
  response_type: 'code',
  scope: 'resumes:read resumes:write',
  state: 'opaque-state',
  code_challenge: 'AAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAA',
  code_challenge_method: 'S256',
};

function route(path = '/authorize') {
  const params = new URLSearchParams(query);
  return `${path}${path.includes('?') ? '&' : '?'}${params}`;
}

function routeWithRedirectURI(redirectURI: string, path = '/authorize') {
  const params = new URLSearchParams({ ...query, redirect_uri: redirectURI });
  return `${path}${path.includes('?') ? '&' : '?'}${params}`;
}

beforeEach(() => {
  review.on = false;
  review.settled = true;
  vi.mocked(navigateTo).mockClear();
  consentMocks.get.mockReset();
  consentMocks.decide.mockReset();
  consentMocks.get.mockResolvedValue({
    clientName: 'Resume agent', clientKind: 'dcr', clientHost: null,
    scopes: ['resumes:read'],
  });
  consentMocks.decide.mockResolvedValue({
    redirectTo: 'https://agent.example/callback?code=x',
  });
});

describe('/authorize identity', () => {
  it('shows one bordered card with hairline scope rows and pill actions',
    async () => {
      const wrapper = await mountSuspended(AuthorizePage, { route: route() });
      await settle();
      const card = wrapper.get('[data-testid="authorize-page"]');
      for (const name of [
        'max-w-[32rem]', 'rounded-[var(--radius-card)]', 'border',
        'border-border', 'bg-card',
      ]) {
        expect(card.classes(), name).toContain(name);
      }
      expect(card.classes().join(' ')).not.toMatch(/shadow/u);
      expect(card.get('h1').classes()).toEqual(
        ['text-xl', 'font-extrabold', 'tracking-[-0.02em]', 'sm:text-2xl'],
      );
      const scopes = wrapper.get('[data-testid="consent-scopes"]');
      for (const name of ['divide-y', 'divide-hairline', 'border-y',
        'border-hairline']) {
        expect(scopes.classes(), name).toContain(name);
      }
      const approve = wrapper.get('[data-decision="approve"]');
      const deny = wrapper.get('[data-decision="deny"]');
      expect(approve.attributes('data-variant')).toBeUndefined();
      expect(approve.classes()).toContain('bg-primary');
      expect(deny.attributes('data-variant')).toBe('outline');
      for (const button of [approve, deny]) {
        expect(button.classes()).toContain('rounded-full');
        expect(button.classes()).not.toContain('h-9');
      }
    });
});

describe('/authorize', () => {
  for (const language of ['vi', 'en'] as const) {
    it(`signs in without an oversized next in ${language}`, async () => {
      setSiteLocale(language);
      consentMocks.decide.mockRejectedValue(
        new OAuthConsentFailure('reauth-required'),
      );
      const wrapper = await mountSuspended(AuthorizePage, {
        route: `/authorize?${new URLSearchParams({
          ...query,
          redirect_uri: `https://agent.example/${'a'.repeat(450)}`,
          state: '&'.repeat(512),
        })}`,
      });
      await settle();
      expect(new TextEncoder().encode(useRoute().fullPath).byteLength)
        .toBeGreaterThan(2048);
      expect(consentMocks.get).toHaveBeenCalledWith({
        ...query,
        redirect_uri: `https://agent.example/${'a'.repeat(450)}`,
        state: '&'.repeat(512),
      });
      await wrapper.get('[data-testid="consent-form"]').trigger('submit');
      await settle();
      expect(wrapper.get('[data-testid="consent-error"]').text()).toBe(
        language === 'vi'
          ? 'Hãy đăng nhập lại, sau đó bắt đầu lại yêu cầu cấp quyền '
          + 'từ trợ lý của bạn.'
          : 'Sign in again, then start authorization again from your '
            + 'assistant.',
      );
      expect(wrapper.find('[data-testid="consent-form"]').exists())
        .toBe(false);
      expect(vi.mocked(navigateTo)).not.toHaveBeenCalled();
      const action = wrapper.get('[data-testid="consent-sign-in-again"]');
      expect(action.text()).toBe(language === 'vi'
        ? 'Đăng nhập lại'
        : 'Sign in again');
      await action.trigger('click');
      await settle();
      expect(vi.mocked(navigateTo)).toHaveBeenCalledTimes(1);
      expect(vi.mocked(navigateTo)).toHaveBeenCalledWith('/login');
      expect(consentMocks.decide).toHaveBeenCalledTimes(1);
    });

    it(`isolates the CIMD host and name in ${language}`, async () => {
      setSiteLocale(language);
      const host = `${'long'.repeat(12)}.example`;
      const name = '<img src=x>\u202EClaude';
      consentMocks.get.mockResolvedValue({
        clientKind: 'cimd',
        clientHost: host,
        clientName: name,
        scopes: ['resumes:read'],
      });
      const wrapper = await mountSuspended(AuthorizePage, {
        route: routeWithRedirectURI('http://localhost:20095/callback'),
      });
      await settle();
      expect(wrapper.get('[data-page-title]').text()).toBe(
        language === 'vi'
          ? `${host} muốn đọc CV của bạn.`
          : `${host} wants to read your resumes.`,
      );
      expect(
        wrapper.get('[data-testid="consent-client-host"]').attributes('dir'),
      ).toBe('ltr');
      expect(wrapper.get('[data-testid="consent-client-name"]').text()).toBe(
        name,
      );
      expect(wrapper.get('p').text()).toBe(language === 'vi'
        ? `Trợ lý AI tự gọi là “${name}”.`
        : `The AI assistant calls itself “${name}”.`);
      expect(wrapper.find('img').exists()).toBe(false);
      expect(
        wrapper.get('[data-testid="consent-loopback-warning"]').text(),
      ).toBe(
        language === 'vi'
          ? 'Chỉ cho phép nếu bạn vừa bắt đầu đăng nhập '
          + 'từ một trợ lý trên thiết bị này.'
          : 'Allow only if you just started this sign-in '
            + 'from an assistant on this device.',
      );
    });
  }
  it('composes the consent page and shared banner', async () => {
    const wrapper = await mountSuspended(AuthorizePage, {
      route: '/authorize?client_id=only-one-field',
    });
    await settle();

    const main = wrapper.get('[data-testid="authorize-page"]');
    expect(main.find('[data-slot="card"]').exists()).toBe(false);
    expect(main.get('[data-page-title]').text())
      .toBe('Authorize an AI assistant');
    expect(
      wrapper.get('[data-testid="consent-error"]').attributes('role'),
    ).toBe(
      'alert',
    );
  });

  it('renders hostile client names as text and displays scopes', async () => {
    consentMocks.get.mockResolvedValue({
      clientName: '<img src=x onerror=alert(1)>',
      clientKind: 'dcr', clientHost: null,
      scopes: ['resumes:read', 'resumes:write'],
    });
    const wrapper = await mountSuspended(AuthorizePage, { route: route() });
    await settle();
    expect(wrapper.get('[data-testid="consent-client-name"]').text()).toBe(
      '<img src=x onerror=alert(1)>',
    );
    expect(wrapper.get('[data-page-title]').text()).toContain(
      'Allow <img src=x onerror=alert(1)> to edit your resumes?',
    );
    expect(descendantNames(wrapper.element)).not.toContain('img');
    expect(wrapper.get('[data-testid="consent-scopes"]').element.tagName)
      .toBe('DL');
    expect(wrapper.get('[data-testid="consent-scopes"]').text()).toContain(
      'Read resumes',
    );
    expect(wrapper.get('[data-testid="consent-scopes"]').text()).toContain(
      'Write resumes',
    );
  });

  it(
    'renders Vietnamese consent copy and keeps scope identifiers private',
    async () => {
      setSiteLocale('vi');
      consentMocks.get.mockResolvedValue({
        clientName: 'Resume agent', clientKind: 'dcr', clientHost: null,
        scopes: ['resumes:read', 'resumes:write'],
      });
      const wrapper = await mountSuspended(AuthorizePage, { route: route() });
      await settle();

      expect(wrapper.get('[data-page-title]').text()).toContain(
        'Cho phép Resume agent chỉnh sửa CV của bạn?',
      );
      expect(wrapper.get('[data-testid="consent-scopes"]').text()).toContain(
        'Đọc CV',
      );
      expect(wrapper.get('[data-testid="consent-scopes"]').text()).toContain(
        'Chỉnh sửa CV',
      );
      expect(wrapper.text()).not.toContain('resumes:read');
    },
  );

  it.each([
    ['en', 'cimd', 'agent.example wants to read your resumes and projects.'],
    ['vi', 'cimd', 'agent.example muốn đọc CV và dự án của bạn.'],
    ['en', 'dcr', 'Allow Resume agent to read your resumes and projects?'],
    ['vi', 'dcr', 'Cho phép Resume agent đọc CV và dự án của bạn?'],
  ] as const)(
    'names resumes and projects for a project scope in %s (%s)',
    async (language, clientKind, headline) => {
      setSiteLocale(language);
      consentMocks.get.mockResolvedValue({
        clientName: 'Resume agent', clientKind,
        clientHost: clientKind === 'cimd' ? 'agent.example' : null,
        scopes: ['resumes:read', 'projects:read'],
      });
      const wrapper = await mountSuspended(AuthorizePage, { route: route() });
      await settle();
      expect(wrapper.get('[data-page-title]').text()).toBe(headline);
      expect(wrapper.find('[data-testid="consent-projects-public"]').exists())
        .toBe(false);
    },
  );

  it.each([
    [
      'en', ['resumes:read', 'resumes:write'],
      'Allow Resume agent to edit your resumes?',
      'The AI assistant Resume agent is asking to edit your resumes.',
    ],
    [
      'vi', ['resumes:read', 'resumes:write'],
      'Cho phép Resume agent chỉnh sửa CV của bạn?',
      'Trợ lý AI Resume agent đang yêu cầu quyền chỉnh sửa CV của bạn.',
    ],
    [
      'en', ['resumes:read', 'projects:write'],
      'Allow Resume agent to read your resumes and edit your projects?',
      'The AI assistant Resume agent is asking to read your resumes and edit '
      + 'your projects.',
    ],
    [
      'vi', ['resumes:read', 'projects:write'],
      'Cho phép Resume agent đọc CV và chỉnh sửa dự án của bạn?',
      'Trợ lý AI Resume agent đang yêu cầu quyền đọc CV và chỉnh sửa dự án của '
      + 'bạn.',
    ],
    [
      'en', ['tracks:read'],
      'Allow Resume agent to read your tracks?',
      'The AI assistant Resume agent is asking to read your tracks.',
    ],
    [
      'vi', ['resumes:read', 'tracks:read'],
      'Cho phép Resume agent đọc CV và nhật ký của bạn?',
      'Trợ lý AI Resume agent đang yêu cầu quyền đọc CV và nhật ký của bạn.',
    ],
    [
      'en', ['resumes:write', 'projects:write', 'tracks:write'],
      'Allow Resume agent to edit your resumes, projects, and tracks?',
      'The AI assistant Resume agent is asking to edit your resumes, projects, '
      + 'and tracks.',
    ],
    [
      'vi', ['resumes:write', 'projects:write', 'tracks:write'],
      'Cho phép Resume agent chỉnh sửa CV, dự án và nhật ký của bạn?',
      'Trợ lý AI Resume agent đang yêu cầu quyền chỉnh sửa CV, dự án và nhật '
      + 'ký của bạn.',
    ],
    [
      'en', ['resumes:write', 'projects:read', 'tracks:read'],
      'Allow Resume agent to read your projects and tracks, and edit your '
      + 'resumes?',
      'The AI assistant Resume agent is asking to read your projects and '
      + 'tracks, and edit your resumes.',
    ],
    [
      'vi', ['resumes:write', 'projects:read', 'tracks:read'],
      'Cho phép Resume agent đọc dự án và nhật ký, chỉnh sửa CV của bạn?',
      'Trợ lý AI Resume agent đang yêu cầu quyền đọc dự án và nhật ký, chỉnh '
      + 'sửa CV của bạn.',
    ],
  ] as const)(
    'shows the DCR headline and request line in %s for %j',
    async (language, scopes, headline, requestLine) => {
      setSiteLocale(language);
      consentMocks.get.mockResolvedValue({
        clientName: 'Resume agent', clientKind: 'dcr', clientHost: null,
        scopes: [...scopes],
      });
      const wrapper = await mountSuspended(AuthorizePage, { route: route() });
      await settle();
      expect(wrapper.get('[data-page-title]').text()).toBe(headline);
      const line = wrapper.get('[data-testid="consent-client-name"]')
        .element.parentElement?.textContent?.replace(/\s+/g, ' ').trim();
      expect(line).toBe(requestLine);
    },
  );

  it.each([
    [
      'en',
      ['Read resumes', 'Write resumes', 'Read projects', 'Write projects'],
      'View the projects in your library.',
      'Create, edit, and delete projects in your library.',
      'A change to a project shown on a published resume is public at once.',
    ],
    [
      'vi',
      ['Đọc CV', 'Chỉnh sửa CV', 'Đọc dự án', 'Chỉnh sửa dự án'],
      'Xem các dự án trong thư viện của bạn.',
      'Tạo, sửa và xóa dự án trong thư viện của bạn.',
      'Thay đổi trên một dự án đang hiện trên CV đã xuất bản '
      + 'sẽ công khai ngay.',
    ],
  ] as const)(
    'lists the project permissions and the public line in %s',
    async (language, names, readDescription, writeDescription, publicLine) => {
      setSiteLocale(language);
      consentMocks.get.mockResolvedValue({
        clientName: 'Resume agent', clientKind: 'dcr', clientHost: null,
        scopes: [
          'resumes:read', 'resumes:write', 'projects:read', 'projects:write',
        ],
      });
      const wrapper = await mountSuspended(AuthorizePage, { route: route() });
      await settle();
      const scopes = wrapper.get('[data-testid="consent-scopes"]');
      expect(scopes.findAll('dt').map((term) => term.text())).toEqual(names);
      expect([...scopes.element.children].map((pair) =>
        [...pair.children].map((part) => part.localName).join(' ')))
        .toEqual(names.map(() => 'dt dd'));
      expect(scopes.text()).toContain(readDescription);
      expect(scopes.text()).toContain(writeDescription);
      expect(wrapper.get('[data-testid="consent-projects-public"]').text())
        .toBe(publicLine);
      expect(wrapper.text()).not.toContain('projects:write');
    },
  );

  it('sorts a requested scope set and refuses a repeated scope', async () => {
    const sorted = await mountSuspended(AuthorizePage, {
      route: `/authorize?${new URLSearchParams({
        ...query, scope: 'projects:write resumes:read projects:read',
      })}`,
    });
    await settle();
    expect(sorted.find('[data-testid="consent-form"]').exists()).toBe(true);
    expect(consentMocks.get).toHaveBeenLastCalledWith({
      ...query, scope: 'resumes:read projects:read projects:write',
    });

    consentMocks.get.mockClear();
    const repeated = await mountSuspended(AuthorizePage, {
      route: `/authorize?${new URLSearchParams({
        ...query, scope: 'projects:read projects:read',
      })}`,
    });
    await settle();
    expect(repeated.get('[data-testid="consent-error"]').text())
      .toContain('invalid');
    expect(consentMocks.get).not.toHaveBeenCalled();
  });

  it(
    'changes loaded consent copy without repeating the read or changing '
    + 'its request',
    async () => {
      setSiteLocale('vi');
      const wrapper = await mountSuspended(AuthorizePage, { route: route() });
      await settle();
      expect(consentMocks.get).toHaveBeenCalledTimes(1);

      useLocale().setLocale('en');
      await settle();

      expect(wrapper.get('[data-page-title]').text()).toContain(
        'Allow Resume agent to read your resumes?',
      );
      expect(consentMocks.get).toHaveBeenCalledTimes(1);
      expect(consentMocks.get).toHaveBeenLastCalledWith(query);
      expect(consentMocks.decide).not.toHaveBeenCalled();
    },
  );

  it.each(['approve', 'deny'] as const)(
    'posts exact %s decision body',
    async (decision) => {
      let body: unknown;
      consentMocks.decide.mockImplementation(
        async (request: unknown, selected: string) => {
          body = { ...(request as object), decision: selected };
          return { redirectTo: 'https://agent.example/callback?code=x' };
        },
      );
      const wrapper = await mountSuspended(AuthorizePage, { route: route() });
      await settle();
      if (decision === 'approve') {
        await wrapper.get('[data-testid="consent-form"]').trigger('submit');
      } else {
        await wrapper.get('[data-decision="deny"]').trigger('click');
      }
      await settle();
      expect(body).toEqual({ ...query, decision });
    },
  );

  it(
    'navigates to returned redirectTo verbatim as an external page',
    async () => {
      const redirectTo = 'https://agent.example/callback?code=a%2Fb&state=x';
      consentMocks.decide.mockResolvedValue({ redirectTo });
      const wrapper = await mountSuspended(AuthorizePage, { route: route() });
      await settle();
      await wrapper.get('[data-testid="consent-form"]').trigger('submit');
      await settle();
      expect(vi.mocked(navigateTo)).toHaveBeenCalledWith(redirectTo, {
        external: true,
      });
    },
  );

  it('does not call the API for an incomplete local query', async () => {
    const calls = consentMocks.get;
    const wrapper = await mountSuspended(AuthorizePage, {
      route: '/authorize?client_id=only-one-field',
    });
    await settle();
    expect(wrapper.get('[data-testid="consent-error"]').text()).toContain(
      'invalid',
    );
    expect(calls).not.toHaveBeenCalled();
  });

  it.each([
    [400, 'request_invalid', 'invalid'],
    [503, 'server_error', 'unable'],
  ])(
    'renders closed %s error copy without server details',
    async (status, code, word) => {
      consentMocks.get.mockRejectedValue(
        new OAuthConsentFailure(code === 'request_invalid'
          ? 'invalid-request'
          : 'unavailable'),
      );
      const wrapper = await mountSuspended(AuthorizePage, { route: route() });
      await settle();
      const error = wrapper.get('[data-testid="consent-error"]');
      expect(error.text().toLowerCase()).toContain(word);
      expect(error.text()).not.toContain('do not show this');
    },
  );

  it(
    'redirects session-required failures to login with the exact full path',
    async () => {
      consentMocks.get.mockRejectedValue(
        new OAuthConsentFailure('session-required'),
      );
      await mountSuspended(AuthorizePage, {
        route: route('/authorize?x=1'),
      });
      await settle();
      const currentPath = useRoute().fullPath;
      expect(vi.mocked(navigateTo)).toHaveBeenCalledWith(
        `/login?next=${encodeURIComponent(currentPath)}`,
      );
    },
  );

  for (const language of ['vi', 'en'] as const) {
    it.each(['load', 'approve'] as const)(
      `offers sign-in after stale authentication on %s in ${language}`,
      async (operation) => {
        setSiteLocale(language);
        const failure = new OAuthConsentFailure('reauth-required');
        if (operation === 'load') consentMocks.get.mockRejectedValue(failure);
        else consentMocks.decide.mockRejectedValue(failure);
        const wrapper = await mountSuspended(AuthorizePage, {
          route: route('/authorize?x=1'),
        });
        await settle();
        if (operation === 'approve') {
          await wrapper.get('[data-testid="consent-form"]').trigger('submit');
          await settle();
        }

        const banner = wrapper.get('[data-testid="consent-error"]');
        expect(banner.attributes('role')).toBe('alert');
        expect(banner.text()).toBe(language === 'vi'
          ? 'Để cấp quyền truy cập, bạn cần đăng nhập lại. '
          + 'Sau đó, bạn sẽ quay lại yêu cầu này.'
          : 'Sign in again to allow access. '
            + 'You will return to this request afterward.');
        expect(wrapper.find('[data-testid="consent-form"]').exists())
          .toBe(false);
        expect(wrapper.findAll('button')).toHaveLength(1);
        expect(vi.mocked(navigateTo)).not.toHaveBeenCalled();
        const action = wrapper.get('[data-testid="consent-sign-in-again"]');
        expect(action.text()).toBe(language === 'vi'
          ? 'Đăng nhập lại'
          : 'Sign in again');
        const currentPath = useRoute().fullPath;
        await action.trigger('click');
        expect(vi.mocked(navigateTo)).toHaveBeenCalledWith(
          `/login?next=${encodeURIComponent(currentPath)}`,
        );
        expect(consentMocks.decide).toHaveBeenCalledTimes(
          operation === 'approve' ? 1 : 0,
        );
      },
    );

    it(`separates invalid requests from outages in ${language}`, async () => {
      setSiteLocale(language);
      consentMocks.get.mockRejectedValue(
        new OAuthConsentFailure('invalid-request'),
      );
      const invalid = await mountSuspended(AuthorizePage, { route: route() });
      await settle();
      expect(invalid.get('[data-testid="consent-error"]').text()).toBe(
        language === 'vi'
          ? 'Yêu cầu cấp quyền này đã hết hạn hoặc không hợp lệ. '
          + 'Hãy bắt đầu lại từ trợ lý của bạn.'
          : 'This authorization request has expired or is invalid. '
            + 'Start again from your assistant.',
      );
      expect(invalid.find('[data-testid="consent-sign-in-again"]').exists())
        .toBe(false);
      invalid.unmount();

      consentMocks.get.mockRejectedValue(
        new OAuthConsentFailure('unavailable'),
      );
      const unavailable = await mountSuspended(AuthorizePage, {
        route: route(),
      });
      await settle();
      expect(unavailable.get('[data-testid="consent-error"]').text()).toBe(
        language === 'vi'
          ? 'Không thể tải yêu cầu cấp quyền. Hãy thử lại.'
          : 'Unable to load authorization. Please try again.',
      );
      expect(unavailable.find('[data-testid="consent-sign-in-again"]').exists())
        .toBe(false);
      const retry = unavailable.get('[data-testid="consent-retry"]');
      expect(retry.text()).toBe(language === 'vi' ? 'Thử lại' : 'Try again');
      consentMocks.get.mockResolvedValue({
        clientName: 'Resume agent', clientKind: 'dcr', clientHost: null,
        scopes: ['resumes:read'],
      });
      await retry.trigger('click');
      await settle();
      expect(unavailable.find('[data-testid="consent-form"]').exists())
        .toBe(true);
      expect(unavailable.find('[data-testid="consent-retry"]').exists())
        .toBe(false);
    });

    it(`says how to undo or switch the account in ${language}`, async () => {
      setSiteLocale(language);
      const signOut = vi.fn();
      registerEndpoint('/api/v1/auth/logout', {
        method: 'POST',
        handler: (event) => {
          signOut();
          setResponseStatus(event, 204);
          return null;
        },
      });
      const wrapper = await mountSuspended(AuthorizePage, { route: route() });
      await settle();
      const copy = consentCopy[language];
      expect(wrapper.get('[data-testid="consent-revoke-note"]').text())
        .toBe(copy.revokeNote);
      expect(wrapper.get('[data-testid="consent-account"] bdi').classes())
        .toEqual(expect.arrayContaining(['font-medium', 'text-foreground']));
      for (const action of wrapper.findAll('form button')) {
        expect(action.classes()).toContain('pointer-coarse:min-h-11');
      }
      const other = wrapper.get('[data-testid="consent-other-account"]');
      expect(other.text()).toBe(copy.otherAccount);
      const currentPath = useRoute().fullPath;
      await other.trigger('click');
      await settle();
      expect(signOut).toHaveBeenCalledOnce();
      expect(consentMocks.decide).not.toHaveBeenCalled();
      expect(vi.mocked(navigateTo)).toHaveBeenCalledWith(
        `/login?next=${encodeURIComponent(currentPath)}`, { external: true },
      );
    });

    it(`keeps the request when sign-out fails in ${language}`, async () => {
      setSiteLocale(language);
      registerEndpoint('/api/v1/auth/logout', {
        method: 'POST',
        handler: (event) => {
          setResponseStatus(event, 503);
          return { error: { code: 'unavailable', message: 'x' } };
        },
      });
      const wrapper = await mountSuspended(AuthorizePage, { route: route() });
      await settle();
      await wrapper.get('[data-testid="consent-other-account"]')
        .trigger('click');
      await settle();
      expect(wrapper.get('[data-testid="consent-sign-out-error"]').text())
        .toBe(consentCopy[language].signOutFailed);
      expect(vi.mocked(navigateTo)).not.toHaveBeenCalled();
      expect(wrapper.get('[data-decision="approve"]').attributes('disabled'))
        .toBeUndefined();
    });
  }

  it.each([
    ['approve', 'approve'],
    ['approve', 'deny'],
  ] as const)(
    'guards rapid %s/%s submissions with one request',
    async (first, second) => {
      let calls = 0;
      let release: () => void = () => {};
      consentMocks.decide.mockImplementation(() => new Promise((resolve) => {
        calls += 1;
        release = () => resolve({ redirectTo: 'https://agent.example' });
      }));
      const wrapper = await mountSuspended(AuthorizePage, { route: route() });
      await settle();
      const firstSubmit = first === 'approve'
        ? wrapper.get('[data-testid="consent-form"]').trigger('submit')
        : wrapper.get('[data-decision="deny"]').trigger('click');
      const secondSubmit = second === 'approve'
        ? wrapper.get('[data-testid="consent-form"]').trigger('submit')
        : wrapper.get('[data-decision="deny"]').trigger('click');
      await Promise.all([firstSubmit, secondSubmit]);
      await settle();
      expect(calls).toBe(1);
      release();
      await settle();
    });

  it(
    'redirects to login when the session expires during a decision',
    async () => {
      consentMocks.decide.mockRejectedValue(
        new OAuthConsentFailure('session-required'),
      );
      const path = route('/authorize?x=1');
      const wrapper = await mountSuspended(AuthorizePage, { route: path });
      await settle();
      await wrapper.get('[data-testid="consent-form"]').trigger('submit');
      await settle();
      const target = vi.mocked(navigateTo).mock.calls[0]?.[0] as string;
      const currentPath = useRoute().fullPath;
      expect(target).toBe(`/login?next=${encodeURIComponent(currentPath)}`);
    });
});

describe('consent return-to line', () => {
  it.each([
    [
      'en',
      'https://agent.example/callback',
      'After you allow, you return to agent.example.',
    ],
    [
      'en',
      'https://agent.example:8443/callback',
      'After you allow, you return to agent.example:8443.',
    ],
    [
      'vi',
      'https://agent.example/callback',
      'Sau khi cho phép, bạn sẽ quay lại agent.example.',
    ],
    [
      'vi',
      'https://agent.example:8443/callback',
      'Sau khi cho phép, bạn sẽ quay lại agent.example:8443.',
    ],
  ] as const)(
    'shows the %s https host line for %s',
    async (locale, redirectURI, expected) => {
      setSiteLocale(locale);
      const wrapper = await mountSuspended(AuthorizePage, {
        route: routeWithRedirectURI(redirectURI),
      });
      await settle();
      expect(wrapper.get('[data-testid="consent-return-to"]').text()).toBe(
        expected,
      );
    },
  );

  it.each([
    ['en', 'http://127.0.0.1:51234/callback'],
    ['en', 'http://localhost:51234/callback'],
    ['en', 'http://[::1]:51234/callback'],
    ['vi', 'http://127.0.0.1:51234/callback'],
    ['vi', 'http://localhost:51234/callback'],
    ['vi', 'http://[::1]:51234/callback'],
  ] as const)('shows the %s loopback line for %s', async (
    locale, redirectURI,
  ) => {
    setSiteLocale(locale);
    const wrapper = await mountSuspended(AuthorizePage, {
      route: routeWithRedirectURI(redirectURI),
    });
    await settle();
    const host = new URL(redirectURI).hostname;
    expect(wrapper.get('[data-testid="consent-return-to"]').text()).toBe(
      locale === 'en'
        ? 'After you allow, you return to the assistant running on this '
        + 'device.'
        : 'Sau khi cho phép, bạn quay lại trợ lý đang chạy trên thiết bị này.',
    );
    expect(wrapper.get('[data-testid="consent-return-address"]').text())
      .toBe(locale === 'en'
        ? `Address on this device: ${host}`
        : `Địa chỉ trên thiết bị này: ${host}`);
  });

  it('shows no line for an unparseable redirect_uri', async () => {
    const wrapper = await mountSuspended(AuthorizePage, {
      route: routeWithRedirectURI('not-a-url'),
    });
    await settle();
    expect(wrapper.find('[data-testid="consent-return-to"]').exists()).toBe(
      false,
    );
  });

  it(
    'shows no line for a redirect scheme that is neither https nor '
    + 'loopback http',
    async () => {
      const wrapper = await mountSuspended(AuthorizePage, {
        route: routeWithRedirectURI('myapp://callback'),
      });
      await settle();
      expect(
        wrapper.find('[data-testid="consent-return-to"]').exists(),
      ).toBe(false);
    },
  );

  it(
    'renders only the host as text, even when the path holds markup',
    async () => {
      const wrapper = await mountSuspended(AuthorizePage, {
        route: routeWithRedirectURI(
          'https://good.example/<script>evil</script>',
        ),
      });
      await settle();
      const line = wrapper.get('[data-testid="consent-return-to"]');
      expect(line.text()).toBe(
        'After you allow, you return to good.example.',
      );
      expect(descendantNames(wrapper.element)).not.toContain('script');
    },
  );
});

describe('grant limit banner', () => {
  it.each(['en', 'vi'] as const)(
    'shows the %s banner text with a settings link',
    async (locale) => {
      setSiteLocale(locale);
      consentMocks.decide.mockRejectedValue(
        new OAuthConsentFailure('agent-limit'),
      );
      const wrapper = await mountSuspended(AuthorizePage, { route: route() });
      await settle();
      await wrapper.get('[data-testid="consent-form"]').trigger('submit');
      await settle();

      const banner = wrapper.get('[data-testid="consent-error"]');
      const link = banner.get('[data-testid="consent-settings-link"]');
      expect(link.attributes('href')).toBe('/app/settings/sessions');
      const expectedText = locale === 'en'
        ? 'You already have 10 connected AI assistants. Revoke one in '
        + 'Settings, then try again.'
        : 'Bạn đã có 10 trợ lý AI được kết nối. Thu hồi một trợ lý trong '
          + 'Cài đặt rồi thử lại.';
      expect(banner.text().replace(/\s+/g, ' ').trim()).toBe(expectedText);
      expect(link.text()).toBe(locale === 'en' ? 'Settings' : 'Cài đặt');
    },
  );
});

function descendantNames(root: Element): string[] {
  const names: string[] = [];
  const pending = [...root.children];
  while (pending.length > 0) {
    const element = pending.pop()!;
    names.push(element.localName);
    pending.push(...element.children);
  }
  return names;
}

describe('login next preservation', () => {
  it.each([false, true])(
    'resumes stale-auth consent after login, with expired client %s',
    async (expired) => {
      consentMocks.decide.mockRejectedValue(
        new OAuthConsentFailure('reauth-required'),
      );
      const consent = await mountSuspended(AuthorizePage, { route: route() });
      await settle();
      const originalPath = useRoute().fullPath;
      await consent.get('[data-testid="consent-form"]').trigger('submit');
      await settle();
      await consent.get('[data-testid="consent-sign-in-again"]')
        .trigger('click');
      const loginTarget = vi.mocked(navigateTo).mock.calls[0]?.[0] as string;
      consent.unmount();

      registerEndpoint('/api/v1/auth/password/login', {
        method: 'POST',
        handler: (event) => {
          setResponseStatus(event, 204);
          return null;
        },
      });
      const login = await mountSuspended(LoginPage, { route: loginTarget });
      await login.get('[autocomplete="email"]').setValue('ada@example.com');
      await login.get('[autocomplete="current-password"]')
        .setValue('correct horse battery staple');
      await login.get('[data-testid="login-form"]').trigger('submit');
      await settle();
      expect(vi.mocked(navigateTo)).toHaveBeenLastCalledWith(originalPath);
      login.unmount();

      if (expired) {
        consentMocks.get.mockRejectedValue(
          new OAuthConsentFailure('invalid-request'),
        );
      } else {
        consentMocks.decide.mockResolvedValue({
          redirectTo: 'https://agent.example/callback?code=fresh',
        });
      }
      const resumed = await mountSuspended(AuthorizePage, {
        route: originalPath,
      });
      await settle();
      expect(consentMocks.get).toHaveBeenLastCalledWith(query);
      expect(consentMocks.decide).toHaveBeenCalledTimes(1);
      if (expired) {
        expect(resumed.get('[data-testid="consent-error"]').text()).toContain(
          'Start again from your assistant.',
        );
        expect(resumed.find('[data-testid="consent-form"]').exists())
          .toBe(false);
      } else {
        await resumed.get('[data-testid="consent-form"]').trigger('submit');
        await settle();
        expect(consentMocks.decide).toHaveBeenLastCalledWith(
          query, 'approve', 'csrf-token',
        );
        expect(vi.mocked(navigateTo)).toHaveBeenLastCalledWith(
          'https://agent.example/callback?code=fresh', { external: true },
        );
      }
    },
  );

  it('keeps provider links bare when next is absent or invalid', async () => {
    const invalid = [
      '//evil',
      'https://evil',
      'javascript:alert(1)',
      `/ok?value=${'é'.repeat(1025)}`,
      'not-relative',
      '/\\evil',
    ];
    for (const next of [undefined, ...invalid]) {
      const path = next === undefined
        ? '/login'
        : `/login?next=${encodeURIComponent(next)}`;
      const wrapper = await mountSuspended(LoginPage, { route: path });
      await settle();
      expect(wrapper.get('[href="/api/v1/auth/google/start"]').exists())
        .toBe(true);
      expect(wrapper.get('[href="/api/v1/auth/github/start"]').exists())
        .toBe(true);
      expect(wrapper.get('[href="/api/v1/auth/linkedin/start"]').exists())
        .toBe(true);
    }
    const arrayWrapper = await mountSuspended(LoginPage, {
      route: '/login?next=%2Fone&next=%2Ftwo',
    });
    await settle();
    expect(arrayWrapper.get('[href="/api/v1/auth/google/start"]').exists())
      .toBe(true);
  });

  it.each([
    ['2048 bytes', `/${'a'.repeat(2047)}`, true],
    ['2049 bytes', `/${'a'.repeat(2048)}`, false],
    ['carriage return', '/authorize\rnext', false],
    ['line feed', '/authorize\nnext', false],
    ['malformed percent escape', '/authorize/%ZZ', false],
  ] as const)(
    'enforces the exact next boundary: %s',
    async (_name, next, valid) => {
      const wrapper = await mountSuspended(LoginPage, {
        route: `/login?next=${encodeURIComponent(next)}`,
      });
      await settle();
      const hrefs = wrapper
        .findAll('[href]')
        .map((link) => link.attributes('href'));
      for (const provider of ['google', 'github', 'linkedin']) {
        const prefix = `/api/v1/auth/${provider}/start`;
        if (valid) {
          expect(hrefs).toContain(`${prefix}?next=${encodeURIComponent(next)}`);
        } else {
          expect(hrefs).toContain(prefix);
        }
      }
    },
  );

  it(
    'preserves a valid query next on password and provider paths',
    async () => {
      const next = '/authorize?x=1&y=two';
      const wrapper = await mountSuspended(LoginPage, {
        route: `/login?next=${encodeURIComponent(next)}`,
      });
      await settle();
      const hrefs = wrapper
        .findAll('[href]')
        .map((link) => link.attributes('href'));
      for (const provider of ['google', 'github', 'linkedin']) {
        expect(hrefs).toContain(
          `/api/v1/auth/${provider}/start?next=${encodeURIComponent(next)}`,
        );
      }
    });

  it('keeps only the checked /app/new query on every onward link', async () => {
    const next = '/app/new?sample=ats-plain&lng=vi&evil=%2F%2Fx';
    const kept = '/app/new?sample=ats-plain&lng=vi';
    const wrapper = await mountSuspended(LoginPage, {
      route: `/login?next=${encodeURIComponent(next)}`,
    });
    await settle();
    const hrefs = wrapper
      .findAll('[href]')
      .map((link) => link.attributes('href'));
    expect(hrefs).toContain(
      `/api/v1/auth/google/start?next=${encodeURIComponent(kept)}`,
    );
    expect(hrefs).toContain(`/register?next=${encodeURIComponent(kept)}`);
    expect(hrefs.some((href) => href?.includes('evil'))).toBe(false);
  });

  it.each(['/%2F%2Fevil.example', '/%5Cevil.example', '/\tx'])(
    'drops an encoded or control-character next %s',
    async (next) => {
      const wrapper = await mountSuspended(LoginPage, {
        route: `/login?next=${encodeURIComponent(next)}`,
      });
      await settle();
      expect(wrapper.get('[href="/api/v1/auth/google/start"]').exists())
        .toBe(true);
      expect(wrapper.get('[href="/register"]').exists()).toBe(true);
    },
  );

  it('returns a successful password login to valid next verbatim', async () => {
    registerEndpoint('/api/v1/auth/password/login', {
      method: 'POST',
      handler: (event) => {
        setResponseStatus(event, 204);
        return null;
      },
    });
    const next = '/authorize?x=1';
    const wrapper = await mountSuspended(LoginPage, {
      route: `/login?next=${encodeURIComponent(next)}`,
    });
    await wrapper.get('[autocomplete="email"]').setValue(
      'ada@example.com',
    );
    await wrapper.get('[autocomplete="current-password"]')
      .setValue('correct horse battery staple');
    await wrapper.get('[data-testid="login-form"]').trigger('submit');
    await settle();
    expect(vi.mocked(navigateTo)).toHaveBeenCalledWith(next);
  });

  it('round-trips an unauthenticated authorize request through password login',
    async () => {
      consentMocks.get.mockRejectedValue(
        new OAuthConsentFailure('session-required'),
      );
      const authorizePath = route('/authorize?x=1');
      await mountSuspended(AuthorizePage, { route: authorizePath });
      await settle();
      const loginTarget = vi.mocked(navigateTo).mock.calls[0]?.[0] as string;
      expect(loginTarget).toMatch(/^\/login\?next=/);

      registerEndpoint('/api/v1/auth/password/login', {
        method: 'POST',
        handler: (event) => {
          setResponseStatus(event, 204);
          return null;
        },
      });
      const login = await mountSuspended(LoginPage, { route: loginTarget });
      await login.get('[autocomplete="email"]').setValue(
        'ada@example.com',
      );
      await login.get('[autocomplete="current-password"]')
        .setValue('correct horse battery staple');
      await login.get('[data-testid="login-form"]').trigger('submit');
      await settle();
      const expectedPath = new URL(
        loginTarget,
        'http://localhost',
      ).searchParams.get('next');
      expect(vi.mocked(navigateTo)).toHaveBeenLastCalledWith(expectedPath);
    });
});

describe('/authorize review notices', () => {
  const scopes = async (requested: readonly string[]) => {
    consentMocks.get.mockResolvedValue({
      clientName: 'Resume agent', clientKind: 'dcr', clientHost: null,
      scopes: requested,
    });
    const wrapper = await mountSuspended(AuthorizePage, { route: route() });
    await settle();
    return wrapper;
  };

  it('keeps the earlier text while the flag is off', async () => {
    const wrapper = await scopes(['resumes:write', 'projects:write']);
    expect(wrapper.find('[data-testid="consent-review"]').exists())
      .toBe(false);
    expect(wrapper.get('[data-testid="consent-projects-public"]').text())
      .toBe(consentCopy.en.projectsPublicAtOnce);
  });

  it('says what waits for review while the flag is on', async () => {
    review.on = true;
    const wrapper = await scopes(['resumes:write', 'projects:write']);
    expect(wrapper.get('[data-testid="consent-review"]').text())
      .toBe(consentCopy.en.reviewNote);
    expect(wrapper.get('[data-testid="consent-projects-public"]').text())
      .toBe(consentCopy.en.projectsReview);
  });

  it.each([
    [consentCopy.vi, /không xóa được CV đó/u, /kể cả khi trợ lý xóa CV/u],
    [consentCopy.en, /cannot delete that resume/u, /deletions included/u],
  ])('says which resumes the assistant can delete', (copy, kept, open) => {
    const [published, others] = copy.reviewNote.split('. ');
    expect(published).toMatch(kept);
    expect(others).toMatch(open);
  });

  it('adds no review note without resume writes', async () => {
    review.on = true;
    const wrapper = await scopes(['resumes:read']);
    expect(wrapper.find('[data-testid="consent-review"]').exists())
      .toBe(false);
  });

  it('holds the form until the capability has settled', async () => {
    review.settled = false;
    const wrapper = await scopes(['resumes:write']);
    expect(wrapper.find('[data-testid="consent-form"]').exists())
      .toBe(false);
    expect(wrapper.get('[role="status"]').text())
      .toBe(consentCopy.en.loading);
  });
});

describe('the words for an assistant', () => {
  it('names it one way in both languages', () => {
    const texts = (value: unknown): string[] => {
      if (typeof value === 'string') return [value];
      return typeof value === 'object' && value !== null
        ? Object.values(value).flatMap(texts)
        : [];
    };
    for (const text of texts(consentCopy.vi)) {
      expect(text).not.toMatch(/tác nhân|ứng dụng|máy tính/iu);
    }
    for (const text of texts(consentCopy.en)) {
      expect(text).not.toMatch(/\bcomputer\b/iu);
      expect(text).not.toMatch(/\bagents?\b|\bapps?\b|\bapprove/iu);
    }
  });
});
