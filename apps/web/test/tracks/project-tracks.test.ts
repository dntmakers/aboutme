import { mountSuspended } from '@nuxt/test-utils/runtime';
import { flushPromises } from '@vue/test-utils';
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest';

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

afterEach(() => {
  clearNuxtState(['aboutme-account-pin', 'aboutme-account-seen']);
});

describe('related tracks in the project editor', () => {
  beforeEach(() => {
    clearNuxtState(['aboutme-account-pin', 'aboutme-account-seen']);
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

  it('keeps what it shows when another account signs in', async () => {
    api.list.mockResolvedValueOnce(failed('unavailable') as never);
    const wrapper = await mountSection();
    useState('aboutme-account-pin').value = 'ada';
    useState('aboutme-account-seen').value = 'bob';
    api.list.mockResolvedValue(page([]));

    await wrapper.get('[data-action="project-tracks-retry"]').trigger('click');
    await flushPromises();

    expect(api.list).toHaveBeenCalledOnce();
    expect(wrapper.text()).not.toContain('No track entries');
    expect(wrapper.find('[role="alert"]').exists()).toBe(true);
  });

  it('drops an answer that arrives after another account signed in',
    async () => {
      let finish = (_: ReturnType<typeof page>): void => {};
      api.list.mockReturnValueOnce(new Promise((resolve) => {
        finish = resolve;
      }));
      const wrapper = await mountSection();
      useState('aboutme-account-pin').value = 'ada';
      useState('aboutme-account-seen').value = 'bob';
      finish(page([]));
      await flushPromises();

      expect(wrapper.text()).not.toContain('No track entries');
      expect(wrapper.find('[role="alert"]').exists()).toBe(true);
    });

  it('shows the newest answer when an older one arrives late', async () => {
    let finish = (_: ReturnType<typeof page>): void => {};
    api.list.mockReturnValueOnce(new Promise((resolve) => {
      finish = resolve;
    }));
    const wrapper = await mountSection();
    api.list.mockResolvedValueOnce(page([entry({ title: 'Other' })]));
    await wrapper.setProps({ projectId: 'project-2' });
    await flushPromises();
    finish(page([entry()]));
    await flushPromises();

    expect(wrapper.text()).toContain('Other');
    expect(wrapper.text()).not.toContain('Indexing');
  });
});
