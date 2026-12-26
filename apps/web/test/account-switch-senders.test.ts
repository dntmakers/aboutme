import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest';
import { mockNuxtImport } from '@nuxt/test-utils/runtime';
import { flushPromises } from '@vue/test-utils';
import { onScopeDispose, ref, shallowRef } from 'vue';
import { useProjectProposals } from '../app/composables/useProjectProposals';
import { useReceivedReviews } from '../app/composables/useReceivedReviews';
import { useSharedReview } from '../app/composables/useSharedReview';
import { useTrackProjects } from '../app/composables/useTrackProjects';
import { useTrackDelete, useTrackEditor } from '../app/composables/useTracks';
import { useWrittenReviews } from '../app/composables/useWrittenReviews';
import { createHistoryController } from '../app/editor/historyController';
import { createProposalsController } from '../app/editor/proposalsController';
import { createPublishController } from '../app/editor/publishController';
import { useResumeStore } from '../app/stores/resumes';
import { acceptedFixture } from './editor/fixture';
import * as history from './editor/history/support';
import * as proposals from './editor/proposals/support';
import * as projects from './projects/fixtures';
import * as reviews from './shared-review/support';
import { browser, resetBrowser, serveMe } from './support/account';
import {
  inAccountPage,
  leaveAccountPages,
  switchTo,
} from './support/account-page';
import * as tracks from './tracks/fixtures';

const reload = vi.hoisted(() => vi.fn());
mockNuxtImport('navigateTo', () => vi.fn());
mockNuxtImport('reloadNuxtApp', () => reload);
serveMe();

type Auth = ReturnType<typeof useAuth>;

interface Sender {
  readonly act: () => unknown;
  readonly tokens: () => readonly unknown[];
  readonly complaints: () => readonly unknown[];
  readonly prepare?: () => unknown;
}

const REVIEW_REJECTED = reviews.failed(403, 'csrf_rejected');
const PROJECT_REJECTED = { kind: 'failed', failure: 'csrf-rejected' } as const;
const EDITOR_REJECTED = { kind: 'csrf-rejected' } as const;

let rejectOnce = false;

function answer<R, F>(value: R, rejected: F) {
  return vi.fn(async (..._args: unknown[]): Promise<R | F> => {
    if (!rejectOnce) return value;
    rejectOnce = false;
    browser.account = 'bob';
    return rejected;
  });
}

const lastArguments = (
  write: { readonly mock: { readonly calls: readonly unknown[][] } },
) => () => write.mock.calls.map((call) => call.at(-1));

function trackEditor(auth: Auth): Sender {
  const create = answer(tracks.ok(tracks.entry()), PROJECT_REJECTED);
  const editor = useTrackEditor(
    { upsert: vi.fn(), drop: vi.fn() }, vi.fn(),
    { auth, api: { ...tracks.fakeTracksApi(), create } as never,
      now: () => tracks.NOW },
  );
  editor.show(null);
  editor.draft.value.title = 'Indexing';
  return {
    act: () => editor.save(),
    tokens: lastArguments(create),
    complaints: () => [editor.notice.value],
  };
}

function trackDelete(auth: Auth): Sender {
  const remove = answer(tracks.ok(null), PROJECT_REJECTED);
  const navigate = vi.fn();
  const remover = useTrackDelete(
    { upsert: vi.fn(), drop: vi.fn() }, vi.fn(),
    { auth, navigate, api: { ...tracks.fakeTracksApi(), remove } as never },
  );
  remover.request(tracks.entry());
  return {
    act: () => remover.confirm(),
    tokens: lastArguments(remove),
    complaints: () => [remover.error.value, ...navigate.mock.calls],
  };
}

function trackProjects(auth: Auth) {
  const replaceTrack = answer(tracks.ok(tracks.entry()), PROJECT_REJECTED);
  const create = answer(projects.ok(projects.project()), PROJECT_REJECTED);
  const list = vi.fn(async () => projects.ok([projects.project()]));
  const read = vi.fn(async () => tracks.ok(tracks.entry()));
  const controller = useTrackProjects({ upsert: vi.fn() }, {
    auth,
    navigate: vi.fn(),
    linker: { resumes: vi.fn(), link: vi.fn() },
    api: {
      ...tracks.fakeTracksApi(), read, replace: replaceTrack,
    } as never,
    projects: { ...projects.fakeApi(), create, list } as never,
  });
  const complaints = () =>
    [controller.startNotice.value, controller.addNotice.value];
  return { controller, create, replaceTrack, complaints };
}

function startProject(auth: Auth): Sender {
  const { controller, create, complaints } = trackProjects(auth);
  return {
    act: () => controller.start(tracks.entry(), {
      defaultLanguage: 'en', text: { en: { name: 'Indexing' } },
    }),
    tokens: lastArguments(create),
    complaints,
  };
}

function addToProject(auth: Auth): Sender {
  const { controller, replaceTrack, complaints } = trackProjects(auth);
  return {
    prepare: () => controller.load(),
    act: () => controller.add(tracks.entry(), 'project-1', {
      technologies: false, text: false, language: 'en',
    }),
    tokens: lastArguments(replaceTrack),
    complaints,
  };
}

function linkAgain(auth: Auth): Sender {
  const { controller, replaceTrack, complaints } = trackProjects(auth);
  controller.unlinked.value = {
    kind: 'created',
    name: 'Shop site',
    entryId: tracks.entry().id,
    projectId: 'project-1',
  };
  return {
    act: () => controller.linkAgain(),
    tokens: lastArguments(replaceTrack),
    complaints,
  };
}

function projectProposal(
  kind: 'update' | 'delete',
  act: 'accept' | 'reject',
) {
  return (auth: Auth): Sender => {
    const write = answer({ kind: 'done' }, EDITOR_REJECTED);
    const onSessionLost = vi.fn();
    const onProjectMissing = vi.fn();
    const state = useProjectProposals({
      auth,
      projectId: 'project-1',
      project: () => projects.project(),
      blocked: () => false,
      enabled: ref(true),
      providerLogin: ref(false),
      projects: {} as never,
      api: {
        write,
        list: vi.fn(async () => browser.account === 'ada'
          ? {
              kind: 'ok',
              value: {
                revision: '3',
                current: {},
                publishedResumeIds: [],
                proposals: [{
                  id: 'p1',
                  sequence: 1,
                  kind,
                  status: 'pending',
                  proposed: kind === 'delete' ? null : { slug: 'shop-site' },
                }],
              },
            }
          : { kind: 'not-found' }),
      } as never,
      onAccepted: vi.fn(),
      onDeleted: vi.fn(),
      onProjectStale: vi.fn(),
      onProjectMissing,
      onSessionLost,
    });
    return {
      act: async () => {
        await state[act]('p1');
        if (kind === 'delete' && act === 'accept') {
          await state.dialogAction.start('delete', projects.project());
        }
      },
      tokens: lastArguments(write),
      complaints: () => [
        state.cards.value.p1?.alert ?? null,
        ...onSessionLost.mock.calls,
        ...onProjectMissing.mock.calls,
      ],
    };
  };
}

function editorProposal(act: 'accept' | 'reject') {
  return (auth: Auth): Sender => {
    const fake = proposals.fakeDeps([
      proposals.apiProposal('p1', [proposals.apiChange('c1')]),
    ]);
    const write = answer({ kind: 'done' }, EDITOR_REJECTED);
    const controller = createProposalsController({
      ...fake.deps, auth, api: { ...fake.api, write } as never,
    });
    controller.start();
    return {
      act: () => controller[act]('p1', 'c1'),
      tokens: lastArguments(write),
      complaints: () => [controller.cards.value.c1?.alert ?? null],
    };
  };
}

function versionDelete(auth: Auth): Sender {
  const write = answer({ kind: 'done' }, EDITOR_REJECTED);
  const api = { ...history.fakeApi([history.item('v1')]), write } as never;
  const { deps } = history.fakeDeps(api);
  const controller = createHistoryController({ ...deps, auth });
  controller.open();
  return {
    prepare: () => controller.select('v1'),
    act: async () => {
      controller.openDelete();
      await controller.confirmDelete();
    },
    tokens: lastArguments(write),
    complaints: () => [controller.remove.value?.phase ?? null],
  };
}

function publishing(auth: Auth): Sender {
  const accepted = acceptedFixture();
  const store = useResumeStore();
  store.initialize(accepted);
  const dispatch = answer(
    { kind: 'accepted', resume: accepted }, EDITOR_REJECTED);
  const controller = createPublishController({
    resumeId: accepted.metadata.id,
    store,
    auth,
    coordinator: { flush: vi.fn(), completeRead: vi.fn() } as never,
    api: { dispatch } as never,
    runtime: {
      nowEpochMs: () => 0, uuid: () => 'publish-key', delay: async () => {},
    },
    providerLogin: false,
  });
  onScopeDispose(() => store.removeResume(accepted.metadata.id));
  return {
    act: () => controller.submit({
      slug: 'ada-lovelace',
      live: true,
      downloadEnabled: true,
      seoGeoEnabled: false,
    }),
    tokens: lastArguments(dispatch),
    complaints: () =>
      [controller.state.value.kind === 'failed' ? 'failed' : null],
  };
}

function reviewSend(auth: Auth): Sender {
  const save = answer(reviews.ok(reviews.written()), REVIEW_REJECTED);
  const controller = useSharedReview({
    slug: 'sample-person', auth, api: reviews.fakeApi({ save } as never),
  });
  return {
    prepare: async () => {
      await controller.load();
      controller.draft.value.name = 'Reader';
      controller.draft.value.overall.body = 'Good start';
    },
    act: () => controller.send(),
    tokens: lastArguments(save),
    complaints: () => [
      controller.banner.value === 'accountChanged'
        ? null
        : controller.banner.value,
    ],
  };
}

function reviewDelete(auth: Auth): Sender {
  const deleteWritten = answer(reviews.ok(undefined), REVIEW_REJECTED);
  const controller = useSharedReview({
    slug: 'sample-person',
    auth,
    api: reviews.fakeApi({
      deleteWritten,
      target: vi.fn(async () => reviews.ok({ review: reviews.written() })),
    } as never),
  });
  return {
    prepare: () => controller.load(),
    act: () => controller.remove(),
    tokens: lastArguments(deleteWritten),
    complaints: () => [
      controller.banner.value, controller.deleteFailed.value || null,
    ],
  };
}

function writtenDelete(auth: Auth): Sender {
  const deleteWritten = answer(reviews.ok(undefined), REVIEW_REJECTED);
  const onSignedOut = vi.fn();
  const list = useWrittenReviews({
    auth, onSignedOut, api: reviews.fakeApi({ deleteWritten } as never),
  });
  return {
    prepare: () => list.load(),
    act: () => list.remove('review-1'),
    tokens: lastArguments(deleteWritten),
    complaints: () =>
      [list.deleteFailed.value || null, ...onSignedOut.mock.calls],
  };
}

function receivedReview(
  method: 'resolve' | 'deleteReceived' | 'block' | 'unblock',
) {
  return (auth: Auth): Sender => {
    const review = reviews.received('a');
    const write = answer(
      reviews.ok(method === 'resolve' ? review : undefined), REVIEW_REJECTED);
    const panel = useReceivedReviews({
      resumeId: 'resume-1',
      auth,
      onSessionLost: vi.fn(),
      api: reviews.fakeApi({
        [method]: write,
        received: vi.fn(async () => reviews.inbox([review])),
      }),
    });
    const acts = {
      resolve: () => panel.resolve(review, review.comments[0]!),
      deleteReceived: () => panel.remove(review),
      block: () => panel.block(review),
      unblock: () => panel.unblock('block-1'),
    };
    return {
      prepare: () => panel.load(),
      act: acts[method],
      tokens: lastArguments(write),
      complaints: () => [panel.notes.value.a ?? null],
    };
  };
}

const senders: readonly (readonly [string, (auth: Auth) => Sender])[] = [
  ['a track entry', trackEditor],
  ['a track deletion', trackDelete],
  ['a project started from an entry', startProject],
  ['an entry added to a project', addToProject],
  ['a repeated project link', linkAgain],
  ['an accepted project change', projectProposal('update', 'accept')],
  ['a rejected project change', projectProposal('update', 'reject')],
  ['an accepted project deletion', projectProposal('delete', 'accept')],
  ['an accepted resume change', editorProposal('accept')],
  ['a rejected resume change', editorProposal('reject')],
  ['a version deletion', versionDelete],
  ['a publication', publishing],
  ['written feedback', reviewSend],
  ['a deletion of written feedback', reviewDelete],
  ['a deletion from my feedback', writtenDelete],
  ['a resolved comment', receivedReview('resolve')],
  ['a deletion of received feedback', receivedReview('deleteReceived')],
  ['a block', receivedReview('block')],
  ['an unblock', receivedReview('unblock')],
];

async function open(make: (auth: Auth) => Sender) {
  const { auth, value } = await inAccountPage(make);
  await value.prepare?.();
  await flushPromises();
  return { auth, ...value };
}

const noComplaint = (sender: Sender) =>
  sender.complaints().filter((item) => item !== null);

beforeEach(() => {
  resetBrowser();
  rejectOnce = false;
  reload.mockClear();
});

afterEach(leaveAccountPages);

describe.each(senders)('%s after an account switch', (_name, make) => {
  it('is not sent and reports no other failure', async () => {
    const sender = await open(make);
    await switchTo(sender.auth, 'bob');

    await sender.act();

    expect(sender.tokens()).toEqual([]);
    expect(useAccountChanged().value).toBe(true);
    expect(noComplaint(sender)).toEqual([]);
  });

  it('is sent once after the owner returns', async () => {
    const sender = await open(make);
    await switchTo(sender.auth, 'bob');
    browser.account = 'ada';
    browser.generation = 2;

    await sender.act();

    expect(sender.tokens()).toEqual(['csrf-ada-2']);
    expect(useAccountChanged().value).toBe(false);
  });

  it('is not repeated when the switch happens during the send', async () => {
    const sender = await open(make);
    rejectOnce = true;

    await sender.act();
    await flushPromises();

    expect(sender.tokens()).toEqual(['csrf-ada-1']);
    expect(useAccountChanged().value).toBe(true);
    expect(noComplaint(sender)).toEqual([]);
  });
});

describe('work that only the first account can read', () => {
  it('keeps a typed track entry instead of reading it again', async () => {
    const api = tracks.fakeTracksApi();
    api.read.mockResolvedValue(tracks.failed('not-found'));
    const { auth, value } = await inAccountPage((auth) => useTrackEditor(
      { upsert: vi.fn(), drop: vi.fn() }, vi.fn(), { auth, api }));
    value.show(tracks.entry());
    value.draft.value.title = 'Typed';
    await switchTo(auth, 'bob');

    await value.reload();

    expect(api.read).not.toHaveBeenCalled();
    expect(value.open.value).toBe(true);
    expect(value.draft.value.title).toBe('Typed');
  });

  it('never loads another account\'s feedback into a draft', async () => {
    const target = vi.fn(async () => reviews.ok({ review: null }));
    const { auth, value } = await inAccountPage((auth) => useSharedReview({
      slug: 'sample-person', auth, api: reviews.fakeApi({ target } as never),
    }));
    await value.load();
    value.draft.value.overall.body = 'Typed';
    await switchTo(auth, 'bob');

    await value.loadSaved();
    await value.keepMine();

    expect(target).toHaveBeenCalledOnce();
    expect(value.draft.value.overall.body).toBe('Typed');
  });

  it('does not close a project whose proposals another account lacks',
    async () => {
      const list = vi.fn(async () => browser.account === 'ada'
        ? {
            kind: 'ok',
            value: {
              revision: '3', current: {}, publishedResumeIds: [],
              proposals: [{ id: 'p1', sequence: 1, kind: 'update' }],
            },
          }
        : { kind: 'not-found' });
      const onProjectMissing = vi.fn();
      const loaded = shallowRef(projects.project());
      const { auth, value } = await inAccountPage((auth) =>
        useProjectProposals({
          auth,
          projectId: 'project-1',
          project: () => loaded.value,
          blocked: () => false,
          enabled: ref(true),
          providerLogin: ref(false),
          projects: {} as never,
          api: { list, write: vi.fn() } as never,
          onAccepted: vi.fn(),
          onDeleted: vi.fn(),
          onProjectStale: vi.fn(),
          onProjectMissing,
          onSessionLost: vi.fn(),
        }));
      await switchTo(auth, 'bob');

      await value.reload();

      expect(onProjectMissing).not.toHaveBeenCalled();
      expect(value.list.value).toMatchObject({
        kind: 'ready', proposals: [{ id: 'p1' }],
      });
    });
});
