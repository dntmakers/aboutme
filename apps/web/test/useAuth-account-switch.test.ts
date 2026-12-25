import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest';
import {
  mockNuxtImport,
  mountSuspended,
} from '@nuxt/test-utils/runtime';
import { flushPromises } from '@vue/test-utils';
import { defineComponent, h } from 'vue';
import { sendWithCsrf } from '../app/composables/projectsApi';
import { browser, resetBrowser, serveMe, serveWrite } from './support/account';

const reload = vi.hoisted(() => vi.fn());
mockNuxtImport('navigateTo', () => vi.fn());
mockNuxtImport('reloadNuxtApp', () => reload);
serveMe();

const Probe = defineComponent({
  setup() {
    return { auth: useAuth() };
  },
  render: () => h('div'),
});

let wrapper: Awaited<ReturnType<typeof mountSuspended>> | undefined;

async function openPage() {
  const mounted = await mountSuspended(Probe);
  wrapper = mounted;
  const { auth } = mounted.vm;
  await auth.refresh();
  await flushPromises();
  return auth;
}

function write(auth: Awaited<ReturnType<typeof openPage>>, path: string) {
  serveWrite(path);
  return auth.mutate(path, { method: 'POST' });
}

function switchTo(account: string | null): () => void {
  return () => {
    browser.account = account;
  };
}

beforeEach(() => {
  resetBrowser();
  reload.mockClear();
  vi.mocked(navigateTo).mockClear();
});

afterEach(() => wrapper?.unmount());

describe('mutate after csrf_rejected', () => {
  it('does not resend under another account', async () => {
    const auth = await openPage();
    browser.beforeWrite = switchTo('bob');

    await expect(write(auth, '/api/v1/switch'))
      .rejects.toMatchObject({ kind: 'account_changed' });

    expect(browser.sent).toEqual(['csrf-ada-1']);
    expect(auth.user.value?.id).toBe('bob');
    expect(reload).toHaveBeenCalledOnce();
    expect(sessionStorage.getItem('aboutme.accountChanged')).not.toBeNull();
  });

  it('resends once when the same account got a new token', async () => {
    const auth = await openPage();
    browser.beforeWrite = () => {
      browser.generation = 2;
    };

    await write(auth, '/api/v1/rotate');

    expect(browser.sent).toEqual(['csrf-ada-1', 'csrf-ada-2']);
    expect(reload).not.toHaveBeenCalled();
  });

  it('does not resend when the session ended', async () => {
    const auth = await openPage();
    browser.beforeWrite = switchTo(null);

    await expect(write(auth, '/api/v1/ended'))
      .rejects.toMatchObject({ kind: 'session_ended' });

    expect(browser.sent).toEqual(['csrf-ada-1']);
    expect(vi.mocked(navigateTo)).toHaveBeenCalledWith('/login', {
      external: true,
    });
    expect(reload).not.toHaveBeenCalled();
  });

  it('reacts once when two writes meet the same switch', async () => {
    const auth = await openPage();
    browser.beforeWrite = switchTo('bob');

    const results = await Promise.allSettled([
      write(auth, '/api/v1/first'),
      write(auth, '/api/v1/second'),
    ]);

    expect(results.map(({ status }) => status))
      .toEqual(['rejected', 'rejected']);
    expect(browser.accepted).toEqual([]);
    expect(reload).toHaveBeenCalledOnce();
  });

  it('sends account deletion exactly once', async () => {
    const auth = await openPage();
    serveWrite('/api/v1/me', 'DELETE');
    browser.beforeWrite = switchTo('bob');

    await expect(auth.mutate('/api/v1/me', { method: 'DELETE' }))
      .rejects.toMatchObject({ kind: 'account_changed' });

    expect(browser.sent).toEqual(['csrf-ada-1']);
  });

  it('sends sign-out once and leaves the new account signed in', async () => {
    const auth = await openPage();
    serveWrite('/api/v1/auth/logout');
    browser.beforeWrite = switchTo('bob');

    await auth.logout();

    expect(browser.sent).toEqual(['csrf-ada-1']);
    expect(auth.user.value?.id).toBe('bob');
    expect(reload).toHaveBeenCalledOnce();
    expect(vi.mocked(navigateTo)).not.toHaveBeenCalled();
  });
});

describe('the account a page was rendered for', () => {
  it('refuses every write after a change was seen', async () => {
    const auth = await openPage();
    browser.account = 'bob';
    await auth.refresh();

    expect(auth.csrfToken.value).toBeNull();
    await expect(write(auth, '/api/v1/first-click'))
      .rejects.toMatchObject({ kind: 'account_changed' });
    await expect(write(auth, '/api/v1/second-click'))
      .rejects.toMatchObject({ kind: 'account_changed' });

    expect(browser.sent).toEqual([]);
    expect(reload).toHaveBeenCalledOnce();
  });

  it('survives a failed /me read', async () => {
    const auth = await openPage();
    browser.beforeWrite = () => {
      browser.account = 'bob';
      browser.meFails = true;
    };

    await expect(write(auth, '/api/v1/offline')).rejects.toBeDefined();
    expect(auth.user.value).toBeNull();

    browser.meFails = false;
    await expect(write(auth, '/api/v1/again'))
      .rejects.toMatchObject({ kind: 'account_changed' });
    await expect(write(auth, '/api/v1/third'))
      .rejects.toMatchObject({ kind: 'account_changed' });

    expect(browser.accepted).toEqual([]);
    expect(browser.sent).not.toContain('csrf-bob-1');
  });

  it('refuses a write when no account was ever read', async () => {
    browser.meFails = true;
    const auth = await openPage();

    await expect(write(auth, '/api/v1/unknown'))
      .rejects.toMatchObject({ kind: 'account_unknown' });

    expect(browser.sent).toEqual([]);
  });

  it('refuses a project or evidence write for the new account', async () => {
    const auth = await openPage();
    browser.account = 'bob';
    await auth.refresh();
    const send = vi.fn();

    await expect(sendWithCsrf(auth, 'bob', send))
      .resolves.toEqual({ kind: 'failed', failure: 'session-lost' });

    expect(send).not.toHaveBeenCalled();
    expect(reload).toHaveBeenCalledOnce();
  });

  it('writes again once its own account is back, and reacts to the next '
    + 'switch after a cancelled reload', async () => {
    const auth = await openPage();
    browser.account = 'bob';
    await auth.refresh();
    browser.account = 'ada';
    await auth.refresh();

    await write(auth, '/api/v1/back');
    expect(browser.accepted).toEqual(['/api/v1/back as ada']);
    expect(sessionStorage.getItem('aboutme.accountChanged')).toBeNull();

    browser.account = 'bob';
    await auth.refresh();
    expect(reload).toHaveBeenCalledTimes(2);
  });
});
