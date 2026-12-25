import { ref, shallowRef } from 'vue';

import {
  createSharedReviewApi,
  sendReviewWrite,
  type ReviewAuth,
  type SharedReviewApi,
  type WrittenReview,
  type WrittenReviewSummary,
} from './sharedReviewApi';

export type WrittenListView = 'loading' | 'ready' | 'failed';

export type WrittenDetail
  = | { readonly kind: 'loading' }
    | { readonly kind: 'failed' }
    | { readonly kind: 'ready'; readonly review: WrittenReview };

export interface WrittenReviewsDeps {
  readonly auth: ReviewAuth;
  readonly api?: SharedReviewApi;
  readonly onSignedOut?: () => void;
}

export function useWrittenReviews(deps: WrittenReviewsDeps) {
  const api = deps.api ?? createSharedReviewApi();
  const view = ref<WrittenListView>('loading');
  const items = shallowRef<readonly WrittenReviewSummary[]>([]);
  const details = ref<Record<string, WrittenDetail>>({});
  const deleting = ref<string | null>(null);
  const deleteFailed = ref(false);
  const deleted = ref(false);
  let ownerId = '';

  async function load(): Promise<void> {
    view.value = 'loading';
    ownerId ||= deps.auth.user.value?.id ?? '';
    const result = await api.written();
    if (result.kind === 'ok') {
      items.value = result.value;
      view.value = 'ready';
      return;
    }
    if (result.kind === 'failed' && result.status === 401) {
      deps.onSignedOut?.();
    }
    view.value = 'failed';
  }

  function forget(id: string): void {
    items.value = items.value.filter((item) => item.id !== id);
    const { [id]: _removed, ...rest } = details.value;
    details.value = rest;
  }

  async function open(id: string): Promise<void> {
    if (details.value[id]?.kind === 'ready') return;
    details.value = { ...details.value, [id]: { kind: 'loading' } };
    const result = await api.writtenOne(id);
    if (result.kind === 'ok') {
      details.value = {
        ...details.value,
        [id]: { kind: 'ready', review: result.value },
      };
    } else if (result.kind === 'failed' && result.status === 404) {
      forget(id);
    } else {
      details.value = { ...details.value, [id]: { kind: 'failed' } };
    }
  }

  async function remove(id: string): Promise<boolean> {
    if (deleting.value !== null) return false;
    deleting.value = id;
    deleteFailed.value = false;
    deleted.value = false;
    const result = await sendReviewWrite(deps.auth, ownerId, (token) =>
      api.deleteWritten(id, token));
    deleting.value = null;
    if (result.kind === 'ok'
      || (result.kind === 'failed' && result.status === 404)) {
      forget(id);
      deleted.value = true;
      return true;
    }
    if (result.kind === 'failed' && result.status === 401) {
      deps.onSignedOut?.();
    }
    deleteFailed.value = true;
    return false;
  }

  return {
    view,
    items,
    details,
    deleting,
    deleteFailed,
    deleted,
    load,
    open,
    remove,
  };
}
