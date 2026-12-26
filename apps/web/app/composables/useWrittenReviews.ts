import { ref, shallowRef } from 'vue';

import { isPinnedAccount, type WriterAuth } from './pinnedWrite';
import {
  createSharedReviewApi,
  sendReviewWrite,
  type PublicResume,
  type SharedReviewApi,
  type WrittenReview,
  type WrittenReviewSummary,
} from './sharedReviewApi';
import { useAccountChanged } from './useAuth';

export type WrittenListView = 'loading' | 'ready' | 'failed';

export type WrittenDetail
  = | { readonly kind: 'loading' }
    | { readonly kind: 'failed' }
    | {
      readonly kind: 'ready';
      readonly review: WrittenReview;
      readonly document?: PublicResume['document'];
    };

export interface WrittenReviewsDeps {
  readonly auth: WriterAuth;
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
  const gone = shallowRef<{ readonly before: string | null } | null>(null);
  let ownerId = '';
  let shown = false;
  const accountChanged = useAccountChanged();

  function keep(): void {
    if (shown) view.value = 'ready';
  }

  async function load(): Promise<void> {
    if (accountChanged.value) {
      await isPinnedAccount(deps.auth);
      return;
    }
    view.value = 'loading';
    gone.value = null;
    ownerId ||= deps.auth.user.value?.id ?? '';
    const result = await api.written();
    if (accountChanged.value) return;
    if (result.kind === 'ok') {
      shown = true;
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
    if (!(await isPinnedAccount(deps.auth))) return;
    gone.value = null;
    deleted.value = false;
    details.value = { ...details.value, [id]: { kind: 'loading' } };
    const item = items.value.find((candidate) => candidate.id === id);
    const [result, published] = await Promise.all([
      api.writtenOne(id),
      item?.open ? api.publicResume(item.slug) : null,
    ]);
    if (accountChanged.value) {
      const { [id]: _unread, ...rest } = details.value;
      details.value = rest;
      return;
    }
    if (result.kind === 'ok') {
      details.value = {
        ...details.value,
        [id]: {
          kind: 'ready',
          review: result.value,
          ...(published?.kind === 'ok'
            ? { document: published.value.document }
            : {}),
        },
      };
    } else if (result.kind === 'failed' && result.status === 404) {
      const index = items.value.findIndex((item) => item.id === id);
      gone.value = { before: items.value[index + 1]?.id ?? null };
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
    gone.value = null;
    const result = await sendReviewWrite(deps.auth, ownerId, (token) =>
      api.deleteWritten(id, token));
    deleting.value = null;
    if (result.kind === 'ok'
      || (result.kind === 'failed' && result.status === 404)) {
      forget(id);
      deleted.value = true;
      return true;
    }
    if (accountChanged.value) return false;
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
    gone,
    load,
    keep,
    open,
    remove,
  };
}
