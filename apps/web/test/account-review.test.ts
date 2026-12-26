import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest';
import {
  mockNuxtImport,
  mountSuspended,
} from '@nuxt/test-utils/runtime';
import { flushPromises } from '@vue/test-utils';
import { defineComponent, h, ref } from 'vue';
import { useAccountNoticeCovered }
  from '../app/composables/useAccountNotice';
import SessionLostDialog from
  '../app/components/editor/SessionLostDialog.vue';
import { sendWithCsrf } from '../app/composables/projectsApi';
import { adoptSignIn } from '../app/composables/useAuth';
import {
  useLeaveGuard,
} from '../app/composables/useUnsavedNavigationGuard';
import { useResumeList } from '../app/composables/useResumeList';
import signedInMiddleware from '../app/middleware/signed-in.global';
import { useResumeStore } from '../app/stores/resumes';
import { browser, resetBrowser, serveMe, serveWrite } from './support/account';
import { setSiteLocale } from './support/locale';
import { resumeSummary } from './projects/fixtures';

const reload = vi.hoisted(() => vi.fn());
mockNuxtImport('navigateTo', () => vi.fn());
mockNuxtImport('reloadNuxtApp', () => reload);
serveMe();

const mounted: { unmount: () => void }[] = [];

async function inPage<T>(setup: () => T) {
  let made!: { auth: ReturnType<typeof useAuth>; value: T };
  const wrapper = await mountSuspended(defineComponent({
    setup() {
      made = { auth: useAuth(), value: setup() };
      return () => h('div');
    },
  }));
  mounted.push(wrapper);
  await made.auth.refresh();
  await flushPromises();
  return made;
}

const signedIn = () => inPage(() => null);

async function switchAway(auth: ReturnType<typeof useAuth>): Promise<void> {
  browser.account = 'bob';
  await auth.refresh();
}

function holdMe(): () => void {
  let release!: () => void;
  browser.meGate = new Promise((resolve) => {
    release = () => {
      browser.meGate = null;
      resolve();
    };
  });
  return release;
}

function write(auth: ReturnType<typeof useAuth>, path: string) {
  serveWrite(path);
  return auth.mutate(path, { method: 'POST' });
}

beforeEach(() => {
  resetBrowser();
  setSiteLocale('en');
  reload.mockClear();
});

afterEach(() => {
  for (const wrapper of mounted.splice(0)) wrapper.unmount();
});

describe('the account a waiting write was started for', () => {
  it('refuses when another account signs in inside the app while /me is read',
    async () => {
      const { auth } = await signedIn();
      await switchAway(auth);
      browser.account = 'ada';
      const release = holdMe();
      const waiting = write(auth, '/api/v1/waiting');
      const refused = expect(waiting).rejects
        .toMatchObject({ kind: 'account_changed' });
      browser.account = 'bob';
      const adopted = adoptSignIn();
      release();

      await refused;
      await adopted;
      expect(browser.sent).toEqual([]);
    });

  it('sends nothing when the session is signed out while /me is read',
    async () => {
      const { auth } = await signedIn();
      await switchAway(auth);
      browser.account = null;
      const release = holdMe();
      const refused = expect(write(auth, '/api/v1/signed-out')).rejects
        .toMatchObject({ kind: 'account_changed' });
      release();

      await refused;
      expect(browser.sent).toEqual([]);
    });

  it('sends nothing after a second switch between the read and the send',
    async () => {
      const { auth } = await signedIn();
      await switchAway(auth);
      browser.account = 'ada';
      const seen = useState<string | null>('aboutme-account-seen');
      void auth.recheckAccount()!.then(() => {
        seen.value = 'bob';
      });

      await expect(write(auth, '/api/v1/twice'))
        .rejects.toMatchObject({ kind: 'account_changed' });
      expect(browser.sent).toEqual([]);
    });
});

describe('a pinned account whose token is missing', () => {
  it('reads /me again for the next project write', async () => {
    const { auth } = await signedIn();
    browser.meFails = true;
    await auth.refresh();
    browser.meFails = false;
    browser.reads = 0;
    const send = vi.fn(async (token: string) => ({ kind: 'ok', token }));

    await expect(sendWithCsrf(auth, 'ada', send))
      .resolves.toEqual({ kind: 'ok', token: 'csrf-ada-1' });
    expect(browser.reads).toBe(1);
  });
});

describe('signing out', () => {
  it('raises the leave prompt on a page with held work after a switch',
    async () => {
      const { auth } = await inPage(() => useLeaveGuard(() => true));
      await switchAway(auth);
      await flushPromises();
      expect(reload).not.toHaveBeenCalled();
      serveWrite('/api/v1/auth/logout');

      await auth.logout();

      expect(reload).toHaveBeenCalledOnce();
      expect(browser.sent).toEqual([]);
    });

  it('keeps the pinned account when the page is not left', async () => {
    const { auth } = await signedIn();
    serveWrite('/api/v1/auth/logout');
    await auth.logout();

    browser.account = 'bob';
    await auth.refresh();

    expect(useAccountChanged().value).toBe(true);
    await expect(write(auth, '/api/v1/after-logout'))
      .rejects.toMatchObject({ kind: 'account_changed' });
    expect(browser.accepted).toEqual(['/api/v1/auth/logout as ada']);
  });
});

describe('the resume list while another account is signed in', () => {
  async function openList() {
    const api = {
      list: vi.fn(async () => ({
        kind: 'ready' as const,
        items: [resumeSummary(`resume-${browser.account}`)],
      })),
      read: vi.fn(),
    };
    const page = await inPage(() => useResumeList({ api: api as never }));
    await vi.waitFor(() => expect(page.value.items.value).toHaveLength(1));
    await switchAway(page.auth);
    await flushPromises();
    return { api, ...page };
  }

  it('keeps the cards of the pinned account', async () => {
    const { value } = await openList();

    expect(value.items.value.map((item) => item.id)).toEqual(['resume-ada']);
  });

  it('accepts no card action', async () => {
    const { api, value } = await openList();

    await value.rename('resume-ada', 'New title');
    await value.remove('resume-ada', 'resume-ada');

    expect(api.read).not.toHaveBeenCalled();
  });

  it('offers a retry for a held rename that was never sent', async () => {
    const api = {
      list: vi.fn(async () => ({ kind: 'ready' as const, items: [] })),
      read: vi.fn(async () => ({ kind: 'failed' as const })),
    };
    const page = await inPage(() => useResumeList({ api: api as never }));
    const store = useResumeStore();
    await page.value.rename('resume-1', 'x');
    store.records.set('resume-1', {
      sessionLost: true,
      attempt: null,
      conflicts: [],
      issues: {},
      templateState: null,
      pending: [{ kind: 'metadataField', field: 'title' }],
      completeReadRequired: false,
      opaquePhotoOutcome: null,
      accepted: { revision: 1n, metadata: { title: 'x', updatedAt: '' } },
      current: { metadata: { title: 'x' } },
    });
    await flushPromises();

    expect(page.value.saveStates.value['resume-1']).toBe('rename-held');
    store.records.delete('resume-1');
  });
});

describe('entering the app from a public page', () => {
  const to = { path: '/app/projects', fullPath: '/app/projects' };
  const from = { path: '/showcase', fullPath: '/showcase' };

  it('adopts the account that is signed in now, without a notice',
    async () => {
      const { auth } = await signedIn();
      browser.account = 'bob';

      await signedInMiddleware(to as never, from as never);
      await flushPromises();

      expect(auth.user.value?.id).toBe('bob');
      expect(useAccountChanged().value).toBe(false);
      expect(reload).not.toHaveBeenCalled();
      await write(auth, '/api/v1/fresh');
      expect(browser.accepted).toEqual(['/api/v1/fresh as bob']);
    });
});

describe('the editor sign-in dialog', () => {
  async function open(actions: Record<string, unknown> = {}) {
    const wrapper = await mountSuspended(SessionLostDialog, {
      props: { open: true, actions: actions as never },
      attachTo: document.body,
    });
    mounted.push(wrapper);
    await flushPromises();
    return document.body.querySelector('[role="alertdialog"]')!;
  }

  it.each(['en', 'vi'] as const)(
    'offers what keeps the draft first and focuses it in %s',
    async (locale) => {
      setSiteLocale(locale);
      const discard = vi.fn();
      const dialog = await open({ discard });

      const actions = [...dialog.querySelectorAll<HTMLElement>(
        '[data-slot="alert-dialog-footer"] [data-action]')];
      expect(actions.map((action) => action.dataset.action)).toEqual([
        'open-sign-in', 'resume-after-auth', 'discard-and-sign-in',
      ]);
      expect(document.activeElement).toBe(actions[0]);
      expect(actions[0]!.getAttribute('target')).toBe('_blank');
      expect(actions[2]!.textContent).toMatch(
        locale === 'en' ? /Discard/ : /Bỏ bản nháp/);
      expect(discard).not.toHaveBeenCalled();
      actions[2]!.click();
      expect(discard).toHaveBeenCalledOnce();
    });

  it.each([
    ['en', 'Your session ended. The resume is still open', 'I signed in'],
    ['vi', 'Phiên đăng nhập đã kết thúc. CV vẫn mở', 'Tôi đã đăng nhập'],
  ] as const)('warns about no draft when the editor is clean in %s', async (
    locale, text, recheck,
  ) => {
    setSiteLocale(locale);
    const record = ref({
      pending: [], attempt: null, conflicts: [], issues: {},
      templateState: null, completeReadRequired: false, discarded: false,
      sessionLost: true, opaquePhotoOutcome: null,
    });
    const dialog = await open({ record });
    const actions = () => [...dialog.querySelectorAll<HTMLElement>(
      '[data-slot="alert-dialog-footer"] [data-action]')];

    expect(dialog.textContent).toContain(text);
    expect(actions().map((action) => action.dataset.action))
      .toEqual(['open-sign-in', 'resume-after-auth']);
    expect(actions()[1]!.textContent).toContain(recheck);

    record.value = { ...record.value, issues: { slug: [{}] } as never };
    await flushPromises();
    expect(actions()).toHaveLength(3);
    expect(dialog.textContent).not.toContain(text);
  });

  it.each([
    ['en', 'sign in again as ada@example.com', 'switched accounts'],
    ['vi', 'đăng nhập lại bằng ada@example.com', 'đã chuyển sang tài khoản'],
  ] as const)('says once what happened and keeps the edits in %s', async (
    locale, keep, title,
  ) => {
    setSiteLocale(locale);
    useState('aboutme-account-pin').value = 'ada';
    useState('aboutme-account-seen').value = 'bob';
    useState('aboutme-account-pin-email').value = 'ada@example.com';
    const dialog = await open();

    expect(dialog.querySelector('[data-slot="alert-dialog-title"]')
      ?.textContent).toContain(title);
    expect(dialog.textContent!.split(keep)).toHaveLength(2);
    expect(dialog.querySelector('[data-testid="held-work-notice"]'))
      .toBeNull();
    expect(useAccountNoticeCovered().value).toBe(true);
    const footer = dialog.querySelector('[data-slot="alert-dialog-footer"]')!;
    expect([...footer.classList]).toEqual(
      expect.arrayContaining(['flex-col', 'sm:flex-col']));
    for (const action of footer.querySelectorAll('[data-action]')) {
      expect([...action.classList]).toContain('whitespace-normal');
      expect([...action.classList]).not.toContain('whitespace-nowrap');
    }
  });
});
