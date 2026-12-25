import { ref } from 'vue';
import { vi } from 'vitest';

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

export function change(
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
    ...over,
  };
}

export function proposal(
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
