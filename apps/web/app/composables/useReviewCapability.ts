import { computed, type ComputedRef } from 'vue';

const READ_TIMEOUT_MS = 1_000;

interface Envelope {
  readonly data?: { readonly changeReview?: unknown };
}

export async function useReviewCapability(): Promise<ComputedRef<boolean>> {
  const origin = import.meta.server ? useRuntimeConfig().apiOrigin : '';
  const { data } = await useAsyncData('review-capability', async () => {
    if (import.meta.server && !origin) return false;
    try {
      const body = await $fetch<Envelope>(`${origin}/api/v1/capabilities`, {
        cache: 'no-store',
        credentials: 'omit',
        retry: 0,
        timeout: READ_TIMEOUT_MS,
      });
      return body.data?.changeReview === true;
    } catch {
      return false;
    }
  });
  return computed(() => data.value === true);
}
