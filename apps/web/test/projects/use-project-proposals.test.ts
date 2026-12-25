import { flushPromises } from '@vue/test-utils';
import { describe, expect, it, vi } from 'vitest';
import { effectScope, ref, shallowRef } from 'vue';

import type {
  ProjectProposalItem,
  ProjectProposalsApi,
  ProjectProposalWrite,
  ProjectProposalWriteResult,
} from '../../app/composables/projectProposalsApi';
import type { ProjectAuth } from '../../app/composables/projectsApi';
import {
  useProjectProposals,
} from '../../app/composables/useProjectProposals';
import type {
  Project,
} from '../../app/components/projects/projectDocument';

const project = {
  id: 'proj-1',
  slug: 'demo',
  revision: '7',
  updatedAt: '2026-12-25T09:00:00Z',
  defaultLanguage: 'en',
  text: { en: { name: 'Demo' } },
} as unknown as Project;

function item(
  over: Partial<ProjectProposalItem> = {},
): ProjectProposalItem {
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
      slug: 'demo', defaultLanguage: 'en', text: { en: { name: 'Demo' } },
    },
    claims: [],
    ...over,
  };
}

async function setup(initial: ProjectProposalItem[] = [item()]) {
  const server = { proposals: initial };
  const loaded = shallowRef<Project | null>(project);
  const api = {
    list: vi.fn<ProjectProposalsApi['list']>(async () => ({
      kind: 'ok',
      value: {
        revision: '7',
        current: { slug: 'demo' },
        publishedResumeIds: ['r1'],
        proposals: server.proposals,
      } as never,
    })),
    write: vi.fn<(
      write: ProjectProposalWrite,
      token: string,
    ) => Promise<ProjectProposalWriteResult>>(async () => ({ kind: 'done' })),
  };
  const auth = {
    user: ref({ id: 'owner-1', hasPassword: true }),
    csrfToken: ref<string | null>('csrf-1'),
    authState: ref('authenticated'),
    identities: ref([]),
    refresh: vi.fn(async () => {}),
    recheckAccount: vi.fn((): Promise<boolean> | null => null),
    mutate: vi.fn(async (_url: string, options: {
      onStatus: (status: number) => void;
    }) => options.onStatus(204)),
  };
  const dirty = ref(false);
  const hooks = {
    onAccepted: vi.fn(),
    onDeleted: vi.fn(),
    onProjectStale: vi.fn(),
    onProjectMissing: vi.fn(),
    onSessionLost: vi.fn(),
  };
  let n = 0;
  const scope = effectScope();
  const state = scope.run(() => useProjectProposals({
    projectId: 'proj-1',
    project: () => loaded.value,
    blocked: () => dirty.value,
    enabled: ref(true),
    providerLogin: ref(false),
    api,
    projects: {} as never,
    auth: auth as unknown as ProjectAuth,
    uuid: () => `key-${++n}`,
    delay: async () => {},
    ...hooks,
  }))!;
  await flushPromises();
  const keys = () => api.write.mock.calls.map((c) => c[0].idempotencyKey);
  return { state, api, auth, server, dirty, loaded, scope, keys, ...hooks };
}

const accepted: ProjectProposalWriteResult = {
  kind: 'accepted', project, changedResumes: [],
};

describe('useProjectProposals', () => {
  it('is none when nothing waits', async () => {
    const t = await setup([]);
    expect(t.state.list.value.kind).toBe('none');
  });

  it('accepts an update with the loaded revision', async () => {
    const t = await setup();
    t.api.write.mockImplementationOnce(async () => {
      t.server.proposals = [];
      return accepted;
    });
    await t.state.accept('p1');
    expect(t.api.write.mock.calls[0]![0]).toMatchObject({
      operation: 'accept', sequence: 1, revision: '7',
    });
    expect(t.onAccepted).toHaveBeenCalledOnce();
    expect(t.state.banner.value).toMatchObject({
      kind: 'accepted', publicCount: 1,
    });
  });

  it('sends nothing while the token is withheld', async () => {
    const t = await setup([item(), item({
      id: 'p2', kind: 'delete', proposed: null,
    })]);
    t.auth.csrfToken.value = null;
    await t.state.accept('p1');
    await t.state.reject('p1');
    await t.state.accept('p2');
    await t.state.dialogAction.start('delete', project);
    expect(t.api.write).not.toHaveBeenCalled();
    expect(t.onSessionLost).toHaveBeenCalled();
  });

  it('takes each token when it sends, never an earlier one', async () => {
    const t = await setup([item({ kind: 'delete', proposed: null })]);
    t.api.write.mockResolvedValue({ kind: 'reauth-required' });
    await t.state.accept('p1');
    t.auth.csrfToken.value = 'csrf-2';
    await t.state.dialogAction.start('delete', project);
    t.auth.csrfToken.value = 'csrf-3';
    await t.state.dialogAction.reauthPassword('secret');
    expect(t.api.write.mock.calls.map((call) => call[1]))
      .toEqual(['csrf-2', 'csrf-3']);
  });

  it('resends no refused write under another account', async () => {
    const t = await setup();
    t.api.write.mockResolvedValueOnce({ kind: 'csrf-rejected' });
    t.auth.refresh.mockImplementationOnce(async () => {
      t.auth.user.value = { id: 'owner-2', hasPassword: true };
    });
    await t.state.accept('p1');
    expect(t.api.write).toHaveBeenCalledOnce();
    expect(t.onSessionLost).toHaveBeenCalledOnce();
  });

  it('waits for a saved form and never accepts a stale card', async () => {
    const t = await setup();
    t.dirty.value = true;
    await t.state.accept('p1');
    const stale = await setup([item({ status: 'stale' })]);
    await stale.state.accept('p1');
    expect(t.api.write).not.toHaveBeenCalled();
    expect(stale.api.write).not.toHaveBeenCalled();
    await stale.state.reject('p1');
    expect(stale.state.status.value).toBe('dismissed');
  });

  it('reuses the key on a retry after no answer', async () => {
    const t = await setup();
    t.api.write.mockResolvedValueOnce({ kind: 'network' });
    await t.state.accept('p1');
    expect(t.state.cards.value.p1).toMatchObject({
      alert: 'network', retry: 'accept',
    });
    await t.state.accept('p1');
    expect(t.keys()[1]).toBe(t.keys()[0]);
  });

  it('confirms a delete, reauthenticates and sends one key', async () => {
    const t = await setup([item({ kind: 'delete', proposed: null })]);
    t.api.write
      .mockResolvedValueOnce({ kind: 'reauth-required' })
      .mockResolvedValueOnce({
        kind: 'accepted', project: null, changedResumes: [],
      });
    await t.state.accept('p1');
    expect(t.state.confirmation.value).toEqual({
      kind: 'delete', proposalId: 'p1', slug: 'demo',
    });
    expect(t.api.write).not.toHaveBeenCalled();
    await t.state.dialogAction.start('delete', project);
    expect(t.state.dialogAction.state.value.kind).toBe('reauth-required');
    expect(t.state.confirmation.value).not.toBeNull();
    await t.state.dialogAction.reauthPassword('secret');
    expect(t.keys()).toHaveLength(2);
    expect(t.keys()[1]).toBe(t.keys()[0]);
    expect(t.onDeleted).toHaveBeenCalledExactlyOnceWith(project);
    expect(t.state.confirmation.value).toBeNull();
  });

  it('sends nothing when the delete is cancelled', async () => {
    const t = await setup([item({ kind: 'delete', proposed: null })]);
    await t.state.accept('p1');
    t.state.cancelConfirmation();
    expect(t.state.confirmation.value).toBeNull();
    expect(t.state.focusRequest.value).toEqual({
      kind: 'accept', proposalId: 'p1',
    });
    expect(t.api.write).not.toHaveBeenCalled();
  });

  it('resends a confirmed delete that got no answer', async () => {
    const t = await setup([item({ kind: 'delete', proposed: null })]);
    t.api.write.mockResolvedValueOnce({ kind: 'network' });
    await t.state.accept('p1');
    await t.state.dialogAction.start('delete', project);
    expect(t.state.confirmation.value).toBeNull();
    expect(t.state.cards.value.p1).toMatchObject({
      alert: 'network', retry: 'accept',
    });
    expect(t.state.focusRequest.value)
      .toEqual({ kind: 'accept', proposalId: 'p1' });
    await t.state.accept('p1');
    expect(t.state.confirmation.value).toBeNull();
    expect(t.keys()[1]).toBe(t.keys()[0]);
  });

  it('reports a session that ends in the confirmation', async () => {
    const t = await setup([item({ kind: 'delete', proposed: null })]);
    t.api.write.mockResolvedValueOnce({ kind: 'session-lost' });
    await t.state.accept('p1');
    await t.state.dialogAction.start('delete', project);
    expect(t.onSessionLost).toHaveBeenCalledOnce();
    expect(t.state.confirmation.value).toBeNull();
  });

  it('holds a reload while the confirmation is open', async () => {
    const t = await setup([item({ kind: 'delete', proposed: null })]);
    await t.state.accept('p1');
    await t.state.reload();
    expect(t.api.list).toHaveBeenCalledOnce();
    t.state.cancelConfirmation();
    await flushPromises();
    expect(t.api.list).toHaveBeenCalledTimes(2);
  });

  it('reads again after a save and reports a missing project', async () => {
    const t = await setup();
    t.loaded.value = { ...project, revision: '8' };
    await flushPromises();
    expect(t.api.list).toHaveBeenCalledTimes(2);
    t.api.list.mockResolvedValueOnce({ kind: 'not-found' });
    await t.state.reload();
    expect(t.onProjectMissing).toHaveBeenCalledOnce();
    expect(t.state.list.value.kind).toBe('none');
  });

  it('asks a rename for reauthentication too', async () => {
    const t = await setup([item({ proposed: { slug: 'other' } as never })]);
    t.api.write.mockResolvedValueOnce({ kind: 'reauth-required' });
    await t.state.accept('p1');
    expect(t.state.dialogAction.state.value.kind).toBe('reauth-required');
    expect(t.state.confirmation.value).toEqual({
      kind: 'address', proposalId: 'p1', slug: 'other',
    });
    t.api.write.mockResolvedValueOnce(accepted);
    await t.state.dialogAction.reauthPassword('secret');
    expect(t.onAccepted).toHaveBeenCalledOnce();
    expect(t.keys()[1]).toBe(t.keys()[0]);
  });

  it.each([
    ['changed', 'changed'],
    ['stale', 'staleNow'],
  ] as const)('reloads and marks the card on %s', async (kind, alert) => {
    const t = await setup();
    t.api.write.mockResolvedValueOnce({ kind });
    await t.state.accept('p1');
    expect(t.state.cards.value.p1?.alert).toBe(alert);
    expect(t.api.list).toHaveBeenCalledTimes(2);
  });

  it('reloads the project on a revision mismatch', async () => {
    const t = await setup();
    t.api.write.mockResolvedValueOnce({ kind: 'revision' });
    await t.state.accept('p1');
    expect(t.onProjectStale).toHaveBeenCalledOnce();
  });

  it('marks refusals, slug conflicts, gone and lost sessions', async () => {
    const t = await setup();
    t.api.write.mockResolvedValueOnce({
      kind: 'invalid', issues: [{ path: 'slug', code: 'invalid_format' }],
    });
    await t.state.accept('p1');
    expect(t.state.cards.value.p1?.alert).toBe('invalid');
    t.api.write.mockResolvedValueOnce({ kind: 'slug-held' });
    await t.state.accept('p1');
    expect(t.state.cards.value.p1?.alert).toBe('slugHeld');
    t.api.write.mockResolvedValueOnce({ kind: 'gone' });
    await t.state.reject('p1');
    expect(t.state.banner.value?.kind).toBe('gone');
    t.api.write.mockResolvedValueOnce({ kind: 'session-lost' });
    await t.state.reject('p1');
    expect(t.onSessionLost).toHaveBeenCalledOnce();
  });
});
