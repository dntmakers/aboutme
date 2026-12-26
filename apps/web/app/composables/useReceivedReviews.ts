import {
  getCurrentScope,
  onScopeDispose,
  ref,
  shallowRef,
  watch,
} from 'vue';

import { isPinnedAccount, type WriterAuth } from './pinnedWrite';
import {
  createSharedReviewApi,
  sendReviewWrite,
  type ApiResult,
  type ReceivedReview,
  type RemovedReview,
  type ReviewBlock,
  type ReviewComment,
  type SharedReviewApi,
} from './sharedReviewApi';
import { useAccountChanged } from './useAuth';

export const SEEN_DELAY_MS = 1000;

export type ReceivedView = 'loading' | 'ready' | 'failed';
export type CardNote = 'actionFailed' | 'reviewChanged';
export type CardBadge = 'new' | 'edited';

export type PanelStatus
  = | { readonly kind: 'deleted' }
    | { readonly kind: 'gone'; readonly before: string | null }
    | { readonly kind: 'unblocked'; readonly name: string }
    | { readonly kind: 'blocked'; readonly name: string };

export type ActionResult
  = | { readonly kind: 'done'; readonly focus: string | null }
    | { readonly kind: 'limit' }
    | { readonly kind: 'session-lost' }
    | { readonly kind: 'failed' };

export type ReviewWriter = Pick<ReceivedReview, 'id' | 'reviewerName'>;

export interface ReceivedReviewsDeps {
  readonly resumeId: string;
  readonly auth: WriterAuth;
  readonly api?: SharedReviewApi;
  readonly onSessionLost: () => void;
  readonly onSeen?: () => void;
}

export function useReceivedReviews(deps: ReceivedReviewsDeps) {
  const api = deps.api ?? createSharedReviewApi();
  const { resumeId } = deps;
  const view = ref<ReceivedView>('loading');
  const reviews = shallowRef<readonly ReceivedReview[]>([]);
  const removed = shallowRef<readonly RemovedReview[]>([]);
  const blocks = shallowRef<readonly ReviewBlock[]>([]);
  const badges = ref<Record<string, CardBadge>>({});
  const notes = ref<Record<string, CardNote>>({});
  const resolving = ref<string | null>(null);
  const busy = ref(false);
  const status = ref<PanelStatus | null>(null);
  const unblockFailed = ref<string | null>(null);
  let timer: ReturnType<typeof setTimeout> | undefined;
  let generation = 0;
  let disposed = false;
  let hidden = false;
  let started = false;
  let ownerId = '';
  const accountChanged = useAccountChanged();

  function dispose(): void {
    disposed = true;
    clearTimeout(timer);
  }
  if (getCurrentScope() !== undefined) onScopeDispose(dispose);

  function write<T>(
    send: (csrfToken: string) => Promise<ApiResult<T>>,
  ): Promise<ApiResult<T>> {
    return sendReviewWrite(deps.auth, ownerId, send);
  }

  function sessionLost(result: ApiResult<unknown>): boolean {
    if (result.kind !== 'failed' || result.status !== 401) return false;
    deps.onSessionLost();
    return true;
  }

  async function markSeen(shown: readonly ReceivedReview[]): Promise<void> {
    if (accountChanged.value) return;
    const unseen = shown.filter((item) => item.state !== 'seen')
      .map(({ id, revision }) => ({ id, revision }));
    if (unseen.length === 0) return;
    const result = await write((token) =>
      api.seen(resumeId, unseen, token));
    if (!sessionLost(result) && result.kind === 'ok') deps.onSeen?.();
  }

  async function load(): Promise<void> {
    if (accountChanged.value) return;
    started = true;
    const current = ++generation;
    ownerId ||= deps.auth.user.value?.id ?? '';
    clearTimeout(timer);
    const [received, blocked] = await Promise.all([
      api.received(resumeId),
      api.blocks(),
    ]);
    if (disposed || current !== generation || accountChanged.value) return;
    if (blocked.kind === 'ok') blocks.value = blocked.value;
    if (received.kind !== 'ok') {
      sessionLost(received);
      if (view.value !== 'ready') view.value = 'failed';
      return;
    }
    const { reviews: listed } = received.value;
    const next = { ...badges.value };
    for (const item of listed) {
      if (item.state !== 'seen') next[item.id] = item.state;
    }
    badges.value = next;
    reviews.value = listed;
    removed.value = received.value.removed;
    view.value = 'ready';
    if (hidden) return;
    timer = setTimeout(() => void markSeen(listed), SEEN_DELAY_MS);
  }

  function open(): Promise<void> {
    hidden = false;
    if (view.value === 'failed') view.value = 'loading';
    return load();
  }

  function close(): void {
    hidden = true;
    clearTimeout(timer);
    status.value = null;
    unblockFailed.value = null;
    notes.value = {};
  }

  async function retry(): Promise<void> {
    if (!(await isPinnedAccount(deps.auth))) return;
    view.value = 'loading';
    await load();
  }

  watch(accountChanged, (changed) => {
    if (!changed && started && !hidden) void load();
  });

  function after(id: string): string | null {
    const index = reviews.value.findIndex((item) => item.id === id);
    return index < 0 ? null : reviews.value[index + 1]?.id ?? null;
  }

  function neighbor(id: string): string | null {
    const index = reviews.value.findIndex((item) => item.id === id);
    if (index < 0) return null;
    return (reviews.value[index + 1] ?? reviews.value[index - 1])?.id ?? null;
  }

  function note(id: string, value: CardNote | null): void {
    const { [id]: _previous, ...rest } = notes.value;
    notes.value = value === null ? rest : { ...rest, [id]: value };
  }

  function drop(id: string): void {
    reviews.value = reviews.value.filter((item) => item.id !== id);
    removed.value = removed.value.filter((item) => item.id !== id);
  }

  async function gone(id: string): Promise<void> {
    status.value = { kind: 'gone', before: after(id) };
    drop(id);
    await load();
  }

  async function resolve(
    review: ReceivedReview,
    comment: ReviewComment,
  ): Promise<void> {
    if (resolving.value !== null) return;
    resolving.value = comment.id;
    status.value = null;
    note(review.id, null);
    const result = await write((token) => api.resolve(
      resumeId,
      review.id,
      comment.id,
      !comment.resolved,
      review.revision,
      token,
    ));
    if (disposed) return;
    if (result.kind === 'ok') {
      await load();
    } else if (result.kind === 'failed' && result.status === 412) {
      badges.value = { ...badges.value, [review.id]: 'edited' };
      note(review.id, 'reviewChanged');
      await load();
    } else if (result.kind === 'failed' && result.status === 404) {
      await gone(review.id);
    } else if (!sessionLost(result)) {
      note(review.id, 'actionFailed');
    }
    resolving.value = null;
  }

  async function removal(
    id: string,
    send: (csrfToken: string) => Promise<ApiResult<undefined>>,
    done: PanelStatus,
  ): Promise<ActionResult> {
    if (busy.value) return { kind: 'failed' };
    busy.value = true;
    status.value = null;
    const result = await write(send);
    busy.value = false;
    if (disposed) return { kind: 'failed' };
    if (result.kind === 'ok') {
      const focus = neighbor(id);
      drop(id);
      status.value = done;
      await load();
      return { kind: 'done', focus };
    }
    if (result.kind === 'failed' && result.status === 404) {
      const focus = neighbor(id);
      await gone(id);
      return { kind: 'done', focus };
    }
    if (result.kind === 'failed' && result.code === 'review_block_limit') {
      return { kind: 'limit' };
    }
    return { kind: sessionLost(result) ? 'session-lost' : 'failed' };
  }

  function remove(review: ReceivedReview): Promise<ActionResult> {
    return removal(
      review.id,
      (token) => api.deleteReceived(resumeId, review.id, token),
      { kind: 'deleted' },
    );
  }

  function block(review: ReviewWriter): Promise<ActionResult> {
    return removal(
      review.id,
      (token) => api.block(resumeId, review.id, token),
      { kind: 'blocked', name: review.reviewerName },
    );
  }

  async function unblock(blockId: string): Promise<boolean> {
    if (busy.value) return false;
    const name = blocks.value.find((item) => item.id === blockId)?.name ?? '';
    busy.value = true;
    status.value = null;
    unblockFailed.value = null;
    const result = await write((token) => api.unblock(blockId, token));
    busy.value = false;
    if (disposed) return false;
    if (result.kind === 'ok'
      || (result.kind === 'failed' && result.status === 404)) {
      blocks.value = blocks.value.filter((item) => item.id !== blockId);
      status.value = { kind: 'unblocked', name };
      await load();
      return true;
    }
    if (!sessionLost(result)) unblockFailed.value = blockId;
    return false;
  }

  return {
    view,
    reviews,
    removed,
    blocks,
    badges,
    notes,
    resolving,
    busy,
    status,
    unblockFailed,
    load,
    open,
    close,
    retry,
    resolve,
    remove,
    block,
    unblock,
    dispose,
  };
}

export type ReceivedReviewsController = ReturnType<typeof useReceivedReviews>;
