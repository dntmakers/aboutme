import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest';
import {
  mockNuxtImport,
  mountSuspended,
} from '@nuxt/test-utils/runtime';
import { flushPromises } from '@vue/test-utils';
import { defineComponent, h, ref } from 'vue';
import { createProjectLinker } from
  '../app/components/projects/projectLinks';
import {
  createReleaseAction,
  type ProjectsApi,
} from '../app/composables/projectsApi';
import {
  useProjectEditor,
  useProjectList,
} from '../app/composables/useProjects';
import { useResumeList } from '../app/composables/useResumeList';
import { captureCommand } from '../app/editor/commands';
import { freezeAttempt } from '../app/editor/resumeApi';
import { useResumeStore } from '../app/stores/resumes';
import { acceptedFixture } from './editor/fixture';
import { browser, resetBrowser, serveMe, serveWrite } from './support/account';
import { project, resumeSummary } from './projects/fixtures';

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

async function switchAway(auth: ReturnType<typeof useAuth>): Promise<void> {
  browser.account = 'bob';
  await auth.refresh();
  expect(useAccountChanged().value).toBe(true);
}

function signBackIn(account: string | null = 'ada'): void {
  browser.account = account;
  browser.generation = 2;
  browser.reads = 0;
}

function write(auth: ReturnType<typeof useAuth>, path: string) {
  serveWrite(path);
  return auth.mutate(path, { method: 'POST' });
}

function projectsApi() {
  return {
    list: vi.fn(async () => ({ kind: 'ok' as const, value: [] })),
    read: vi.fn(async () => ({ kind: 'ok' as const, value: project() })),
    create: vi.fn(async () => ({ kind: 'ok' as const, value: project() })),
    replace: vi.fn(async () => ({ kind: 'ok' as const, value: project() })),
    remove: vi.fn(async () => ({ kind: 'ok' as const, value: null })),
  };
}

beforeEach(() => {
  resetBrowser();
  reload.mockClear();
});

afterEach(() => {
  for (const wrapper of mounted.splice(0)) wrapper.unmount();
});

describe('mutate once the pinned account is back', () => {
  it('reads again, sends with the fresh token and clears the change',
    async () => {
      const { auth } = await inPage(() => null);
      await switchAway(auth);
      signBackIn();

      await write(auth, '/api/v1/back');

      expect(browser.sent).toEqual(['csrf-ada-2']);
      expect(browser.reads).toBe(1);
      expect(useAccountChanged().value).toBe(false);
      expect(sessionStorage.getItem('aboutme.accountChanged')).toBeNull();
    });

  it('reads once for two writes started together', async () => {
    const { auth } = await inPage(() => null);
    await switchAway(auth);
    signBackIn();

    await Promise.all([
      write(auth, '/api/v1/one'),
      write(auth, '/api/v1/two'),
    ]);

    expect(browser.reads).toBe(1);
    expect(browser.accepted).toHaveLength(2);
  });

  it.each([
    ['another account', () => signBackIn('bob')],
    ['no account', () => signBackIn(null)],
    ['a failed read', () => {
      signBackIn();
      browser.meFails = true;
    }],
  ])('refuses after %s and sends nothing', async (_, state) => {
    const { auth } = await inPage(() => null);
    await switchAway(auth);
    state();

    await expect(write(auth, '/api/v1/refused'))
      .rejects.toMatchObject({ kind: 'account_changed' });

    expect(browser.sent).toEqual([]);
    expect(browser.reads).toBe(1);
    expect(useAccountChanged().value).toBe(true);
  });
});

describe('held work once the pinned account is back', () => {
  async function projectDraft() {
    const api = projectsApi();
    const page = await inPage(() => useProjectEditor('project-1', {
      api: api as unknown as ProjectsApi,
    }));
    await vi.waitFor(() => expect(page.value.draft.value).not.toBeNull());
    page.value.draft.value!.technologies = ['Rust'];
    await switchAway(page.auth);
    return { api, ...page };
  }

  it('saves a held project draft', async () => {
    const { api, value } = await projectDraft();
    signBackIn();

    await value.save();

    expect(api.replace).toHaveBeenCalledOnce();
    expect(api.replace.mock.calls[0]).toContain('csrf-ada-2');
    expect(value.notice.value).toBeNull();
  });

  it('keeps a project draft while another account is signed in', async () => {
    const { api, value } = await projectDraft();
    signBackIn('bob');

    await value.save();

    expect(api.replace).not.toHaveBeenCalled();
    expect(value.notice.value).toBe('session-lost');
    expect(value.draft.value!.technologies).toEqual(['Rust']);
    expect(browser.reads).toBe(1);
  });

  it('creates the typed project', async () => {
    const api = projectsApi();
    const page = await inPage(() => useProjectList(ref('en'), {
      api: api as unknown as ProjectsApi,
    }));
    await switchAway(page.auth);
    signBackIn();

    await page.value.create('Shop site', []);

    expect(api.create).toHaveBeenCalledOnce();
    expect(api.create.mock.calls[0]).toContain('csrf-ada-2');
  });

  it('runs a release action', async () => {
    const api = projectsApi();
    const page = await inPage(() => createReleaseAction({
      api: api as unknown as ProjectsApi,
      auth: useAuth(),
      uuid: () => 'key-1',
      providerLogin: ref(false),
      onDone: async () => {},
      onStale: () => {},
    }));
    await switchAway(page.auth);
    signBackIn();

    await page.value.start('delete', project());

    expect(api.remove).toHaveBeenCalledOnce();
  });

  it('links a project to a resume', async () => {
    const link = vi.fn(async () => ({ kind: 'ok' as const, value: null }));
    const page = await inPage(() => createProjectLinker({
      auth: useAuth(),
      links: { link } as never,
      resumes: {
        list: async () => ({
          kind: 'ready' as const, items: [resumeSummary('resume-1')],
        }),
      },
    }));
    await switchAway(page.auth);
    signBackIn();

    await page.value.link('ada', 'resume-1', 'project-1');

    expect(link).toHaveBeenCalledOnce();
  });

  it('creates a resume from the list', async () => {
    const dispatch = vi.fn(async () => ({
      kind: 'rejected' as const, code: 'resume_cap_exceeded',
    }));
    const page = await inPage(() => useResumeList({
      api: {
        dispatch,
        list: async () => ({ kind: 'ready' as const, items: [] }),
      } as never,
    }));
    await switchAway(page.auth);
    signBackIn();

    await page.value.create('CV', undefined);

    expect(dispatch).toHaveBeenCalledOnce();
    expect(dispatch.mock.calls[0]).toContain('csrf-ada-2');
    expect(browser.reads).toBe(1);
  });

  it('resumes a held list write that was stopped', async () => {
    const resumeAfterAuth = vi.fn(async () => {});
    const retry = vi.fn(async () => {});
    const page = await inPage(() => useResumeList({
      api: {
        list: async () => ({ kind: 'ready' as const, items: [] }),
      } as never,
      coordinator: { resumeAfterAuth, retry, stop: () => {} } as never,
    }));
    const runtime = {
      nowEpochMs: () => 0,
      uuid: () => 'command-1',
      delay: async () => {},
    };
    const accepted = acceptedFixture();
    const id = accepted.metadata.id;
    const command = captureCommand(accepted, {
      resumeId: id,
      ownerId: 'ada',
      sequence: 1,
      dependencyIds: [],
      intent: { kind: 'metadataField', field: 'title', value: 'CV' },
    }, runtime);
    const store = useResumeStore();
    store.initialize(accepted);
    store.enqueue(id, command);
    store.startAttempt(
      id, command, command, freezeAttempt(command, accepted, runtime),
    );
    store.markSessionLost(id);

    await page.value.retry(id);
    store.removeResume(id);

    expect(resumeAfterAuth).toHaveBeenCalledWith(id);
    expect(retry).not.toHaveBeenCalled();
  });
});
