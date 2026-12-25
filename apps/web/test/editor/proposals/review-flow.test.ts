import { readFileSync } from 'node:fs';

import { mountSuspended, registerEndpoint } from '@nuxt/test-utils/runtime';
import { CURRENT_VERSION } from '@aboutme/schema/released';
import { flushPromises } from '@vue/test-utils';
import { computed, defineComponent, h, provide } from 'vue';
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest';

import EditorShell from '../../../app/components/editor/EditorShell.vue';
import type {
  ResumeEditorActions,
} from '../../../app/composables/useResumeEditor';
import type {
  ResumeProposal,
  ResumeProposalChange,
} from '../../../app/editor/proposalsApi';
import { parseCurrentDocument } from '../../../app/editor/documentValidation';
import { parseRevision } from '../../../app/editor/revision';
import { editorProposalsCopy } from '../../../app/i18n/editor-proposals';
import { editorShellCopy } from '../../../app/i18n/editor-shell';
import {
  createProposalSignal,
  ProposalSignalKey,
} from '../../../app/realtime/proposalSignal';
import { useResumeStore } from '../../../app/stores/resumes';
import { registerCapabilities } from '../../support/capabilities';
import { setSiteLocale } from '../../support/locale';
import { acceptedFixture } from '../fixture';
import { apiChange, apiProposal, headline } from './support';

const copy = editorProposalsCopy.en;
const signal = createProposalSignal();
const realFetch = globalThis.fetch;
const refresh = vi.fn(async () => {
  const store = useResumeStore();
  const { accepted } = store.recordFor('resume-1')!;
  store.adoptCompleteRead('resume-1', {
    ...accepted, metadataFreshness: 'complete',
  });
  return { kind: 'complete' };
});

interface Sent {
  readonly path: string;
  readonly headers: Headers;
  readonly body: { readonly changes: readonly { readonly id: string }[] };
}

const server = {
  revision: '1',
  proposals: [] as ResumeProposal[],
  sent: [] as Sent[],
  reads: 0,
  answers: [] as (() => Response)[],
};

function json(
  status: number,
  body: unknown,
  headers: Record<string, string> = {},
): Response {
  return new Response(body === null ? null : JSON.stringify(body), {
    status,
    headers: { 'Content-Type': 'application/json', ...headers },
  });
}

const refused = (status: number, code: string, details?: unknown) => () =>
  json(status, { error: { code, message: 'no', details } });

function waiting(
  id: string,
  over: Partial<ResumeProposalChange> = {},
): ResumeProposalChange {
  return apiChange(id, { items: [headline()] as never, ...over });
}

function withClaim(id: string): ResumeProposalChange {
  return waiting(id, {
    claims: [{
      field: 'headline', line: 'Senior', reasons: ['fact'], numbers: [],
      source: null,
    }],
  });
}

const fullDocument = (() => {
  const value = JSON.parse(readFileSync(
    '../../packages/schema/fixtures/full.json', 'utf8')) as {
    personalDetails: Record<string, unknown>;
  };
  delete value.personalDetails.photo;
  return parseCurrentDocument(value);
})();
const [workKey, workSection] = Object.entries(fullDocument.content)
  .find(([, section]) => section.sectionType === 'work')!;
const workEntry = workSection.entries[0]!.id;
const inWork = {
  key: `entry:${workKey}:${workEntry}:city`,
  kind: 'entryField',
  status: 'pending',
  target: {
    section: { key: workKey, sectionType: 'work', displayName: 'Work' },
    entry: { id: workEntry, label: 'Engineer' },
    field: 'city',
  },
  current: 'London',
  proposed: 'Hanoi',
} as const;

function drop(ids: readonly string[]): void {
  server.proposals = server.proposals
    .map((proposal) => ({
      ...proposal,
      changes: proposal.changes.filter((change) => !ids.includes(change.id)),
    }))
    .filter((proposal) => proposal.changes.length > 0);
}

function decided(sent: Sent): Response {
  const accepts = sent.path.endsWith('/accept');
  drop(sent.body.changes.map((change) => change.id));
  if (!accepts) return json(204, null);
  server.revision = String(Number(server.revision) + 1);
  const { document, metadata } = acceptedFixture();
  return json(
    200,
    {
      data: {
        ...metadata,
        live: true,
        slug: 'sample',
        revision: server.revision,
        document: {
          ...document,
          personalDetails: {
            ...document.personalDetails, headline: 'Senior Engineer',
          },
        },
      },
    },
    {
      'ETag': `"r${server.revision}"`,
      'X-Resume-Schema-Version': String(CURRENT_VERSION),
    },
  );
}

async function answer(
  input: RequestInfo | URL,
  init?: RequestInit,
): Promise<Response> {
  if (!(input instanceof Request) || !input.url.includes('/proposals')) {
    return realFetch(input, init);
  }
  if (input.method === 'GET') {
    server.reads += 1;
    return json(200, {
      data: { revision: server.revision, proposals: server.proposals },
    });
  }
  const sent: Sent = {
    path: new URL(input.url, 'http://x').pathname,
    headers: input.headers,
    body: await input.json(),
  };
  server.sent.push(sent);
  return server.answers.shift()?.() ?? decided(sent);
}

const Host = defineComponent({
  setup() {
    provide(ProposalSignalKey, signal);
    const store = useResumeStore();
    const record = computed(() => store.recordFor('resume-1')!);
    const actions = {
      record,
      refresh,
      discard: vi.fn(),
      downloadPdf: {
        state: computed(() => ({ kind: 'idle' })),
        start: vi.fn(),
        cancel: vi.fn(),
        dispose: vi.fn(),
      },
      publish: { state: computed(() => ({ kind: 'idle' })), cancel: vi.fn() },
    } as unknown as ResumeEditorActions;
    return () => h(EditorShell, { actions, record: record.value });
  },
});

const mounted: { unmount: () => void }[] = [];

async function mountEditor(options: {
  changeReview?: boolean;
  panel?: boolean;
  full?: boolean;
} = {}) {
  registerCapabilities({
    providerLogin: false,
    agentAccess: true,
    changeReview: options.changeReview ?? true,
  });
  const base = acceptedFixture();
  useResumeStore().initialize(acceptedFixture({
    ...(options.full ? { document: structuredClone(fullDocument) } : {}),
    revision: parseRevision(server.revision),
    metadata: { ...base.metadata, live: true, slug: 'sample' },
  }));
  const wrapper = await mountSuspended(Host, {
    attachTo: document.body,
    route: options.panel === false
      ? '/app/resumes/resume-1'
      : '/app/resumes/resume-1?panel=proposals',
    global: {
      stubs: {
        EditorPreview: { name: 'EditorPreview', template: '<div />' },
        PersonalDetailsPanel: { template: '<div data-stub-personal />' },
      },
    },
  });
  mounted.push(wrapper);
  await settle();
  return wrapper;
}

async function settle(): Promise<void> {
  for (let i = 0; i < 6; i += 1) await flushPromises();
}

async function press(selector: string): Promise<void> {
  const element = document.body.querySelector<HTMLElement>(selector);
  if (element === null) throw new Error(`Missing ${selector}`);
  element.click();
  await settle();
}

const cardText = (id: string) => document.body
  .querySelector(`[data-change-title="${id}"]`)
  ?.closest('article')?.textContent ?? '';
const inCard = (id: string, action: string) =>
  `article:has([data-change-title="${id}"]) [data-action="${action}"]`;
const banner = () => document.body
  .querySelector('[data-proposals-banner]')?.textContent ?? '';
const focused = () => document.activeElement;

beforeEach(() => {
  setSiteLocale('en');
  clearNuxtData();
  registerEndpoint('/api/v1/me', () => ({
    data: {
      user: {
        id: 'owner-1',
        email: 'owner@example.invalid',
        name: 'Owner',
        avatarKey: null,
        hasPassword: true,
      },
      csrfToken: 'csrf-1',
      identities: [],
    },
  }));
  server.revision = '1';
  server.sent = [];
  server.reads = 0;
  server.answers = [];
  server.proposals = [apiProposal('p1', [waiting('a'), waiting('b')])];
  refresh.mockClear();
  vi.stubGlobal('fetch', vi.fn(answer));
});

afterEach(() => {
  for (const wrapper of mounted.splice(0)) wrapper.unmount();
  useResumeStore().$reset();
  document.body.innerHTML = '';
  vi.unstubAllGlobals();
  setSiteLocale(undefined);
});

describe('reviewing proposed changes in the editor', () => {
  it('opens from the resume list link with the count on the tool',
    async () => {
      const wrapper = await mountEditor();
      expect(wrapper.get('#proposals-title').text())
        .toBe(editorShellCopy.en.proposals);
      expect(wrapper.get('[data-proposals-badge]').text()).toBe('2');
      expect(wrapper.get('[data-proposals-effect]').text())
        .toBe(copy.publicNote('aboutme.vn/sample'));
    });

  it('accepts one change and shows the saved resume', async () => {
    const wrapper = await mountEditor();
    await press(inCard('a', 'proposal-accept'));

    const [sent] = server.sent;
    expect(sent!.path).toBe('/api/v1/resumes/resume-1/proposals/p1/accept');
    expect(sent!.headers.get('If-Match')).toBe('"r1"');
    expect(sent!.body.changes).toEqual([{ id: 'a', sequence: 1 }]);
    const record = useResumeStore().recordFor('resume-1')!;
    expect(record.accepted.revision).toBe('2');
    expect(record.current.document.personalDetails.headline)
      .toBe('Senior Engineer');
    expect(banner()).toContain(copy.acceptedPublic(1, 'aboutme.vn/sample'));
    expect(wrapper.get('[data-proposals-badge]').text()).toBe('1');
    expect(focused()?.getAttribute('data-change-title')).toBe('b');
    expect(wrapper.get('[data-proposals-status]').text())
      .toContain(copy.acceptedPublic(1, 'aboutme.vn/sample'));

    await press('[data-action="proposal-open-history"]');
    expect(wrapper.find('#history-title').exists()).toBe(true);
  });

  it('rejects one change without a revision and keeps the resume',
    async () => {
      const wrapper = await mountEditor();
      await press(inCard('a', 'proposal-reject'));
      await press(inCard('b', 'proposal-reject'));

      expect(server.sent.map((sent) => sent.headers.get('If-Match')))
        .toEqual([null, null]);
      expect(useResumeStore().recordFor('resume-1')!.accepted.revision)
        .toBe('1');
      expect(banner()).toContain(copy.rejected(1));
      expect(focused()?.hasAttribute('data-proposals-banner')).toBe(true);
      expect(wrapper.find('[data-proposals-empty]').exists()).toBe(true);
      expect(wrapper.find('[data-proposals-badge]').exists()).toBe(false);
    });

  it('dismisses a stale change', async () => {
    server.proposals = [
      apiProposal('p1', [waiting('a', { status: 'stale' })]),
    ];
    await mountEditor();
    await press(inCard('a', 'proposal-dismiss'));
    expect(server.sent[0]!.path).toContain('/reject');
    expect(banner()).toContain(copy.dismissed);
  });

  it('accepts all after naming the changes without a source', async () => {
    server.proposals = [apiProposal('p1', [
      withClaim('a'), waiting('b'), waiting('c', { status: 'stale' }),
    ])];
    await mountEditor();
    await press('[data-action="proposal-accept-all"]');
    const dialog = document.body.querySelector('[role="alertdialog"]');
    expect(dialog?.textContent).toContain(copy.acceptAllUnsourced(1));
    expect(dialog?.textContent).toContain(copy.acceptAllStale(1));
    expect(server.sent).toHaveLength(0);

    await press('[data-action="proposal-dialog-confirm"]');
    expect(server.sent[0]!.body.changes.map((change) => change.id))
      .toEqual(['a', 'b']);
    expect(document.body.querySelector('[role="alertdialog"]')).toBeNull();
    expect(banner()).toContain(copy.acceptedPublic(2, 'aboutme.vn/sample'));
  });

  it('reloads and marks the card on proposal_changed', async () => {
    await mountEditor();
    server.answers = [() => {
      server.proposals = [apiProposal('p1', [
        waiting('a', { sequence: 2 }), waiting('b'),
      ])];
      return refused(409, 'proposal_changed')();
    }];
    await press(inCard('a', 'proposal-accept'));
    expect(cardText('a')).toContain(copy.changed);
    expect(cardText('a')).toContain(copy.updatedTag);
    expect(focused()?.getAttribute('data-change-title')).toBe('a');
  });

  it('leaves only Dismiss on proposal_stale', async () => {
    await mountEditor();
    server.answers = [() => {
      server.proposals = [apiProposal('p1', [
        waiting('a', { status: 'stale' }), waiting('b'),
      ])];
      return refused(409, 'proposal_stale')();
    }];
    await press(inCard('a', 'proposal-accept'));
    expect(cardText('a')).toContain(copy.staleNow);
    expect(document.body.querySelector(inCard('a', 'proposal-accept')))
      .toBeNull();
    expect(document.body.querySelector(inCard('a', 'proposal-dismiss')))
      .not.toBeNull();
  });

  it('takes the winning resume on a 412 and accepts again', async () => {
    await mountEditor();
    const { document: winner } = acceptedFixture();
    server.answers = [() => {
      server.revision = '6';
      return refused(412, 'revision_mismatch', {
        revision: '6', document: winner,
      })();
    }];
    await press(inCard('a', 'proposal-accept'));
    expect(refresh).toHaveBeenCalled();
    expect(cardText('a')).toContain(copy.revisionChanged);
    expect(useResumeStore().recordFor('resume-1')!.accepted.revision)
      .toBe('6');

    await press(inCard('a', 'proposal-accept'));
    expect(server.sent[1]!.headers.get('If-Match')).toBe('"r6"');
    expect(server.sent[1]!.headers.get('Idempotency-Key'))
      .not.toBe(server.sent[0]!.headers.get('Idempotency-Key'));
  });

  it('keeps Accept on document_invalid and marks no part', async () => {
    await mountEditor();
    server.answers = [refused(422, 'document_invalid', {
      issues: [{ path: 'personalDetails.headline', code: 'maxLength' }],
    })];
    await press(inCard('a', 'proposal-accept'));
    expect(cardText('a')).toContain(copy.invalid);
    expect(cardText('a')).not.toContain('personalDetails.headline');
    expect(document.body.querySelector(inCard('a', 'proposal-accept')))
      .not.toBeNull();
  });

  it('reads again on an owner frame', async () => {
    const wrapper = await mountEditor({ panel: false });
    expect(wrapper.find('#proposals-title').exists()).toBe(false);
    const before = server.reads;
    server.proposals = [
      apiProposal('p1', [
        waiting('a'), waiting('b'), waiting('c', {
          sequence: 2,
          items: [{
            ...headline(), key: 'personal:fullName', kind: 'fullName',
          }] as never,
        }),
      ]),
    ];
    signal.notify();
    await settle();
    expect(server.reads).toBe(before + 1);
    expect(wrapper.get('[data-proposals-badge]').text()).toBe('3');
    expect(wrapper.get('[data-rail-status]').text())
      .toBe(copy.arrived(1, 'Assistant p1'));
  });

  it('opens the entry of a card and comes back to the same card',
    async () => {
      server.proposals = [apiProposal('p1', [
        waiting('a'),
        apiChange('work', { sequence: 2, items: [inWork] as never }),
      ])];
      const wrapper = await mountEditor({ full: true });
      const scroller = document.querySelector<HTMLElement>(
        '[data-region="inspector"]')!;
      scroller.scrollTop = 240;
      await press(inCard('work', 'proposal-open-place'));
      expect(wrapper.find('#proposals-title').exists()).toBe(false);
      const entry = document.querySelector(`[data-entry-id="${workEntry}"]`);
      expect(focused()).toBe(entry);
      const notices = entry!.querySelectorAll('[data-waiting-notice]');
      expect(notices).toHaveLength(1);
      expect(notices[0]!.textContent).toContain(copy.entryWaiting);
      expect(document.querySelectorAll('[data-waiting-notice]'))
        .toHaveLength(1);

      scroller.scrollTop = 0;
      await press('[data-action="open-proposals"]');
      expect(focused()?.getAttribute('data-change-title')).toBe('work');
      expect(scroller.scrollTop).toBe(240);
    });

  it('keeps an open disclosure over a visit to another tool', async () => {
    server.proposals = [apiProposal('p1', [waiting('a', { status: 'stale' })])];
    await mountEditor();
    const details = () => document.querySelector<HTMLDetailsElement>(
      '[data-stale-proposed]')!;
    details().open = true;
    await press('[data-action="open-photo"]');
    expect(details()).toBeNull();
    await press('[data-action="open-proposals"]');
    expect(details().open).toBe(true);
  });

  it('leads from the notice in an entry to its card', async () => {
    server.proposals = [apiProposal('p1', [
      waiting('a'),
      apiChange('work', { sequence: 2, items: [inWork] as never }),
      apiChange('old', {
        sequence: 3, status: 'stale', items: [inWork] as never,
      }),
    ])];
    await mountEditor({ panel: false, full: true });
    await press(`[data-outline-key="${inWork.target.section.key}"]`);
    await press('[data-action="show-waiting-change"]');
    expect(document.querySelector('#proposals-title')).not.toBeNull();
    expect(focused()?.getAttribute('data-change-title')).toBe('work');
  });

  it('says in words that changes wait, and where they open', async () => {
    const wrapper = await mountEditor({ panel: false });
    const link = wrapper.get('[data-action="open-waiting-changes"]');
    expect(link.text()).toBe('2 changes to review');
    expect(link.classes()).toContain('min-[72rem]:hidden');
    expect(wrapper.find('[data-action="open-sections"]').exists()).toBe(true);
    await press('[data-action="open-waiting-changes"]');
    expect(wrapper.find('[data-action="open-waiting-changes"]').exists())
      .toBe(false);
    expect(wrapper.find('[data-action="open-sections"]').exists())
      .toBe(false);
    expect(focused()?.getAttribute('data-action')).toBe('open-proposals');
  });

  it('renders and reads nothing while the flag is off', async () => {
    const wrapper = await mountEditor({ changeReview: false });
    signal.notify();
    await settle();
    expect(wrapper.find('[data-action="open-proposals"]').exists())
      .toBe(false);
    expect(wrapper.find('#proposals-title').exists()).toBe(false);
    expect(wrapper.find('[data-stub-personal]').exists()).toBe(true);
    expect(server.reads).toBe(0);
  });
});
