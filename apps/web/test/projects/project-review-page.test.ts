import { mockNuxtImport, mountSuspended } from '@nuxt/test-utils/runtime';
import { flushPromises } from '@vue/test-utils';
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest';

import type {
  ProjectProposalItem,
} from '../../app/composables/projectProposalsApi';
import type { Project } from '../../app/components/projects/projectDocument';
import { projectProposalsCopy } from '../../app/i18n/project-proposals';
import { projectsCopy } from '../../app/i18n/projects';
import ProjectEditorPage from '../../app/pages/app/projects/[id].vue';
import ProjectListPage from '../../app/pages/app/projects/index.vue';
import { setSiteLocale } from '../support/locale';
import { failed, fakeApi, ok, project } from './fixtures';
import {
  click,
  dialogText,
  inDocument,
  reauthCalls,
  registerSignedIn,
  typeInto,
} from './page-support';

const fake = vi.hoisted(() => ({ api: null as unknown }));
vi.mock('../../app/composables/projectsApi', async (importOriginal) => ({
  ...await importOriginal<
    typeof import('../../app/composables/projectsApi')>(),
  createProjectsApi: () => fake.api,
}));
mockNuxtImport('navigateTo', () => vi.fn());

const copy = projectProposalsCopy.en;
const realFetch = globalThis.fetch;
const mounted: { unmount: () => void }[] = [];
let api: ReturnType<typeof fakeApi>;

const server = {
  project: project(),
  proposals: [] as ProjectProposalItem[],
  published: [] as string[],
  sent: [] as Request[],
  answers: [] as (() => Response)[],
  reads: 0,
  gone: false,
};

function json(status: number, body: unknown): Response {
  return new Response(body === null ? null : JSON.stringify(body), {
    status,
    headers: { 'Content-Type': 'application/json' },
  });
}

const refused = (status: number, code: string) => () =>
  json(status, { error: { code, message: 'no' } });

const content = (source: Project) => ({
  slug: source.slug,
  defaultLanguage: source.defaultLanguage,
  text: source.text,
  technologies: source.technologies,
});

function item(over: Partial<ProjectProposalItem> = {}): ProjectProposalItem {
  return {
    id: 'p1',
    assistant: { name: 'Assistant', connected: true },
    createdAt: '2026-12-25T09:00:00Z',
    updatedAt: '2026-12-25T09:00:00Z',
    expiresAt: '2027-01-08T09:00:00Z',
    sequence: 1,
    kind: 'update',
    status: 'pending',
    proposed: {
      ...content(server.project),
      text: { en: { name: 'Proposed shop' } },
    },
    claims: [],
    ...over,
  };
}

function decided(request: Request): Response {
  const [proposal] = server.proposals;
  server.proposals = [];
  if (request.url.endsWith('/reject')) return json(204, null);
  if (proposal!.kind === 'delete') {
    return json(200, { data: { project: null, changedResumes: [] } });
  }
  server.project = project({
    ...proposal!.proposed as Partial<Project>, revision: '4',
  });
  return json(200, { data: { project: server.project, changedResumes: [] } });
}

async function answer(
  input: RequestInfo | URL,
  init?: RequestInit,
): Promise<Response> {
  if (!(input instanceof Request) || !input.url.includes('/proposals')) {
    return realFetch(input, init);
  }
  if (server.gone) return refused(404, 'project_not_found')();
  if (input.method === 'GET') {
    server.reads += 1;
    return json(200, {
      data: {
        revision: server.project.revision,
        current: content(server.project),
        publishedResumeIds: server.published,
        proposals: server.proposals,
      },
    });
  }
  server.sent.push(input);
  return server.answers.shift()?.() ?? decided(input);
}

async function settle(): Promise<void> {
  for (let i = 0; i < 6; i += 1) await flushPromises();
}

async function press(selector: string): Promise<void> {
  await click(selector);
  await settle();
}

async function mountEditor() {
  api.read.mockImplementation(async () => ok(server.project));
  const wrapper = await mountSuspended(ProjectEditorPage, {
    route: `/app/projects/${server.project.id}`,
    attachTo: document.body,
  });
  mounted.push(wrapper);
  await settle();
  return wrapper;
}

const accept = '[data-action="project-proposal-accept"]';
const keys = () => server.sent.map((sent) =>
  sent.headers.get('Idempotency-Key'));

beforeEach(() => {
  setSiteLocale('en');
  clearNuxtData();
  registerSignedIn({ changeReview: true });
  reauthCalls.length = 0;
  api = fakeApi();
  fake.api = api;
  server.project = project();
  server.proposals = [item()];
  server.published = [];
  server.sent = [];
  server.answers = [];
  server.reads = 0;
  server.gone = false;
  vi.mocked(navigateTo).mockClear();
  vi.stubGlobal('fetch', vi.fn(answer));
});

afterEach(() => {
  for (const wrapper of mounted.splice(0)) wrapper.unmount();
  document.body.innerHTML = '';
  vi.unstubAllGlobals();
  setSiteLocale(undefined);
});

describe('proposed changes in the project editor', () => {
  it('accepts an update and shows the saved project', async () => {
    const wrapper = await mountEditor();
    expect(wrapper.get('#project-proposals').text())
      .toContain('Proposed shop');
    await press(accept);

    expect(server.sent[0]!.headers.get('If-Match')).toBe('"r3"');
    expect(wrapper.get('[data-testid="project-title"]').text())
      .toBe('Proposed shop');
    expect(inDocument<HTMLInputElement>('#project-en-name').value)
      .toBe('Proposed shop');
    expect(wrapper.get('[data-project-proposals-banner]').text())
      .toContain(copy.accepted);
  });

  it('reads out an accept while another proposal waits', async () => {
    server.proposals = [item(), item({ id: 'p2' })];
    const wrapper = await mountEditor();
    const status = wrapper.get('[data-project-proposals-status]').element;
    server.answers = [() => {
      server.project = project({
        revision: '4', text: { en: { name: 'Proposed shop' } },
      });
      server.proposals = [item({ id: 'p2', status: 'stale' })];
      return json(200, {
        data: { project: server.project, changedResumes: [] },
      });
    }];
    await press(accept);

    expect(wrapper.get('[data-project-proposals-status]').element)
      .toBe(status);
    expect(status.textContent?.trim()).toBe(copy.accepted);
    expect(document.activeElement?.getAttribute('data-change-title'))
      .toBe('p2');
  });

  it('rejects an update, reads it out and focuses the title', async () => {
    const wrapper = await mountEditor();
    await press('[data-action="project-proposal-reject"]');
    expect(server.sent[0]!.url).toContain('/reject');
    expect(wrapper.find('#project-proposals').exists()).toBe(false);
    expect(wrapper.get('[data-project-proposals-status]').text())
      .toBe(copy.rejected);
    expect(document.activeElement?.getAttribute('data-testid'))
      .toBe('project-title');
  });

  it('blocks Accept while the owner has unsaved text', async () => {
    const wrapper = await mountEditor();
    await typeInto('#project-en-name', 'Typed');
    expect(wrapper.get('[data-accept-blocked]').text())
      .toBe(copy.acceptBlockedDirty);
    await press(accept);
    expect(server.sent).toHaveLength(0);
  });

  it('reauthenticates a rename with the proposed address', async () => {
    server.proposals = [item({
      proposed: { ...content(server.project), slug: 'new-shop' } as never,
    })];
    const wrapper = await mountEditor();
    expect(wrapper.get('#project-proposals').text()).toContain('new-shop');
    server.answers = [refused(403, 'reauth_required')];
    await press(accept);

    expect(dialogText()).toContain(projectsCopy.en.reauthIntro);
    const address = inDocument<HTMLInputElement>(
      '[data-action="project-new-address"]');
    expect(address.value).toBe('new-shop');
    expect(address.disabled).toBe(true);
    expect(dialogText()).toContain(projectsCopy.en.proposalAddressTitle);
    expect(dialogText()).not.toContain(projectsCopy.en.addressHint);
    expect(document.activeElement?.getAttribute('data-action'))
      .toBe('project-password');
    await typeInto('[data-action="project-password"]', 'secret');
    inDocument('[data-action="project-password"]').dispatchEvent(
      new KeyboardEvent('keydown', { key: 'Enter', bubbles: true }));
    await settle();

    expect(reauthCalls).toHaveLength(1);
    expect(keys()).toHaveLength(2);
    expect(keys()[1]).toBe(keys()[0]);
    expect(document.body.querySelector('[role="dialog"]')).toBeNull();
    expect(wrapper.get('[data-testid="project-slug"]').text())
      .toBe('new-shop');
  });

  it('shows a taken address on the card', async () => {
    server.proposals = [item({
      proposed: { ...content(server.project), slug: 'new-shop' } as never,
    })];
    const wrapper = await mountEditor();
    server.answers = [refused(409, 'project_slug_taken')];
    await press(accept);
    expect(wrapper.get('#project-proposals').text())
      .toContain(projectsCopy.en.slugTaken);
  });

  it('confirms a delete and says so on the project list', async () => {
    server.proposals = [item({ kind: 'delete', proposed: null })];
    await mountEditor();
    await press(accept);
    expect(server.sent).toHaveLength(0);
    await press('[data-action="project-release-cancel"]');
    expect(document.activeElement?.getAttribute('data-action'))
      .toBe('project-proposal-accept');

    await press(accept);
    inDocument('[role="dialog"] form').dispatchEvent(
      new Event('submit', { bubbles: true, cancelable: true }));
    await settle();
    expect(server.sent).toHaveLength(1);
    expect(navigateTo).toHaveBeenCalledWith('/app/projects');

    api.list.mockResolvedValue(ok([]));
    const list = await mountSuspended(ProjectListPage, {
      route: '/app/projects',
    });
    mounted.push(list);
    await settle();
    expect(list.get('[data-testid="project-deleted-by-accept"]').text())
      .toContain(copy.deletedByAccept('Shop site'));
  });

  it('moves to the password a deletion asks for', async () => {
    server.proposals = [item({ kind: 'delete', proposed: null })];
    server.answers = [refused(403, 'reauth_required')];
    await mountEditor();
    await press(accept);
    inDocument('[data-action="project-delete-submit"]').focus();
    inDocument('[role="dialog"] form').dispatchEvent(
      new Event('submit', { bubbles: true, cancelable: true }));
    await settle();
    expect(document.activeElement?.getAttribute('data-action'))
      .toBe('project-password');
  });

  it('takes the newer project after a 412', async () => {
    const wrapper = await mountEditor();
    server.answers = [() => {
      server.project = project({
        revision: '9', text: { en: { name: 'Elsewhere' } },
      });
      server.proposals = [item({ status: 'stale' })];
      return refused(412, 'revision_mismatch')();
    }];
    await press(accept);
    expect(wrapper.get('[data-testid="project-title"]').text())
      .toBe('Elsewhere');
    expect(wrapper.get('#project-proposals').text())
      .toContain(copy.staleNow);
    expect(wrapper.find('[data-action="project-proposal-dismiss"]').exists())
      .toBe(true);
  });

  it('shows not found when the project is gone', async () => {
    const wrapper = await mountEditor();
    api.read.mockResolvedValue(failed('not-found'));
    server.gone = true;
    await press(accept);
    expect(wrapper.find('[data-testid="project-not-found"]').exists())
      .toBe(true);
  });

  it.each([
    ['shows', undefined, true],
    ['leaves out', false, false],
  ] as const)('%s related tracks as the server allows', async (
    _name, served, shown,
  ) => {
    registerSignedIn({ tracks: served });
    const wrapper = await mountEditor();
    expect(wrapper.find('[data-testid="project-tracks"]').exists())
      .toBe(shown);
  });

  it('renders and reads nothing while the flag is off', async () => {
    registerSignedIn();
    const wrapper = await mountEditor();
    expect(wrapper.find('#project-proposals').exists()).toBe(false);
    expect(wrapper.find('[data-project-proposals-status]').exists())
      .toBe(false);
    expect(server.reads).toBe(0);
  });
});
