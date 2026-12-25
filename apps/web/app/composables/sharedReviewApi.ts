import type { components } from '../api/generated/openapi';
import {
  dataOf,
  parseError,
  retryAfterMs,
} from '../editor/resumeApiParsing';
import type { UseAuthReturn } from './useAuth';

type Schemas = components['schemas'];
export type ReviewAnchor = Schemas['ReviewAnchor'];
export type ReviewComment = Schemas['ReviewComment'];
export type ReviewSectionType = Schemas['ReviewSectionType'];
export type WrittenReviewSummary = Schemas['WrittenReviewSummary'];
export type WrittenReview = Schemas['WrittenReview'];
export type ReceivedReview = Schemas['ReceivedReview'];
export type SaveReviewBody = Schemas['SaveReviewRequest'];
export interface LocalReceivedList {
  readonly reviews: ReceivedReview[];
  readonly removed: {
    readonly id: string;
    readonly reviewerName: string;
    readonly removedBy: 'writer' | 'owner';
    readonly createdAt: string;
    readonly removedAt: string;
    readonly expiresAt: string;
  }[];
}
export type RemovedReview = LocalReceivedList['removed'][number];
export type ReviewCount = Schemas['ReviewCount'];
export type ReviewBlock = Schemas['ReviewBlock'];
export type PublicResume = Schemas['PublicResume'];

export interface ReviewIssue {
  readonly path: string;
  readonly code: string;
}

export type ApiResult<T>
  = | { readonly kind: 'ok'; readonly value: T }
    | {
      readonly kind: 'failed';
      readonly status: number;
      readonly code: string;
      readonly issues: readonly ReviewIssue[];
      readonly retryAfterMs: number | null;
    }
    | { readonly kind: 'network' };

export type SavePrecondition
  = | { readonly kind: 'create' }
    | { readonly kind: 'replace'; readonly revision: string };

export type ReviewAuth = Pick<
  UseAuthReturn,
  'user' | 'csrfToken' | 'refresh'
>;

const SIGNED_OUT: ApiResult<never> = {
  kind: 'failed',
  status: 401,
  code: 'session_required',
  issues: [],
  retryAfterMs: null,
};

export async function sendReviewWrite<T>(
  auth: ReviewAuth,
  ownerId: string,
  send: (csrfToken: string) => Promise<ApiResult<T>>,
): Promise<ApiResult<T>> {
  const token = (): string | null =>
    auth.user.value?.id === ownerId ? auth.csrfToken.value : null;
  let current = token();
  if (current === null) {
    await auth.refresh().catch(() => {});
    current = token();
    if (current === null) return SIGNED_OUT;
  }
  const first = await send(current);
  if (first.kind !== 'failed' || first.code !== 'csrf_rejected') return first;
  await auth.refresh().catch(() => {});
  const fresh = token();
  return fresh === null ? SIGNED_OUT : send(fresh);
}

const BASE = '/api/v1';

function segment(value: string): string {
  return encodeURIComponent(value);
}

function issuesOf(raw: readonly unknown[] | undefined): ReviewIssue[] {
  return (raw ?? []).flatMap((item) => {
    const issue = item as { path?: unknown; code?: unknown };
    return typeof issue?.path === 'string' && typeof issue.code === 'string'
      ? [{ path: issue.path, code: issue.code }]
      : [];
  });
}

async function failureOf(response: Response): Promise<ApiResult<never>> {
  const error = await parseError(response).catch(() => ({
    code: '',
    issues: undefined,
  }));
  return {
    kind: 'failed',
    status: response.status,
    code: error.code,
    issues: issuesOf(error.issues),
    retryAfterMs: retryAfterMs(response),
  };
}

interface Send {
  readonly method?: string;
  readonly csrfToken?: string;
  readonly headers?: Record<string, string>;
  readonly body?: unknown;
  readonly credentials?: RequestCredentials;
}

function isObject(value: unknown): boolean {
  return typeof value === 'object' && value !== null;
}

export function createSharedReviewApi(fetcher: typeof fetch = fetch) {
  async function request<T>(
    path: string,
    send: Send,
    valid: ((value: unknown) => boolean) | null,
  ): Promise<ApiResult<T>> {
    const headers: Record<string, string> = {
      Accept: 'application/json',
      ...send.headers,
    };
    if (send.csrfToken !== undefined) headers['X-CSRF-Token'] = send.csrfToken;
    if (send.body !== undefined) headers['Content-Type'] = 'application/json';
    let response: Response;
    try {
      response = await fetcher(new Request(`${BASE}${path}`, {
        method: send.method ?? 'GET',
        cache: 'no-store',
        credentials: send.credentials ?? 'include',
        headers,
        ...(send.body === undefined
          ? {}
          : { body: JSON.stringify(send.body) }),
      }));
    } catch {
      return { kind: 'network' };
    }
    if (!response.ok) return failureOf(response);
    if (valid === null) return { kind: 'ok', value: undefined as T };
    try {
      const value = dataOf(await response.json());
      if (!valid(value)) throw new Error('invalid response');
      return { kind: 'ok', value: value as T };
    } catch {
      return { kind: 'network' };
    }
  }

  const list = (value: unknown): boolean => Array.isArray(value);
  const inbox = (value: unknown): boolean => isObject(value)
    && list((value as LocalReceivedList).reviews)
    && list((value as LocalReceivedList).removed);
  const review = (value: unknown): boolean => isObject(value)
    && Array.isArray((value as { comments?: unknown }).comments);
  const target = (value: unknown): boolean => isObject(value)
    && 'review' in (value as object);

  return {
    target: (slug: string) => request<{ review: WrittenReview | null }>(
      `/review-targets/${segment(slug)}`, {}, target),
    save: (
      slug: string,
      body: SaveReviewBody,
      precondition: SavePrecondition,
      csrfToken: string,
    ) => request<WrittenReview>(`/review-targets/${segment(slug)}`, {
      method: 'PUT',
      csrfToken,
      headers: precondition.kind === 'create'
        ? { 'If-None-Match': '*' }
        : { 'If-Match': `"r${precondition.revision}"` },
      body,
    }, review),
    publicResume: (slug: string) => request<PublicResume>(
      `/public/resumes/${segment(slug)}`,
      { credentials: 'same-origin' },
      (value) => isObject(value)
        && (value as PublicResume).slug === slug
        && isObject((value as PublicResume).document),
    ),
    written: () => request<WrittenReviewSummary[]>('/reviews', {}, list),
    writtenOne: (id: string) => request<WrittenReview>(
      `/reviews/${segment(id)}`, {}, review),
    deleteWritten: (id: string, csrfToken: string) => request<undefined>(
      `/reviews/${segment(id)}`, { method: 'DELETE', csrfToken }, null),
    counts: () => request<ReviewCount[]>('/review-counts', {}, list),
    received: (resumeId: string) => request<LocalReceivedList>(
      `/resumes/${segment(resumeId)}/reviews`, {}, inbox),
    seen: (
      resumeId: string,
      reviews: readonly { id: string; revision: string }[],
      csrfToken: string,
    ) => request<undefined>(
      `/resumes/${segment(resumeId)}/reviews/seen`,
      { method: 'POST', csrfToken, body: { reviews } },
      null,
    ),
    deleteReceived: (resumeId: string, id: string, csrfToken: string) =>
      request<undefined>(
        `/resumes/${segment(resumeId)}/reviews/${segment(id)}`,
        { method: 'DELETE', csrfToken },
        null,
      ),
    resolve: (
      resumeId: string,
      id: string,
      commentId: string,
      resolved: boolean,
      revision: string,
      csrfToken: string,
    ) => request<ReceivedReview>(
      `/resumes/${segment(resumeId)}/reviews/${segment(id)}`
      + `/comments/${segment(commentId)}`,
      {
        method: 'PATCH',
        csrfToken,
        headers: { 'If-Match': `"r${revision}"` },
        body: { resolved },
      },
      review,
    ),
    block: (resumeId: string, id: string, csrfToken: string) =>
      request<undefined>(
        `/resumes/${segment(resumeId)}/reviews/${segment(id)}/block`,
        { method: 'POST', csrfToken },
        null,
      ),
    blocks: () => request<ReviewBlock[]>('/review-blocks', {}, list),
    unblock: (blockId: string, csrfToken: string) => request<undefined>(
      `/review-blocks/${segment(blockId)}`,
      { method: 'DELETE', csrfToken },
      null,
    ),
  };
}

export type SharedReviewApi = ReturnType<typeof createSharedReviewApi>;
