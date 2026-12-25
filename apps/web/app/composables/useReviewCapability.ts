import type { ComputedRef } from 'vue';

export interface UseReviewCapabilityReturn {
  readonly reviewing: ComputedRef<boolean>;
}

export function useReviewCapability(): UseReviewCapabilityReturn {
  const origin = import.meta.server
    ? (useRuntimeConfig() as { apiOrigin?: unknown }).apiOrigin
    : undefined;
  const { data } = useFetch<{ data?: { changeReview?: unknown } }>(
    '/api/v1/capabilities',
    {
      key: 'review-capability',
      credentials: 'omit',
      cache: 'no-store',
      ...(typeof origin === 'string' && origin !== ''
        ? { baseURL: origin }
        : {}),
    },
  );
  return {
    reviewing: computed(() => data.value?.data?.changeReview === true),
  };
}
