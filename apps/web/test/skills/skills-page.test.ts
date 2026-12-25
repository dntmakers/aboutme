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

async function mountPage() {
  const wrapper = await mountSuspended(SkillsPage, {
    route: '/app/skills',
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

  it('shows five skeleton rows and a disabled Reload', async () => {
    api.read.mockReturnValue(new Promise(() => {}));
    const wrapper = await mountPage();

    expect(wrapper.get('[data-testid="skills-loading"]')
      .findAll('[data-slot="skeleton"]')).toHaveLength(5);
    expect(wrapper.get('[data-action="skills-reload"]').attributes('disabled'))
      .toBeDefined();
    expect(wrapper.find('[data-testid="skills-filters"]').exists())
      .toBe(false);
  });

  it.each([
    ['skills-no-resumes', { resumes: [], skills: [] }, 'Create a resume'],
    ['skills-no-skills', { skills: [] }, 'Open your resumes'],
  ])('shows the %s panel', async (testid, overrides, action) => {
    api.read.mockResolvedValue(ok(evidence(overrides)));
    const wrapper = await mountPage();

    expect(wrapper.get(`[data-testid="${testid}"] a`).text()).toBe(action);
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
    expect(wrapper.get('[data-action="skills-retry"]').attributes('disabled'))
      .toBeDefined();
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
