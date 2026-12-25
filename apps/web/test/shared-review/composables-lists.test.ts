import { afterEach, describe, expect, it, vi } from 'vitest';
import { ref } from 'vue';

import {
  SEEN_DELAY_MS,
  useReceivedReviews,
} from '../../app/composables/useReceivedReviews';
import {
  useReviewCounts,
  type ReviewCountState,
} from '../../app/composables/useReviewCounts';
import { useWrittenReviews } from '../../app/composables/useWrittenReviews';
import {
  comment,
  failed,
  fakeApi,
  fakeAuth,
  ok,
  received,
  summary,
} from './support';

afterEach(() => vi.useRealTimers());

function panel(api = fakeApi()) {
  const onSessionLost = vi.fn();
  const onSeen = vi.fn();
  const controller = useReceivedReviews({
    resumeId: 'resume-1',
    auth: fakeAuth(),
    api,
    onSessionLost,
    onSeen,
  });
  return { controller, onSessionLost, onSeen };
}

describe('useReceivedReviews', () => {
  it('marks only unseen reviews as seen after a second', async () => {
    vi.useFakeTimers();
    const api = fakeApi({
      received: async () => ok([received('a', 'new'), received('b')]),
    });
    const { controller, onSeen } = panel(api);
    await controller.load();
    expect(controller.badges.value).toEqual({ a: 'new' });
    expect(api.seen).not.toHaveBeenCalled();
    await vi.advanceTimersByTimeAsync(SEEN_DELAY_MS);
    expect(api.seen).toHaveBeenCalledWith(
      'resume-1', [{ id: 'a', revision: '1' }], 'token');
    expect(onSeen).toHaveBeenCalled();
    controller.dispose();
  });

  it('keeps a card and notes a changed review on resolve', async () => {
    const note = comment('c1', 'Text', 'work');
    const review = received('a', 'seen', [note]);
    const api = fakeApi({
      received: async () => ok([review]),
      resolve: async () => failed(412),
    });
    const { controller } = panel(api);
    await controller.load();
    await controller.resolve(review, note);
    expect(controller.notes.value.a).toBe('reviewChanged');
    controller.dispose();
  });

  it('moves focus to the next card after a delete', async () => {
    const list = [received('a'), received('b')];
    const { controller } = panel(fakeApi({
      received: vi.fn()
        .mockResolvedValueOnce(ok(list))
        .mockResolvedValue(ok([list[1]!])),
    }));
    await controller.load();
    expect(await controller.remove(list[0]!))
      .toEqual({ kind: 'done', focus: 'b' });
    expect(controller.status.value).toEqual({ kind: 'deleted' });
    controller.dispose();
  });

  it('reports the block limit and a lost session', async () => {
    const review = received('a');
    const { controller, onSessionLost } = panel(fakeApi({
      received: async () => ok([review]),
      block: async () => failed(409, 'review_block_limit'),
      deleteReceived: async () => failed(401, 'session_required'),
    }));
    await controller.load();
    expect(await controller.block(review)).toEqual({ kind: 'limit' });
    expect(await controller.remove(review)).toEqual({ kind: 'failed' });
    expect(onSessionLost).toHaveBeenCalled();
    controller.dispose();
  });

  it('shows a failed state when the list cannot load', async () => {
    const { controller } = panel(fakeApi({
      received: async () => failed(500),
    }));
    await controller.load();
    expect(controller.view.value).toBe('failed');
  });
});

describe('useWrittenReviews', () => {
  it('lists, opens and deletes', async () => {
    const api = fakeApi({
      written: async () => ok([summary('review-1'), summary('review-2')]),
    });
    const list = useWrittenReviews({ auth: fakeAuth(), api });
    await list.load();
    expect(list.items.value).toHaveLength(2);
    await list.open('review-1');
    expect(list.details.value['review-1']?.kind).toBe('ready');
    expect(await list.remove('review-1')).toBe(true);
    expect(list.items.value.map((item) => item.id)).toEqual(['review-2']);
    expect(list.deleted.value).toBe(true);
  });

  it('keeps the row when the delete fails', async () => {
    const list = useWrittenReviews({
      auth: fakeAuth(),
      api: fakeApi({ deleteWritten: async () => failed(500) }),
    });
    await list.load();
    expect(await list.remove('review-1')).toBe(false);
    expect(list.items.value).toHaveLength(1);
    expect(list.deleteFailed.value).toBe(true);
  });
});

describe('useReviewCounts', () => {
  it('keys counts by resume and drops them on failure', async () => {
    const state = ref<ReviewCountState>({ counts: {}, loadedAt: 0 });
    const counts = vi.fn()
      .mockResolvedValueOnce(
        ok([{ resumeId: 'resume-1', total: 2, unseen: 1 }]))
      .mockResolvedValueOnce(failed(500));
    const hook = useReviewCounts({
      state,
      api: fakeApi({ counts }),
      now: () => 5,
    });
    await hook.refresh();
    expect(state.value.counts['resume-1']?.unseen).toBe(1);
    expect(state.value.loadedAt).toBe(5);
    await hook.refresh();
    expect(state.value.counts).toEqual({});
  });
});
