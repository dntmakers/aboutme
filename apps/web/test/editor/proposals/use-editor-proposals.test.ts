import { flushPromises } from '@vue/test-utils';
import { describe, expect, it, vi } from 'vitest';
import { effectScope, reactive, ref } from 'vue';

import {
  useEditorProposals,
} from '../../../app/composables/useEditorProposals';
import type {
  ResumeEditorActions,
} from '../../../app/composables/useResumeEditor';
import type {
  ProposalsController,
} from '../../../app/editor/proposalsController';
import { parseRevision } from '../../../app/editor/revision';
import type { SaveState } from '../../../app/editor/types';
import type { ResumeRecord } from '../../../app/stores/resumes';
import { acceptedFixture } from '../fixture';

function setup() {
  const record = reactive({
    accepted: acceptedFixture(),
    conflicts: [] as unknown[],
    sessionLost: false,
  });
  const controller = {
    start: vi.fn(),
    stop: vi.fn(),
    frame: vi.fn(),
    revisionChanged: vi.fn(),
    reload: vi.fn(async () => {}),
    setOnline: vi.fn(),
  };
  const enabled = ref(false);
  const frames = ref(0);
  const saveState = ref<SaveState>('saved');
  const scope = effectScope();
  const result = scope.run(() => useEditorProposals({
    saveState,
    record: () => record as unknown as ResumeRecord,
    sessionCheckFailing: () => false,
    actions: {} as ResumeEditorActions,
    enabled,
    frames,
    controller: controller as unknown as ProposalsController,
  }))!;
  return { record, controller, enabled, frames, saveState, scope, result };
}

describe('useEditorProposals', () => {
  it('follows the capability, frames, revisions and sign-in', async () => {
    const t = setup();
    expect(t.controller.start).not.toHaveBeenCalled();
    t.enabled.value = true;
    await flushPromises();
    expect(t.controller.start).toHaveBeenCalledOnce();
    t.frames.value = 1;
    await flushPromises();
    expect(t.controller.frame).toHaveBeenCalledOnce();
    t.record.accepted = acceptedFixture({ revision: parseRevision('2') });
    await flushPromises();
    expect(t.controller.revisionChanged).toHaveBeenCalledOnce();
    t.record.sessionLost = true;
    await flushPromises();
    t.record.sessionLost = false;
    await flushPromises();
    expect(t.controller.reload).toHaveBeenCalledOnce();
    t.scope.stop();
    expect(t.controller.stop).toHaveBeenCalled();
  });

  it('blocks accept until saved and names the review state', () => {
    const t = setup();
    expect(t.result.acceptBlocked.value).toBe(false);
    t.saveState.value = 'saving';
    expect(t.result.acceptBlocked.value).toBe(true);
    expect(t.result.reviewState.value).toBe('unpublished');
    t.record.accepted = acceptedFixture({
      metadata: { ...acceptedFixture().metadata, live: true },
    });
    expect(t.result.reviewState.value).toBe('on');
    t.record.accepted = acceptedFixture({
      metadata: {
        ...acceptedFixture().metadata, live: true, reviewEnabled: false,
      },
    });
    expect(t.result.reviewState.value).toBe('off');
    t.scope.stop();
  });
});
