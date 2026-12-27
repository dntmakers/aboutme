import { beforeEach, describe, expect, it, vi } from 'vitest';
import {
  mockNuxtImport,
  mountSuspended,
  registerEndpoint,
} from '@nuxt/test-utils/runtime';
import { flushPromises } from '@vue/test-utils';
import { setResponseStatus } from 'h3';
import AppShell from '../../app/components/app/AppShell.vue';
import { registerCapabilities } from '../support/capabilities';
import { setSiteLocale } from '../support/locale';
import { holdSignedOutRedirects } from '../support/signedOutRedirects';

const me = {
  data: {
    user: {
      id: 'user-1',
      email: 'dev@aboutme.invalid',
      name: 'Dev User',
      avatarKey: null,
      hasPassword: true,
    },
    csrfToken: 'csrf',
    identities: [],
  },
};
let meStatus = 401;
let meReads = 0;
mockNuxtImport('navigateTo', () => vi.fn());
registerEndpoint('/api/v1/me', (event) => {
  meReads += 1;
  if (meStatus !== 200) {
    setResponseStatus(event, meStatus);
    return { error: { code: 'session_required', message: 'Sign in.' } };
  }
  return me;
});
registerEndpoint('/api/v1/auth/logout', {
  method: 'POST',
  handler: (event) => {
    setResponseStatus(event, 204);
    return null;
  },
});
function mountShell(route = '/app/resumes') {
  return mountSuspended(AppShell, { route });
}
function links(
  wrapper: Awaited<ReturnType<typeof mountSuspended>>,
): Record<string, string> {
  const out: Record<string, string> = {};
  for (const a of wrapper.findAll('[href]')) {
    out[a.text().trim()] = a.attributes('href') ?? '';
  }
  return out;
}

describe('AppShell', () => {
  beforeEach(() => {
    setSiteLocale('en');
    clearNuxtData();
    vi.mocked(navigateTo).mockClear();
    holdSignedOutRedirects();
    registerCapabilities();
  });

  it('shows sign-in and registration while signed out', async () => {
    meStatus = 401;
    meReads = 0;
    const wrapper = await mountShell('/forgot-password');
    await flushPromises();
    const found = links(wrapper);
    expect(found['Sign in']).toBe('/login');
    expect(found['Create account']).toBe('/register');
    expect(found['Library']).toBe('/templates');
    expect(found['Resumes']).toBeUndefined();
    expect(found['Settings']).toBeUndefined();
    expect(wrapper.find('[data-testid="account-menu"]').exists()).toBe(false);
    expect(wrapper.find('[data-testid="site-menu"]').exists()).toBe(true);
    expect(meReads).toBe(1);
  });
  it('shows the signed-out shell when /me returns a server error', async () => {
    meStatus = 500;
    const wrapper = await mountShell('/forgot-password');
    // ofetch retries a failed GET once by default.
    await vi.waitFor(() => expect(links(wrapper)['Sign in']).toBe('/login'));
    const found = links(wrapper);
    expect(found['Sign in']).toBe('/login');
    expect(found['Create account']).toBe('/register');
    expect(found['Resumes']).toBeUndefined();
    expect(found['Settings']).toBeUndefined();
    expect(wrapper.find('[data-testid="account-menu"]').exists()).toBe(false);
  });
  it.each([
    '/app/settings/sessions',
    '/authorize',
    '/app/resumes',
    '/app/new',
  ])(
    'shows no signed-out account links while /me is still loading on %s',
    async (route) => {
      const unregisterMe = registerEndpoint(
        '/api/v1/me',
        () => new Promise(() => {}),
      );
      try {
        const wrapper = await mountShell(route);
        await flushPromises();
        const found = links(wrapper);
        expect(found['Sign in']).toBeUndefined();
        expect(found['Create account']).toBeUndefined();
        expect(wrapper.find('[data-testid="account-menu"]').exists()).toBe(
          false,
        );
        wrapper.unmount();
      } finally {
        unregisterMe();
      }
    },
  );
  it.each([
    '/app/settings/sessions',
    '/authorize',
    '/app/resumes',
    '/app/new',
  ])(
    'never shows signed-out account links on %s once /me settles to a 401',
    async (route) => {
      meStatus = 401;
      const wrapper = await mountShell(route);
      expect(links(wrapper)['Sign in']).toBeUndefined();
      expect(links(wrapper)['Create account']).toBeUndefined();
      await flushPromises();
      const found = links(wrapper);
      expect(found['Sign in']).toBeUndefined();
      expect(found['Create account']).toBeUndefined();
      expect(wrapper.find('[data-testid="account-menu"]').exists()).toBe(
        false,
      );
      wrapper.unmount();
    },
  );
  it('keeps signed-out account links immediate on / while /me is still '
    + 'loading', async () => {
    const unregisterMe = registerEndpoint(
      '/api/v1/me',
      () => new Promise(() => {}),
    );
    try {
      const wrapper = await mountShell('/');
      await flushPromises();
      const found = links(wrapper);
      expect(found['Sign in']).toBe('/login');
      expect(found['Create your resume']).toBe('/register');
      wrapper.unmount();
    } finally {
      unregisterMe();
    }
  });
  it.each(['/', '/login', '/privacy'])(
    'keeps signed-out account links compact on phones at %s',
    async (route) => {
      meStatus = 401;
      const wrapper = await mountShell(route);
      await flushPromises();
      const signIn = wrapper.findAll('a')
        .find((link) => link.attributes('href') === '/login');
      const createAccount = wrapper.findAll('a')
        .find((link) => link.attributes('href') === '/register');

      expect(signIn?.classes()).toContain('max-[44rem]:hidden');
      expect(createAccount?.classes()).toContain('max-[44rem]:hidden');
      wrapper.unmount();
    },
  );
  it('shows app navigation and account menu when authenticated', async () => {
    meStatus = 200;
    const originalName = me.data.user.name;
    me.data.user.name = '<img src=x onerror=alert(1)>';
    const wrapper = await mountShell();
    await flushPromises();
    const found = links(wrapper);
    expect(found['Resumes']).toBe('/app/resumes');
    expect(found['Projects']).toBe('/app/projects');
    expect(found['Views']).toBe('/app/views');
    expect(found['Settings']).toBe('/app/settings/sessions');
    expect(found['Library']).toBe('/templates');
    expect(found['Sign in']).toBeUndefined();
    expect(found['Create account']).toBeUndefined();
    expect(wrapper.get('[aria-label="Menu and account"]').exists()).toBe(true);
    expect(
      document.body.querySelector('[data-testid="account-menu"] [onerror]'),
    ).toBeNull();
    me.data.user.name = originalName;
    wrapper.unmount();
  });
  it('puts Projects right after Resumes, marked on its pages', async () => {
    meStatus = 200;
    const wrapper = await mountShell('/app/projects/project-1');
    await flushPromises();
    const nav = wrapper.findAll('nav a').map((a) => a.attributes('href'));
    const resumes = nav.indexOf('/app/resumes');
    expect(nav.slice(resumes, resumes + 2))
      .toEqual(['/app/resumes', '/app/projects']);
    const projects = wrapper.findAll('a')
      .find((a) => a.attributes('href') === '/app/projects');
    expect(projects?.attributes('aria-current')).toBe('page');
    expect(projects?.classes()).toContain('max-md:hidden');
    expect(projects?.classes()).not.toContain('max-sm:hidden');
    wrapper.unmount();
  });
  it(
    'hides Views and Settings but keeps Resumes on phones when signed in',
    async () => {
      meStatus = 200;
      const wrapper = await mountShell();
      await flushPromises();
      const resumes = wrapper.findAll('a')
        .find((a) => a.attributes('href') === '/app/resumes');
      const views = wrapper.findAll('a')
        .find((a) => a.attributes('href') === '/app/views');
      const settings = wrapper.findAll('a')
        .find((a) => a.attributes('href') === '/app/settings/sessions');
      expect(resumes?.classes()).not.toContain('max-sm:hidden');
      expect(views?.classes()).toContain('max-sm:hidden');
      expect(settings?.classes()).toContain('max-md:hidden');
      expect(wrapper.find('[data-testid="account-menu"]').exists()).toBe(
        true,
      );
      wrapper.unmount();
    },
  );

  it(
    'hides the Library link on phones when signed in, keeps it when signed out',
    async () => {
      meStatus = 200;
      const signedInWrapper = await mountShell();
      await flushPromises();
      const signedInTemplates = signedInWrapper.findAll('a')
        .find((a) => a.attributes('href') === '/templates');
      expect(signedInTemplates?.classes()).toContain('max-sm:hidden');
      signedInWrapper.unmount();

      meStatus = 401;
      clearNuxtData();
      const signedOutWrapper = await mountShell();
      await flushPromises();
      const signedOutTemplates = signedOutWrapper.findAll('a')
        .find((a) => a.attributes('href') === '/templates');
      expect(signedOutTemplates?.classes()).not.toContain('max-sm:hidden');
    },
  );

  it('lists the places first, then settings, theme and log out', async () => {
    meStatus = 200;
    const wrapper = await mountShell('/app/projects/project-1');
    await flushPromises();
    await wrapper.get('[data-testid="account-menu"]').trigger('click');
    await flushPromises();
    const rows = [...document.body.querySelectorAll<HTMLElement>(
      '[role="menu"] :is([role="menuitem"], [role="separator"])',
    )];
    expect(rows.map((row) => row.getAttribute('role') === 'separator'
      ? '---'
      : row.textContent?.trim())).toEqual([
      'Resumes', 'Projects', 'Tracks', 'Skills', 'Views', 'Feedback you sent',
      '---',
      'Library', 'Community', 'Guides', '---', 'Settings',
      expect.stringMatching(/^(?:Dark|Light) theme$/u), 'Log out',
    ]);
    expect(rows.filter((row) => row.classList.contains('sm:hidden'))
      .map((row) => row.textContent?.trim()))
      .toEqual(['', 'Library', 'Community']);
    expect(rows.filter((row) => row.getAttribute('aria-current') === 'page')
      .map((row) => row.dataset.testid)).toEqual(['account-menu-projects']);
    document.body
      .querySelector<HTMLElement>('[data-testid="account-menu-guides"]')
      ?.dispatchEvent(new MouseEvent('click', { bubbles: true }));
    await flushPromises();
    expect(vi.mocked(navigateTo)).toHaveBeenCalledWith('/guide/en');
    wrapper.unmount();
  });
  it('names Tracks only when the server serves it', async () => {
    meStatus = 200;
    const served = await mountShell();
    await vi.waitFor(() =>
      expect(links(served)['Tracks']).toBe('/app/tracks'));
    served.unmount();

    clearNuxtData();
    registerCapabilities({
      providerLogin: true, agentAccess: true, tracks: false,
    });
    const absent = await mountShell();
    await flushPromises();
    await absent.get('[data-testid="account-menu"]').trigger('click');
    await flushPromises();
    expect(links(absent)['Projects']).toBe('/app/projects');
    expect(links(absent)['Tracks']).toBeUndefined();
    expect(document.body.querySelector('[data-testid="account-menu-skills"]'))
      .not.toBeNull();
    expect(document.body.querySelector('[data-testid="account-menu-tracks"]'))
      .toBeNull();
    absent.unmount();
  });
  it('asks for no capabilities while signed out', async () => {
    meStatus = 401;
    let reads = 0;
    registerEndpoint('/api/v1/capabilities', () => {
      reads += 1;
      return { data: {} };
    });
    const wrapper = await mountShell('/terms');
    await flushPromises();
    expect(reads).toBe(0);
    wrapper.unmount();
  });
  it('shows a menu icon on phones and the person icon from 48 rem',
    async () => {
      meStatus = 200;
      const wrapper = await mountShell();
      await flushPromises();
      const trigger = wrapper.get('[data-testid="account-menu"]');
      expect(trigger.get('.lucide-menu').classes()).toContain('md:hidden');
      expect(trigger.get('.lucide-user-round').classes())
        .toContain('max-md:hidden');
      expect(trigger.classes()).toContain('pointer-coarse:after:-inset-1');
      wrapper.unmount();
    });
  it.each([
    ['vi', [
      'Tạo CV của bạn', 'Đăng nhập', 'Thư viện', 'Cộng đồng', 'Cẩm nang',
    ], '/guide'],
    ['en', [
      'Create your resume', 'Sign in', 'Library', 'Community', 'Guides',
    ], '/guide/en'],
  ] as const)('reaches every place from a signed-out phone in %s', async (
    locale, places, target,
  ) => {
    meStatus = 401;
    setSiteLocale(locale);
    const wrapper = await mountShell('/templates');
    await flushPromises();
    const trigger = wrapper.get('[data-testid="site-menu"]');
    expect(trigger.attributes('aria-label')).toBe('Menu');
    expect(trigger.classes()).toContain('min-[44rem]:hidden');
    expect(wrapper.get('.theme-toggle').classes())
      .toContain('max-[44rem]:hidden');
    expect(wrapper.get('nav a[href="/showcase"]').classes())
      .toContain('max-[22.5rem]:hidden');
    await trigger.trigger('click');
    await flushPromises();
    const items = [...document.body.querySelectorAll<HTMLElement>(
      '[role="menuitem"]',
    )];
    expect(items.slice(0, 5).map((item) => item.textContent?.trim()))
      .toEqual(places);
    expect(items).toHaveLength(6);
    expect(items[2]?.getAttribute('aria-current')).toBe('page');
    expect([...document.body.querySelectorAll(
      '[role="menu"] [role="separator"]',
    )].map((line) => line.classList.contains('sm:hidden')))
      .toEqual([false, false]);
    items[4]?.dispatchEvent(new MouseEvent('click', { bubbles: true }));
    await flushPromises();
    expect(vi.mocked(navigateTo)).toHaveBeenCalledWith(target);
    wrapper.unmount();
  });
  it.each([
    ['/terms', '/register', '/login'],
    ['/login?next=%2Fapp%2Fskills', '/register?next=%2Fapp%2Fskills',
      '/login?next=%2Fapp%2Fskills'],
  ])('sends the menu of %s to the same places as the bar', async (
    route, create, signIn,
  ) => {
    meStatus = 401;
    const wrapper = await mountShell(route);
    await flushPromises();
    for (const [id, target] of [['create', create], ['sign-in', signIn]]) {
      await wrapper.get('[data-testid="site-menu"]').trigger('click');
      await flushPromises();
      document.body
        .querySelector<HTMLElement>(`[data-testid="account-menu-${id}"]`)
        ?.dispatchEvent(new MouseEvent('click', { bubbles: true }));
      await flushPromises();
      expect(vi.mocked(navigateTo)).toHaveBeenLastCalledWith(target);
      expect(wrapper.findAll('a').map((a) => a.attributes('href')))
        .toContain(target);
    }
    wrapper.unmount();
  });
  it('offers no account links in the menu of a page that needs a session',
    async () => {
      meStatus = 401;
      const wrapper = await mountShell('/app/resumes');
      await flushPromises();
      await wrapper.get('[data-testid="site-menu"]').trigger('click');
      await flushPromises();
      expect(document.body.querySelectorAll('[role="menuitem"]'))
        .toHaveLength(4);
      expect(document.body.querySelector(
        '[data-testid="account-menu-sign-in"]')).toBeNull();
      wrapper.unmount();
    });
  it('navigates from account menu and logs out', async () => {
    meStatus = 200;
    const wrapper = await mountShell();
    await flushPromises();
    await wrapper.get('[data-testid="account-menu"]').trigger('click');
    await flushPromises();
    document.body
      .querySelector<HTMLElement>('[data-testid="account-menu-settings"]')
      ?.dispatchEvent(new MouseEvent('click', { bubbles: true }));
    await flushPromises();
    expect(vi.mocked(navigateTo)).toHaveBeenCalledWith(
      '/app/settings/sessions',
    );

    await wrapper.get('[data-testid="account-menu"]').trigger('click');
    await flushPromises();
    document.body
      .querySelector<HTMLElement>('[data-testid="account-menu-logout"]')
      ?.dispatchEvent(new MouseEvent('click', { bubbles: true }));
    await flushPromises();
    expect(vi.mocked(navigateTo)).toHaveBeenCalledWith('/login', {
      external: true,
    });
  });
  it('moves signed-in theme control into the account menu', async () => {
    meStatus = 200;
    const wrapper = await mountShell();
    await flushPromises();
    expect(wrapper.find('[aria-label^="Switch to"]').exists()).toBe(false);

    await wrapper.get('[aria-label="Menu and account"]').trigger('click');
    await flushPromises();
    const toggle = document.body.querySelector<HTMLElement>(
      '[data-testid="theme-toggle"]',
    );
    expect(toggle).not.toBeNull();
    expect(toggle?.textContent).toMatch(/Dark theme|Light theme/);
    toggle?.click();
    await flushPromises();
    expect(document.documentElement.dataset.theme).toMatch(/dark|light/);
    wrapper.unmount();
  });
  it('keeps brand link and theme toggle in both states', async () => {
    meStatus = 401;
    const wrapper = await mountShell();
    await flushPromises();
    expect(wrapper.find('[aria-label^="Switch to"]').exists()).toBe(true);
  });

  it('links the header brand mark to / with an aboutme.vn accessible name',
    async () => {
      meStatus = 401;
      const wrapper = await mountShell();
      await flushPromises();
      const brand = wrapper.findAll('a')
        .find((a) => a.attributes('href') === '/');
      expect(brand).toBeDefined();
      const svg = brand?.find('svg');
      expect(svg?.exists()).toBe(true);
      expect(svg?.attributes('role')).toBe('img');
      const name = svg?.attributes('aria-label')
        ?? svg?.element.querySelector(':scope > title')?.textContent?.trim();
      expect(name).toBe('aboutme.vn');
    });

  it('speaks the homepage language in the signed-out shell on /', async () => {
    meStatus = 401;
    setSiteLocale('vi');
    const wrapper = await mountShell('/');
    await flushPromises();
    const found = links(wrapper);
    expect(found['Đăng nhập']).toBe('/login');
    expect(found['Tạo CV của bạn']).toBe('/register');
    const theme = wrapper.get('[aria-label^="Chuyển sang chế độ"]');
    expect(theme.text()).toBe('');

    setSiteLocale('en');
    const english = await mountShell('/');
    await flushPromises();
    expect(links(english)['Sign in']).toBe('/login');
    expect(english.find('[aria-label^="Switch to"]').exists()).toBe(true);
  });
  it('localizes the workspace shell and offers its language toggle',
    async () => {
      meStatus = 401;
      setSiteLocale('vi');
      const wrapper = await mountShell('/app/resumes');
      await flushPromises();
      expect(links(wrapper)['Thư viện']).toBe('/templates');
      expect(wrapper.find('[data-testid="landing-locale"]').exists()).toBe(
        true,
      );
    });
  it('preserves focus when the header locale control uses a pointer',
    async () => {
      meStatus = 401;
      setSiteLocale('en');
      const wrapper = await mountShell('/app/settings/sessions');
      await flushPromises();
      const field = document.createElement('input');
      document.body.append(field);
      field.focus();
      const localeButton = wrapper.get('[data-testid="landing-locale-vi"]');
      const pointerdown = new PointerEvent('pointerdown', {
        bubbles: true,
        cancelable: true,
      });

      localeButton.element.dispatchEvent(pointerdown);

      expect(pointerdown.defaultPrevented).toBe(true);
      expect(document.activeElement).toBe(field);
      field.remove();
      wrapper.unmount();
    });
  it('offers the language toggle on / when signed in', async () => {
    meStatus = 200;
    const wrapper = await mountShell('/');
    await flushPromises();
    expect(wrapper.find('[data-testid="landing-locale"]').exists()).toBe(true);
    expect(wrapper.find('[aria-label="Menu and account"]').exists()).toBe(true);
    wrapper.unmount();
  });
  it('localizes the shell on the account pages', async () => {
    meStatus = 401;
    for (const route of ['/login', '/register', '/forgot-password']) {
      setSiteLocale('vi');
      const wrapper = await mountShell(route);
      await flushPromises();
      expect(links(wrapper)['Tạo tài khoản']).toBe('/register');
      expect(wrapper.find('[data-testid="landing-locale"]').exists()).toBe(
        true,
      );
    }
  });

  it(
    'carries a valid next from /login onto the header register link',
    async () => {
      meStatus = 401;
      setSiteLocale('en');
      const next = '/app/new?sample=ats-plain&lng=vi';
      const wrapper = await mountShell(
        `/login?next=${encodeURIComponent(next)}`,
      );
      await flushPromises();
      const found = links(wrapper);
      expect(found['Create account']).toBe(
        `/register?next=${encodeURIComponent(next)}`,
      );
      expect(found['Sign in']).toBe(`/login?next=${encodeURIComponent(next)}`);
    },
  );

  it(
    'carries a valid next from /register onto the header sign-in link',
    async () => {
      meStatus = 401;
      setSiteLocale('en');
      const next = '/app/resumes';
      const wrapper = await mountShell(
        `/register?next=${encodeURIComponent(next)}`,
      );
      await flushPromises();
      const found = links(wrapper);
      expect(found['Sign in']).toBe(`/login?next=${encodeURIComponent(next)}`);
      expect(found['Create account']).toBe(
        `/register?next=${encodeURIComponent(next)}`,
      );
    },
  );

  it('drops a hostile next from the header links', async () => {
    meStatus = 401;
    setSiteLocale('en');
    const wrapper = await mountShell(
      `/login?next=${encodeURIComponent('//evil.example')}`,
    );
    await flushPromises();
    const found = links(wrapper);
    expect(found['Sign in']).toBe('/login');
    expect(found['Create account']).toBe('/register');
  });

  it(
    'marks the Library link current on the gallery and its pages',
    async () => {
      meStatus = 401;
      for (const route of ['/templates', '/templates/engineer-compact']) {
        const wrapper = await mountShell(route);
        await flushPromises();
        const templatesLink = wrapper.findAll('a')
          .find((a) => a.attributes('href') === '/templates');
        expect(templatesLink?.attributes('aria-current')).toBe('page');
      }
      const elsewhere = await mountShell('/app/resumes');
      await flushPromises();
      const templatesLink = elsewhere.findAll('a')
        .find((a) => a.attributes('href') === '/templates');
      expect(templatesLink?.attributes('aria-current')).toBeUndefined();
    },
  );

  it('speaks Vietnamese for Library on the localized gallery', async () => {
    meStatus = 401;
    setSiteLocale('vi');
    const wrapper = await mountShell('/templates');
    await flushPromises();
    expect(links(wrapper)['Thư viện']).toBe('/templates');
  });

  it(
    'speaks Vietnamese for Resumes and Settings on a localized page',
    async () => {
      meStatus = 200;
      setSiteLocale('vi');
      const wrapper = await mountShell('/templates');
      await flushPromises();
      const found = links(wrapper);
      expect(found['CV']).toBe('/app/resumes');
      expect(found['Cài đặt']).toBe('/app/settings/sessions');
      expect(found['Resumes']).toBeUndefined();
      expect(found['Settings']).toBeUndefined();
      wrapper.unmount();
    },
  );

  it('localizes Resumes and Settings on workspace routes', async () => {
    meStatus = 200;
    setSiteLocale('vi');
    const wrapper = await mountShell('/app/resumes');
    await flushPromises();
    const found = links(wrapper);
    expect(found['CV']).toBe('/app/resumes');
    expect(found['Cài đặt']).toBe('/app/settings/sessions');
    wrapper.unmount();
  });

  it.each([
    [undefined, '/app/settings/sessions', 'CV', 'Cài đặt'],
    ['fr', '/authorize', 'CV', 'Cài đặt'],
    ['en', '/app/settings/sessions', 'Resumes', 'Settings'],
    ['en', '/authorize', 'Resumes', 'Settings'],
  ])('localizes the shell with locale %s on %s', async (
    locale,
    route,
    resumes,
    settings,
  ) => {
    meStatus = 200;
    setSiteLocale(locale);
    const wrapper = await mountShell(route);
    await flushPromises();
    const found = links(wrapper);
    expect(found[resumes]).toBe('/app/resumes');
    expect(found[settings]).toBe('/app/settings/sessions');
    expect(wrapper.find('[data-testid="landing-locale"]').exists()).toBe(true);
    expect(wrapper.find('[data-testid="account-menu"]').exists()).toBe(true);
    wrapper.unmount();
  });

  it('localizes the account menu on workspace routes', async () => {
    meStatus = 200;
    setSiteLocale('vi');
    const wrapper = await mountShell('/app/new');
    await flushPromises();
    await wrapper.get('[data-testid="account-menu"]').trigger('click');
    await flushPromises();
    expect(wrapper.get('[aria-label="Menu và tài khoản"]').exists()).toBe(true);
    expect(document.body.querySelector('[data-testid="account-menu-views"]')
      ?.textContent).toContain('Lượt xem');
    expect(document.body.querySelector('[data-testid="account-menu-settings"]')
      ?.textContent).toContain('Cài đặt');
    expect(document.body.querySelector('[data-testid="account-menu-logout"]')
      ?.textContent).toContain('Đăng xuất');
    wrapper.unmount();
  });

  it(
    'shortens locale labels on phones without changing the accessible name',
    async () => {
      meStatus = 401;
      const wrapper = await mountShell('/');
      await flushPromises();
      const vi = wrapper.get('[data-testid="landing-locale-vi"]');
      const en = wrapper.get('[data-testid="landing-locale-en"]');
      expect(vi.attributes('aria-label')).toBe('Tiếng Việt');
      expect(en.attributes('aria-label')).toBe('English');
      expect(vi.text()).toContain('VI');
      expect(vi.text()).toContain('Tiếng Việt');
      expect(en.text()).toContain('EN');
      expect(en.text()).toContain('English');
    },
  );

  it.each([
    ['/', 'Create your resume'],
    ['/templates', 'Create your resume'],
    ['/templates/engineer-compact', 'Create your resume'],
    ['/terms', 'Create your resume'],
    ['/privacy', 'Create your resume'],
    ['/verify', 'Create your resume'],
    ['/showcase', 'Create your resume'],
    ['/guide/mcp', 'Create your resume'],
    ['/guide/en', 'Create your resume'],
    ['/login', 'Create account'],
    ['/register', 'Create account'],
  ])('labels the header CTA %s as %s', async (route, label) => {
    meStatus = 401;
    setSiteLocale('en');
    const wrapper = await mountShell(route);
    await flushPromises();
    const createAccount = wrapper.findAll('a')
      .find((link) => link.attributes('href')?.startsWith('/register'));
    expect(createAccount?.text()).toBe(label);
  });

  it(
    'links the guides index directly after Community, current on guide pages',
    async () => {
      meStatus = 401;
      setSiteLocale('en');
      const wrapper = await mountShell('/guide/mcp');
      await flushPromises();
      const anchors = wrapper.findAll('a');
      const labels = anchors.map((a) => a.text().trim());
      const libraryIndex = labels.indexOf('Library');
      const guideIndex = labels.indexOf('Guides');
      expect(libraryIndex).toBeGreaterThanOrEqual(0);
      expect(labels[libraryIndex + 1]).toBe('Community');
      expect(guideIndex).toBe(libraryIndex + 2);
      const guideLink = anchors[guideIndex]!;
      expect(guideLink.attributes('href')).toBe('/guide/en');
      expect(guideLink.attributes('aria-current')).toBe('page');

      const elsewhere = await mountShell('/templates');
      await flushPromises();
      const other = elsewhere.findAll('a')
        .find((a) => a.attributes('href') === '/guide/en');
      expect(other?.attributes('aria-current')).toBeUndefined();
    },
  );

  it.each([
    ['en', 'Community'],
    ['vi', 'Cộng đồng'],
  ] as const)(
    'links the community showcase after Library in %s',
    async (nextLocale, label) => {
      meStatus = 401;
      setSiteLocale(nextLocale);
      const wrapper = await mountShell('/templates');
      await flushPromises();
      const anchors = wrapper.findAll('a');
      const hrefs = anchors.map((a) => a.attributes('href'));
      const community = anchors.find(
        (a) => a.attributes('href') === '/showcase',
      );
      expect(community?.text().trim()).toBe(label);
      expect(hrefs.indexOf('/showcase')).toBe(hrefs.indexOf('/templates') + 1);
      expect(community?.attributes('aria-current')).toBeUndefined();
      expect(community?.classes()).not.toContain('max-sm:hidden');
    },
  );

  it('marks the Community link current on /showcase', async () => {
    meStatus = 401;
    setSiteLocale('en');
    const wrapper = await mountShell('/showcase');
    await flushPromises();
    const community = wrapper.findAll('a')
      .find((a) => a.attributes('href') === '/showcase');
    expect(community?.attributes('aria-current')).toBe('page');
  });

  it('hides the Community link on phones when signed in', async () => {
    meStatus = 200;
    const wrapper = await mountShell();
    await flushPromises();
    const community = wrapper.findAll('a')
      .find((a) => a.attributes('href') === '/showcase');
    expect(community?.classes()).toContain('max-sm:hidden');
  });

  it('compacts the signed-out header below 64rem, never the signed-in one',
    async () => {
      meStatus = 401;
      setSiteLocale('en');
      const signedOut = await mountShell('/');
      await flushPromises();
      expect(signedOut.get('header').classes()).toContain('max-lg:gap-2');
      expect(signedOut.get('a[href="/"]').classes())
        .toContain('shrink-0');
      const locale = signedOut.get('[data-testid="landing-locale"]');
      const labels = locale.findAll('button span');
      expect(labels[0]?.classes()).toContain('lg:hidden');
      expect(labels[1]?.classes()).toContain('lg:inline');
      signedOut.unmount();

      meStatus = 200;
      clearNuxtData();
      const signedIn = await mountShell('/app/resumes');
      await flushPromises();
      expect(signedIn.get('header').classes()).not.toContain('max-lg:gap-2');
      const signedInLabels = signedIn
        .get('[data-testid="landing-locale"]').findAll('button span');
      expect(signedInLabels[0]?.classes()).toContain('sm:hidden');
    },
  );

  it('draws the header bar, pill links, and the locale pill track',
    async () => {
      meStatus = 401;
      setSiteLocale('en');
      const wrapper = await mountShell('/templates');
      await flushPromises();
      const header = wrapper.get('header').classes();
      for (const name of [
        'min-h-14', 'md:min-h-16', 'border-b', 'border-border',
        'bg-background', 'px-[max(1rem,calc((100vw-75rem)/2))]',
        'md:px-[max(1.5rem,calc((100vw-75rem)/2))]',
        'lg:px-[max(2rem,calc((100vw-75rem)/2))]',
      ]) {
        expect(header, name).toContain(name);
      }
      expect(header).not.toContain('bg-card');
      const library = wrapper.findAll('a')
        .find((a) => a.attributes('href') === '/templates');
      for (const name of [
        'rounded-full', 'text-base', 'font-semibold', 'text-foreground',
        'hover:bg-accent', 'aria-[current=page]:bg-accent', 'max-lg:px-1.5',
      ]) {
        expect(library?.classes(), name).toContain(name);
      }
      expect(library?.attributes('aria-current')).toBe('page');
      const locale = wrapper.get('[data-testid="landing-locale"]');
      expect(locale.classes()).toContain('bg-surface-mist');
      expect(locale.classes()).toContain('rounded-full');
      expect(locale.find('span.bg-border').exists()).toBe(false);
      const pressed = locale.get('button[aria-pressed="true"]').classes();
      expect(pressed).toContain('aria-pressed:bg-foreground');
      expect(pressed).toContain('aria-pressed:text-background');
      for (const name of ['Sign in', 'Create your resume']) {
        const button = wrapper.findAll('a')
          .find((a) => a.text() === name);
        expect(button?.classes(), name).toContain('h-10');
        expect(button?.classes(), name).toContain('rounded-full');
      }
      const theme = wrapper.get('[aria-label^="Switch to"]');
      expect(theme.classes()).toContain('size-9');
      expect(theme.text()).toBe('');
      wrapper.unmount();
    });

  it('shows the mark-only logo below 64rem in both states', async () => {
    for (const status of [401, 200]) {
      meStatus = status;
      clearNuxtData();
      const wrapper = await mountShell(status === 200 ? '/app/resumes' : '/');
      await flushPromises();
      const logos = wrapper.findAll('[data-logo-size]');
      expect(logos, String(status)).toHaveLength(2);
      const [full, mark] = logos;
      expect(full?.find('[data-logo-part="wordmark"]').exists()).toBe(true);
      expect(full?.classes()).toContain('max-[64rem]:hidden');
      expect(mark?.find('[data-logo-part="wordmark"]').exists()).toBe(false);
      expect(mark?.classes()).toContain('min-[64rem]:hidden');
      wrapper.unmount();
    }
  });

  it('speaks Vietnamese for the guides header link', async () => {
    meStatus = 401;
    setSiteLocale('vi');
    const wrapper = await mountShell('/');
    await flushPromises();
    expect(links(wrapper)['Cẩm nang']).toBe('/guide');
  });

  it(
    'hides the guides link below 44rem signed out, 64rem signed in',
    async () => {
      meStatus = 401;
      setSiteLocale('en');
      const signedOut = await mountShell('/');
      await flushPromises();
      const signedOutGuide = signedOut.findAll('a')
        .find((a) => a.attributes('href') === '/guide/en');
      expect(signedOutGuide?.classes()).toContain('max-[44rem]:hidden');
      expect(signedOutGuide?.classes()).not.toContain('max-[64rem]:hidden');
      signedOut.unmount();

      meStatus = 200;
      clearNuxtData();
      const signedIn = await mountShell();
      await flushPromises();
      const signedInGuide = signedIn.findAll('a')
        .find((a) => a.attributes('href') === '/guide/en');
      expect(signedInGuide?.classes()).toContain('max-[64rem]:hidden');
      expect(signedInGuide?.classes()).not.toContain('max-[44rem]:hidden');
    },
  );

  it('shows the open source link only when signed out', async () => {
    meStatus = 401;
    setSiteLocale('en');
    const signedOut = await mountShell('/');
    await flushPromises();
    const openSource = signedOut.get(
      '[data-testid="app-shell-open-source"]',
    );
    expect(openSource.attributes('href')).toBe(
      'https://github.com/dntmakers/aboutme',
    );
    expect(openSource.attributes('rel')).toBe('noopener noreferrer');
    expect(openSource.classes()).toContain('max-[72rem]:hidden');
    signedOut.unmount();

    meStatus = 200;
    const signedIn = await mountShell('/');
    await flushPromises();
    expect(
      signedIn.find('[data-testid="app-shell-open-source"]').exists(),
    ).toBe(false);
  });

  it('ignores next outside /login and /register', async () => {
    meStatus = 401;
    setSiteLocale('en');
    const wrapper = await mountShell(
      `/templates?next=${encodeURIComponent('/app/resumes')}`,
    );
    await flushPromises();
    const found = links(wrapper);
    expect(found['Sign in']).toBe('/login');
    expect(found['Create your resume']).toBe('/register');
  });
});
