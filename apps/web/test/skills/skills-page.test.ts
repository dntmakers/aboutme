import { mockNuxtImport, mountSuspended } from '@nuxt/test-utils/runtime';
import { flushPromises } from '@vue/test-utils';
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest';

import SkillsPage from '../../app/pages/app/skills.vue';
import { registerSignedIn } from '../projects/page-support';
import { setSiteLocale } from '../support/locale';
import {
  evidence,
  fakeApi,
  ok,
  rateLimited,
  skill,
  unavailable,
} from './fixtures';

const fake = vi.hoisted(() => ({ api: null as unknown }));
vi.mock('../../app/composables/skillEvidenceApi', () => ({
  createSkillEvidenceApi: () => fake.api,
}));
mockNuxtImport('navigateTo', () => vi.fn());

let api: ReturnType<typeof fakeApi>;
const mounted: { unmount: () => void }[] = [];

async function mountPage(route = '/app/skills') {
  const wrapper = await mountSuspended(SkillsPage, {
    route,
    attachTo: document.body,
  });
  mounted.push(wrapper);
  await flushPromises();
  return wrapper;
}

afterEach(() => {
  for (const wrapper of mounted.splice(0)) wrapper.unmount();
});

describe('skills page', () => {
  beforeEach(() => {
    setSiteLocale('en');
    clearNuxtData();
    registerSignedIn();
    api = fakeApi();
    fake.api = api;
  });

  it('shows a text label for every state and no score', async () => {
    api.read.mockResolvedValue(ok(evidence({
      skills: [
        skill(),
        skill({ key: 'go', name: 'Go', evidence: 'project' }),
        skill({ key: 'kafka', name: 'Kafka', evidence: 'none', matches: [] }),
      ],
    })));
    const wrapper = await mountPage();

    expect(wrapper.findAll('[data-skill-state]').map((item) => item.text()))
      .toEqual([
        'In a project with GitHub evidence',
        'In a project',
        'No evidence yet',
      ]);
    expect(wrapper.findAll('h1')).toHaveLength(1);
    expect(wrapper.text()).not.toContain('%');
    expect(wrapper.find('meter, progress').exists()).toBe(false);
    expect(wrapper.find('[data-skill="kafka"]').text())
      .toContain('No project in your library names this technology.');
  });

  it('shows five skeleton rows and holds Reload', async () => {
    api.read.mockReturnValue(new Promise(() => {}));
    const wrapper = await mountPage();

    expect(wrapper.get('[data-testid="skills-loading"]')
      .findAll('[data-slot="skeleton"]')).toHaveLength(5);
    expect(wrapper.get('[data-action="skills-reload"]')
      .attributes('aria-disabled')).toBe('true');
    expect(wrapper.find('[data-testid="skills-filters"]').exists())
      .toBe(false);
  });

  it.each([
    ['skills-no-resumes', { resumes: [], skills: [] }, 'Create a resume'],
    ['skills-no-skills', { skills: [] }, 'Open your resumes'],
  ])('shows the %s panel with a way to the resume list', async (
    testid, overrides, action,
  ) => {
    api.read.mockResolvedValue(ok(evidence(overrides)));
    const wrapper = await mountPage();

    const link = wrapper.get(`[data-testid="${testid}"] a`);
    expect(link.text()).toBe(action);
    expect(link.attributes('href')).toBe('/app/resumes');
    expect(wrapper.find('[data-testid="skills-list"]').exists()).toBe(false);
  });

  it('notes an empty library above the list and truncation below', async () => {
    api.read.mockResolvedValue(ok(evidence({
      projectCount: 0, truncated: true,
    })));
    const wrapper = await mountPage();

    expect(wrapper.get('[data-testid="skills-empty-library"]').text())
      .toContain('Your project library is empty');
    expect(wrapper.get('[data-testid="skills-truncated"]').text())
      .toBe('The page shows the first 100 skills only.');
    expect(wrapper.find('[data-testid="skills-list"]').exists()).toBe(true);
  });

  it('says once that there are no projects', async () => {
    api.read.mockResolvedValue(ok(evidence({
      projectCount: 0,
      projects: [],
      skills: ['go', 'kafka', 'redis'].map((key) => skill({
        key, name: key, evidence: 'none', matches: [],
      })),
    })));
    const wrapper = await mountPage();

    expect(wrapper.findAll('main a[href="/app/projects"]')).toHaveLength(1);
    const list = wrapper.get('[data-testid="skills-list"]');
    expect(list.findAll('[data-skill-state]').map((item) => item.text()))
      .toEqual(Array(3).fill('No evidence yet'));
    expect(list.find('a').exists()).toBe(false);
    expect(list.text()).not.toContain('No project in your library');
  });

  it('links a skill without evidence to its resumes and to projects',
    async () => {
      const both = skill({
        key: 'kafka', name: 'Kafka', evidence: 'none', matches: [],
        listings: [
          { resumeId: 'r1', entryId: 'e1', name: 'Kafka' },
          { resumeId: 'r2', entryId: 'e2', name: 'Kafka' },
        ],
      });
      api.read.mockResolvedValue(ok(evidence({ skills: [both] })));
      const wrapper = await mountPage();
      const links = () => wrapper.get('[data-skill="kafka"]').findAll('a')
        .map((link) => [link.attributes('href'), link.text()]);

      expect(links()).toEqual([
        ['/app/resumes/r1', 'Open resume “Backend 2026”'],
        ['/app/resumes/r2', 'Open resume “Data 2026”'],
        ['/app/projects', 'Open Projects'],
      ]);

      await wrapper.get('[data-testid="skills-resume"]').setValue('r2');
      await vi.waitFor(() => expect(links()).toHaveLength(2));
      expect(links()[0]?.[0]).toBe('/app/resumes/r2');
    });

  it('keeps the chosen resume and filter in the address', async () => {
    api.read.mockResolvedValue(ok());
    const wrapper = await mountPage();

    await wrapper.get('[data-testid="skills-resume"]').setValue('r2');
    await wrapper.get('[data-filter="none"]').trigger('click');

    await vi.waitFor(() => expect(useRouter().currentRoute.value.query)
      .toEqual({ resumeId: 'r2', evidence: 'none' }));
    expect(api.read).toHaveBeenCalledTimes(1);

    await wrapper.get('[data-filter="all"]').trigger('click');
    await vi.waitFor(() => expect(useRouter().currentRoute.value.query)
      .toEqual({ resumeId: 'r2' }));
  });

  it('keeps the latest choice when the address catches up late', async () => {
    api.read.mockResolvedValue(ok());
    const wrapper = await mountPage();
    const lost: number[] = [];

    for (let turns = 0; turns < 40; turns += 1) {
      await wrapper.get('[data-filter="none"]').trigger('keydown', {
        key: 'End',
      });
      for (let turn = 0; turn < turns; turn += 1) await Promise.resolve();
      wrapper.get('[data-filter="none"]').element.dispatchEvent(
        new KeyboardEvent('keydown', { key: 'Home', bubbles: true }));
      await flushPromises();
      await new Promise((resolve) => setTimeout(resolve, 5));
      if (wrapper.get('[aria-checked="true"]').attributes('data-filter')
        !== 'all') lost.push(turns);
      await wrapper.get('[data-filter="all"]').trigger('click');
      await flushPromises();
    }

    expect(lost).toEqual([]);
  });

  it('opens with the choice the address names', async () => {
    api.read.mockResolvedValue(ok());
    const wrapper = await mountPage(
      '/app/skills?resumeId=r2&evidence=none');

    expect(wrapper.findAll('[data-skill]').map((row) =>
      row.attributes('data-skill'))).toEqual(['kafka']);
    expect(wrapper.get('[aria-checked="true"]').attributes('data-filter'))
      .toBe('none');

    await useRouter().push('/app/skills');
    await vi.waitFor(() => expect(wrapper.findAll('[data-skill]'))
      .toHaveLength(2));
  });

  it('drops a choice the address cannot use', async () => {
    api.read.mockResolvedValue(ok());
    await mountPage('/app/skills?resumeId=gone&evidence=best&x=1');

    await vi.waitFor(() => expect(useRouter().currentRoute.value.fullPath)
      .toBe('/app/skills'));
  });

  it('keeps focus on Reload while it reads', async () => {
    api.read.mockResolvedValueOnce(ok());
    const wrapper = await mountPage();
    let finish: (result: ReturnType<typeof ok>) => void = () => {};
    api.read.mockReturnValueOnce(new Promise((resolve) => {
      finish = resolve;
    }));
    const reload = wrapper.get('[data-action="skills-reload"]');
    (reload.element as HTMLElement).focus();

    await reload.trigger('click');
    expect(reload.attributes('disabled')).toBeUndefined();
    expect(reload.attributes('aria-disabled')).toBe('true');
    expect(document.activeElement).toBe(reload.element);
    await reload.trigger('click');
    finish(ok());
    await flushPromises();

    expect(api.read).toHaveBeenCalledTimes(2);
    expect(reload.attributes('aria-disabled')).toBeUndefined();
    expect(document.activeElement).toBe(reload.element);
  });

  it('returns focus to Try again when it fails again', async () => {
    api.read.mockResolvedValue(unavailable);
    const wrapper = await mountPage();
    await wrapper.get('[data-action="skills-retry"]').trigger('click');
    await flushPromises();

    expect(document.activeElement)
      .toBe(wrapper.get('[data-action="skills-retry"]').element);
  });

  it('moves the radio group with the arrow, Home and End keys', async () => {
    api.read.mockResolvedValue(ok());
    const wrapper = await mountPage();
    const group = wrapper.get('[data-testid="skills-filters"]');
    const checked = () =>
      group.get('[aria-checked="true"]').attributes('data-filter');

    expect(group.findAll('[tabindex="0"]')).toHaveLength(1);
    await group.trigger('keydown', { key: 'ArrowRight' });
    expect(checked()).toBe('github');
    await group.trigger('keydown', { key: 'End' });
    expect(checked()).toBe('none');
    expect(document.activeElement?.getAttribute('data-filter')).toBe('none');
    await group.trigger('keydown', { key: 'ArrowRight' });
    expect(checked()).toBe('all');
    expect(group.get('[data-filter="none"]').attributes('aria-label'))
      .toBe('No evidence yet, 1 skill');
    expect(wrapper.get('[data-testid="skills-status"]').text())
      .toBe('Showing 2 skills');
  });

  it('shows one row when the filter holds nothing', async () => {
    api.read.mockResolvedValue(ok());
    const wrapper = await mountPage();

    await wrapper.get('[data-filter="project"]').trigger('click');

    expect(wrapper.get('[data-testid="skills-empty-filter"]').text())
      .toBe('No skills in this group.');
  });

  it('shows three projects, then the rest', async () => {
    const ids = ['p1', 'p2', 'p3', 'p4', 'p5'];
    api.read.mockResolvedValue(ok(evidence({
      projects: ids.map((id) => ({
        id, name: id, confirmedEvidence: 0, resumeIds: ['r1'],
      })),
      skills: [skill({
        matches: ids.map((projectId) => ({
          projectId, technology: 'PostgreSQL',
        })),
      })],
    })));
    const wrapper = await mountPage();
    const more = wrapper.get('[data-action="skills-more-projects"]');

    expect(wrapper.findAll('[data-skill-project]')).toHaveLength(3);
    expect(more.text()).toBe('Show 2 more projects');
    await more.trigger('click');
    expect(wrapper.findAll('[data-skill-project]')).toHaveLength(5);
    expect(more.attributes('aria-expanded')).toBe('true');
    expect(more.text()).toBe('Show fewer');
  });

  it('focuses the heading after Try again succeeds', async () => {
    api.read.mockResolvedValueOnce(unavailable).mockResolvedValueOnce(ok());
    const wrapper = await mountPage();

    const banner = wrapper.get('[data-testid="skills-failed"]');
    expect(banner.attributes('role')).toBe('alert');
    await banner.get('[data-action="skills-retry"]').trigger('click');
    await flushPromises();

    expect(document.activeElement).toBe(wrapper.get('h1').element);
  });

  it('disables Try again while rate limited', async () => {
    api.read.mockResolvedValue(rateLimited(60));
    const wrapper = await mountPage();

    expect(wrapper.get('[data-testid="skills-failed"]').text())
      .toContain('Too many requests. Try again in a few minutes.');
    expect(wrapper.get('[data-action="skills-retry"]')
      .attributes('aria-disabled')).toBe('true');
  });

  it('speaks Vietnamese by default', async () => {
    setSiteLocale('vi');
    api.read.mockResolvedValue(ok());
    const wrapper = await mountPage();

    expect(wrapper.get('h1').text()).toBe('Kỹ năng');
    expect(wrapper.get('[data-testid="skills-private"]').text())
      .toContain('Chỉ mình bạn thấy trang này.');
  });
});
