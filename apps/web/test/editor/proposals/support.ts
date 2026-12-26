import { ref } from 'vue';
import { vi } from 'vitest';

import type {
  Proposal,
  ProposalChange,
  ProposalContext,
  ProposalItem,
} from '../../../app/editor/proposals/types';
import type {
  ProposalsControllerDeps,
} from '../../../app/editor/proposalsController';
import type {
  ProposalsApi,
  ProposalWrite,
  ProposalWriteResult,
  ResumeProposal,
  ResumeProposalChange,
} from '../../../app/editor/proposalsApi';
import { acceptedFixture } from '../fixture';

export const NOW = new Date('2026-12-20T10:00:00Z');

export const context: ProposalContext = {
  lng: 'en',
  dateFormat: 'Mon YYYY',
  pageFormat: 'a4',
  publicLink: 'aboutme.vn/sample',
  photo: { kind: 'unavailable' },
  sharedProjectIds: new Set(),
  checkingProjectIds: new Set(),
  places: new Map([['work', new Set(['one'])]]),
};

const workSection = {
  key: 'work',
  sectionType: 'work',
  displayName: 'Experience',
} as const;

export function headline(
  current: string | null = 'Engineer',
  proposed: string | null = 'Senior Engineer',
): ProposalItem {
  return {
    key: 'personal:headline',
    kind: 'headline',
    status: 'pending',
    target: { section: null, entry: null, field: null },
    current,
    proposed,
  };
}

export function description(
  current: string,
  proposed: string,
): ProposalItem {
  return {
    key: 'entry:work:one:description',
    kind: 'entryField',
    status: 'pending',
    target: {
      section: workSection,
      entry: { id: 'one', label: 'Engineer' },
      field: 'description',
    },
    current,
    proposed,
  };
}

export function deletedEntry(): ProposalItem {
  return {
    key: 'entry:work:one',
    kind: 'entry',
    status: 'pending',
    target: {
      section: workSection,
      entry: { id: 'one', label: 'Engineer' },
      field: null,
    },
    current: {
      id: 'one',
      isHidden: false,
      jobTitle: 'Engineer',
    } as never,
    proposed: null,
  };
}

export function projectLink(
  id: string,
  projectId = 'p',
): ProposalChange {
  return change(id, [{
    ...description('', ''),
    key: 'entry:work:one:projectId',
    target: {
      section: workSection,
      entry: { id: 'one', label: 'Engineer' },
      field: 'projectId',
    },
    current: null,
    proposed: projectId,
  } as never], { projects: [{
    id: projectId, entryId: 'one', slug: 'shop', revision: '1',
    updatedAt: '2026-12-01T00:00:00Z', status: 'current',
    defaultLanguage: 'en', text: { en: { name: 'Shop' } },
  }] as never });
}

export function change(
  id: string,
  items: readonly ProposalItem[] = [headline()],
  patch: Partial<ProposalChange> = {},
): ProposalChange {
  return {
    id,
    sequence: 1,
    status: 'pending',
    createdAt: '2026-12-19T08:00:00Z',
    updatedAt: '2026-12-19T08:00:00Z',
    items,
    projects: [],
    claims: [],
    ...patch,
  };
}

export function proposal(
  changes: readonly ProposalChange[] = [change('c1')],
  patch: Partial<Proposal> = {},
): Proposal {
  return {
    id: 'p1',
    assistant: { name: 'Sample agent', connected: true },
    createdAt: '2026-12-19T08:00:00Z',
    expiresAt: '2027-01-02T08:00:00Z',
    changes,
    ...patch,
  };
}

export function apiChange(
  id: string,
  over: Partial<ResumeProposalChange> = {},
): ResumeProposalChange {
  return {
    id,
    sequence: 1,
    status: 'pending',
    createdAt: '2026-12-25T09:00:00Z',
    updatedAt: '2026-12-25T09:00:00Z',
    items: [],
    projects: [],
    claims: [],
    ...over,
  };
}

export function apiProposal(
  id: string,
  changes: ResumeProposalChange[],
): ResumeProposal {
  return {
    id,
    assistant: { name: `Assistant ${id}`, connected: true },
    createdAt: '2026-12-25T09:00:00Z',
    expiresAt: '2027-01-08T09:00:00Z',
    changes,
  };
}

export function fakeDeps(initial: ResumeProposal[]) {
  const server = { proposals: initial, revision: '4' };
  const api = {
    list: vi.fn<ProposalsApi['list']>(async () => ({
      kind: 'ok',
      value: structuredClone({
        revision: server.revision,
        proposals: server.proposals,
      }),
    })),
    write: vi.fn<(
      write: ProposalWrite,
      csrfToken: string,
    ) => Promise<ProposalWriteResult>>(async () => ({ kind: 'done' })),
  };
  const record = {
    accepted: acceptedFixture(),
    conflicts: [],
    sessionLost: false,
  };
  const store = {
    recordFor: vi.fn(() => record),
    adoptComplete: vi.fn(),
    adoptStaleWinner: vi.fn(),
    setTemplateState: vi.fn(),
    markSessionLost: vi.fn(),
  };
  const auth = {
    user: ref({ id: 'owner-1' }),
    csrfToken: ref<string | null>('csrf-1'),
    authState: ref('authenticated'),
    refresh: vi.fn(async () => {}),
    recheckAccount: vi.fn((): Promise<boolean> | null => null),
  };
  const blocked = { value: false };
  let n = 0;
  let release: () => void = () => {};
  const deps = {
    resumeId: 'resume-1',
    store,
    auth,
    api,
    runtime: {
      uuid: () => `key-${++n}`,
      nowEpochMs: () => 1_000,
      delay: () => new Promise<void>((done) => {
        release = done;
      }),
    },
    refresh: vi.fn(async () => {}),
    acceptBlocked: () => blocked.value,
  } as unknown as ProposalsControllerDeps;
  return {
    deps,
    api,
    store,
    auth,
    server,
    blocked,
    endDelay: () => release(),
  };
}
