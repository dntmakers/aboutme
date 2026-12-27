import { flushPromises } from '@vue/test-utils';
import { describe, expect, it } from 'vitest';

import {
  createProposalsController,
} from '../../../app/editor/proposalsController';
import type { ResumeProposalItem } from '../../../app/editor/proposalsApi';
import { parseRevision } from '../../../app/editor/revision';
import { acceptedFixture } from '../fixture';
import { apiChange, apiProposal, fakeDeps } from './support';

async function opened(
  initial = [apiProposal('p1', [apiChange('a'), apiChange('b')])],
) {
  const fake = fakeDeps(initial);
  const controller = createProposalsController(fake.deps);
  controller.start();
  controller.open();
  await flushPromises();
  return { ...fake, controller };
}

const target = { section: null, entry: null, field: null };

function item(
  kind: 'entry' | 'entryOrder' | 'title' | 'details',
): ResumeProposalItem {
  const section = { key: 'work', sectionType: 'work', displayName: '' };
  const values = {
    entry: { current: null, proposed: { id: 'one' } },
    entryOrder: { current: [], proposed: [{ id: 'one', label: '' }] },
    title: { current: 'Old', proposed: 'New' },
    details: { current: null, proposed: [] },
  }[kind];
  return {
    key: `part:${kind}`,
    kind,
    status: 'pending',
    target: kind === 'title' || kind === 'details'
      ? target
      : { ...target, section },
    ...values,
  } as ResumeProposalItem;
}

function accepted() {
  return acceptedFixture({ revision: parseRevision('5') });
}

describe('proposals controller', () => {
  it('counts pending and stale changes of every assistant', async () => {
    const { controller } = await opened([
      apiProposal('p1', [apiChange('a'), apiChange('b', { status: 'stale' })]),
      apiProposal('p2', [apiChange('c')]),
    ]);
    expect(controller.count.value).toBe(3);
  });

  it('reads nothing before it starts', async () => {
    const fake = fakeDeps([]);
    const controller = createProposalsController(fake.deps);
    controller.frame();
    await controller.reload();
    expect(fake.api.list).not.toHaveBeenCalled();
    expect(controller.count.value).toBeNull();
  });

  it('sends no change that is still being checked, alone or with all',
    async () => {
      const fake = fakeDeps(
        [apiProposal('p1', [apiChange('a'), apiChange('b')])]);
      const checking = new Set(['b']);
      const controller = createProposalsController({
        ...fake.deps, changeBlocked: (change) => checking.has(change.id),
      });
      controller.start();
      controller.open();
      await flushPromises();

      await controller.accept('p1', 'b');
      controller.openAcceptAll('p1');
      expect(controller.dialog.value).toBeNull();
      expect(fake.api.write).not.toHaveBeenCalled();

      checking.clear();
      controller.openAcceptAll('p1');
      checking.add('b');
      await controller.confirmAll();
      expect(fake.api.write).not.toHaveBeenCalled();
      checking.clear();
      await controller.confirmAll();
      expect(fake.api.write).toHaveBeenCalledOnce();
    });

  it('still rejects a change that is being checked', async () => {
    const fake = fakeDeps([apiProposal('p1', [apiChange('a')])]);
    const controller = createProposalsController({
      ...fake.deps, changeBlocked: () => true,
    });
    controller.start();
    await flushPromises();
    await controller.reject('p1', 'a');
    expect(fake.api.write).toHaveBeenCalledOnce();
  });

  it('accepts one change with its sequence and the list revision', async () => {
    const { controller, api, server, store } = await opened();
    api.write.mockImplementationOnce(async () => {
      server.proposals = [apiProposal('p1', [apiChange('b')])];
      return { kind: 'accepted', resume: accepted() };
    });
    await controller.accept('p1', 'a');
    expect(api.write.mock.calls[0]![0]).toMatchObject({
      operation: 'accept',
      proposalId: 'p1',
      revision: '4',
      changes: [{ id: 'a', sequence: 1 }],
    });
    expect(store.adoptComplete).toHaveBeenCalledOnce();
    expect(store.setTemplateState).toHaveBeenCalledWith('resume-1', null);
    expect(controller.banner.value).toMatchObject({
      kind: 'accepted', count: 1,
    });
    expect(controller.count.value).toBe(1);
    expect(controller.focusRequest.value).toEqual({
      kind: 'card', changeId: 'b',
    });
  });

  it('waits for the Saved state before accept but not reject', async () => {
    const { controller, api, blocked } = await opened();
    blocked.value = true;
    await controller.accept('p1', 'a');
    controller.openAcceptAll('p1');
    expect(api.write).not.toHaveBeenCalled();
    expect(controller.dialog.value).toBeNull();
    await controller.reject('p1', 'a');
    expect(api.write.mock.calls[0]![0]).toMatchObject({
      operation: 'reject', revision: undefined,
    });
  });

  it('dismisses a stale change and never accepts it', async () => {
    const { controller, api } = await opened([
      apiProposal('p1', [apiChange('a', { status: 'stale' })]),
    ]);
    await controller.accept('p1', 'a');
    expect(api.write).not.toHaveBeenCalled();
    await controller.reject('p1', 'a');
    expect(controller.banner.value?.kind).toBe('dismissed');
  });

  it('selects pending changes for accept all and all for reject', async () => {
    const { controller, api } = await opened([
      apiProposal('p1', [apiChange('a'), apiChange('s', { status: 'stale' })]),
      apiProposal('p2', [apiChange('c')]),
    ]);
    controller.openAcceptAll('p1');
    await controller.confirmAll();
    expect(api.write.mock.calls[0]![0].changes).toEqual([
      { id: 'a', sequence: 1 },
    ]);
    controller.openRejectAll('p1');
    await controller.confirmAll();
    expect(api.write.mock.calls[1]![0].changes.map((c) => c.id))
      .toEqual(['a', 's']);
    expect(controller.dialog.value).toBeNull();
  });

  it('reuses the key and revision on a network retry', async () => {
    const { controller, api } = await opened();
    api.write.mockResolvedValueOnce({ kind: 'network' });
    await controller.accept('p1', 'a');
    expect(controller.cards.value.a).toMatchObject({
      alert: 'network', retry: 'accept',
    });
    await controller.accept('p1', 'a');
    const [first, second] = api.write.mock.calls;
    expect(second![0].idempotencyKey).toBe(first![0].idempotencyKey);
    expect(second![0].revision).toBe(first![0].revision);
  });

  it('keeps an accept-all dialog and its key on no answer', async () => {
    const { controller, api } = await opened();
    api.write.mockResolvedValueOnce({ kind: 'network' });
    controller.openAcceptAll('p1');
    await controller.confirmAll();
    expect(controller.dialog.value?.phase).toBe('network');
    await controller.confirmAll();
    const [first, second] = api.write.mock.calls;
    expect(second![0].idempotencyKey).toBe(first![0].idempotencyKey);
  });

  it('reloads and marks the card on proposal_changed', async () => {
    const { controller, api, server } = await opened();
    api.write.mockImplementationOnce(async () => {
      server.proposals = [
        apiProposal('p1', [apiChange('a', { sequence: 2 }), apiChange('b')]),
      ];
      return { kind: 'changed' };
    });
    await controller.accept('p1', 'a');
    expect(controller.cards.value.a).toMatchObject({
      alert: 'changed', updated: true,
    });
    await controller.accept('p1', 'a');
    const [first, second] = api.write.mock.calls;
    expect(second![0].idempotencyKey).not.toBe(first![0].idempotencyKey);
  });

  it('says gone when a changed card left', async () => {
    const { controller, api, server } = await opened();
    api.write.mockImplementationOnce(async () => {
      server.proposals = [apiProposal('p1', [apiChange('b')])];
      return { kind: 'changed' };
    });
    await controller.accept('p1', 'a');
    expect(controller.banner.value?.kind).toBe('gone');
  });

  it('counts the stale changes after proposal_stale', async () => {
    const { controller, api, server } = await opened();
    api.write.mockImplementationOnce(async () => {
      server.proposals = [
        apiProposal('p1', [
          apiChange('a', { status: 'stale' }), apiChange('b'),
        ]),
      ];
      return { kind: 'stale' };
    });
    controller.openAcceptAll('p1');
    await controller.confirmAll();
    expect(controller.groups.value.p1?.alert)
      .toEqual({ kind: 'staleAll', count: 1 });
    expect(controller.dialog.value).toBeNull();
  });

  it('adopts the winner of a 412 and uses a new key next', async () => {
    const { controller, api, deps, store, server } = await opened();
    api.write.mockImplementationOnce(async () => {
      server.revision = '6';
      return {
        kind: 'revision',
        winner: {
          revision: parseRevision('6'),
          document: accepted().document,
        },
      };
    });
    await controller.accept('p1', 'a');
    expect(store.adoptStaleWinner).toHaveBeenCalledOnce();
    expect(deps.refresh).toHaveBeenCalledOnce();
    expect(controller.cards.value.a?.alert).toBe('revisionChanged');
    await controller.accept('p1', 'a');
    const [first, second] = api.write.mock.calls;
    expect(second![0].revision).toBe('6');
    expect(second![0].idempotencyKey).not.toBe(first![0].idempotencyKey);
  });

  it('keeps issue paths of an invalid accept', async () => {
    const { controller, api } = await opened();
    api.write.mockResolvedValueOnce({
      kind: 'invalid',
      issues: [{ path: 'content.work', code: 'too_long' }],
    });
    await controller.accept('p1', 'a');
    expect(controller.cards.value.a?.alert).toBe('invalid');
    expect(controller.issues.value.a?.[0]?.path).toBe('content.work');
  });

  it('reports a missing proposal, a lost session and other codes', async () => {
    const { controller, api, store } = await opened();
    api.write.mockResolvedValueOnce({ kind: 'gone' });
    await controller.reject('p1', 'a');
    expect(controller.banner.value?.kind).toBe('gone');
    api.write.mockResolvedValueOnce({ kind: 'failed' });
    await controller.accept('p1', 'a');
    expect(controller.cards.value.a?.alert).toBe('failed');
    api.write.mockResolvedValueOnce({ kind: 'session-lost' });
    await controller.accept('p1', 'a');
    expect(store.markSessionLost).toHaveBeenCalledWith('resume-1');
  });

  it('names a project that another entry already links', async () => {
    const { controller, api } = await opened();
    api.write.mockResolvedValue({ kind: 'project-linked' });
    await controller.accept('p1', 'a');
    expect(controller.cards.value.a?.alert).toBe('projectLinked');
    controller.openAcceptAll('p1');
    await controller.confirmAll();
    expect(controller.groups.value.p1?.alert)
      .toEqual({ kind: 'projectLinkedAll' });
  });

  it('accepts the next card at once with the revision just saved',
    async () => {
      const { controller, api, server } = await opened();
      let answerRead: () => void = () => {};
      const answers: string[] = [];
      api.write.mockImplementation(async (write) => {
        answers.push(write.revision!);
        server.revision = String(Number(write.revision) + 1);
        server.proposals = answers.length === 1
          ? [apiProposal('p1', [apiChange('b')])]
          : [];
        return {
          kind: 'accepted',
          resume: acceptedFixture({
            revision: parseRevision(server.revision),
          }),
        };
      });
      const list = api.list.getMockImplementation()!;
      api.list.mockImplementationOnce(async (id) => {
        await new Promise<void>((done) => {
          answerRead = done;
        });
        return list(id);
      });
      const first = controller.accept('p1', 'a');
      await flushPromises();
      expect(controller.busy.value).toBe(false);
      const second = controller.accept('p1', 'b');
      await flushPromises();
      expect(answers).toEqual(['4', '5']);
      answerRead();
      await Promise.all([first, second]);
      await flushPromises();
      expect(controller.cards.value.b?.alert).toBeUndefined();
      expect(controller.banner.value?.kind).toBe('accepted');
      expect(controller.count.value).toBe(0);
    });

  it('sends the revision the editor holds when the list is older',
    async () => {
      const { controller, api, store } = await opened();
      store.recordFor.mockReturnValue({
        accepted: acceptedFixture({ revision: parseRevision('9') }),
        conflicts: [],
        sessionLost: false,
      });
      await controller.accept('p1', 'a');
      expect(api.write.mock.calls[0]![0].revision).toBe('9');
    });

  it('puts the result where the decided card was', async () => {
    const { controller, server } = await opened([apiProposal('p1', [
      apiChange('a'), apiChange('b'), apiChange('c'),
    ])]);
    server.proposals = [apiProposal('p1', [apiChange('a'), apiChange('c')])];
    await controller.reject('p1', 'b');
    expect(controller.banner.value?.at)
      .toEqual({ proposalId: 'p1', before: 'c' });
    server.proposals = [apiProposal('p1', [apiChange('a')])];
    await controller.reject('p1', 'c');
    expect(controller.banner.value?.at)
      .toEqual({ proposalId: 'p1', before: null });
    server.proposals = [];
    await controller.reject('p1', 'a');
    expect(controller.banner.value?.at).toBeUndefined();
  });

  it('keeps the updated marks over a visit to the editor', async () => {
    const { controller, server } = await opened();
    server.proposals = [
      apiProposal('p1', [apiChange('a', { sequence: 2 }), apiChange('b')]),
    ];
    await controller.reload();
    controller.close({ keepMarks: true });
    expect(controller.cards.value.a).toEqual({ updated: true });
    controller.close();
    expect(controller.cards.value.a).toBeUndefined();
  });

  it('marks a joined card with an id of its own as updated', async () => {
    const order = item('entryOrder');
    const { controller, server } = await opened([apiProposal('p1', [
      apiChange('a', { sequence: 1, items: [item('entry')] }),
      apiChange('b', { sequence: 2, items: [order] }),
    ])]);
    for (const sequence of [2, 3]) {
      const id = `joined-${sequence}`;
      server.proposals = [apiProposal('p1', [
        apiChange(id, { sequence, items: [item('entry'), order] }),
      ])];
      controller.frame();
      await flushPromises();
      expect(controller.cards.value[id]?.updated).toBe(true);
      expect(controller.announcement.value).toBeNull();
    }
  });

  it('retries once after a rejected CSRF token', async () => {
    const { controller, api, auth } = await opened();
    api.write.mockResolvedValueOnce({ kind: 'csrf-rejected' });
    await controller.reject('p1', 'a');
    expect(auth.refresh).toHaveBeenCalledOnce();
    expect(api.write).toHaveBeenCalledTimes(2);
  });

  it('holds actions until Retry-After passes', async () => {
    const { controller, api, endDelay } = await opened();
    api.write.mockResolvedValueOnce({
      kind: 'rate-limited', retryAfterMs: 5_000,
    });
    await controller.accept('p1', 'a');
    expect(controller.cards.value.a?.alert).toBe('busy');
    await controller.accept('p1', 'a');
    expect(api.write).toHaveBeenCalledTimes(1);
    endDelay();
    await flushPromises();
    await controller.accept('p1', 'a');
    expect(api.write).toHaveBeenCalledTimes(2);
  });

  it('sends nothing offline and reloads when back', async () => {
    const { controller, api } = await opened();
    controller.setOnline(false);
    await controller.reject('p1', 'a');
    expect(api.write).not.toHaveBeenCalled();
    const reads = api.list.mock.calls.length;
    controller.setOnline(true);
    await flushPromises();
    expect(api.list.mock.calls.length).toBe(reads + 1);
  });

  it('reloads on a frame and announces arrivals and withdrawals', async () => {
    const { controller, server } = await opened();
    server.proposals = [
      apiProposal('p1', [
        apiChange('a'), apiChange('b'), apiChange('c', { sequence: 2 }),
      ]),
    ];
    controller.frame();
    await flushPromises();
    expect(controller.announcement.value).toEqual({
      kind: 'arrived', count: 1, name: 'Assistant p1',
    });
    server.proposals = [apiProposal('p1', [apiChange('a')])];
    controller.frame();
    await flushPromises();
    expect(controller.announcement.value).toEqual({ kind: 'withdrawn' });
  });

  it('holds a frame reload while a dialog is open', async () => {
    const { controller, api } = await opened();
    controller.openRejectAll('p1');
    const reads = api.list.mock.calls.length;
    controller.frame();
    await flushPromises();
    expect(api.list.mock.calls.length).toBe(reads);
    controller.closeDialog();
    await flushPromises();
    expect(api.list.mock.calls.length).toBe(reads + 1);
  });

  it('keeps the busy text of an accept-all dialog until a retry', async () => {
    const { controller, api, endDelay } = await opened();
    api.write.mockResolvedValueOnce({
      kind: 'public-state-busy', retryAfterMs: 1_000,
    });
    controller.openAcceptAll('p1');
    await controller.confirmAll();
    expect(controller.dialog.value?.phase).toBe('later');
    expect(controller.coolingDown.value).toBe(true);
    endDelay();
    await flushPromises();
    expect(controller.coolingDown.value).toBe(false);
    expect(controller.dialog.value?.phase).toBe('later');
    await controller.confirmAll();
    const [first, second] = api.write.mock.calls;
    expect(second![0].idempotencyKey).toBe(first![0].idempotencyKey);
  });

  it.each([
    [{ kind: 'invalid', issues: [] }, 'invalidAll'],
    [{ kind: 'failed' }, 'failed'],
  ] as const)('moves to the group after a refused accept all', async (
    result, alert,
  ) => {
    const { controller, api } = await opened();
    api.write.mockResolvedValueOnce(result);
    controller.openAcceptAll('p1');
    await controller.confirmAll();
    expect(controller.dialog.value).toBeNull();
    expect(controller.groups.value.p1?.alert?.kind).toBe(alert);
    expect(controller.focusRequest.value).toEqual({
      kind: 'group', proposalId: 'p1',
    });
  });

  it('drops a read that ends while a dialog is open', async () => {
    const { controller, server } = await opened();
    server.proposals = [];
    const reading = controller.reload();
    controller.openRejectAll('p1');
    await reading;
    expect(controller.count.value).toBe(2);
    controller.closeDialog();
    await flushPromises();
    expect(controller.count.value).toBe(0);
  });

  it('calls a joined change neither withdrawn nor new', async () => {
    const order = item('entryOrder');
    const { controller, server } = await opened([apiProposal('p1', [
      apiChange('a', { sequence: 1, items: [item('entry')] }),
      apiChange('b', { sequence: 2, items: [order] }),
    ])]);
    const joined = apiChange('a', {
      sequence: 2, items: [item('entry'), order],
    });
    const apart = server.proposals;
    server.proposals = [apiProposal('p1', [joined])];
    controller.frame();
    await flushPromises();
    expect(controller.announcement.value).toBeNull();
    expect(controller.cards.value.a?.updated).toBe(true);
    server.proposals = apart;
    controller.frame();
    await flushPromises();
    expect(controller.announcement.value).toBeNull();
    expect(controller.count.value).toBe(2);
  });

  it('marks a joined card whose own number did not move', async () => {
    const order = item('entryOrder');
    const { controller, server } = await opened([apiProposal('p1', [
      apiChange('a', { sequence: 2, items: [item('entry')] }),
      apiChange('b', { sequence: 1, items: [order] }),
    ])]);
    server.proposals = [apiProposal('p1', [
      apiChange('a', { sequence: 2, items: [item('entry'), order] }),
    ])];
    controller.frame();
    await flushPromises();
    expect(controller.cards.value.a?.updated).toBe(true);
    expect(controller.announcement.value).toBeNull();
  });

  it('moves to the change that took in the one acted on', async () => {
    const order = item('entryOrder');
    const { controller, api, server } = await opened([apiProposal('p1', [
      apiChange('a', { sequence: 1, items: [item('entry')] }),
      apiChange('b', { sequence: 2, items: [order] }),
    ])]);
    api.write.mockImplementationOnce(async () => {
      server.proposals = [apiProposal('p1', [
        apiChange('a', { sequence: 2, items: [item('entry'), order] }),
      ])];
      return { kind: 'changed' };
    });
    await controller.reject('p1', 'b');
    expect(controller.banner.value).toBeNull();
    expect(controller.cards.value.a?.alert).toBe('changed');
    expect(controller.focusRequest.value).toEqual({
      kind: 'card', changeId: 'a',
    });
  });

  it('counts the stale members a joined change split into', async () => {
    const order = item('entryOrder');
    const { controller, api, server } = await opened([apiProposal('p1', [
      apiChange('a', { sequence: 2, items: [item('entry'), order] }),
      apiChange('c', { sequence: 3, items: [item('title')] }),
    ])]);
    api.write.mockImplementationOnce(async () => {
      server.proposals = [apiProposal('p1', [
        apiChange('a', { sequence: 1, items: [item('entry')] }),
        apiChange('b', { sequence: 2, status: 'stale', items: [order] }),
        apiChange('c', { sequence: 3, items: [item('title')] }),
      ])];
      return { kind: 'stale' };
    });
    controller.openAcceptAll('p1');
    await controller.confirmAll();
    expect(controller.groups.value.p1?.alert)
      .toEqual({ kind: 'staleAll', count: 1 });
  });

  it('says gone when the whole proposal left before accept all', async () => {
    const { controller, api, server } = await opened();
    api.write.mockImplementationOnce(async () => {
      server.proposals = [];
      return { kind: 'changed' };
    });
    controller.openAcceptAll('p1');
    await controller.confirmAll();
    expect(controller.banner.value?.kind).toBe('gone');
    expect(controller.focusRequest.value).toEqual({ kind: 'banner' });
  });

  it('fails the read when a pending change cannot be shown', async () => {
    const broken = { ...item('details'), proposed: ['x'] } as never;
    const { controller, server } = await opened([
      apiProposal('p1', [apiChange('a', { items: [broken] })]),
    ]);
    expect(controller.list.value.kind).toBe('failed');
    server.proposals = [
      apiProposal('p1', [
        apiChange('a', { status: 'stale', items: [broken] }), apiChange('b'),
      ]),
    ];
    await controller.reload();
    expect(controller.count.value).toBe(2);
  });

  it('sends nothing while the token is withheld', async () => {
    const { controller, api, auth } = await opened();
    auth.csrfToken.value = null;
    await controller.accept('p1', 'a');
    await controller.reject('p1', 'a');
    expect(api.write).not.toHaveBeenCalled();
  });

  it('takes the token of the moment and resends none under another account',
    async () => {
      const { controller, api, auth, store } = await opened();
      auth.csrfToken.value = 'csrf-2';
      api.write.mockResolvedValueOnce({ kind: 'csrf-rejected' });
      auth.refresh.mockImplementationOnce(async () => {
        auth.user.value = { id: 'owner-2' };
      });
      await controller.accept('p1', 'a');
      expect(api.write.mock.calls.map((call) => call[1])).toEqual(['csrf-2']);
      expect(store.markSessionLost).toHaveBeenCalledWith('resume-1');
    });

  it('forgets an announcement when the panel opens or closes', async () => {
    const { controller, server } = await opened([]);
    controller.close();
    server.proposals = [apiProposal('p1', [apiChange('a')])];
    controller.frame();
    await flushPromises();
    expect(controller.announcement.value?.kind).toBe('arrived');
    controller.open();
    expect(controller.announcement.value).toBeNull();
  });

  it('keeps cards when a later read fails', async () => {
    const { controller, api } = await opened();
    api.list.mockResolvedValueOnce({ kind: 'network' });
    await controller.reload();
    expect(controller.loadFailed.value).toBe(true);
    expect(controller.count.value).toBe(2);
  });

  it('drops a late read after stop', async () => {
    const { controller } = await opened();
    const reading = controller.reload();
    controller.stop();
    await reading;
    expect(controller.list.value.kind).toBe('loading');
  });
});
