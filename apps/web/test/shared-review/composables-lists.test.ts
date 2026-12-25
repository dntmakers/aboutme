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
  inbox,
  ok,
  received,
  removedReview,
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
      received: async () => inbox([received('a', 'new'), received('b')]),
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
      received: async () => inbox([review]),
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
        .mockResolvedValueOnce(inbox(list))
        .mockResolvedValue(inbox([list[1]!])),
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
      received: async () => inbox([review]),
      block: async () => failed(409, 'review_block_limit'),
      deleteReceived: async () => failed(401, 'session_required'),
    }));
    await controller.load();
    expect(await controller.block(review)).toEqual({ kind: 'limit' });
    expect(await controller.remove(review)).toEqual({ kind: 'session-lost' });
    expect(onSessionLost).toHaveBeenCalled();
    controller.dispose();
  });

  it('lists removed reviews and blocks a writer from one', async () => {
    vi.useFakeTimers();
    const row = removedReview('gone');
    const api = fakeApi({
      received: vi.fn()
        .mockResolvedValueOnce(inbox([], [row]))
        .mockResolvedValue(inbox()),
    });
    const { controller } = panel(api);
    await controller.load();
    expect(controller.removed.value).toEqual([row]);
    await vi.advanceTimersByTimeAsync(SEEN_DELAY_MS);
    expect(api.seen).not.toHaveBeenCalled();
    expect(await controller.block(row))
      .toEqual({ kind: 'done', focus: null });
    expect(api.block).toHaveBeenCalledWith('resume-1', 'gone', 'token');
    expect(controller.status.value)
      .toEqual({ kind: 'blocked', name: 'Reader gone' });
    expect(controller.removed.value).toEqual([]);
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

describe('a panel that is not on screen', () => {
  it('marks nothing as seen until it shows the reviews', async () => {
    vi.useFakeTimers();
    const api = fakeApi({
      received: async () => inbox([received('a', 'new')]),
    });
    const { controller } = panel(api);
    const loading = controller.open();
    controller.close();
    await loading;
    await vi.advanceTimersByTimeAsync(SEEN_DELAY_MS);
    expect(api.seen).not.toHaveBeenCalled();
    await controller.open();
    await vi.advanceTimersByTimeAsync(SEEN_DELAY_MS);
    expect(api.seen).toHaveBeenCalledOnce();
    controller.dispose();
  });
});

describe('useWrittenReviews', () => {
  it('says where a review that is gone was', async () => {
    const list = useWrittenReviews({
      auth: fakeAuth(),
      api: fakeApi({
        written: async () => ok([summary('review-1'), summary('review-2')]),
        writtenOne: async () => failed(404),
      }),
    });
    await list.load();
    await list.open('review-1');
    expect(list.items.value.map((item) => item.id)).toEqual(['review-2']);
    expect(list.gone.value).toEqual({ before: 'review-2' });
    await list.open('review-2');
    expect(list.gone.value).toEqual({ before: null });
  });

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

describe('a write after another account signed in', () => {
  function switched(auth: ReturnType<typeof fakeAuth>): void {
    auth.user.value = { ...auth.user.value!, id: 'user-2' };
  }

  it('sends no delete from the written list', async () => {
    const auth = fakeAuth();
    const api = fakeApi();
    const onSignedOut = vi.fn();
    const list = useWrittenReviews({ auth, api, onSignedOut });
    await list.load();
    switched(auth);
    expect(await list.remove('review-1')).toBe(false);
    expect(api.deleteWritten).not.toHaveBeenCalled();
    expect(onSignedOut).toHaveBeenCalled();
  });

  it('sends no owner action from the panel', async () => {
    const auth = fakeAuth();
    const review = received('a', 'seen');
    const api = fakeApi({ received: vi.fn(async () => inbox([review])) });
    const onSessionLost = vi.fn();
    const controller = useReceivedReviews({
      resumeId: 'resume-1',
      auth,
      api,
      onSessionLost,
    });
    await controller.load();
    switched(auth);
    expect(await controller.block(review)).toEqual({ kind: 'session-lost' });
    expect(await controller.remove(review)).toEqual({ kind: 'session-lost' });
    expect(await controller.unblock('block-1')).toBe(false);
    expect(api.block).not.toHaveBeenCalled();
    expect(api.deleteReceived).not.toHaveBeenCalled();
    expect(api.unblock).not.toHaveBeenCalled();
    expect(onSessionLost).toHaveBeenCalled();
    controller.dispose();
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

  it('drops an answer that a later request overtook', async () => {
    const state = ref<ReviewCountState>({ counts: {}, loadedAt: 0 });
    const answers: ((unseen: number) => void)[] = [];
    const counts = vi.fn(() => new Promise((done) => {
      answers.push((unseen) => done(
        ok([{ resumeId: 'resume-1', total: 2, unseen }])));
    }));
    const api = fakeApi({ counts } as never);
    const early = useReviewCounts({ state, api }).refresh();
    const late = useReviewCounts({ state, api }).refresh();
    answers[1]!(0);
    await late;
    answers[0]!(1);
    await early;
    expect(state.value.counts['resume-1']?.unseen).toBe(0);
  });
});
