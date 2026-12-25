import {
  computed, getCurrentScope, inject, onScopeDispose, watch,
  type Ref,
} from 'vue';

import type { ReviewState } from '../editor/proposalState';
import {
  createProposalsController,
  type ProposalsController,
} from '../editor/proposalsController';
import type { SaveState } from '../editor/types';
import { ProposalSignalKey } from '../realtime/proposalSignal';
import { useResumeStore, type ResumeRecord } from '../stores/resumes';
import { useAuth } from './useAuth';
import {
  browserEditorRuntime,
  type ResumeEditorActions,
} from './useResumeEditor';

export interface EditorProposalsInputs {
  readonly saveState: Readonly<Ref<SaveState>>;
  readonly record: () => ResumeRecord;
  readonly sessionCheckFailing: () => boolean;
  readonly actions: ResumeEditorActions;
  readonly enabled?: Readonly<Ref<boolean>>;
  readonly frames?: Readonly<Ref<number>>;
  readonly controller?: ProposalsController;
}

export function useEditorProposals(inputs: EditorProposalsInputs) {
  const enabled = inputs.enabled ?? useCapabilities().changeReview;
  const frames = inputs.frames ?? inject(ProposalSignalKey, undefined)?.frames;

  const acceptBlocked = computed(
    () =>
      (inputs.saveState.value !== 'saved' && inputs.saveState.value !== 'idle')
      || inputs.record().conflicts.length > 0
      || inputs.sessionCheckFailing(),
  );
  const proposals: ProposalsController = inputs.controller
    ?? createProposalsController({
      resumeId: inputs.record().accepted.metadata.id,
      store: useResumeStore(),
      auth: useAuth(),
      runtime: browserEditorRuntime,
      refresh: () => inputs.actions.refresh(),
      acceptBlocked: () => acceptBlocked.value,
    });
  const reviewState = computed<ReviewState>(() => {
    const { live, reviewEnabled } = inputs.record().accepted.metadata;
    if (!live) return 'unpublished';
    return reviewEnabled === false ? 'off' : 'on';
  });

  watch(enabled, (on) => {
    if (on) proposals.start();
    else proposals.stop();
  }, { immediate: true });
  if (frames !== undefined) watch(frames, () => proposals.frame());
  watch(
    () => inputs.record().accepted.revision,
    () => proposals.revisionChanged(),
  );
  watch(() => inputs.record().sessionLost, (lost) => {
    if (!lost) void proposals.reload();
  });

  if (import.meta.client) {
    const sync = (): void => proposals.setOnline(window.navigator.onLine);
    sync();
    window.addEventListener('online', sync);
    window.addEventListener('offline', sync);
    if (getCurrentScope() !== undefined) {
      onScopeDispose(() => {
        window.removeEventListener('online', sync);
        window.removeEventListener('offline', sync);
        proposals.stop();
      });
    }
  }

  return { proposals, enabled, reviewState, acceptBlocked };
}
