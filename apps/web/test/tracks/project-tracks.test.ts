import { mountSuspended } from '@nuxt/test-utils/runtime';
import { flushPromises } from '@vue/test-utils';
import { beforeEach, describe, expect, it, vi } from 'vitest';

import ProjectTracks
  from '../../app/components/projects/ProjectTracks.vue';
import { entry, failed, fakeTracksApi, page } from './fixtures';

const fake = vi.hoisted(() => ({ api: null as unknown }));
vi.mock('../../app/composables/tracksApi', async (importOriginal) => ({
  ...await importOriginal<typeof import('../../app/composables/tracksApi')>(),
  createTracksApi: () => fake.api,
}));

let api: ReturnType<typeof fakeTracksApi>;
const mountSection = async () => {
  const wrapper = await mountSuspended(ProjectTracks, {
    props: { projectId: 'project-1', locale: 'en' },
  });
  await flushPromises();
  return wrapper;
};

describe('related tracks in the project editor', () => {
  beforeEach(() => {
    api = fakeTracksApi();
    fake.api = api;
  });

  it('asks for the five newest linked entries', async () => {
    api.list.mockResolvedValue(page([entry()]));
    const wrapper = await mountSection();

    expect(api.list).toHaveBeenCalledWith({
      projectId: 'project-1', limit: 5,
    });
    expect(wrapper.text()).toContain('Indexing');
    expect(wrapper.get('[data-testid="project-tracks-all"]')
      .attributes('href')).toBe('/app/tracks?projectId=project-1');
  });

  it('says when nothing is linked', async () => {
    const wrapper = await mountSection();

    expect(wrapper.text())
      .toContain('No track entries are linked to this project.');
  });

  it('offers Retry when the read fails', async () => {
    api.list.mockResolvedValueOnce(failed('unavailable') as never);
    const wrapper = await mountSection();
    expect(wrapper.get('[role="alert"]').text())
      .toContain('Could not load related tracks.');
    api.list.mockResolvedValue(page([entry()]));

    await wrapper.get('[data-action="project-tracks-retry"]').trigger('click');
    await flushPromises();

    expect(wrapper.text()).toContain('Indexing');
  });
});
