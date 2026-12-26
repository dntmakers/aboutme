import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest';
import {
  mockNuxtImport,
  mountSuspended,
  registerEndpoint,
} from '@nuxt/test-utils/runtime';
import { flushPromises } from '@vue/test-utils';
import { ref } from 'vue';
import ConnectedAgents from '../app/components/settings/ConnectedAgents.vue';
import { useProjectList } from '../app/composables/useProjects';
import { useReceivedReviews } from '../app/composables/useReceivedReviews';
import { useReviewCounts } from '../app/composables/useReviewCounts';
import { useSkillEvidence } from '../app/composables/useSkillEvidence';
import { useTrackProjects } from '../app/composables/useTrackProjects';
import { useTrackList } from '../app/composables/useTracks';
import ReviewsPage from '../app/pages/app/reviews.vue';
import * as projects from './projects/fixtures';
import * as reviews from './shared-review/support';
import * as skills from './skills/fixtures';
import {
  browser,
  resetBrowser,
  serveMe,
  serveWrite,
} from './support/account';
import {
  inAccountPage,
  leaveAccountPages,
  switchTo,
} from './support/account-page';
import { registerCapabilities } from './support/capabilities';
import { setSiteLocale } from './support/locale';
import { settle } from './support/settle';
import * as tracks from './tracks/fixtures';

const reload = vi.hoisted(() => vi.fn());
const fake = vi.hoisted(() => ({ reviews: null as unknown }));
registerCapabilities();
mockNuxtImport('navigateTo', () => vi.fn());
mockNuxtImport('reloadNuxtApp', () => reload);
vi.mock('../app/composables/sharedReviewApi', async (importOriginal) => ({
  ...await importOriginal<
    typeof import('../app/composables/sharedReviewApi')>(),
  createSharedReviewApi: () => fake.reviews,
}));
serveMe();

type Auth = ReturnType<typeof useAuth>;

interface List {
  readonly load?: () => unknown;
  readonly read: { readonly mock: { readonly calls: readonly unknown[] } };
  readonly again: () => unknown;
  readonly shown: () => unknown;
  readonly ready?: () => boolean;
}

const mine = <T>(make: (id: string) => T) =>
  vi.fn(async () => make(browser.account ?? 'none'));

function trackList(auth: Auth): List {
  const list = mine((id) => tracks.page(
    [tracks.entry({ id })], { nextCursor: 'next' }));
  const controller = useTrackList(ref({}), {
    auth, api: { ...tracks.fakeTracksApi(), list },
  });
  return {
    read: list,
    again: async () => {
      await controller.retry();
      await controller.showMore();
    },
    shown: () => controller.entries.value.map((item) => item.id),
    ready: () => controller.view.value === 'ready',
  };
}

function trackLibrary(auth: Auth): List {
  const list = mine((id) => projects.ok([projects.project({ id })]));
  const controller = useTrackProjects({ upsert: vi.fn() }, {
    auth,
    api: tracks.fakeTracksApi(),
    projects: { ...projects.fakeApi(), list },
    linker: { resumes: vi.fn(), link: vi.fn() },
  });
  return {
    load: () => controller.load(),
    read: list,
    again: () => controller.load(),
    shown: () => controller.library.value.map((item) => item.id),
  };
}

function projectList(auth: Auth): List {
  const list = mine((id) => projects.ok([projects.project({ id })]));
  const controller = useProjectList(ref('en'), {
    auth, api: { ...projects.fakeApi(), list },
  });
  return {
    read: list,
    again: () => controller.retry(),
    shown: () => controller.items.value.map((item) => item.id),
    ready: () => controller.view.value.kind === 'ready',
  };
}

function skillPage(auth: Auth): List {
  const read = mine((id) => skills.ok(skills.evidence({
    resumes: [{ id, title: id, lng: 'en' }],
  })));
  const page = useSkillEvidence({ auth, api: { read } });
  return {
    read,
    again: () => page.reload(),
    shown: () => page.data.value?.resumes.map((item) => item.id),
    ready: () => page.view.value === 'ready',
  };
}

function receivedPanel(auth: Auth): List {
  const received = mine((id) => reviews.inbox([reviews.received(id)]));
  const panel = useReceivedReviews({
    resumeId: 'resume-1',
    auth,
    onSessionLost: vi.fn(),
    api: reviews.fakeApi({
      received,
      blocks: mine((id) => reviews.ok(
        [{ id, name: id, createdAt: '2026-12-01T00:00:00Z' }])),
    }),
  });
  return {
    load: () => panel.load(),
    read: received,
    again: () => panel.retry(),
    shown: () => [
      ...new Set([...panel.reviews.value, ...panel.blocks.value]
        .map((item) => item.id)),
    ],
    ready: () => panel.view.value === 'ready',
  };
}

function reviewCounts(): List {
  const counts = mine((id) => reviews.ok(
    [{ resumeId: id, total: 1, unseen: 1 }]));
  const controller = useReviewCounts({
    api: reviews.fakeApi({ counts }),
    state: ref({ counts: {}, loadedAt: 0 }),
  });
  return {
    load: () => controller.refresh(),
    read: counts,
    again: () => controller.refresh(),
    shown: () => Object.keys(controller.state.value.counts),
  };
}

const lists: readonly (readonly [string, (auth: Auth) => List])[] = [
  ['tracks', trackList],
  ['the projects a track can join', trackLibrary],
  ['projects', projectList],
  ['skills', skillPage],
  ['received feedback', receivedPanel],
  ['feedback counts', reviewCounts],
];

beforeEach(() => {
  resetBrowser();
  setSiteLocale('en');
  reload.mockClear();
});

afterEach(leaveAccountPages);

describe.each(lists)('%s while another account is signed in', (_n, make) => {
  it('keep the first account\'s rows and read nothing', async () => {
    const { auth, value } = await inAccountPage(make);
    await value.load?.();
    await flushPromises();
    expect(value.shown()).toEqual(['ada']);
    const reads = value.read.mock.calls.length;
    await switchTo(auth, 'bob');

    await value.again();
    await flushPromises();

    expect(value.read.mock.calls).toHaveLength(reads);
    expect(value.shown()).toEqual(['ada']);
    expect(value.ready?.() ?? true).toBe(true);
  });

  it('drop an answer that arrives after the switch', async () => {
    const { auth, value } = await inAccountPage(make);
    await value.load?.();
    await flushPromises();
    let release!: () => void;
    const gate = new Promise<void>((resolve) => {
      release = resolve;
    });
    const read = value.read as unknown as ReturnType<typeof vi.fn>;
    const answer = read.getMockImplementation()!;
    read.mockImplementationOnce(async () => {
      await gate;
      return answer();
    });
    const pending = value.again();
    await switchTo(auth, 'bob');
    release();
    await pending;
    await flushPromises();

    expect(value.shown()).toEqual(['ada']);
  });
});

describe('my feedback page while another account is signed in', () => {
  it('keeps its rows and never shows the other account\'s', async () => {
    const list = mine((id) => reviews.ok([reviews.summary(id)]));
    fake.reviews = reviews.fakeApi({ written: list });
    const wrapper = await mountSuspended(ReviewsPage, {
      route: '/app/reviews',
    });
    const { auth } = await inAccountPage(() => null);
    await settle();
    expect(wrapper.findAll('li')).toHaveLength(1);
    const reads = list.mock.calls.length;

    await switchTo(auth, 'bob');
    await settle();

    expect(wrapper.findAll('li')).toHaveLength(1);
    expect(list.mock.calls).toHaveLength(reads);
    expect(wrapper.find('[data-testid="reviews-unavailable"]').exists())
      .toBe(false);
    wrapper.unmount();
  });
});

describe('connected assistants while another account is signed in', () => {
  const grant = {
    id: 'grant-1',
    clientName: 'Assistant',
    clientKind: 'dcr',
    clientHost: null,
    connected: false,
    scopes: ['tracks:read'],
    createdAt: '2026-09-01T09:00:00Z',
    lastUsedAt: null,
  };
  let reads = 0;
  registerEndpoint('/api/v1/me/agents', () => {
    reads += 1;
    return { data: { grants: browser.accepted.length > 0 ? [] : [grant] } };
  });
  serveWrite('/api/v1/me/agents/grant-1', 'DELETE');

  const confirm = () => document.body.querySelector<HTMLElement>(
    '[data-action="agent-revoke-confirm"]');

  async function openWithdraw() {
    const { auth } = await inAccountPage(() => null);
    const wrapper = await mountSuspended(ConnectedAgents, {
      attachTo: document.body,
    });
    await settle();
    await wrapper.get('[data-testid="agent-revoke"]').trigger('click');
    await settle();
    reads = 0;
    return { auth, wrapper };
  }

  it('withdraws nothing, says why and keeps the question open', async () => {
    const { wrapper } = await openWithdraw();
    browser.beforeWrite = () => {
      browser.account = 'bob';
    };

    confirm()!.click();
    await settle();

    expect(browser.accepted).toEqual([]);
    expect(browser.sent).toEqual(['csrf-ada-1']);
    expect(reads).toBe(0);
    expect(wrapper.find('[data-testid="agents-error"]').exists()).toBe(false);
    expect(document.body.querySelector(
      '[role="alertdialog"] [data-testid="held-work-notice"]')?.textContent)
      .toContain('sign in again as ada@example.com');
    wrapper.unmount();
  });

  it('withdraws once after the owner returns', async () => {
    const { auth, wrapper } = await openWithdraw();
    await switchTo(auth, 'bob');
    confirm()!.click();
    await settle();
    expect(browser.sent).toEqual([]);
    browser.account = 'ada';
    browser.generation = 2;

    confirm()!.click();
    await settle();

    expect(browser.sent).toEqual(['csrf-ada-2']);
    expect(confirm()).toBeNull();
    wrapper.unmount();
  });
});
