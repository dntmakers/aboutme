import { describe, expect, it, vi } from 'vitest';

import { useSharedReview } from '../../app/composables/useSharedReview';
import {
  comment,
  failed,
  fakeApi,
  fakeAuth,
  ok,
  written,
} from './support';

async function form(api = fakeApi(), auth = fakeAuth()) {
  const controller = useSharedReview({ slug: 'sample-person', auth, api });
  await controller.load();
  return controller;
}

describe('useSharedReview', () => {
  it('starts a new draft with the account name', async () => {
    const controller = await form();
    expect(controller.view.value).toBe('ready');
    expect(controller.draft.value.name).toBe('Reader');
    expect(controller.dirty.value).toBe(false);
  });

  it('shows the own and unavailable states', async () => {
    const own = await form(fakeApi({
      target: async () => failed(403, 'review_own_resume'),
    }));
    expect(own.view.value).toBe('own');
    const gone = await form(fakeApi({
      target: async () => failed(404),
    }));
    expect(gone.view.value).toBe('unavailable');
    const malformed = await form(fakeApi({
      target: async () => failed(400, 'request_invalid'),
    }));
    expect(malformed.view.value).toBe('unavailable');
  });

  it('does not send an empty review', async () => {
    const api = fakeApi();
    const controller = await form(api);
    await controller.send();
    expect(api.save).not.toHaveBeenCalled();
    expect(controller.banner.value).toBe('fixErrors');
    expect(controller.errors.value.overall?.code).toBe('emptyReview');
  });

  it('creates with no precondition revision, then replaces', async () => {
    const api = fakeApi();
    const controller = await form(api);
    controller.draft.value.overall.body = 'Good start';
    await controller.send();
    expect(api.save).toHaveBeenLastCalledWith(
      'sample-person',
      {
        reviewerName: 'Reader',
        comments: [{ anchor: null, body: 'Good start' }],
      },
      { kind: 'create' },
      'token',
    );
    expect(controller.banner.value).toBe('sent');
    controller.draft.value.overall.body = 'Better';
    await controller.send();
    expect(api.save).toHaveBeenLastCalledWith(
      'sample-person',
      {
        reviewerName: 'Reader',
        comments: [{ id: 'o1', anchor: null, body: 'Better' }],
      },
      { kind: 'replace', revision: '1' },
      'token',
    );
    expect(controller.banner.value).toBe('updated');
  });

  it('keeps the draft on a conflict and keeps mine on request', async () => {
    const save = vi.fn()
      .mockResolvedValueOnce(failed(412))
      .mockResolvedValueOnce(ok(written()));
    const stored = written([comment('o1', 'Elsewhere')], '2');
    const api = fakeApi({
      save,
      target: vi.fn()
        .mockResolvedValueOnce(ok({ review: written() }))
        .mockResolvedValue(ok({ review: stored })),
    });
    const controller = await form(api);
    controller.draft.value.overall.body = 'Mine';
    await controller.send();
    expect(controller.banner.value).toBe('changed');
    expect(controller.draft.value.overall.body).toBe('Mine');
    await controller.keepMine();
    expect(save.mock.calls[1]![2]).toEqual({
      kind: 'replace',
      revision: '2',
    });
  });

  it('places server errors on the comment they name', async () => {
    const api = fakeApi({
      save: async () => failed(422, 'validation_failed', [
        { path: 'comments[1].body', code: 'link_not_allowed' },
      ]),
    });
    const controller = await form(api);
    controller.draft.value.overall.body = 'Fine';
    const key = controller.addComment()!;
    controller.draft.value.comments[0]!.part = 'work';
    controller.draft.value.comments[0]!.body = 'Text';
    await controller.send();
    expect(controller.errors.value[`comment:${key}:body`]?.code)
      .toBe('noLinks');
  });

  it('closes the form when the resume stops accepting', async () => {
    const api = fakeApi({ save: async () => failed(404) });
    const controller = await form(api);
    controller.draft.value.overall.body = 'Fine';
    await controller.send();
    expect(controller.banner.value).toBe('closedWhileWriting');
    expect(controller.closed.value).toBe(true);
    expect(controller.draft.value.overall.body).toBe('Fine');
  });

  it('stops at twenty comments', async () => {
    const controller = await form();
    for (let index = 0; index < 20; index += 1) controller.addComment();
    expect(controller.full.value).toBe(true);
    expect(controller.addComment()).toBeNull();
  });

  it('clears the draft after deleting the stored review', async () => {
    const api = fakeApi({
      target: async () => ok({ review: written() }),
    });
    const controller = await form(api);
    expect(await controller.remove()).toBe(true);
    expect(api.deleteWritten).toHaveBeenCalledWith('review-1', 'token');
    expect(controller.review.value).toBeNull();
    expect(controller.status.value).toBe('deleted');
  });
});
