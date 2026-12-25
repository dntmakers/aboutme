import { flushPromises } from '@vue/test-utils';
import { effectScope, ref } from 'vue';
import { describe, expect, it, vi } from 'vitest';

import type { TrackEntry }
  from '../../app/components/tracks/trackDocument';
import type { TrackFilterValues }
  from '../../app/components/tracks/trackQuery';
import {
  useTrackDelete,
  useTrackEditor,
  useTrackList,
} from '../../app/composables/useTracks';
import { fakeAuth, sequence } from '../projects/fixtures';
import {
  entry,
  failed,
  fakeTracksApi,
  NOW,
  ok,
  page,
  stale,
} from './fixtures';

const SIGN_IN = '/login?next=%2Fapp%2Ftracks%3Fkind%3Dwork';

function inScope<T>(run: () => T): T {
  return effectScope().run(run)!;
}

function setup(filters: TrackFilterValues = {}) {
  const api = fakeTracksApi();
  const { auth } = fakeAuth();
  const navigate = vi.fn();
  const current = ref<TrackFilterValues>(filters);
  const deps = {
    api, auth, navigate, uuid: sequence(), now: () => NOW,
    returnPath: () => '/app/tracks?kind=work',
  };
  const onStatus = vi.fn();
  return { api, auth, navigate, current, deps, onStatus };
}

async function listSetup(
  initial = page(),
  filters: TrackFilterValues = {},
) {
  const context = setup(filters);
  context.api.list.mockResolvedValue(initial);
  const list = inScope(() => useTrackList(context.current, context.deps));
  await flushPromises();
  return { ...context, list };
}

const older = entry({ id: 'a', date: '2026-11-30' });
const newer = entry({ id: 'b', date: '2026-12-02' });

describe('track list', () => {
  it('loads with the filters and reloads when they change', async () => {
    const { api, current, list } = await listSetup(
      page([newer], { total: 4, technologies: ['Go'] }), { kind: 'work' });

    expect(api.list).toHaveBeenLastCalledWith({ kind: 'work' });
    expect(list.view.value).toBe('ready');
    expect(list.total.value).toBe(4);

    current.value = { q: 'index' };
    await flushPromises();
    expect(api.list).toHaveBeenLastCalledWith({ q: 'index' });
  });

  it('sends the cursor on Show more and returns the first new id', async () => {
    const { api, list } = await listSetup(
      page([newer], { nextCursor: 'next', total: 2 }));
    api.list.mockResolvedValueOnce(page([older], { total: 2 }));

    await expect(list.showMore()).resolves.toBe('a');

    expect(api.list).toHaveBeenLastCalledWith({ cursor: 'next' });
    expect(list.entries.value.map((item) => item.id)).toEqual(['b', 'a']);
    expect(list.nextCursor.value).toBeNull();
  });

  it('keeps the loaded rows when Show more fails', async () => {
    const { api, list } = await listSetup(
      page([newer], { nextCursor: 'next' }));
    api.list.mockResolvedValueOnce(failed('unavailable'));

    await list.showMore();

    expect(list.moreFailed.value).toBe(true);
    expect(list.entries.value).toHaveLength(1);
  });

  it('is unavailable when the first load fails', async () => {
    const { list } = await listSetup(failed('unavailable') as never);
    expect(list.view.value).toBe('unavailable');
  });

  it('places a saved entry by date and counts a new one', async () => {
    const { list } = await listSetup(
      page([newer, older], { technologies: ['Vue'] }));

    list.upsert(entry({
      id: 'c', date: '2026-12-01', technologies: ['go'],
    }), true);

    expect(list.entries.value.map((item) => item.id)).toEqual(['b', 'c', 'a']);
    expect(list.total.value).toBe(3);
    expect(list.technologies.value).toEqual(['go', 'Vue']);
  });

  it('keeps an edited entry that no longer matches and says so', async () => {
    const { list } = await listSetup(
      page([entry({ id: 'a', kind: 'work' })]), { kind: 'work' });

    expect(list.upsert(entry({ id: 'a', kind: 'note' }))).toBe(false);

    expect(list.entries.value.map((item) => item.kind)).toEqual(['note']);
  });

  it('keeps a created entry that does not match the filters', async () => {
    const { list } = await listSetup(
      page([entry({ id: 'a', kind: 'work' })]), { kind: 'work' });

    expect(list.upsert(entry({ id: 'b', kind: 'note' }), true)).toBe(false);

    expect(list.entries.value.map((item) => item.id)).toEqual(['b', 'a']);
  });

  it('adds nothing for an entry that was neither shown nor made', async () => {
    const { list } = await listSetup(
      page([entry({ id: 'a', kind: 'work' })]), { kind: 'work' });

    list.upsert(entry({ id: 'b', kind: 'note' }));

    expect(list.entries.value.map((item) => item.id)).toEqual(['a']);
  });

  it('keeps the oldest loaded entry after an edit', async () => {
    const { list } = await listSetup(
      page([newer, older], { nextCursor: 'next', total: 9 }));

    list.upsert({ ...older, revision: '2', title: 'Edited' });

    expect(list.entries.value.map((item) => item.title))
      .toEqual(['Indexing', 'Edited']);
  });

  it('keeps an entry past the loaded range in its date position', async () => {
    const { api, list } = await listSetup(
      page([newer], { nextCursor: 'next', total: 2 }));

    list.upsert(entry({ id: 'z', date: '2020-01-01' }), true);
    expect(list.entries.value.map((item) => item.id)).toEqual(['b', 'z']);

    api.list.mockResolvedValueOnce(
      page([older, entry({ id: 'z', date: '2020-01-01' })], { total: 3 }));
    await expect(list.showMore()).resolves.toBe('a');
    expect(list.entries.value.map((item) => item.id)).toEqual(['b', 'a', 'z']);
  });

  it('leaves out an entry deleted while older ones load', async () => {
    const { api, list } = await listSetup(
      page([newer], { nextCursor: 'next', total: 2 }));
    list.upsert(older, true);
    api.list.mockImplementationOnce(async () => {
      list.drop('a');
      return page([older], { total: 1 });
    });

    await list.showMore();

    expect(list.entries.value.map((item) => item.id)).toEqual(['b']);
  });

  it('returns to the filtered page after signing in again', async () => {
    const { navigate } = await listSetup(failed('session-lost') as never);

    expect(navigate).toHaveBeenCalledWith(SIGN_IN);
  });

  it('asks to sign in when Show more finds no session', async () => {
    const { api, list, navigate } = await listSetup(
      page([newer], { nextCursor: 'next' }));
    api.list.mockResolvedValueOnce(failed('session-lost'));

    await list.showMore();

    expect(navigate).toHaveBeenCalledWith(SIGN_IN);
    expect(list.moreFailed.value).toBe(false);
  });
});

function editorSetup() {
  const context = setup();
  const list = {
    upsert: vi.fn<(item: TrackEntry, created?: boolean) => boolean>()
      .mockReturnValue(true),
    drop: vi.fn(),
  };
  const editor = inScope(() =>
    useTrackEditor(list, context.onStatus, context.deps));
  return { ...context, list, editor };
}

describe('track editor', () => {
  it('saves a new entry only when a field changed and is valid', async () => {
    const { api, list, editor, onStatus } = editorSetup();
    editor.show(null);
    expect(editor.draft.value.kind).toBe('learning');
    expect(editor.canSave.value).toBe(false);

    editor.draft.value.title = 'Read a book';
    editor.draft.value.links = [{ url: 'http://example.invalid', label: '' }];
    api.create.mockResolvedValue(ok(entry()));
    await editor.save();
    expect(api.create).not.toHaveBeenCalled();
    editor.draft.value.links = [];

    await editor.save();

    expect(api.create).toHaveBeenCalledWith(
      expect.objectContaining({ title: 'Read a book', projectId: null }),
      expect.any(String),
      'csrf-1',
    );
    expect(list.upsert).toHaveBeenCalledWith(entry(), true);
    expect(editor.open.value).toBe(false);
    expect(onStatus).toHaveBeenCalledWith('saved');
  });

  it('keeps the typed text on a conflict and reloads the winner', async () => {
    const { api, editor } = editorSetup();
    editor.show(entry());
    editor.draft.value.title = 'Mine';
    api.replace.mockResolvedValue(stale(entry({
      revision: '2', title: 'Theirs',
    })));

    await editor.save();

    expect(editor.notice.value).toBe('changed-elsewhere');
    expect(editor.draft.value.title).toBe('Mine');

    await editor.reload();
    expect(editor.draft.value.title).toBe('Theirs');
    expect(editor.base.value?.revision).toBe('2');
  });

  it('keeps the text and the key when the service is down', async () => {
    const { api, editor } = editorSetup();
    editor.show(entry());
    editor.draft.value.title = 'Mine';

    await editor.save();
    await editor.save();

    expect(editor.notice.value).toBe('try-again');
    expect(editor.draft.value.title).toBe('Mine');
    expect(api.replace.mock.calls[0]?.[3])
      .toBe(api.replace.mock.calls[1]?.[3]);
  });

  it('clears a deleted project so the next save keeps the entry', async () => {
    const { api, editor } = editorSetup();
    editor.show(entry({ projectId: 'gone' }));
    editor.draft.value.title = 'Mine';
    api.replace.mockResolvedValue(failed('project-not-found'));

    await editor.save();

    expect(editor.draft.value.projectId).toBeNull();
    expect(editor.notice.value).toBe('project-gone');
  });

  it('closes and removes a row that no longer exists', async () => {
    const { api, list, editor, onStatus } = editorSetup();
    editor.show(entry());
    editor.draft.value.title = 'Mine';
    api.replace.mockResolvedValue(failed('not-found'));

    await editor.save();

    expect(list.drop).toHaveBeenCalledWith(entry().id);
    expect(editor.open.value).toBe(false);
    expect(onStatus).toHaveBeenCalledWith('gone');
  });

  it('counts an unconfirmed technology as unsaved and holds it', async () => {
    const { api, editor } = editorSetup();
    editor.show(entry());

    editor.technologyText.value = 'PostgreSQL';

    expect(editor.dirty.value).toBe(true);
    expect(editor.canSave.value).toBe(true);
    await editor.save();
    expect(api.replace).not.toHaveBeenCalled();
    editor.show(entry());
    expect(editor.technologyText.value).toBe('');
  });

  it('allows the local tomorrow of the moment it opened', () => {
    const { deps, onStatus } = setup();
    let now = new Date(2026, 11, 25, 23, 59);
    const editor = inScope(() => useTrackEditor(
      { upsert: vi.fn(), drop: vi.fn() }, onStatus,
      { ...deps, now: () => now }));

    editor.show(null);
    expect(editor.latest.value).toBe('2026-12-26');

    now = new Date(2026, 11, 26, 0, 1);
    editor.show(null);
    expect(editor.draft.value.date).toBe('2026-12-26');
    expect(editor.latest.value).toBe('2026-12-27');
  });

  it('keeps the date of an entry written ahead of this clock', () => {
    const { editor } = editorSetup();

    editor.show(entry({ date: '2026-12-31' }));

    expect(editor.latest.value).toBe('2026-12-31');
    expect(editor.issues.value).toEqual([]);
  });

  it('says when a saved entry is outside the filters', async () => {
    const { api, list, editor, onStatus } = editorSetup();
    list.upsert.mockReturnValue(false);
    editor.show(entry());
    editor.draft.value.kind = 'note';
    api.replace.mockResolvedValue(ok(entry({ kind: 'note' })));

    await editor.save();

    expect(onStatus).toHaveBeenCalledWith('saved-outside');
  });

  it('says the tracks are full', async () => {
    const { api, editor } = editorSetup();
    editor.show(null);
    editor.draft.value.title = 'One more';
    api.create.mockResolvedValue(failed('limit'));

    await editor.save();

    expect(editor.notice.value).toBe('full');
    expect(editor.open.value).toBe(true);
  });
});

function deleteSetup() {
  const context = setup();
  const list = {
    upsert: vi.fn<(item: TrackEntry, created?: boolean) => boolean>()
      .mockReturnValue(true),
    drop: vi.fn(),
  };
  const remover = inScope(() =>
    useTrackDelete(list, context.onStatus, context.deps));
  return { ...context, list, remover };
}

describe('track delete', () => {
  it('deletes at the entry revision', async () => {
    const { api, list, remover, onStatus } = deleteSetup();
    api.remove.mockResolvedValue(ok(null));
    remover.request(entry({ revision: '4' }));

    await expect(remover.confirm()).resolves.toBe(entry().id);

    expect(api.remove).toHaveBeenCalledWith(
      entry().id, '4', expect.any(String), 'csrf-1');
    expect(list.drop).toHaveBeenCalledWith(entry().id);
    expect(onStatus).toHaveBeenCalledWith('deleted');
  });

  it('returns to the page after signing in again', async () => {
    const { api, navigate, remover } = deleteSetup();
    api.remove.mockResolvedValue(failed('session-lost'));
    remover.request(entry());

    await remover.confirm();

    expect(navigate).toHaveBeenCalledWith(SIGN_IN);
  });

  it('asks again with the new revision after a conflict', async () => {
    const { api, remover } = deleteSetup();
    api.remove.mockResolvedValueOnce(stale(entry({ revision: '2' })));
    remover.request(entry());

    await expect(remover.confirm()).resolves.toBeNull();

    expect(remover.error.value).toBe('changed-elsewhere');
    expect(remover.target.value?.revision).toBe('2');
  });
});
