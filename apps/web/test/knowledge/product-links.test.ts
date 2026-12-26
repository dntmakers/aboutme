import { mockNuxtImport, mountSuspended } from '@nuxt/test-utils/runtime';
import { flushPromises } from '@vue/test-utils';
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest';

import LanguageTwinReview
  from '../../app/components/editor/LanguageTwinReview.vue';
import CreateResumeDialog
  from '../../app/components/editor/list/CreateResumeDialog.vue';
import {
  forgetLanguageTwin,
  rememberLanguageTwin,
} from '../../app/editor/languageTwin';
import { knowledgeCopy } from '../../app/i18n/knowledge';
import type { Locale } from '../../app/i18n/locale';
import { knowledgePath, publishedArticle } from '../../app/knowledge/paths';
import ProjectsPage from '../../app/pages/app/projects/index.vue';
import TracksPage from '../../app/pages/app/tracks/index.vue';
import TemplatePage from '../../app/pages/templates/[id].vue';
import { acceptedFixture } from '../editor/fixture';
import {
  fakeApi as fakeProjectsApi,
  ok as projectsOk,
  project,
} from '../projects/fixtures';
import { registerSignedIn } from '../projects/page-support';
import { setSiteLocale } from '../support/locale';
import { fakeTracksApi } from '../tracks/fixtures';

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
vi.mock('../../app/composables/agentGrants', () => ({
  useAgentGrants: () => ({ grants: { value: [] }, refresh: async () => {} }),
}));
mockNuxtImport('navigateTo', () => vi.fn());

const mounted: { unmount: () => void }[] = [];

async function open(
  page: Promise<{ unmount: () => void }>,
): Promise<void> {
  mounted.push(await page);
  await flushPromises();
}

function link(testId: string): { href: string | null; text: string } {
  const element = document.body.querySelector(`[data-testid="${testId}"]`);
  return {
    href: element?.getAttribute('href') ?? null,
    text: element?.textContent?.trim() ?? '',
  };
}

function expectGuide(slug: string, locale: Locale, testId?: string): void {
  expect(publishedArticle(slug)).toBeDefined();
  const { href, text } = link(testId ?? `knowledge-link-${slug}`);
  expect(href).toBe(knowledgePath(slug, locale));
  expect(text).not.toBe('');
}

afterEach(() => {
  for (const wrapper of mounted.splice(0)) wrapper.unmount();
  forgetLanguageTwin();
});

describe.each(['vi', 'en'] as const)('guide links in %s', (locale) => {
  beforeEach(() => {
    setSiteLocale(locale);
    clearNuxtData();
    registerSignedIn();
    fake.tracks = fakeTracksApi();
    fake.projects = fakeProjectsApi();
    (fake.projects as ReturnType<typeof fakeProjectsApi>)
      .list.mockResolvedValue(projectsOk([]));
  });

  it('names a published article in every link', () => {
    for (const slug of Object.keys(knowledgeCopy[locale].productLinks)) {
      expect(publishedArticle(slug), slug).toBeDefined();
    }
  });

  it('sits beside the language choice when creating a resume', async () => {
    await open(mountSuspended(CreateResumeDialog, {
      attachTo: document.body,
      props: { open: true, busy: false, retained: null, resumeCount: 1 },
    }));
    expectGuide('resume-language', locale);
  });

  it('sits under the ATS tab of a template', async () => {
    await open(mountSuspended(TemplatePage, {
      route: '/templates/engineer-compact',
      attachTo: document.body,
    }));
    const tab = document.body.querySelectorAll('[role="tab"]')[2];
    tab?.dispatchEvent(new MouseEvent('mousedown', { bubbles: true }));
    await flushPromises();
    expectGuide('ats-basics', locale);
  });

  it('sits in the language twin checklist', async () => {
    rememberLanguageTwin('twin', {
      title: 'Backend',
      lng: 'vi',
      document: acceptedFixture().document,
      notes: [],
    });
    await open(mountSuspended(LanguageTwinReview, {
      attachTo: document.body,
      props: { resumeId: 'twin', title: 'Backend' },
    }));
    expectGuide('english-terms', locale);
  });

  it.each([
    ['an empty', []], ['a filled', [project()]],
  ])('sits on %s project list', async (_name, items) => {
    (fake.projects as ReturnType<typeof fakeProjectsApi>)
      .list.mockResolvedValue(projectsOk(items));
    await open(mountSuspended(ProjectsPage, {
      route: '/app/projects',
      attachTo: document.body,
    }));
    expectGuide('projects-as-proof', locale);
  });

  it('sits on the empty tracks page', async () => {
    await open(mountSuspended(TracksPage, {
      route: '/app/tracks',
      attachTo: document.body,
    }));
    expectGuide('keep-a-record', locale, 'tracks-article');
  });
});
