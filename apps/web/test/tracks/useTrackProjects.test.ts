import { effectScope } from 'vue';
import { describe, expect, it, vi } from 'vitest';

import { useTrackProjects } from '../../app/composables/useTrackProjects';
import { takeStarted } from '../../app/components/projects/projectLinks';
import {
  failed as projectFailed,
  fakeApi,
  fakeAuth,
  ok as projectOk,
  project,
  sequence,
  stale as projectStale,
} from '../projects/fixtures';
import { entry, failed, fakeTracksApi, ok, stale } from './fixtures';

function setup() {
  const api = fakeTracksApi();
  const projects = fakeApi();
  const { auth } = fakeAuth();
  const navigate = vi.fn();
  const list = { upsert: vi.fn(), drop: vi.fn() };
  const linker = { resumes: vi.fn(), link: vi.fn() };
  const controller = effectScope().run(() => useTrackProjects(list, {
    api, projects, auth, navigate, linker, uuid: sequence(),
  }))!;
  return { api, projects, navigate, list, linker, controller };
}

const body = { defaultLanguage: 'en', text: { en: { name: 'Indexing' } } };
const addition = { technologies: false, text: false, language: 'en' };

describe('start a project from an entry', () => {
  it('creates, links and opens the editor', async () => {
    const { api, projects, navigate, controller } = setup();
    projects.create.mockResolvedValue(projectOk(project({ id: 'new' })));
    api.replace.mockResolvedValue(ok(entry({ projectId: 'new' })));

    await expect(controller.start(entry(), body)).resolves.toBe(true);

    expect(api.replace).toHaveBeenCalledWith(
      entry().id,
      '1',
      expect.objectContaining({ projectId: 'new', title: 'Indexing' }),
      expect.any(String),
      'csrf-1',
    );
    expect(navigate).toHaveBeenCalledWith('/app/projects/new');
    expect(takeStarted('new')).toBe(true);
    expect(takeStarted('new')).toBe(false);
  });

  it('offers to link again when only the link fails', async () => {
    const { api, projects, navigate, controller } = setup();
    projects.create.mockResolvedValue(projectOk(project({ id: 'new' })));

    await controller.start(entry(), body);

    expect(navigate).not.toHaveBeenCalled();
    expect(controller.unlinked.value).toEqual({
      kind: 'created',
      name: 'Shop site',
      entryId: entry().id,
      projectId: 'new',
    });

    api.read.mockResolvedValue(ok(entry({ revision: '5' })));
    api.replace.mockResolvedValue(ok(entry({ projectId: 'new' })));
    await expect(controller.linkAgain()).resolves.toEqual({
      kind: 'linked', name: 'Shop site', entryId: entry().id,
    });
    expect(api.replace.mock.lastCall?.[1]).toBe('5');
    expect(controller.unlinked.value).toBeNull();
  });

  it('says the project limit is reached', async () => {
    const { api, projects, controller } = setup();
    projects.create.mockResolvedValue(projectFailed('limit'));

    await expect(controller.start(entry(), body)).resolves.toBe(false);

    expect(controller.startNotice.value).toBe('limit');
    expect(api.replace).not.toHaveBeenCalled();
  });
});

describe('add an entry to a project', () => {
  async function loaded() {
    const context = setup();
    context.projects.list.mockResolvedValue(projectOk([project()]));
    await context.controller.load();
    return context;
  }

  it('says when the projects could not be read', async () => {
    const { projects, controller } = setup();
    projects.list.mockResolvedValueOnce(projectFailed('unavailable'));

    await controller.load();
    expect(controller.loadFailed.value).toBe(true);
    expect(controller.loaded.value).toBe(false);

    projects.list.mockResolvedValue(projectOk([project()]));
    await controller.load();
    expect(controller.loadFailed.value).toBe(false);
    expect(controller.loaded.value).toBe(true);
  });

  it('only links by default', async () => {
    const { api, projects, controller } = await loaded();
    api.replace.mockResolvedValue(ok(entry({ projectId: 'project-1' })));

    await expect(controller.add(entry(), 'project-1', addition))
      .resolves.toEqual({ kind: 'linked', name: 'Shop site' });

    expect(projects.replace).not.toHaveBeenCalled();
  });

  it('saves the merged project before the link', async () => {
    const { api, projects, controller } = await loaded();
    projects.replace.mockResolvedValue(projectOk(project({ revision: '4' })));
    api.replace.mockResolvedValue(ok(entry({ projectId: 'project-1' })));

    await controller.add(
      entry({ technologies: ['Postgres'] }),
      'project-1',
      { ...addition, technologies: true },
    );

    expect(projects.replace).toHaveBeenCalledWith(
      'project-1',
      '3',
      expect.objectContaining({ technologies: ['Go', 'Vue', 'Postgres'] }),
      expect.any(String),
      'csrf-1',
    );
    expect(api.replace).toHaveBeenCalledTimes(1);
  });

  it('keeps the dialog open when the project changed', async () => {
    const { api, projects, controller } = await loaded();
    projects.replace.mockResolvedValue(
      projectStale(project({ revision: '9' })));

    await expect(controller.add(
      entry(), 'project-1', { ...addition, technologies: true }))
      .resolves.toEqual({ kind: 'open' });

    expect(controller.addNotice.value).toBe('changed');
    expect(controller.library.value[0]?.revision).toBe('9');
    expect(api.replace).not.toHaveBeenCalled();
  });

  it('reports a saved project whose link failed', async () => {
    const { api, projects, controller } = await loaded();
    projects.replace.mockResolvedValue(projectOk(project({ revision: '4' })));
    api.replace.mockResolvedValue(failed('unavailable'));

    await expect(controller.add(
      entry(), 'project-1', { ...addition, technologies: true }))
      .resolves.toEqual({ kind: 'unlinked' });

    expect(controller.unlinked.value?.kind).toBe('updated');
  });

  it('retries the link once at the newer entry revision', async () => {
    const { api, controller } = await loaded();
    api.replace
      .mockResolvedValueOnce(stale(entry({ revision: '2' })))
      .mockResolvedValueOnce(ok(entry({ projectId: 'project-1' })));

    await controller.add(entry(), 'project-1', addition);

    expect(api.replace.mock.calls.map((call) => call[1])).toEqual(['1', '2']);
  });
});

describe('reading the resumes of a project', () => {
  it('says the session ended until a read succeeds', async () => {
    const { linker, controller } = setup();
    linker.resumes.mockResolvedValue({ kind: 'session-lost' });
    await controller.loadResumes();
    expect(controller.addNotice.value).toBe('session-lost');
    expect(controller.resumes.value).toBeNull();

    linker.resumes.mockResolvedValue({ kind: 'ready', items: [] });
    await controller.loadResumes();
    expect(controller.addNotice.value).toBeNull();
    expect(controller.resumes.value).toEqual([]);
  });
});
