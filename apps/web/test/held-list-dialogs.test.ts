import {
  mockNuxtImport,
  mountSuspended,
  registerEndpoint,
} from '@nuxt/test-utils/runtime';
import { defineComponent, h } from 'vue';
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest';

import { CURRENT_VERSION } from '@aboutme/schema/released';
import { NuxtPage } from '#components';

import SessionLostDialog
  from '../app/components/editor/SessionLostDialog.vue';
import { shellCopy } from '../app/i18n/shell';
import {
  failed,
  fakeApi,
  ok,
  project,
  resumeSummary,
} from './projects/fixtures';
import {
  click,
  inDocument,
  submitDialog,
  typeInto,
} from './projects/page-support';
import { browser, resetBrowser, serveMe } from './support/account';
import { registerCapabilities } from './support/capabilities';
import { setSiteLocale } from './support/locale';
import { settle } from './support/settle';

const fake = vi.hoisted(() => ({ api: null as unknown }));
vi.mock('../app/composables/projectsApi', async (importOriginal) => ({
  ...await importOriginal<typeof import('../app/composables/projectsApi')>(),
  createProjectsApi: () => fake.api,
}));
mockNuxtImport('navigateTo', () => vi.fn());
registerCapabilities();
serveMe();
registerEndpoint('/api/v1/review-counts', () => ({ data: [] }));
const realFetch = globalThis.fetch;
async function answer(
  input: RequestInfo | URL,
  init?: RequestInit,
): Promise<Response> {
  if (
    !(input instanceof Request)
    || new URL(input.url).pathname !== '/api/v1/resumes'
  ) return realFetch(input, init);
  return new Response(JSON.stringify({ data: [resumeSummary('resume-1')] }), {
    status: 200,
    headers: {
      'Content-Type': 'application/json',
      'Cache-Control': 'no-store, no-transform',
      'X-Resume-Schema-Version': String(CURRENT_VERSION),
    },
  });
}

const Outlet = defineComponent({
  render: () => h(NuxtPage),
});
const mounted: { unmount: () => void }[] = [];
let api: ReturnType<typeof fakeApi>;

async function openPage(route: string, ready: string) {
  const outlet = await mountSuspended(Outlet, {
    route, attachTo: document.body,
  });
  mounted.push(outlet);
  await vi.waitFor(() => expect(outlet.find(ready).exists()).toBe(true));
  return outlet;
}

const forms = [
  {
    name: 'a new project',
    path: '/app/projects',
    open: async () => {
      const page = await openPage(
        '/app/projects', '[data-testid="new-project"]');
      await page.get('[data-testid="new-project"]').trigger('click');
      await settle();
    },
    input: '#project-create-name',
  },
  {
    name: 'a new resume',
    path: '/app/resumes',
    open: async () => {
      const page = await openPage(
        '/app/resumes', '[data-testid="create-resume"]');
      await page.get('[data-testid="create-resume"]').trigger('click');
      await settle();
    },
    input: '[role="dialog"] input[name="title"]',
  },
] as const;

const value = (selector: string) =>
  document.body.querySelector<HTMLInputElement>(selector)?.value;

beforeEach(() => {
  setSiteLocale('en');
  resetBrowser();
  vi.stubGlobal('fetch', vi.fn(answer));
  vi.mocked(navigateTo).mockClear();
  api = fakeApi();
  api.list.mockResolvedValue(ok([project()]));
  fake.api = api;
});

afterEach(() => {
  for (const wrapper of mounted.splice(0)) wrapper.unmount();
  document.body.innerHTML = '';
  vi.unstubAllGlobals();
});

describe.each(forms)('the typed name of $name', (form) => {
  it('stays when the session ends', async () => {
    await form.open();
    await typeInto(form.input, 'Typed name');
    browser.account = null;
    await useAuth().refresh();
    await settle();

    expect(navigateTo).not.toHaveBeenCalled();
    expect(value(form.input)).toBe('Typed name');
  });

  it('is asked about before Escape or a route change drops it',
    async () => {
      await form.open();
      await typeInto(form.input, 'Typed name');
      inDocument(form.input).dispatchEvent(new KeyboardEvent('keydown', {
        key: 'Escape', bubbles: true, cancelable: true,
      }));
      await settle();
      await click('[data-action="dialog-keep-editing"]');
      expect(value(form.input)).toBe('Typed name');

      void useRouter().push('/terms');
      await vi.waitFor(() => expect(document.body.querySelector(
        '[data-action="project-leave-stay"]')).not.toBeNull());
      await click('[data-action="project-leave-stay"]');
      await settle();
      expect(useRoute().path).toBe(form.path);
      expect(value(form.input)).toBe('Typed name');
    });

  it('returns to the list after sign-in once nothing is held', async () => {
    await form.open();
    await typeInto(form.input, 'Typed name');
    browser.account = null;
    await useAuth().refresh();
    await settle();
    inDocument(form.input).dispatchEvent(new KeyboardEvent('keydown', {
      key: 'Escape', bubbles: true, cancelable: true,
    }));
    await settle();
    await click('[data-action="dialog-discard"]');
    await settle();

    expect(navigateTo).toHaveBeenCalledWith(
      `/login?next=${encodeURIComponent(form.path)}`);
  });
});

describe('a title typed on the new resume page', () => {
  const input = '[data-action="new-resume-title"]';
  const path = '/app/new?template=classic-serif';

  async function typed() {
    await openPage(path, input);
    await typeInto(input, 'Typed name');
  }

  it('is asked about before a route change drops it', async () => {
    await typed();
    void useRouter().push('/terms');
    await vi.waitFor(() => expect(document.body.querySelector(
      '[data-action="project-leave-stay"]')).not.toBeNull());
    await click('[data-action="project-leave-stay"]');
    await settle();

    expect(useRoute().path).toBe('/app/new');
    expect(value(input)).toBe('Typed name');
  });

  it('stays on the page, with a way to sign in, when the session ends',
    async () => {
      await typed();
      browser.account = null;
      await useAuth().refresh();
      await settle();
      expect(navigateTo).not.toHaveBeenCalled();
      expect(value(input)).toBe('Typed name');

      await click('[data-action="create-from-start"]');
      await settle();
      expect(inDocument('main a[href="/login"][target="_blank"]'))
        .not.toBeNull();
    });
});

describe('a lost session', () => {
  it('offers sign-in beside a typed project name', async () => {
    api.create.mockResolvedValue(failed('session-lost'));
    await forms[0].open();
    await typeInto('#project-create-name', 'Typed name');
    await submitDialog();
    await settle();

    const link = inDocument('[role="dialog"] a[href="/login"]');
    expect(link.getAttribute('target')).toBe('_blank');
    expect(link.textContent?.trim()).toBe(shellCopy.en.openSignIn);
  });

  it('opens a created project without asking', async () => {
    api.create.mockResolvedValue(ok(project({ id: 'created' })));
    await forms[0].open();
    await typeInto('#project-create-name', 'Typed name');
    await submitDialog();
    await settle();

    expect(navigateTo).toHaveBeenCalledWith('/app/projects/created');
    void useRouter().push('/terms');
    await vi.waitFor(() => expect(useRoute().path).toBe('/terms'));
  });

  it('comes back to the resume after its edits are discarded',
    async () => {
      const discard = vi.fn();
      mounted.push(await mountSuspended(SessionLostDialog, {
        route: '/app/resumes/resume-1',
        props: { open: true, actions: { discard } as never },
      }));
      await settle();
      await click('[data-action="discard-and-sign-in"]');

      expect(discard).toHaveBeenCalledOnce();
      expect(navigateTo).toHaveBeenCalledWith(
        '/login?next=%2Fapp%2Fresumes%2Fresume-1');
    });
});
