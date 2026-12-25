import { beforeEach, describe, expect, it, vi } from 'vitest';
import {
  mockNuxtImport,
  mountSuspended,
  registerEndpoint,
} from '@nuxt/test-utils/runtime';
import { flushPromises } from '@vue/test-utils';
import { setResponseStatus } from 'h3';
import { defineComponent, h } from 'vue';

const reload = vi.hoisted(() => vi.fn());
mockNuxtImport('navigateTo', () => vi.fn());
mockNuxtImport('reloadNuxtApp', () => reload);

let account: string | null = 'ada';
let generation = 1;
let afterRejection: (() => void) | null = null;
let sent: unknown[] = [];

registerEndpoint('/api/v1/me', (event) => {
  if (account === null) {
    setResponseStatus(event, 401);
    return { error: { code: 'session_required', message: 'x' } };
  }
  return {
    data: {
      user: {
        id: account,
        email: `${account}@example.com`,
        name: account,
        avatarKey: null,
        hasPassword: true,
      },
      csrfToken: `csrf-${account}-${generation}`,
      identities: [],
    },
  };
});

function rejectOnce(path: string, method: 'POST' | 'DELETE'): void {
  let rejected = false;
  registerEndpoint(path, {
    method,
    handler: (event) => {
      sent.push(Object.entries(event.node.req.headers).find(
        ([name]) => name.toLowerCase() === 'x-csrf-token',
      )?.[1]);
      if (!rejected) {
        rejected = true;
        afterRejection?.();
        setResponseStatus(event, 403);
        return { error: { code: 'csrf_rejected', message: 'x' } };
      }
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

async function signedInAuth() {
  const wrapper = await mountSuspended(Probe);
  const { auth } = wrapper.vm;
  await auth.refresh();
  await flushPromises();
  return auth;
}

beforeEach(() => {
  account = 'ada';
  generation = 1;
  afterRejection = null;
  sent = [];
  reload.mockClear();
  vi.mocked(navigateTo).mockClear();
  sessionStorage.clear();
  clearNuxtState('aboutme-account-changed');
});

describe('mutate after csrf_rejected', () => {
  it('does not resend under another account', async () => {
    const auth = await signedInAuth();
    rejectOnce('/api/v1/switch', 'POST');
    afterRejection = () => {
      account = 'bob';
    };

    await expect(auth.mutate('/api/v1/switch', { method: 'POST' }))
      .rejects.toMatchObject({ kind: 'account_changed' });

    expect(sent).toEqual(['csrf-ada-1']);
    expect(auth.user.value?.id).toBe('bob');
    expect(reload).toHaveBeenCalledOnce();
    expect(sessionStorage.getItem('aboutme.accountChanged')).not.toBeNull();
  });

  it('resends once when the same account got a new token', async () => {
    const auth = await signedInAuth();
    rejectOnce('/api/v1/rotate', 'POST');
    afterRejection = () => {
      generation = 2;
    };

    await auth.mutate('/api/v1/rotate', { method: 'POST' });

    expect(sent).toEqual(['csrf-ada-1', 'csrf-ada-2']);
    expect(reload).not.toHaveBeenCalled();
  });

  it('does not resend when the session ended', async () => {
    const auth = await signedInAuth();
    rejectOnce('/api/v1/ended', 'POST');
    afterRejection = () => {
      account = null;
    };

    await expect(auth.mutate('/api/v1/ended', { method: 'POST' }))
      .rejects.toMatchObject({ kind: 'session_ended' });

    expect(sent).toEqual(['csrf-ada-1']);
    expect(vi.mocked(navigateTo)).toHaveBeenCalledWith('/login', {
      external: true,
    });
    expect(reload).not.toHaveBeenCalled();
  });

  it('reacts once when two writes meet the same switch', async () => {
    const auth = await signedInAuth();
    rejectOnce('/api/v1/first', 'POST');
    rejectOnce('/api/v1/second', 'POST');
    afterRejection = () => {
      account = 'bob';
    };

    const results = await Promise.allSettled([
      auth.mutate('/api/v1/first', { method: 'POST' }),
      auth.mutate('/api/v1/second', { method: 'POST' }),
    ]);

    expect(results.map(({ status }) => status))
      .toEqual(['rejected', 'rejected']);
    expect(sent).toHaveLength(2);
    expect(reload).toHaveBeenCalledOnce();
  });

  it('sends account deletion exactly once', async () => {
    const auth = await signedInAuth();
    rejectOnce('/api/v1/me', 'DELETE');
    afterRejection = () => {
      account = 'bob';
    };

    await expect(auth.mutate('/api/v1/me', { method: 'DELETE' }))
      .rejects.toMatchObject({ kind: 'account_changed' });

    expect(sent).toEqual(['csrf-ada-1']);
  });

  it('sends sign-out once and leaves the new account signed in', async () => {
    const auth = await signedInAuth();
    rejectOnce('/api/v1/auth/logout', 'POST');
    afterRejection = () => {
      account = 'bob';
    };

    await auth.logout();

    expect(sent).toEqual(['csrf-ada-1']);
    expect(auth.user.value?.id).toBe('bob');
    expect(reload).toHaveBeenCalledOnce();
    expect(vi.mocked(navigateTo)).not.toHaveBeenCalled();
  });
});
