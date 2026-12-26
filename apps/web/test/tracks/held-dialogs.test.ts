import { mockNuxtImport, mountSuspended } from '@nuxt/test-utils/runtime';
import { flushPromises } from '@vue/test-utils';
import { defineComponent, h } from 'vue';
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest';

import { CURRENT_VERSION } from '@aboutme/schema/released';
import { NuxtPage } from '#components';

import TrackList from '../../app/components/tracks/TrackList.vue';
import { shellCopy } from '../../app/i18n/shell';
import { tracksCopy } from '../../app/i18n/tracks';
import TracksPage from '../../app/pages/app/tracks/index.vue';
import {
  failed as projectFailed,
  fakeApi,
  ok as projectOk,
  project,
} from '../projects/fixtures';
import {
  click,
  inDocument,
  submitDialog,
  typeInto,
} from '../projects/page-support';
import { browser, resetBrowser, serveMe } from '../support/account';
import { registerCapabilities } from '../support/capabilities';
import { setSiteLocale } from '../support/locale';
import { settle } from '../support/settle';
import { entry, failed, fakeTracksApi, ok, page } from './fixtures';

const fake = vi.hoisted(() => ({
  tracks: null as unknown,
  projects: null as unknown,
}));
vi.mock('../../app/composables/tracksApi', async (importOriginal) => ({
  ...await importOriginal<typeof import('../../app/composables/tracksApi')>(),
  createTracksApi: () => fake.tracks,
}));
vi.mock('../../app/composables/projectsApi', async (importOriginal) => ({
  ...await importOriginal<
    typeof import('../../app/composables/projectsApi')>(),
  createProjectsApi: () => fake.projects,
}));
const reload = vi.hoisted(() => vi.fn());
mockNuxtImport('navigateTo', () => vi.fn());
mockNuxtImport('reloadNuxtApp', () => reload);
registerCapabilities();
serveMe();

const copy = tracksCopy.en;
const ITEM = entry({ body: 'Text' });
const LEAVE = 'Discard unsaved changes?';
const SIGN_IN = '[role="dialog"] a[href="/login"][target="_blank"]';
const mounted: { unmount: () => void }[] = [];
let tracks: ReturnType<typeof fakeTracksApi>;
let projects: ReturnType<typeof fakeApi>;

async function mountPage() {
  const wrapper = await mountSuspended(TracksPage, {
    route: '/app/tracks', attachTo: document.body,
  });
  mounted.push(wrapper);
  await settle();
  return wrapper;
}

interface Dialog {
  readonly name: string;
  readonly open: (wrapper: Awaited<ReturnType<typeof mountPage>>)
  => Promise<void>;
  readonly type: () => Promise<void>;
  readonly kept: () => unknown;
  readonly typed: unknown;
  readonly loseSession: () => void;
}

const field = (selector: string) =>
  document.body.querySelector<HTMLInputElement>(selector)?.value;

async function emitFromList(
  wrapper: Awaited<ReturnType<typeof mountPage>>,
  event: 'start' | 'add',
): Promise<void> {
  wrapper.getComponent(TrackList).vm.$emit(event as 'add', ITEM);
  await settle();
}

const dialogs: readonly Dialog[] = [
  {
    name: 'a new entry',
    open: async (wrapper) => {
      await wrapper.get('[data-testid="new-entry"]').trigger('click');
      await settle();
    },
    type: () => typeInto('#track-title', 'Half written'),
    kept: () => field('#track-title'),
    typed: 'Half written',
    loseSession: () => tracks.create.mockResolvedValue(failed('session-lost')),
  },
  {
    name: 'a project name',
    open: (wrapper) => emitFromList(wrapper, 'start'),
    type: () => typeInto('#track-project-name', 'Search service'),
    kept: () => field('#track-project-name'),
    typed: 'Search service',
    loseSession: () =>
      projects.create.mockResolvedValue(projectFailed('session-lost')),
  },
  {
    name: 'a technology that is not a chip yet',
    open: (wrapper) => emitFromList(wrapper, 'start'),
    type: () => typeInto('#track-project-technologies', 'Redis'),
    kept: () => field('#track-project-technologies'),
    typed: 'Redis',
    loseSession: () =>
      projects.create.mockResolvedValue(projectFailed('session-lost')),
  },
  {
    name: 'the choices for a project',
    open: (wrapper) => emitFromList(wrapper, 'add'),
    type: () => click('#track-add-text'),
    kept: () => document.body.querySelector('#track-add-text')
      ?.getAttribute('aria-checked'),
    typed: 'true',
    loseSession: () =>
      projects.replace.mockResolvedValue(projectFailed('session-lost')),
  },
];

beforeEach(() => {
  setSiteLocale('en');
  resetBrowser();
  reload.mockClear();
  vi.mocked(navigateTo).mockClear();
  tracks = fakeTracksApi();
  projects = fakeApi();
  tracks.list.mockResolvedValue(page([ITEM]));
  projects.list.mockResolvedValue(projectOk([project({
    linkedResumeIds: [],
  })]));
  fake.tracks = tracks;
  fake.projects = projects;
});

afterEach(() => {
  for (const wrapper of mounted.splice(0)) wrapper.unmount();
  document.body.innerHTML = '';
});

describe.each(dialogs)('$name in an open dialog', (dialog) => {
  async function typedDialog() {
    const wrapper = await mountPage();
    await dialog.open(wrapper);
    await dialog.type();
    expect(dialog.kept()).toBe(dialog.typed);
    return wrapper;
  }

  it('stays when the session ends', async () => {
    await typedDialog();
    browser.account = null;
    await useAuth().refresh();
    await settle();

    expect(navigateTo).not.toHaveBeenCalled();
    expect(dialog.kept()).toBe(dialog.typed);
  });

  it('asks before Escape closes it, and Keep editing keeps it', async () => {
    await typedDialog();
    inDocument('[role="dialog"] :is(input, select)').dispatchEvent(
      new KeyboardEvent(
        'keydown', { key: 'Escape', bubbles: true, cancelable: true }));
    await settle();

    expect(document.body.textContent).toContain(LEAVE);
    await click('[data-action="dialog-keep-editing"]');
    expect(dialog.kept()).toBe(dialog.typed);
  });

  it('asks before an outside click closes it', async () => {
    await typedDialog();
    await new Promise((resolve) => setTimeout(resolve, 0));
    inDocument('[data-slot="dialog-overlay"]').dispatchEvent(
      new PointerEvent('pointerdown', {
        bubbles: true, button: 0, cancelable: true,
      }));
    await settle();

    expect(document.body.textContent).toContain(LEAVE);
    expect(dialog.kept()).toBe(dialog.typed);
  });

  it('closes after Discard', async () => {
    await typedDialog();
    inDocument('[role="dialog"] :is(input, select)').dispatchEvent(
      new KeyboardEvent(
        'keydown', { key: 'Escape', bubbles: true, cancelable: true }));
    await settle();
    await click('[data-action="dialog-discard"]');
    await settle();

    expect(document.body.querySelector('[role="dialog"]')).toBeNull();
  });

  it('is held while another account signs in', async () => {
    await typedDialog();
    browser.account = 'bob';
    await useAuth().refresh();
    await settle();

    expect(reload).not.toHaveBeenCalled();
    expect(document.body.querySelector(
      '[role="dialog"] [data-testid="held-work-notice"]')).not.toBeNull();
    expect(dialog.kept()).toBe(dialog.typed);
  });

  it('offers sign-in in another tab when saving finds no session',
    async () => {
      await typedDialog();
      dialog.loseSession();
      await submitDialog();
      await settle();

      const link = inDocument(SIGN_IN);
      expect(link.textContent?.trim()).toBe(shellCopy.en.openSignIn);
      expect(link.getAttribute('rel')).toBe('noopener noreferrer');
      expect(navigateTo).not.toHaveBeenCalled();
    });
});

describe('an ended session with nothing held', () => {
  it('goes to sign in and back to the same filters', async () => {
    const wrapper = await mountSuspended(TracksPage, {
      route: '/app/tracks?kind=learning', attachTo: document.body,
    });
    mounted.push(wrapper);
    await settle();
    browser.account = null;
    await useAuth().refresh();
    await settle();

    expect(navigateTo).toHaveBeenCalledWith(
      '/login?next=%2Fapp%2Ftracks%3Fkind%3Dlearning');
  });
});

describe('leaving the diary', () => {
  const Outlet = defineComponent({
    render: () => h(NuxtPage),
  });

  it.each(dialogs)('asks before a route change drops $name',
    async (dialog) => {
      const outlet = await mountSuspended(Outlet, {
        route: '/app/tracks', attachTo: document.body,
      });
      mounted.push(outlet);
      await vi.waitFor(() => expect(
        outlet.find('[data-track-title]').exists()).toBe(true));
      await dialog.open(outlet as never);
      await dialog.type();

      void useRouter().push('/terms');
      await vi.waitFor(() => expect(document.body.textContent)
        .toContain(LEAVE));

      expect(useRoute().path).toBe('/app/tracks');
      expect(dialog.kept()).toBe(dialog.typed);
      await click('[data-action="tracks-stay"]');
      await settle();
      expect(dialog.kept()).toBe(dialog.typed);
    });

  it('opens a started project without asking', async () => {
    projects.create.mockResolvedValue(projectOk(project({ id: 'new' })));
    tracks.replace.mockResolvedValue(ok(entry({ projectId: 'new' })));
    const wrapper = await mountPage();
    await emitFromList(wrapper, 'start');
    await typeInto('#track-project-name', 'Search service');
    await submitDialog();
    await settle();

    expect(navigateTo).toHaveBeenCalledWith('/app/projects/new');
    expect(document.body.textContent).not.toContain(LEAVE);
  });
});

describe('deleting while an edit is held', () => {
  async function confirmDelete(edit: boolean) {
    const wrapper = await mountPage();
    await wrapper.get('[data-track-title]').trigger('click');
    await settle();
    if (edit) await typeInto('#track-title', 'Half written');
    await click('[data-action="track-dialog-delete"]');
    tracks.remove.mockResolvedValue(failed('session-lost'));
    await click('[data-action="track-delete-confirm"]');
    await settle();
  }

  it('says the session ended in the question and keeps the edit',
    async () => {
      await confirmDelete(true);

      expect(navigateTo).not.toHaveBeenCalled();
      const question = inDocument('[role="alertdialog"]');
      expect(question.textContent).toContain(copy.sessionLost);
      expect(question.querySelector('a[href="/login"][target="_blank"]'))
        .not.toBeNull();
      expect(document.body.textContent).not.toContain(LEAVE);
      expect(field('#track-title')).toBe('Half written');
    });

  it('goes to sign in and back when nothing is held', async () => {
    await confirmDelete(false);

    expect(navigateTo)
      .toHaveBeenCalledWith('/login?next=%2Fapp%2Ftracks');
  });
});

describe('adding to a project shown on resumes', () => {
  const resumes = vi.fn();
  const realFetch = globalThis.fetch;
  beforeEach(() => {
    projects.list.mockResolvedValue(projectOk([project({
      linkedResumeIds: ['resume-1'],
    })]));
    resumes.mockReset();
    vi.stubGlobal('fetch', vi.fn((
      input: RequestInfo | URL, init?: RequestInit,
    ) => String(input instanceof Request ? input.url : input)
      .endsWith('/api/v1/resumes')
      ? resumes()
      : realFetch(input, init)));
  });
  afterEach(() => vi.unstubAllGlobals());

  const submit = () =>
    inDocument<HTMLButtonElement>('[data-action="track-add-submit"]');

  it('waits for the resumes without calling it a failed save', async () => {
    resumes.mockReturnValue(new Promise(() => {}));
    await emitFromList(await mountPage(), 'add');
    await click('#track-add-text');

    expect(document.body.querySelector('[data-testid="track-add-error"]'))
      .toBeNull();
    expect(inDocument('[data-testid="track-add-checking"]').textContent)
      .toContain(copy.resumesChecking);
    expect(submit().disabled).toBe(true);
  });

  it('offers Retry when the resumes did not load and keeps the choice',
    async () => {
      resumes.mockImplementation(async () => new Response('{}', {
        status: 503, headers: { 'Content-Type': 'application/json' },
      }));
      await emitFromList(await mountPage(), 'add');
      await click('#track-add-text');
      await settle();

      const alert = inDocument('[data-testid="track-add-resumes-failed"]');
      expect(alert.textContent).toContain(copy.resumesFailed);
      expect(submit().disabled).toBe(true);

      resumes.mockImplementation(async () => new Response(
        JSON.stringify({ data: [] }), {
          status: 200,
          headers: {
            'Content-Type': 'application/json',
            'Cache-Control': 'no-store, no-transform',
            'X-Resume-Schema-Version': String(CURRENT_VERSION),
          },
        }));
      await click('[data-action="track-add-resumes-retry"]');
      await flushPromises();
      await settle();
      expect(submit().disabled).toBe(false);
      expect(inDocument('#track-add-text').getAttribute('aria-checked'))
        .toBe('true');
    });
});
