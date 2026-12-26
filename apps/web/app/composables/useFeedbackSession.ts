import { shallowRef } from 'vue';

import { useResumeStore } from '../stores/resumes';
import type { SharedReviewApi } from './sharedReviewApi';
import { useReceivedReviews } from './useReceivedReviews';
import { useReviewCounts } from './useReviewCounts';

export interface FeedbackPlace {
  readonly scrollTop: number;
  readonly left: {
    readonly reviewId: string;
    readonly commentId: string;
  } | null;
}

export function useFeedbackSession(resumeId: string, api?: SharedReviewApi) {
  const store = useResumeStore();
  const deps = api === undefined ? {} : { api };
  const counts = useReviewCounts(deps);
  const panel = useReceivedReviews({
    resumeId,
    auth: useAuth(),
    ...deps,
    onSessionLost: () => store.markSessionLost(resumeId),
    onSeen: () => void counts.refresh(),
  });
  const place = shallowRef<FeedbackPlace | null>(null);
  return { panel, place };
}

export type FeedbackSession = ReturnType<typeof useFeedbackSession>;
