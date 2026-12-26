import {
  computed,
  getCurrentScope,
  onScopeDispose,
  ref,
  shallowRef,
  watch,
} from 'vue';

import {
  bodyField,
  cleanDraft,
  type DraftComment,
  draftFingerprint,
  draftFrom,
  emptyDraft,
  type FieldErrors,
  hasContent,
  NAME_FIELD,
  OVERALL_FIELD,
  partField,
  rebaseDraft,
  requestBody,
  serverErrors,
  validateDraft,
  type ReviewDraft,
} from '../shared-review/draft';
import { COMMENTS_MAX } from '../shared-review/textRules';
import { isPinnedAccount, type WriterAuth } from './pinnedWrite';
import {
  createSharedReviewApi,
  sendReviewWrite,
  type ApiResult,
  type PublicResume,
  type ReviewSectionType,
  type SharedReviewApi,
  type WrittenReview,
} from './sharedReviewApi';
import { useAccountChanged } from './useAuth';

export type ReviewView
  = 'loading' | 'ready' | 'unavailable' | 'own' | 'failed';

export type ReviewBanner
  = | 'sent'
    | 'updated'
    | 'fixErrors'
    | 'changed'
    | 'closedWhileWriting'
    | 'accountFull'
    | 'dailyLimit'
    | 'busy'
    | 'network'
    | 'failed'
    | 'sessionEnded'
    | 'accountChanged';

export interface RemovedComment {
  readonly comment: DraftComment;
  readonly index: number;
  readonly undoable: boolean;
}

export interface SharedReviewDeps {
  readonly slug: string;
  readonly auth: WriterAuth;
  readonly api?: SharedReviewApi;
  readonly onSignedOut?: () => void;
}

export function useSharedReview(deps: SharedReviewDeps) {
  const api = deps.api ?? createSharedReviewApi();
  const auth = deps.auth;
  let keys = 0;
  const nextKey = (): string => `c${++keys}`;

  const view = ref<ReviewView>('loading');
  const resume = shallowRef<PublicResume | null>(null);
  const review = shallowRef<WrittenReview | null>(null);
  const draft = ref<ReviewDraft>(emptyDraft(''));
  const baseline = ref(draftFingerprint(draft.value));
  const errors = ref<FieldErrors>({});
  const banner = ref<ReviewBanner | null>(null);
  const bannerId = ref(0);
  const saving = ref(false);
  const deleting = ref(false);
  const deleteFailed = ref(false);
  const closed = ref(false);
  const waiting = ref(false);
  const status = ref<'commentRemoved' | 'deleted' | null>(null);
  const statusId = ref(0);
  const removedComment = shallowRef<RemovedComment | null>(null);
  let ownerId = '';
  const accountChanged = useAccountChanged();
  let disposed = false;
  let timer: ReturnType<typeof setTimeout> | undefined;

  if (getCurrentScope() !== undefined) {
    onScopeDispose(() => {
      disposed = true;
      clearTimeout(timer);
    });
  }

  const dirty = computed(
    () => view.value === 'ready'
      && draftFingerprint(draft.value) !== baseline.value,
  );
  const full = computed(() => draft.value.comments.length >= COMMENTS_MAX);

  function show(next: ReviewBanner | null): void {
    banner.value = next;
    bannerId.value += 1;
  }

  function adopt(stored: WrittenReview | null): void {
    review.value = stored;
    draft.value = stored === null
      ? emptyDraft(auth.user.value?.name ?? '')
      : draftFrom(stored, nextKey);
    baseline.value = draftFingerprint(draft.value);
    errors.value = {};
    removedComment.value = null;
  }

  function edited(path: string): void {
    const whole = errors.value[OVERALL_FIELD]?.code;
    const stale = whole === 'emptyReview' || whole === 'tooLarge';
    errors.value = Object.fromEntries(Object.entries(errors.value).filter(
      ([field]) => field !== path && !(stale && field === OVERALL_FIELD),
    ));
    const fixed = banner.value === 'fixErrors'
      && Object.keys(errors.value).length === 0;
    if (fixed || banner.value === 'sent' || banner.value === 'updated') {
      show(null);
    }
  }

  function setName(value: string): void {
    draft.value.name = value;
    edited(NAME_FIELD);
  }

  function setOverall(value: string): void {
    draft.value.overall.body = value;
    edited(OVERALL_FIELD);
  }

  function setPart(
    key: string,
    value: string,
    sectionType?: ReviewSectionType,
  ): void {
    const comment = draft.value.comments.find((item) => item.key === key);
    if (comment === undefined) return;
    comment.part = value;
    if (sectionType !== undefined) comment.sectionType = sectionType;
    edited(partField(key));
  }

  function setBody(key: string, value: string): void {
    const comment = draft.value.comments.find((item) => item.key === key);
    if (comment === undefined) return;
    comment.body = value;
    edited(bodyField(key));
  }

  watch(accountChanged, (changed) => {
    if (!changed && banner.value === 'accountChanged') show(null);
  });

  async function load(): Promise<void> {
    if (!(await isPinnedAccount(auth))) return;
    view.value = 'loading';
    ownerId = auth.user.value?.id ?? '';
    const [published, target] = await Promise.all([
      api.publicResume(deps.slug),
      api.target(deps.slug),
    ]);
    if (disposed || accountChanged.value) return;
    if (target.kind === 'failed') {
      if (target.status === 401) deps.onSignedOut?.();
      view.value = target.code === 'review_own_resume'
        ? 'own'
        : target.status === 404 || target.status === 400
          ? 'unavailable'
          : 'failed';
      return;
    }
    if (published.kind !== 'ok' || target.kind !== 'ok') {
      view.value = published.kind === 'failed' && published.status === 404
        ? 'unavailable'
        : 'failed';
      return;
    }
    resume.value = published.value;
    closed.value = false;
    adopt(target.value.review);
    view.value = 'ready';
  }

  async function refreshResume(): Promise<void> {
    const published = await api.publicResume(deps.slug);
    if (!disposed && published.kind === 'ok') resume.value = published.value;
  }

  function wait(ms: number | null): void {
    if (ms === null) return;
    waiting.value = true;
    clearTimeout(timer);
    timer = setTimeout(() => {
      waiting.value = false;
    }, ms);
  }

  function settle(
    result: ApiResult<WrittenReview>,
    sent: ReturnType<typeof requestBody>,
    created: boolean,
  ): void {
    if (result.kind === 'ok') {
      adopt(result.value);
      show(created ? 'sent' : 'updated');
      void refreshResume();
      return;
    }
    if (accountChanged.value) {
      show('accountChanged');
      return;
    }
    if (result.kind === 'network') {
      show('network');
      return;
    }
    wait(result.retryAfterMs);
    if (result.status === 401) show('sessionEnded');
    else if (result.code === 'review_own_resume') view.value = 'own';
    else if (result.status === 404) {
      closed.value = true;
      show('closedWhileWriting');
    } else if (result.code === 'review_account_full') show('accountFull');
    else if (result.code === 'review_daily_limit') show('dailyLimit');
    else if (result.status === 412) show('changed');
    else if (result.status === 413) {
      errors.value = { overall: { code: 'tooLarge' } };
      show('fixErrors');
    } else if (result.status === 422) {
      errors.value = serverErrors(draft.value, sent, result.issues);
      show('fixErrors');
      void refreshResume();
    } else if (result.status === 429) show('busy');
    else show('failed');
  }

  async function send(): Promise<void> {
    if (
      saving.value || waiting.value || closed.value || view.value !== 'ready'
    ) return;
    status.value = null;
    cleanDraft(draft.value);
    errors.value = validateDraft(draft.value);
    if (Object.keys(errors.value).length > 0) {
      show('fixErrors');
      return;
    }
    const stored = review.value;
    const body = requestBody(draft.value);
    saving.value = true;
    show(null);
    const result = await sendReviewWrite(auth, ownerId, (token) => api.save(
      deps.slug,
      body,
      stored === null
        ? { kind: 'create' }
        : { kind: 'replace', revision: stored.revision },
      token,
    ));
    saving.value = false;
    if (!disposed) settle(result, body, stored === null);
  }

  async function reread(): Promise<WrittenReview | null | undefined> {
    if (!(await isPinnedAccount(auth))) return undefined;
    const target = await api.target(deps.slug);
    if (disposed || accountChanged.value) return undefined;
    if (target.kind === 'ok') return target.value.review;
    if (target.kind === 'network') show('network');
    else if (target.status === 401) show('sessionEnded');
    else if (target.status === 404) {
      closed.value = true;
      show('closedWhileWriting');
    } else show('failed');
    return undefined;
  }

  async function loadSaved(): Promise<void> {
    const stored = await reread();
    if (stored === undefined) return;
    adopt(stored);
    show(null);
    await refreshResume();
  }

  async function keepMine(): Promise<void> {
    const stored = await reread();
    if (stored === undefined) return;
    review.value = stored;
    rebaseDraft(draft.value, stored);
    removedComment.value = null;
    await send();
  }

  async function remove(): Promise<boolean> {
    const stored = review.value;
    if (stored === null || deleting.value) return false;
    deleting.value = true;
    deleteFailed.value = false;
    const result = await sendReviewWrite(auth, ownerId, (token) =>
      api.deleteWritten(stored.id, token));
    deleting.value = false;
    if (disposed) return false;
    if (result.kind === 'ok'
      || (result.kind === 'failed' && result.status === 404)) {
      adopt(null);
      closed.value = false;
      show(null);
      status.value = 'deleted';
      return true;
    }
    if (accountChanged.value) return false;
    if (result.kind === 'failed' && result.status === 401) {
      show('sessionEnded');
    }
    deleteFailed.value = true;
    return false;
  }

  function addComment(): string | null {
    if (full.value) return null;
    const key = nextKey();
    draft.value.comments.push({ key, part: '', body: '' });
    status.value = null;
    return key;
  }

  function removeComment(key: string): string | null {
    const index = draft.value.comments.findIndex((item) => item.key === key);
    if (index < 0) return null;
    const [comment] = draft.value.comments.splice(index, 1);
    removedComment.value = {
      comment: comment!,
      index,
      undoable: hasContent(comment!),
    };
    edited(bodyField(key));
    edited(partField(key));
    status.value = 'commentRemoved';
    statusId.value += 1;
    return draft.value.comments[index]?.key ?? null;
  }

  function undoRemove(): string | null {
    const removed = removedComment.value;
    if (removed === null || !removed.undoable || full.value) return null;
    draft.value.comments.splice(removed.index, 0, removed.comment);
    removedComment.value = null;
    status.value = null;
    edited(partField(removed.comment.key));
    return removed.comment.key;
  }

  return {
    view,
    resume,
    review,
    draft,
    errors,
    banner,
    bannerId,
    saving,
    deleting,
    deleteFailed,
    closed,
    waiting,
    status,
    statusId,
    removedComment,
    dirty,
    full,
    load,
    send,
    loadSaved,
    keepMine,
    remove,
    setName,
    setOverall,
    setPart,
    setBody,
    addComment,
    removeComment,
    undoRemove,
  };
}

export type SharedReviewController = ReturnType<typeof useSharedReview>;
