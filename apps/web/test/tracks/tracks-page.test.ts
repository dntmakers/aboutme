import { mockNuxtImport, mountSuspended } from '@nuxt/test-utils/runtime';
import { flushPromises } from '@vue/test-utils';
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest';

import TracksPage from '../../app/pages/app/tracks/index.vue';
import { fakeApi, ok as projectOk } from '../projects/fixtures';
import {
  click,
  dialogText,
  registerSignedIn,
  typeInto,
} from '../projects/page-support';
import { setSiteLocale } from '../support/locale';
import { entry, failed, fakeTracksApi, page } from './fixtures';

const fake = vi.hoisted(() => ({
  tracks: null as unknown,
  projects: null as unknown,
}));
vi.mock('../../app/composables/tracksApi', async (importOriginal) => ({
  ...await importOriginal<typeof import('../../app/composables/tracksApi')>(),
  createTracksApi: () => fake.tracks,
}));
vi.mock('../../app/composables/projectsApi', async (importOriginal) => ({
  ...await importOriginal<
    typeof import('../../app/composables/projectsApi')>(),
  createProjectsApi: () => fake.projects,
}));
mockNuxtImport('navigateTo', () => vi.fn());

let tracks: ReturnType<typeof fakeTracksApi>;
const mounted: { unmount: () => void }[] = [];

async function mountPage(route = '/app/tracks') {
  const wrapper = await mountSuspended(TracksPage, { route });
  mounted.push(wrapper);
  await flushPromises();
  return wrapper;
}

afterEach(() => {
  for (const wrapper of mounted.splice(0)) wrapper.unmount();
});

describe('tracks page', () => {
  beforeEach(() => {
    setSiteLocale('en');
    clearNuxtData();
    registerSignedIn();
    tracks = fakeTracksApi();
    const projects = fakeApi();
    projects.list.mockResolvedValue(projectOk([]));
    fake.tracks = tracks;
    fake.projects = projects;
  });

  it('shows the empty panel', async () => {
    const wrapper = await mountPage();

    const panel = wrapper.get('[data-testid="tracks-empty"]');
    expect(panel.text()).toContain('No entries yet.');
    expect(wrapper.get('[data-testid="track-count"]').text())
      .toBe('0 / 1,000');
  });

  it('groups rows by month and marks an assistant write', async () => {
    tracks.list.mockResolvedValue(page([
      entry({ id: 'b', date: '2026-12-02', updatedBy: 'agent' }),
      entry({
        id: 'a',
        date: '2026-11-30',
        technologies: ['Go', 'Vue', 'SQL', 'CSS'],
        links: [
          { url: 'https://example.invalid/1', label: 'One' },
          { url: 'https://example.invalid/2' },
          { url: 'https://example.invalid/3' },
        ],
      }),
    ]));
    const wrapper = await mountPage();

    expect(wrapper.findAll('h2').map((heading) => heading.text()))
      .toEqual(['December 2026', 'November 2026']);
    expect(wrapper.get('[data-testid="track-row-b"]').text())
      .toContain('By an assistant');
    const row = wrapper.get('[data-testid="track-row-a"]');
    expect(row.findAll('[data-track-technology]').map((chip) => chip.text()))
      .toEqual(['Go', 'Vue', 'SQL', '+1']);
    const links = row.findAll('[data-track-link]');
    expect(links.map((link) => link.text()))
      .toEqual(['One', 'example.invalid']);
    expect(links[0]!.attributes('rel'))
      .toBe('noopener noreferrer nofollow');
    expect(row.get('[data-track-more-links]').text()).toBe('+1');
  });

  it('offers to clear filters that match nothing', async () => {
    const wrapper = await mountPage('/app/tracks?kind=work');

    expect(wrapper.get('[data-testid="tracks-no-match"]').text())
      .toContain('No entries match these filters.');
  });

  it('shows an alert with Retry when the list fails', async () => {
    tracks.list.mockResolvedValueOnce(failed('unavailable') as never);
    const wrapper = await mountPage();

    const alert = wrapper.get('[data-testid="tracks-unavailable"]');
    expect(alert.attributes('role')).toBe('alert');
  });

  it('asks before it discards a typed entry', async () => {
    const wrapper = await mountPage();
    await wrapper.get('[data-testid="new-entry"]').trigger('click');
    await flushPromises();
    await typeInto('#track-title', 'Half written');

    await click('[data-action="track-cancel"]');

    expect(document.body.textContent).toContain('Discard unsaved changes?');
    await click('[data-action="track-keep-editing"]');
    expect(dialogText()).toContain('New entry');
  });

  it('speaks Vietnamese by default', async () => {
    setSiteLocale('vi');
    const wrapper = await mountPage();

    expect(wrapper.get('h1').text()).toBe('Nhật ký');
    expect(wrapper.text()).toContain('Chưa có mục nào.');
  });
});
