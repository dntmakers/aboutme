import { computed, onMounted, type ComputedRef } from 'vue';

const READ_TIMEOUT_MS = 1_000;

interface Envelope {
  readonly data?: { readonly changeReview?: unknown };
}

async function readCapability(): Promise<boolean | null> {
  try {
    const body = await $fetch<Envelope>('/api/v1/capabilities', {
      cache: 'no-store',
      credentials: 'omit',
      retry: 0,
      timeout: READ_TIMEOUT_MS,
    });
    return body.data?.changeReview === true;
  } catch {
    return null;
  }
}

export async function useReviewCapability(): Promise<ComputedRef<boolean>> {
  const hydrating = import.meta.client
    && useNuxtApp().isHydrating === true;
  const read = useAsyncData('review-capability', async () => {
    if (import.meta.server) {
      return String(useRuntimeConfig().changeReview) === 'true';
    }
    return (await readCapability()) === true;
  });
  const reviewing = computed(() => read.data.value === true);
  if (hydrating) {
    onMounted(async () => {
      const capability = await readCapability();
      if (capability !== null && capability !== reviewing.value) {
        console.warn('review-capability-mismatch');
      }
    });
  }
  await read;
  return reviewing;
}
