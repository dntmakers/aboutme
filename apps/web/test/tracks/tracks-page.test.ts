import { mockNuxtImport, mountSuspended } from '@nuxt/test-utils/runtime';
import { flushPromises } from '@vue/test-utils';
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest';

import TrackAddToProjectDialog
  from '../../app/components/tracks/TrackAddToProjectDialog.vue';
import TrackList from '../../app/components/tracks/TrackList.vue';
import TracksPage from '../../app/pages/app/tracks/index.vue';
import {
  failed as projectFailed,
  fakeApi,
  ok as projectOk,
  project,
} from '../projects/fixtures';
import {
  click,
  dialogText,
  inDocument,
  registerSignedIn,
  submitDialog,
  typeInto,
} from '../projects/page-support';
import { setSiteLocale } from '../support/locale';
import { entry, failed, fakeTracksApi, ok, page } from './fixtures';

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
let projects: ReturnType<typeof fakeApi>;
const mounted: { unmount: () => void }[] = [];

async function mountPage(route = '/app/tracks') {
  const wrapper = await mountSuspended(TracksPage, {
    route, attachTo: document.body,
  });
  mounted.push(wrapper);
  await flushPromises();
  return wrapper;
}

afterEach(() => {
  for (const wrapper of mounted.splice(0)) wrapper.unmount();
  vi.useRealTimers();
  vi.unstubAllEnvs();
});

async function blur(selector: string): Promise<void> {
  inDocument(selector).dispatchEvent(new FocusEvent('blur'));
  inDocument(selector)
    .dispatchEvent(new FocusEvent('focusout', { bubbles: true }));
  await flushPromises();
}

function shownErrors(): string[] {
  return [...document.body.querySelectorAll('[role="dialog"] p[role="alert"]')]
    .map((item) => item.textContent?.trim() ?? '');
}

describe('tracks page', () => {
  beforeEach(() => {
    setSiteLocale('en');
    clearNuxtData();
    registerSignedIn();
    tracks = fakeTracksApi();
    projects = fakeApi();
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

  it('asks for no entries when the server has no tracks', async () => {
    registerSignedIn({ tracks: false });
    const wrapper = await mountPage();

    expect(tracks.list).not.toHaveBeenCalled();
    expect(wrapper.get('[data-testid="tracks-unavailable"]').text())
      .toContain('Could not load your tracks.');
    expect(wrapper.text()).not.toContain('No entries');

    registerSignedIn();
    tracks.list.mockResolvedValue(page([entry()]));
    await wrapper.get('[data-action="tracks-retry"]').trigger('click');
    await vi.waitFor(() => expect(
      wrapper.find('[data-track-title]').exists()).toBe(true));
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
      .toContain('By an AI assistant');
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
    tracks.list.mockResolvedValue(page([], { total: 3 }));
    const wrapper = await mountPage('/app/tracks?kind=work');

    expect(wrapper.get('[data-testid="tracks-no-match"]').text())
      .toContain('No entries match these filters.');
  });

  it('never says there are no entries while Clear filters loads',
    async () => {
      const item = entry();
      tracks.list.mockImplementation(async (query) =>
        page(query.kind === undefined ? [item] : [], { total: 1 }));
      const wrapper = await mountPage('/app/tracks?kind=work');
      let finish = (_: ReturnType<typeof page>): void => {};
      tracks.list.mockReturnValue(new Promise((resolve) => {
        finish = resolve;
      }));
      const clear = wrapper.get('[data-action="tracks-clear"]');
      (clear.element as HTMLElement).focus();
      await clear.trigger('click');
      await vi.waitFor(() =>
        expect(tracks.list).toHaveBeenLastCalledWith({}));
      await flushPromises();

      expect(wrapper.text()).not.toContain('No entries');
      expect(wrapper.get('[data-testid="tracks-loading"]').text())
        .toContain('Loading');
      expect(document.activeElement).not.toBe(document.body);

      finish(page([item], { total: 1 }));
      await vi.waitFor(() => expect(document.activeElement)
        .toBe(wrapper.get('[data-track-title]').element));
    });

  it('says nothing matches only once the answer is in', async () => {
    tracks.list.mockResolvedValue(page([], { total: 3 }));
    const wrapper = await mountPage('/app/tracks?kind=work');
    tracks.list.mockReturnValue(new Promise(() => {}));
    await wrapper.get('input[type="radio"][value="note"]').setValue(true);
    await vi.waitFor(() =>
      expect(tracks.list).toHaveBeenLastCalledWith({ kind: 'note' }));
    await flushPromises();

    expect(wrapper.find('[data-testid="tracks-no-match"]').exists())
      .toBe(false);
    expect(wrapper.find('[data-testid="tracks-loading"]').exists())
      .toBe(true);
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
    await click('[data-action="dialog-keep-editing"]');
    expect(dialogText()).toContain('New entry');
  });

  it('speaks Vietnamese by default', async () => {
    setSiteLocale('vi');
    const wrapper = await mountPage();

    expect(wrapper.get('h1').text()).toBe('Nhật ký');
    expect(wrapper.text()).toContain('Chưa có mục nào.');
  });

  it('offers filters only once there is something to filter', async () => {
    const filters = '[data-testid="tracks-filters"]';
    const empty = await mountPage('/app/tracks?kind=work');
    expect(empty.find(filters).exists()).toBe(false);
    expect(empty.find('[data-testid="tracks-empty"]').exists()).toBe(true);

    tracks.list.mockResolvedValueOnce(failed('unavailable') as never);
    const broken = await mountPage();
    expect(broken.find(filters).exists()).toBe(false);

    tracks.list.mockResolvedValue(page([entry()]));
    const filled = await mountPage();
    expect(filled.find(filters).exists()).toBe(true);
  });

  it('reads the whole date of a row aloud once', async () => {
    tracks.list.mockResolvedValue(page([entry({ date: '2026-12-26' })]));
    const wrapper = await mountPage();

    const date = wrapper.get('[data-track-date]').element.cloneNode(true) as
      HTMLElement;
    for (const hidden of date.querySelectorAll('[aria-hidden="true"]')) {
      hidden.remove();
    }
    expect(date.textContent?.trim()).toBe('Saturday, Dec 26, 2026');
  });

  it('runs the lines of an entry together in its row', async () => {
    tracks.list.mockResolvedValue(page([
      entry({ body: 'Measured it again.\n\nWrote it up.' }),
    ]));
    const wrapper = await mountPage();

    const body = wrapper.get('[data-track-body]');
    expect(body.classes()).toContain('line-clamp-2');
    expect(body.classes().join(' ')).not.toMatch(/whitespace-pre/u);
    expect(body.text()).toContain('Wrote it up.');
  });

  it('shows a long title in full', async () => {
    tracks.list.mockResolvedValue(page([entry({ title: 'word '.repeat(20) })]));
    const wrapper = await mountPage();

    const title = wrapper.get('[data-track-title]');
    expect(title.classes()).toContain('break-words');
    expect(title.classes().join(' ')).not.toMatch(/truncate|line-clamp/u);
  });

  it('keeps focus on Show more while it loads and when it fails', async () => {
    tracks.list.mockResolvedValue(page([entry()], { nextCursor: 'next' }));
    const wrapper = await mountPage();
    let finish = (_: ReturnType<typeof page>): void => {};
    tracks.list.mockReturnValueOnce(new Promise((resolve) => {
      finish = resolve;
    }));
    const more = wrapper.get('[data-action="tracks-more"]');
    (more.element as HTMLElement).focus();

    await more.trigger('click');
    expect(more.attributes('disabled')).toBeUndefined();
    expect(more.attributes('aria-disabled')).toBe('true');
    finish(failed('unavailable') as never);
    await flushPromises();

    expect(document.activeElement).toBe(more.element);
    expect(more.attributes('aria-disabled')).toBeUndefined();
  });

  it('says a saved entry is outside the filters and keeps it', async () => {
    tracks.list.mockResolvedValue(
      page([entry({ kind: 'work' })], { total: 1 }));
    const wrapper = await mountPage('/app/tracks?kind=work');
    await wrapper.get('[data-track-title]').trigger('click');
    await flushPromises();
    tracks.replace.mockResolvedValue(ok(entry({ kind: 'note' })));
    await typeInto('#track-title', 'Renamed');
    await submitDialog();

    expect(wrapper.get('[data-testid="track-status"]').text())
      .toBe('Entry saved. It does not match the filters you chose.');
    expect(wrapper.find('[data-track-title]').exists()).toBe(true);
  });
});

describe('entry dialog', () => {
  beforeEach(async () => {
    setSiteLocale('en');
    clearNuxtData();
    registerSignedIn();
    tracks = fakeTracksApi();
    projects = fakeApi();
    projects.list.mockResolvedValue(projectOk([]));
    fake.tracks = tracks;
    fake.projects = projects;
  });

  async function openNew() {
    const wrapper = await mountPage();
    await wrapper.get('[data-testid="new-entry"]').trigger('click');
    await flushPromises();
    return wrapper;
  }

  it('names a bad link after blur, never while it is typed', async () => {
    await openNew();
    await click('[data-action="track-link-add"]');

    await typeInto('#track-link-url-0', 'h');
    expect(shownErrors()).toEqual([]);
    await blur('#track-link-url-0');
    expect(shownErrors()).toEqual(['A link must start with https://']);

    await typeInto('#track-link-url-0', 'https://example.invalid');
    expect(shownErrors()).toEqual([]);
    await typeInto('#track-link-url-0', 'https://example.invalid/a b');
    expect(shownErrors()).toEqual([]);
    await blur('#track-link-url-0');
    expect(shownErrors()).toEqual(['This address is not complete or has a '
      + 'space or an unusual character.']);
  });

  it('says why no sixth link can be added', async () => {
    await openNew();
    const add = '[data-action="track-link-add"]';
    for (let index = 0; index < 5; index += 1) {
      expect(document.querySelector('[data-testid="track-links-full"]'))
        .toBeNull();
      await click(add);
    }
    expect(document.querySelector(add)).toBeNull();
    expect(inDocument('[data-testid="track-links-full"]').textContent?.trim())
      .toBe('An entry holds at most 5 links.');
  });

  it('puts a long label under the label, not the address', async () => {
    await openNew();
    await click('[data-action="track-link-add"]');
    await typeInto('#track-link-url-0', 'https://example.invalid');
    await typeInto('#track-link-label-0', 'l'.repeat(81));
    await blur('#track-link-label-0');

    expect(document.querySelector('#track-link-url-0-error')).toBeNull();
    expect(inDocument('#track-link-label-0-error').textContent?.trim())
      .toBe('Use at most 80 characters.');
  });

  it('keeps an error with its link when an earlier row goes', async () => {
    await openNew();
    await click('[data-action="track-link-add"]');
    await click('[data-action="track-link-add"]');
    await typeInto('#track-link-url-0', 'https://example.invalid');
    await typeInto('#track-link-url-1', 'http://example.invalid');
    await blur('#track-link-url-1');

    await click('button[aria-label="Remove link 1"]');

    expect(inDocument('#track-link-url-0-error').textContent?.trim())
      .toBe('A link must start with https://');
  });

  it('explains what stops a save and goes to it', async () => {
    await openNew();
    await click('[data-action="track-link-add"]');
    await typeInto('#track-link-url-0', 'ftp://example.invalid');
    const save = inDocument<HTMLButtonElement>('[data-action="track-save"]');
    expect(save.disabled).toBe(false);

    await submitDialog();

    expect(tracks.create).not.toHaveBeenCalled();
    expect(shownErrors())
      .toEqual(['Enter a title.', 'A link must start with https://']);
    expect(document.activeElement).toBe(inDocument('#track-title'));
  });

  it('counts the title without its padding', async () => {
    await openNew();
    await typeInto('#track-title', `${'a'.repeat(120)}  `);
    expect(inDocument('[data-testid="track-title-counter"]').textContent)
      .toBe('120 / 120');

    await typeInto('#track-title', 'a'.repeat(121));
    expect(shownErrors()).toEqual([]);
    await blur('#track-title');
    expect(shownErrors()).toEqual(['Use at most 120 characters.']);
  });

  it('asks before it drops a typed technology and saves it', async () => {
    tracks.list.mockResolvedValue(page([entry()]));
    const wrapper = await mountPage();
    await wrapper.get('[data-track-title]').trigger('click');
    await flushPromises();
    const input = '#track-technologies';
    await typeInto(input, 'PostgreSQL');

    await click('[data-action="track-cancel"]');
    expect(document.body.textContent).toContain('Discard unsaved changes?');
    await click('[data-action="dialog-keep-editing"]');

    tracks.replace.mockResolvedValue(ok(entry()));
    await submitDialog();
    expect(tracks.replace.mock.calls[0]?.[2].technologies)
      .toEqual(['Go', 'PostgreSQL']);
  });

  it('holds the save on a technology that is too long', async () => {
    await openNew();
    await typeInto('#track-title', 'Caching');
    await typeInto('#track-technologies', 'x'.repeat(41));

    await submitDialog();

    expect(tracks.create).not.toHaveBeenCalled();
    expect(shownErrors())
      .toEqual(['Each technology is at most 40 characters.']);
    expect(inDocument<HTMLInputElement>('#track-technologies').value)
      .toHaveLength(41);
  });

  it.each(['UTC', 'Asia/Ho_Chi_Minh', 'America/Los_Angeles'])(
    'names the latest date and follows the clock in %s',
    async (zone) => {
      vi.stubEnv('TZ', zone);
      vi.useFakeTimers({
        now: new Date(2026, 11, 25, 23, 50), toFake: ['Date'],
      });
      const wrapper = await mountPage();
      vi.setSystemTime(new Date(2026, 11, 26, 0, 10));
      await wrapper.get('[data-testid="new-entry"]').trigger('click');
      await flushPromises();

      const date = inDocument<HTMLInputElement>('#track-date');
      expect(date.value).toBe('2026-12-26');
      expect(date.max).toBe('2026-12-27');
      // Vue ignores an event stamped no later than its listener (runtime-dom).
      vi.setSystemTime(new Date(2026, 11, 26, 0, 11));
      await typeInto('#track-date', '2026-12-28');
      expect(shownErrors()).toEqual([]);
      await blur('#track-date');
      expect(shownErrors())
        .toEqual(['Choose a date from Jan 1, 1970 to Dec 27, 2026.']);
    });

  it('locks every field while it saves', async () => {
    await openNew();
    await typeInto('#track-title', 'Caching');
    tracks.create.mockReturnValue(new Promise(() => {}));

    await submitDialog();

    const open = [...inDocument('[role="dialog"] form')
      .querySelectorAll<HTMLInputElement>('input, textarea, select')]
      .filter((field) => !field.disabled);
    expect(open).toEqual([]);
  });
});

describe('linking again', () => {
  const again = '[data-action="track-link-again"]';

  beforeEach(() => {
    setSiteLocale('en');
    clearNuxtData();
    registerSignedIn();
    vi.mocked(navigateTo).mockClear();
    tracks = fakeTracksApi();
    projects = fakeApi();
    fake.tracks = tracks;
    fake.projects = projects;
  });

  async function unlinked() {
    const item = entry({ body: 'Text' });
    tracks.list.mockResolvedValue(page([item]));
    projects.list.mockResolvedValue(projectOk([project()]));
    projects.replace.mockResolvedValue(projectOk(project({ revision: '4' })));
    const wrapper = await mountPage();
    wrapper.getComponent(TrackList).vm.$emit('add', item);
    await flushPromises();
    await click('#track-add-text');
    await submitDialog();
    await vi.waitFor(() => expect(wrapper.find(again).exists()).toBe(true));
    await vi.waitFor(() => expect(document.activeElement
      ?.getAttribute('data-track-actions')).toBe(item.id));
    return { wrapper, item };
  }

  it('keeps focus while it runs and says each time it fails', async () => {
    const { wrapper } = await unlinked();
    let finish = (_: ReturnType<typeof ok>): void => {};
    tracks.read.mockReturnValueOnce(new Promise((resolve) => {
      finish = resolve as never;
    }));
    const button = wrapper.get(again);
    (button.element as HTMLElement).focus();
    await button.trigger('click');
    await flushPromises();

    expect(button.attributes('disabled')).toBeUndefined();
    expect(button.attributes('aria-disabled')).toBe('true');
    finish(failed('unavailable') as never);
    await flushPromises();

    expect(document.activeElement).toBe(button.element);
    expect(wrapper.get('[data-testid="track-link-notice"]').text())
      .toContain('Could not save. Try again in a moment.');
    tracks.read.mockReturnValueOnce(new Promise(() => {}));
    await button.trigger('click');
    await flushPromises();
    expect(wrapper.get('[data-testid="track-link-notice"]').text()).toBe('');
  });

  it('drops the offer when the entry is gone', async () => {
    const { wrapper, item } = await unlinked();
    tracks.read.mockResolvedValue(failed('not-found'));
    await wrapper.get(again).trigger('click');
    await flushPromises();

    expect(wrapper.find('[data-testid="track-unlinked"]').exists())
      .toBe(false);
    expect(wrapper.get('[data-testid="track-status"]').text())
      .toBe('This entry no longer exists.');
    expect(wrapper.find(`[data-testid="track-row-${item.id}"]`).exists())
      .toBe(false);
    await vi.waitFor(() => expect(document.activeElement
      ?.getAttribute('data-testid')).toMatch(/^new-entry/u));
  });

  it('drops the offer when the project is gone', async () => {
    const { wrapper, item } = await unlinked();
    tracks.read.mockResolvedValue(ok(item));
    tracks.replace.mockResolvedValue(failed('project-not-found'));
    await wrapper.get(again).trigger('click');
    await flushPromises();

    expect(wrapper.find('[data-testid="track-unlinked"]').exists())
      .toBe(false);
    expect(wrapper.get('[data-testid="track-status"]').text())
      .toBe('That project was deleted, so the entry was not linked.');
  });

  it('offers sign-in beside the button when the session ended', async () => {
    const { wrapper } = await unlinked();
    tracks.read.mockResolvedValue(failed('session-lost'));
    await wrapper.get(again).trigger('click');
    await flushPromises();

    expect(navigateTo).not.toHaveBeenCalled();
    expect(wrapper.get('[data-testid="track-unlinked"] a[href="/login"]')
      .attributes('target')).toBe('_blank');
  });

  it('moves to the entry once it is linked', async () => {
    const { wrapper, item } = await unlinked();
    tracks.read.mockResolvedValue(ok(item));
    tracks.replace.mockResolvedValue(ok({ ...item, projectId: 'project-1' }));
    await wrapper.get(again).trigger('click');
    await flushPromises();

    expect(wrapper.get('[data-testid="track-status"]').text())
      .toBe('Entry linked to “Shop site”.');
    await vi.waitFor(() => expect(document.activeElement)
      .toBe(wrapper.get('[data-track-title]').element));
  });
});

describe('add to a project', () => {
  const first = project();
  const second = project({
    id: 'project-2', text: { en: { name: '' } }, technologies: [],
  });

  beforeEach(() => {
    setSiteLocale('en');
    clearNuxtData();
    registerSignedIn();
    tracks = fakeTracksApi();
    projects = fakeApi();
    fake.tracks = tracks;
    fake.projects = projects;
  });

  async function openAdd(item = entry({ body: 'Text' })) {
    tracks.list.mockResolvedValue(page([item]));
    const wrapper = await mountPage();
    wrapper.getComponent(TrackList).vm.$emit('add', item);
    await flushPromises();
    return wrapper;
  }

  const select = () =>
    inDocument<HTMLSelectElement>('#track-add-project');
  const submit = () =>
    inDocument<HTMLButtonElement>('[data-action="track-add-submit"]');

  async function choose(id: string) {
    select().value = id;
    select().dispatchEvent(new Event('change', { bubbles: true }));
    await flushPromises();
  }

  it('asks for a project before it offers additions', async () => {
    projects.list.mockResolvedValue(projectOk([first, second]));
    await openAdd();

    expect([...select().options].map((option) => option.textContent?.trim()))
      .toEqual(['Choose a project', 'Shop site', 'Untitled project']);
    expect(submit().disabled).toBe(true);
    expect(document.querySelector('#track-add-text')).toBeNull();

    await choose('project-2');
    expect(document.querySelector('#track-add-text')).not.toBeNull();
    expect(submit().disabled).toBe(false);
  });

  it('chooses the only project there is', async () => {
    projects.list.mockResolvedValue(projectOk([first]));
    await openAdd();

    expect(select().value).toBe(first.id);
    expect(submit().disabled).toBe(false);
  });

  it('sends nothing for a link that already exists', async () => {
    projects.list.mockResolvedValue(projectOk([first, second]));
    await openAdd(entry({ body: 'Text', projectId: first.id }));

    expect(submit().disabled).toBe(true);
    expect(dialogText())
      .toContain('This entry is already linked to this project.');

    await click('#track-add-text');
    expect(submit().disabled).toBe(false);
  });

  it('says when the projects did not load and tries again', async () => {
    projects.list.mockResolvedValue(projectFailed('unavailable'));
    await openAdd();

    expect(inDocument('[data-testid="track-add-projects-failed"]').textContent)
      .toContain('Could not load your projects.');
    expect(submit().disabled).toBe(true);

    projects.list.mockResolvedValue(projectOk([first]));
    await click('[data-action="track-add-retry"]');
    expect(select().value).toBe(first.id);
  });

  it('starts a project with the technology still in the field', async () => {
    projects.list.mockResolvedValue(projectOk([]));
    const wrapper = await openAdd();
    wrapper.getComponent(TrackAddToProjectDialog).vm.$emit('close');
    wrapper.getComponent(TrackList).vm
      .$emit('start', entry({ body: 'Text' }));
    await flushPromises();
    await typeInto('#track-project-technologies', 'x'.repeat(41));
    await submitDialog();
    expect(projects.create).not.toHaveBeenCalled();

    await typeInto('#track-project-technologies', 'Redis');
    await submitDialog();
    expect(projects.create.mock.calls[0]?.[0].technologies)
      .toEqual(['Go', 'Redis']);
  });
});
