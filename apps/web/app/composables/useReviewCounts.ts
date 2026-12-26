import {
  getCurrentScope,
  onScopeDispose,
  type Ref,
} from 'vue';

import { useAccountChanged } from './useAuth';
import {
  createSharedReviewApi,
  type ReviewCount,
  type SharedReviewApi,
} from './sharedReviewApi';

export const REVIEW_COUNT_INTERVAL_MS = 60_000;

export interface ReviewCountState {
  readonly counts: Readonly<Record<string, ReviewCount>>;
  readonly loadedAt: number;
  readonly request?: number;
}

export interface ReviewCountsDeps {
  readonly api?: SharedReviewApi;
  readonly state?: Ref<ReviewCountState>;
  readonly now?: () => number;
}

export function useReviewCounts(deps: ReviewCountsDeps = {}) {
  const api = deps.api ?? createSharedReviewApi();
  const now = deps.now ?? Date.now;
  const state = deps.state ?? useState<ReviewCountState>(
    'review-counts',
    () => ({ counts: {}, loadedAt: 0 }),
  );

  const accountChanged = useAccountChanged();

  async function refresh(): Promise<void> {
    if (accountChanged.value) return;
    const request = (state.value.request ?? 0) + 1;
    state.value = { ...state.value, loadedAt: now(), request };
    const result = await api.counts();
    if (accountChanged.value || state.value.request !== request) return;
    state.value = {
      ...state.value,
      counts: result.kind === 'ok'
        ? Object.fromEntries(
            result.value.map((item) => [item.resumeId, item]))
        : {},
    };
  }

  function onVisible(): void {
    if (document.visibilityState !== 'visible') return;
    if (now() - state.value.loadedAt < REVIEW_COUNT_INTERVAL_MS) return;
    void refresh();
  }

  function watchPage(): void {
    void refresh();
    document.addEventListener('visibilitychange', onVisible);
  }

  if (getCurrentScope() !== undefined) {
    onScopeDispose(() => {
      if (import.meta.client) {
        document.removeEventListener('visibilitychange', onVisible);
      }
    });
  }

  return { state, refresh, watchPage };
}
