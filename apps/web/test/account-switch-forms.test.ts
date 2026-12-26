import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest';
import {
  mockNuxtImport,
  mountSuspended,
  registerEndpoint,
} from '@nuxt/test-utils/runtime';
import { flushPromises } from '@vue/test-utils';
import { ref } from 'vue';
import ConfirmDialog from '../app/components/app/ConfirmDialog.vue';
import ProposalAllDialog from
  '../app/components/editor/proposals/ProposalAllDialog.vue';
import FeedbackReportDialog from
  '../app/components/editor/feedback/FeedbackReportDialog.vue';
import ProjectDuplicateDialog from
  '../app/components/editor/forms/ProjectDuplicateDialog.vue';
import ProjectLeaveDialog from
  '../app/components/projects/ProjectLeaveDialog.vue';
import ProjectReleaseDialog from
  '../app/components/projects/ProjectReleaseDialog.vue';
import ProjectTechnologies from
  '../app/components/projects/ProjectTechnologies.vue';
import EvidenceDisconnectDialog from
  '../app/components/settings/EvidenceDisconnectDialog.vue';
import TrackAddToProjectDialog from
  '../app/components/tracks/TrackAddToProjectDialog.vue';
import TrackToProjectDialog from
  '../app/components/tracks/TrackToProjectDialog.vue';
import { holdsUnsavedWork } from
  '../app/composables/useUnsavedNavigationGuard';
import { projectsCopy } from '../app/i18n/projects';
import { tracksCopy } from '../app/i18n/tracks';
import ReviewPage from '../app/pages/app/review/[slug].vue';
import TracksPage from '../app/pages/app/tracks/index.vue';
import { project } from './projects/fixtures';
import * as reviews from './shared-review/support';
import { browser, resetBrowser, serveMe } from './support/account';
import { registerCapabilities } from './support/capabilities';
import { setSiteLocale } from './support/locale';
import { settle } from './support/settle';
import { entry, fakeTracksApi, ok } from './tracks/fixtures';

const reload = vi.hoisted(() => vi.fn());
const fake = vi.hoisted(() => ({
  tracks: null as unknown,
  reviews: null as unknown,
}));
registerCapabilities();
mockNuxtImport('navigateTo', () => vi.fn());
mockNuxtImport('reloadNuxtApp', () => reload);
vi.mock('../app/composables/tracksApi', async (importOriginal) => ({
  ...await importOriginal<typeof import('../app/composables/tracksApi')>(),
  createTracksApi: () => fake.tracks,
}));
vi.mock('../app/composables/sharedReviewApi', async (importOriginal) => ({
  ...await importOriginal<
    typeof import('../app/composables/sharedReviewApi')>(),
  createSharedReviewApi: () => fake.reviews,
}));
registerEndpoint('/api/v1/projects', () => ({ data: { projects: [] } }));
serveMe();

const mounted: { unmount: () => void }[] = [];
const notice = '[data-testid="held-work-notice"]';

async function mount(
  component: Parameters<typeof mountSuspended>[0],
  options: Parameters<typeof mountSuspended>[1],
) {
  const wrapper = await mountSuspended(component, {
    attachTo: document.body,
    ...options,
  });
  mounted.push(wrapper);
  await settle();
  return wrapper;
}

async function type(selector: string, value: string): Promise<void> {
  const input = document.body
    .querySelector<HTMLInputElement | HTMLTextAreaElement>(selector)!;
  input.value = value;
  input.dispatchEvent(new Event('input', { bubbles: true }));
  await flushPromises();
}

function click(selector: string): void {
  document.body.querySelector<HTMLElement>(selector)!.click();
}

const controller = () => ({
  library: ref([project(), project({ id: 'project-2' })]),
  loaded: ref(true),
  loadFailed: ref(false),
  resumes: ref([]),
  busy: ref(false),
  startNotice: ref(null),
  addNotice: ref(null),
}) as never;

beforeEach(() => {
  setSiteLocale('en');
  resetBrowser();
  reload.mockClear();
  fake.tracks = fakeTracksApi();
});

afterEach(() => {
  for (const wrapper of mounted.splice(0)) wrapper.unmount();
});

describe('typed text is held work', () => {
  it('in a project started from an entry', async () => {
    await mount(TrackToProjectDialog, {
      props: {
        entry: entry(),
        controller: controller(),
        copy: tracksCopy.en,
        locale: 'en',
      },
    });
    expect(holdsUnsavedWork()).toBe(false);

    await type('#track-project-name', 'Search');

    expect(holdsUnsavedWork()).toBe(true);
  });

  it('in a project chosen for an entry', async () => {
    await mount(TrackAddToProjectDialog, {
      props: {
        entry: entry(),
        controller: controller(),
        copy: tracksCopy.en,
        locale: 'en',
      },
    });
    expect(holdsUnsavedWork()).toBe(false);

    const select = document.body
      .querySelector<HTMLSelectElement>('#track-add-project')!;
    select.value = 'project-1';
    select.dispatchEvent(new Event('change', { bubbles: true }));
    await flushPromises();

    expect(holdsUnsavedWork()).toBe(true);
  });

  it('in a technology that is not added yet', async () => {
    await mount(ProjectTechnologies, {
      props: { id: 'technologies', modelValue: [], copy: projectsCopy.en },
    });
    expect(holdsUnsavedWork()).toBe(false);

    await type('[data-testid="project-technology-input"]', 'Rust');

    expect(holdsUnsavedWork()).toBe(true);
  });

  it('but not in an address an assistant proposed', async () => {
    await mount(ProjectReleaseDialog, {
      props: {
        open: true,
        kind: 'address',
        project: project(),
        proposedSlug: 'proposed-address',
        copy: projectsCopy.en,
        action: {
          state: { value: { kind: 'idle' } },
          reset: () => {},
        } as never,
      },
    });
    expect(holdsUnsavedWork()).toBe(false);

    await type('input', 'typed-address');

    expect(holdsUnsavedWork()).toBe(true);
  });
});

describe('a form that is open when another account signs in', () => {
  it('keeps a typed track entry and saves it once for its owner', async () => {
    const api = fakeTracksApi();
    api.create.mockResolvedValue(ok(entry()));
    fake.tracks = api;
    await mount(TracksPage, { route: '/app/tracks' });
    click('[data-testid="new-entry"]');
    await settle();
    expect(holdsUnsavedWork()).toBe(false);
    await type('#track-title', 'Indexing');
    expect(holdsUnsavedWork()).toBe(true);
    browser.account = 'bob';
    await useAuth().refresh();
    await settle();

    expect(reload).not.toHaveBeenCalled();
    expect(document.body.querySelector(`[role="dialog"] ${notice}`))
      .not.toBeNull();
    const save = document.body
      .querySelector<HTMLElement>('[data-action="track-save"]')!;
    expect(save.getAttribute('aria-disabled')).toBe('true');
    expect(document.getElementById(save.getAttribute('aria-describedby')!)
      ?.textContent).toContain('signed in to another account');
    const scroll = vi.spyOn(document.body.querySelector(
      `[role="dialog"] ${notice} p`)!, 'scrollIntoView');
    document.body.querySelector<HTMLElement>('#track-title')!.focus();
    save.click();
    await settle();
    expect(scroll).toHaveBeenCalledOnce();
    save.focus();
    expect(document.activeElement).toBe(save);
    save.click();
    await settle();
    expect(scroll).toHaveBeenCalledTimes(2);
    expect(document.activeElement).toBe(document.body.querySelector(
      `${notice} [data-testid="account-changed-sign-in"]`));
    expect(api.create).not.toHaveBeenCalled();
    expect(document.body.querySelector('[data-testid="track-notice"]'))
      .toBeNull();

    browser.account = 'ada';
    browser.generation = 2;
    click('[data-action="track-save"]');
    await settle();

    expect(api.create).toHaveBeenCalledOnce();
    expect(api.create.mock.calls[0]).toMatchObject([
      { title: 'Indexing' }, expect.any(String), 'csrf-ada-2',
    ]);
    expect(document.body.querySelector('#track-title')).toBeNull();
  });

  it.each([
    ['start a project', TrackToProjectDialog, 'track-project-create'],
    ['add to a project', TrackAddToProjectDialog, 'track-add-submit'],
  ] as const)('says why the action to %s is off',
    async (_name, component, action) => {
      await mount(component, { props: {
        entry: entry(), controller: controller(), copy: tracksCopy.en,
        locale: 'en',
      } });
      const submit = document.body
        .querySelector(`[data-action="${action}"]`)!;
      expect(submit.getAttribute('aria-describedby')).toBeNull();

      useState('aboutme-account-pin').value = 'ada';
      useState('aboutme-account-seen').value = 'bob';
      await flushPromises();

      expect(submit.getAttribute('aria-disabled')).toBe('true');
      expect(document.getElementById(
        submit.getAttribute('aria-describedby')!)?.textContent)
        .toContain('signed in to another account');
    });

  it('keeps typed feedback and sends it once for its writer', async () => {
    const save = vi.fn(async (..._args: unknown[]) =>
      reviews.ok(reviews.written()));
    fake.reviews = reviews.fakeApi({ save } as never);
    const wrapper = await mount(ReviewPage, {
      route: '/app/review/sample-person',
    });
    expect(holdsUnsavedWork()).toBe(false);
    await wrapper.get('textarea').setValue('Good start');
    expect(holdsUnsavedWork()).toBe(true);
    browser.account = 'bob';
    await useAuth().refresh();
    await settle();
    expect(reload).not.toHaveBeenCalled();

    const send = () => wrapper.get('[data-action="review-send"]')
      .trigger('click');
    for (let tries = 0; tries < 2; tries += 1) {
      wrapper.get<HTMLElement>('[data-review-overall]').element.focus();
      await send();
      await settle();
      expect(save).not.toHaveBeenCalled();
      expect(document.activeElement?.closest('[data-review-actions]'))
        .not.toBeNull();
    }
    const kept = wrapper.get(`[data-review-actions] ${notice}`);
    expect(kept.text()).toContain('ada@example.com');
    expect(kept.text()).toContain('bob@example.com');

    browser.account = 'ada';
    browser.generation = 2;
    await send();
    await settle();

    expect(wrapper.find(notice).exists()).toBe(false);
    expect(save).toHaveBeenCalledOnce();
    expect(save.mock.calls[0]!.at(-1)).toBe('csrf-ada-2');
    expect(wrapper.find('[data-banner="saved"]').exists()).toBe(true);
  });
});

describe('a dialog that covers the notice', () => {
  const copy = projectsCopy.en;
  it.each([
    ['a confirmation', ConfirmDialog, {
      open: true, title: 'Delete', confirmLabel: 'Delete',
    }],
    ['the leave question', ProjectLeaveDialog, { open: true, copy }],
    ['the evidence question', EvidenceDisconnectDialog, {
      open: true,
      title: 'Disconnect',
      keepLabel: 'Keep',
      removeLabel: 'Remove',
      cancelLabel: 'Cancel',
    }],
    ['the review of all changes', ProposalAllDialog, {
      dialog: { kind: 'reject', proposalId: 'p1', phase: 'confirm' },
      proposal: undefined,
      publicLink: null,
      blocked: false,
      offline: false,
      locked: false,
    }],
    ['the feedback report', FeedbackReportDialog, {
      reviewId: 'review-1', locale: 'en',
    }],
    ['the duplicate question', ProjectDuplicateDialog, {
      open: true,
      title: 'Duplicate',
      question: 'Link it?',
      cancelLabel: 'Cancel',
      addLabel: 'Add',
      linkLabel: 'Link',
    }],
  ] as const)('shows it in %s', async (_name, component, props) => {
    await mount(component as never, { props: props as never });
    expect(document.body.querySelector(notice)).toBeNull();
    useState('aboutme-account-pin').value = 'ada';
    useState('aboutme-account-seen').value = 'bob';
    await flushPromises();

    const shown = document.body.querySelector(notice);
    expect(shown?.closest('[role="dialog"], [role="alertdialog"]'))
      .not.toBeNull();
    expect(shown?.textContent).toContain('Reloading discards unsaved work');
  });
});
