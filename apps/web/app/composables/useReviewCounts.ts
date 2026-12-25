import {
  getCurrentScope,
  onScopeDispose,
  type Ref,
} from 'vue';

import {
  createSharedReviewApi,
  type ReviewCount,
  type SharedReviewApi,
} from './sharedReviewApi';

export const REVIEW_COUNT_INTERVAL_MS = 60_000;

export interface ReviewCountState {
  readonly counts: Readonly<Record<string, ReviewCount>>;
  readonly loadedAt: number;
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

  async function refresh(): Promise<void> {
    state.value = { ...state.value, loadedAt: now() };
    const result = await api.counts();
    state.value = {
      loadedAt: state.value.loadedAt,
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
