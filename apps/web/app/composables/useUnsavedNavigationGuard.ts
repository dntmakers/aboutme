import {
  computed,
  onBeforeUnmount,
  onMounted,
  shallowReactive,
  shallowRef,
  type ComputedRef,
  type Ref,
} from 'vue';
import { onBeforeRouteLeave } from 'vue-router';

import type { ResumeRecord } from '../stores/resumes';
import type { FieldDrafts } from './useFieldDrafts';

export function hasUnsavedEdits(record: ResumeRecord | undefined): boolean {
  return (
    record !== undefined
    && (record.pending.length > 0
      || record.attempt !== null
      || record.conflicts.length > 0
      || Object.keys(record.issues).length > 0
      || record.templateState?.kind === 'partial'
      || (record.completeReadRequired && !record.discarded)
      || record.opaquePhotoOutcome !== null)
  );
}

export function hasUnsafeWork(record: ResumeRecord | undefined): boolean {
  return record?.sessionLost === true || hasUnsavedEdits(record);
}

export function shouldRetainEditorOnSessionLoss(
  record: ResumeRecord | undefined,
): boolean {
  return hasUnsafeWork(record);
}

export function flushAndCheckUnsaved(
  record: ResumeRecord | undefined,
  drafts: FieldDrafts | undefined,
): boolean {
  const draftsRemain = drafts?.flushAll() ?? false;
  return draftsRemain || hasUnsafeWork(record);
}

export function useUnsavedNavigationGuard(
  record: Readonly<Ref<ResumeRecord | undefined>>,
  drafts?: FieldDrafts,
): void {
  const unsafe = (): boolean => flushAndCheckUnsaved(record.value, drafts);
  onBeforeRouteLeave(() => !unsafe()
    && (record.value?.discarded === true || !holdsUnsavedWork()));
  useHeldWork(unsafe);
}

const activeGuards = shallowReactive(new Set<() => boolean>());

export function holdsUnsavedWork(): boolean {
  return [...activeGuards].some((unsafe) => unsafe());
}

export function useHeldWork(unsafe: () => boolean): void {
  const beforeUnload = (event: BeforeUnloadEvent): void => {
    if (!unsafe()) return;
    event.preventDefault();
    event.returnValue = '';
  };

  onMounted(() => {
    activeGuards.add(unsafe);
    window.addEventListener('beforeunload', beforeUnload);
  });
  onBeforeUnmount(() => {
    activeGuards.delete(unsafe);
    window.removeEventListener('beforeunload', beforeUnload);
  });
}

export function useLeaveGuard(
  unsafe: () => boolean,
  confirmLeave?: () => Promise<boolean>,
): () => void {
  let released = false;
  onBeforeRouteLeave(() => released || !holdsUnsavedWork()
    || (confirmLeave?.() ?? false));
  useHeldWork(() => !released && unsafe());
  return () => {
    released = true;
  };
}

export interface LeaveQuestion {
  readonly asking: ComputedRef<boolean>;
  readonly leaveFreely: () => void;
  answer(leave: boolean): void;
}

export function useLeaveQuestion(
  unsafe: () => boolean = () => false,
): LeaveQuestion {
  const waiting = shallowRef<((leave: boolean) => void) | null>(null);
  function answer(leave: boolean): void {
    const resolve = waiting.value;
    waiting.value = null;
    resolve?.(leave);
  }
  const leaveFreely = useLeaveGuard(unsafe, () => {
    answer(false);
    return new Promise((resolve) => {
      waiting.value = resolve;
    });
  });
  return {
    asking: computed(() => waiting.value !== null),
    leaveFreely,
    answer,
  };
}
