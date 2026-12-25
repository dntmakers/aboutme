import {
  computed, getCurrentScope, onScopeDispose, ref, shallowRef, watch,
} from 'vue';

import type { SkillEvidence } from '../components/skills/skillEvidence';
import {
  filterCounts,
  filterSkills,
  keptFilter,
  keptResumeId,
  skillsForResume,
  type EvidenceFilter,
} from '../components/skills/skillEvidenceState';
import { signedOutRedirect } from '../utils/returnPath';
import { isPinnedAccount } from './pinnedWrite';
import {
  createSkillEvidenceApi,
  type SkillEvidenceApi,
} from './skillEvidenceApi';
import {
  useAccountChanged,
  useAuth,
  type UseAuthReturn,
} from './useAuth';

export interface SkillEvidenceDeps {
  readonly api?: SkillEvidenceApi;
  readonly auth?: Pick<
    UseAuthReturn, 'authState' | 'recheckAccount' | 'refresh'
  >;
  readonly navigate?: (path: string) => unknown;
}

export type SkillEvidenceAnnouncement
  = | { readonly kind: 'showing'; readonly count: number }
    | { readonly kind: 'reloaded' };

const MAX_TIMER_MS = 2_147_483_647;

export function useSkillEvidence(deps: SkillEvidenceDeps = {}) {
  const api = deps.api ?? createSkillEvidenceApi();
  const auth = deps.auth ?? useAuth();
  const navigate = deps.navigate ?? ((path: string) => navigateTo(path));
  const accountChanged = useAccountChanged();

  const data = shallowRef<SkillEvidence | null>(null);
  const loading = ref(false);
  const failure = ref<'rate-limited' | 'unavailable' | null>(null);
  const blocked = ref(false);
  const resumeId = ref<string | null>(null);
  const filter = ref<EvidenceFilter>('all');
  const announcement = shallowRef<SkillEvidenceAnnouncement | null>(null);
  const announceKey = ref(0);

  let pending: Promise<boolean> | null = null;
  let timer: ReturnType<typeof setTimeout> | undefined;
  let disposed = false;
  let left = false;

  const view = computed(() => {
    if (data.value !== null) return 'ready';
    return failure.value === null ? 'loading' : 'failed';
  });
  const reloading = computed(() => loading.value && data.value !== null);
  const resumeSkills = computed(() => data.value === null
    ? []
    : skillsForResume(data.value, resumeId.value));
  const counts = computed(() => filterCounts(resumeSkills.value));
  const skills = computed(() =>
    filterSkills(resumeSkills.value, filter.value));

  function announce(next: SkillEvidenceAnnouncement): void {
    announcement.value = next;
    announceKey.value += 1;
  }

  function unblock(): void {
    clearTimeout(timer);
    blocked.value = false;
  }

  function block(seconds: number): void {
    blocked.value = true;
    timer = setTimeout(unblock, Math.min(seconds * 1_000, MAX_TIMER_MS));
  }

  async function leave(): Promise<void> {
    if (left || disposed) return;
    left = true;
    await navigate(signedOutRedirect('/app/skills'));
  }

  async function read(): Promise<boolean> {
    loading.value = true;
    failure.value = null;
    unblock();
    const result = await api.read();
    if (disposed) return false;
    if (accountChanged.value) {
      loading.value = false;
      return false;
    }
    if (result.kind === 'ok') {
      const reloaded = data.value !== null;
      data.value = result.value;
      resumeId.value = keptResumeId(result.value, resumeId.value);
      filter.value = keptFilter(result.value, filter.value);
      loading.value = false;
      if (reloaded) announce({ kind: 'reloaded' });
      return true;
    }
    if (result.failure === 'session-lost') {
      await auth.refresh().catch(() => {});
      await leave();
      return false;
    }
    loading.value = false;
    failure.value = result.failure;
    if (result.failure === 'rate-limited'
      && result.retryAfterSeconds !== null) {
      block(result.retryAfterSeconds);
    }
    return false;
  }

  function load(): Promise<boolean> {
    pending ??= read().finally(() => {
      pending = null;
    });
    return pending;
  }

  let started = false;
  let signedIn = false;
  watch(auth.authState, (state) => {
    if (state === 'authenticated') {
      signedIn = true;
      if (!started) {
        started = true;
        void load();
      }
    } else if (state === 'anonymous' && signedIn) {
      void leave();
    } else if (state === 'error' && data.value === null) {
      failure.value = 'unavailable';
    }
  }, { immediate: true });

  if (getCurrentScope() !== undefined) {
    onScopeDispose(() => {
      disposed = true;
      clearTimeout(timer);
    });
  }

  return {
    view,
    data,
    reloading,
    failure,
    blocked,
    resumeId,
    filter,
    counts,
    skills,
    announcement,
    announceKey,
    async reload(): Promise<boolean> {
      if (blocked.value) return false;
      if (accountChanged.value && !(await isPinnedAccount(auth))) return false;
      if (auth.authState.value === 'error') {
        const first = !started;
        await auth.refresh().catch(() => {});
        if (first && data.value !== null) return true;
      }
      if (auth.authState.value !== 'authenticated') {
        if (auth.authState.value === 'error') failure.value = 'unavailable';
        return false;
      }
      started = true;
      return load();
    },
    setResume(id: string | null): void {
      if (data.value === null) return;
      resumeId.value = keptResumeId(data.value, id);
      announce({ kind: 'showing', count: skills.value.length });
    },
    setFilter(next: EvidenceFilter): void {
      if (next === filter.value) return;
      filter.value = next;
      announce({ kind: 'showing', count: skills.value.length });
    },
    clearAnnouncement(): void {
      announcement.value = null;
    },
  };
}
