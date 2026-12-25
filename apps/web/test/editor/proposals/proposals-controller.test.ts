import { flushPromises } from '@vue/test-utils';
import { describe, expect, it } from 'vitest';

import {
  createProposalsController,
} from '../../../app/editor/proposalsController';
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
    api.write.mockResolvedValueOnce({ kind: 'project-linked' });
    await controller.accept('p1', 'a');
    expect(controller.cards.value.a?.alert).toBe('failed');
    api.write.mockResolvedValueOnce({ kind: 'session-lost' });
    await controller.accept('p1', 'a');
    expect(store.markSessionLost).toHaveBeenCalledWith('resume-1');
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
      apiProposal('p1', [apiChange('a'), apiChange('b'), apiChange('c')]),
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
