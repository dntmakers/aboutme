import { createPinia, setActivePinia } from 'pinia';
import { computed, ref } from 'vue';
import { describe, expect, it, vi } from 'vitest';

import { sendWithCsrf } from '../../app/composables/projectsApi';
import { captureCommand } from '../../app/editor/commands';
import { createMutationCoordinator } from '../../app/editor/coordinator';
import { useResumeStore } from '../../app/stores/resumes';
import { acceptedFixture } from './fixture';

const runtime = {
  nowEpochMs: () => 0,
  uuid: () => 'id-1',
  delay: async () => {},
};

function switchingAuth() {
  const userId = ref('owner-1');
  const token = ref('csrf-owner-1');
  return {
    user: computed(() => ({ id: userId.value })),
    csrfToken: computed(() => token.value),
    authState: computed(() => 'authenticated' as const),
    recheckAccount: () => null,
    refresh: vi.fn(async () => {
      userId.value = 'owner-2';
      token.value = 'csrf-owner-2';
    }),
  };
}

describe('an account switch behind a rejected CSRF token', () => {
  it('holds a queued editor save and never sends it again', async () => {
    setActivePinia(createPinia());
    const accepted = acceptedFixture();
    const store = useResumeStore();
    store.initialize(accepted);
    store.enqueue(
      accepted.metadata.id,
      captureCommand(
        accepted,
        {
          resumeId: accepted.metadata.id,
          ownerId: 'owner-1',
          sequence: 1,
          dependencyIds: [],
          intent: { kind: 'metadataField', field: 'title', value: 'Ada' },
        },
        runtime,
      ),
    );
    const dispatch = vi.fn().mockResolvedValue({ kind: 'csrf-rejected' });
    const auth = switchingAuth();
    const coordinator = createMutationCoordinator({
      api: { dispatch } as never,
      store,
      auth: auth as never,
      runtime,
    });

    await coordinator.flush(accepted.metadata.id);
    await coordinator.flush(accepted.metadata.id);

    expect(auth.refresh).toHaveBeenCalledOnce();
    expect(dispatch).toHaveBeenCalledOnce();
    expect(dispatch.mock.calls[0]![1]).toBe('csrf-owner-1');
    const record = store.recordFor(accepted.metadata.id)!;
    expect(record.sessionLost).toBe(true);
    expect(record.attempt?.queueItem.ownerId).toBe('owner-1');
  });

  it('does not send a resume creation again', async () => {
    const dispatch = vi.fn().mockResolvedValue({ kind: 'csrf-rejected' });
    const coordinator = createMutationCoordinator({
      api: { dispatch } as never,
      store: {} as never,
      auth: switchingAuth() as never,
      runtime,
    });

    await expect(coordinator.createResume({
      kind: 'resumeCreate',
      id: 'create-1',
      ownerId: 'owner-1',
      sequence: 1,
      title: 'Ada',
    })).resolves.toMatchObject({ kind: 'blocked', reason: 'session-lost' });

    expect(dispatch).toHaveBeenCalledOnce();
  });

  it('does not send a project or evidence write again', async () => {
    const send = vi.fn().mockResolvedValue({
      kind: 'failed', failure: 'csrf-rejected',
    });

    await expect(sendWithCsrf(switchingAuth() as never, 'owner-1', send))
      .resolves.toEqual({ kind: 'failed', failure: 'session-lost' });

    expect(send).toHaveBeenCalledOnce();
  });
});
