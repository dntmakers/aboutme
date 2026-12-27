import { vi } from 'vitest';
import { ref } from 'vue';

import type { WriterAuth } from '../../app/composables/pinnedWrite';
import type {
  ApiResult,
  PublicResume,
  ReceivedReview,
  ReviewComment,
  SharedReviewApi,
  WrittenReview,
  WrittenReviewSummary,
} from '../../app/composables/sharedReviewApi';

export const ok = <T>(value: T): ApiResult<T> => ({ kind: 'ok', value });

export function failed(
  status: number,
  code = 'failed',
  issues: { path: string; code: string }[] = [],
): ApiResult<never> {
  return { kind: 'failed', status, code, issues, retryAfterMs: null };
}

export function comment(
  id: string,
  body: string,
  sectionKey: string | null = null,
  resolved = false,
): ReviewComment {
  return {
    id,
    anchor: sectionKey === null
      ? null
      : { sectionKey, sectionType: 'work', entryId: null },
    body,
    resolved,
  } as ReviewComment;
}

export function written(
  comments: ReviewComment[] = [comment('o1', 'Good start')],
  revision = '1',
): WrittenReview {
  return {
    id: 'review-1',
    slug: 'sample-person',
    open: true,
    revision,
    commentCount: comments.length,
    resolvedCount: comments.filter((item) => item.resolved).length,
    createdAt: '2026-12-01T00:00:00Z',
    updatedAt: '2026-12-02T00:00:00Z',
    expiresAt: '2027-05-31T00:00:00Z',
    reviewerName: 'Reader',
    comments,
  } as WrittenReview;
}

export function summary(id: string, open = true): WrittenReviewSummary {
  const { comments: _comments, reviewerName: _name, ...rest } = written();
  return { ...rest, id, open } as WrittenReviewSummary;
}

export function received(
  id: string,
  state: ReceivedReview['state'] = 'seen',
  comments: ReviewComment[] = [comment(`${id}-o`, 'Good start')],
): ReceivedReview {
  return {
    id,
    reviewerName: `Reader ${id}`,
    state,
    revision: '1',
    createdAt: '2026-12-01T00:00:00Z',
    updatedAt: '2026-12-02T00:00:00Z',
    expiresAt: '2027-05-31T00:00:00Z',
    comments,
  } as ReceivedReview;
}

export function removedReview(id: string, by: 'writer' | 'owner' = 'writer') {
  return {
    id,
    reviewerName: `Reader ${id}`,
    removedBy: by,
    createdAt: '2026-12-01T00:00:00Z',
    removedAt: '2026-12-03T00:00:00Z',
    expiresAt: '2026-12-10T00:00:00Z',
  };
}

export function inbox(
  reviews: ReceivedReview[] = [],
  removed: ReturnType<typeof removedReview>[] = [],
) {
  return ok({ reviews, removed });
}

export const published = {
  slug: 'sample-person',
  revision: '1',
  lng: 'en',
  downloadEnabled: true,
  document: {
    personalDetails: { fullName: 'Sample Person' },
    content: {},
    customization: { layout: { sections: { main: [], sidebar: [] } } },
  },
} as unknown as PublicResume;

export function fakeAuth(): WriterAuth {
  return {
    user: ref({ id: 'user-1', name: 'Reader' }),
    csrfToken: ref('token'),
    authState: ref('authenticated'),
    refresh: vi.fn(async () => {}),
    recheckAccount: vi.fn(() => null),
  } as unknown as WriterAuth;
}

export function fakeApi(overrides: Partial<SharedReviewApi> = {}) {
  return {
    target: vi.fn(async () => ok({ review: null })),
    save: vi.fn(async () => ok(written())),
    publicResume: vi.fn(async () => ok(published)),
    written: vi.fn(async () => ok([summary('review-1')])),
    writtenOne: vi.fn(async () => ok(written())),
    deleteWritten: vi.fn(async () => ok(undefined)),
    counts: vi.fn(async () => ok([])),
    received: vi.fn(async () => inbox()),
    seen: vi.fn(async () => ok(undefined)),
    deleteReceived: vi.fn(async () => ok(undefined)),
    resolve: vi.fn(async () => ok(received('a'))),
    block: vi.fn(async () => ok(undefined)),
    blocks: vi.fn(async () => ok([])),
    unblock: vi.fn(async () => ok(undefined)),
    ...overrides,
  } as unknown as SharedReviewApi;
}
