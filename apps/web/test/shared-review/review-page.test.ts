import { mockNuxtImport, mountSuspended } from '@nuxt/test-utils/runtime';
import { flushPromises } from '@vue/test-utils';
import { afterEach, describe, expect, it, vi } from 'vitest';
import { ref } from 'vue';

import type {
  PublicResume,
  ReviewComment,
  SharedReviewApi,
} from '../../app/composables/sharedReviewApi';
import { editorShellCopy } from '../../app/i18n/editor-shell';
import { sharedReviewCopy } from '../../app/i18n/shared-review';
import ReviewPage from '../../app/pages/app/review/[slug].vue';
import ReviewsPage from '../../app/pages/app/reviews.vue';
import { typeLabel } from '../../app/shared-review/anchors';
import { setSiteLocale } from '../support/locale';
import * as support from './support';

const fake = vi.hoisted(() => ({ api: null as unknown }));
vi.mock('../../app/composables/sharedReviewApi', async (importOriginal) => ({
  ...await importOriginal<object>(),
  createSharedReviewApi: () => fake.api as SharedReviewApi,
}));
mockNuxtImport('useAuth', () => () => ({
  user: ref({ id: 'user-1', name: 'Reader' }),
  csrfToken: ref('token'),
  authState: ref('authenticated'),
  refresh: async () => {},
  recheckAccount: () => null,
}));

let page: { unmount: () => void } | undefined;
afterEach(() => page?.unmount());

async function open(
  component: typeof ReviewPage | typeof ReviewsPage,
  route: string,
  api: Partial<SharedReviewApi> = {},
) {
  fake.api = support.fakeApi(api);
  const wrapper = await mountSuspended(component, {
    route,
    attachTo: document.body,
  });
  page = wrapper;
  await flushPromises();
  return wrapper;
}

describe.each(['en', 'vi'] as const)('the review page (%s)', (locale) => {
  const copy = sharedReviewCopy[locale];
  const route = '/app/review/sample-person';

  it('opens the public resume beside the draft', async () => {
    setSiteLocale(locale);
    const wrapper = await open(ReviewPage, route);
    const link = wrapper.get('[data-testid="review-public-link"]');
    expect(link.attributes('target')).toBe('_blank');
    expect(link.attributes('rel')).toBe('noopener noreferrer');
  });

  it('lines up with the header and keeps room for a whole sheet', async () => {
    setSiteLocale(locale);
    const wrapper = await open(ReviewPage, route);
    const main = wrapper.get('[data-testid="review-page"]');
    for (const name of [
      'px-[max(1rem,calc((100vw-75rem)/2))]',
      'md:px-[max(1.5rem,calc((100vw-75rem)/2))]',
      'lg:px-[max(2rem,calc((100vw-75rem)/2))]',
    ]) expect(main.classes()).toContain(name);
    expect(wrapper.get('#review-region-resume').element.parentElement
      ?.className).toContain('minmax(46rem,1fr)');
  });

  it('says where to read a resume it cannot draw', async () => {
    setSiteLocale(locale);
    const wrapper = await open(ReviewPage, route);
    await vi.waitFor(() => expect(wrapper.text())
      .toContain(copy.resumeUnavailable));
    const region = wrapper.get('#review-region-resume');
    expect(region.text())
      .not.toContain(editorShellCopy[locale].previewUnavailable);
    expect(region.get('[data-testid="review-unavailable-link"]').attributes())
      .toMatchObject({
        href: '/sample-person', target: '_blank', rel: 'noopener noreferrer',
      });
  });

  it('names a written part from the resume while it is open', async () => {
    setSiteLocale(locale);
    const anchored = {
      ...support.comment('c1', 'Text', 'work'),
      anchor: { sectionKey: 'work', sectionType: 'work', entryId: 'e1' },
    } as ReviewComment;
    const publicResume = vi.fn(async () => support.ok({
      ...support.published,
      document: {
        ...support.published.document,
        content: {
          work: {
            sectionType: 'work',
            displayName: 'Work',
            entries: [{ id: 'e1', jobTitle: 'Engineer', employer: 'Example' }],
          },
        },
      },
    } as PublicResume));
    const wrapper = await open(ReviewsPage, '/app/reviews', {
      written: async () => support.ok(
        [support.summary('review-1'), support.summary('review-2', false)]),
      writtenOne: async () => support.ok(support.written([anchored])),
      publicResume,
    });
    for (const toggle of wrapper.findAll('[data-action="written-toggle"]')) {
      await toggle.trigger('click');
      await flushPromises();
    }
    expect(wrapper.findAll('[data-written-part]').map((part) => part.text()))
      .toEqual([
        'Work: Engineer · Example', typeLabel(anchored.anchor!, locale),
      ]);
    expect(publicResume).toHaveBeenCalledOnce();
    const row = wrapper.get('[data-written-review="review-1"]').element;
    expect(row.lastElementChild?.hasAttribute('data-written-actions'))
      .toBe(true);
  });

  it('names the tabs and the regions they open', async () => {
    setSiteLocale(locale);
    const wrapper = await open(ReviewPage, route);
    expect(wrapper.get('[role="tablist"]').attributes('aria-label'))
      .toBe(copy.tabsLabel);
    for (const tab of wrapper.findAll('[role="tab"]')) {
      const region = wrapper.get(`#${tab.attributes('aria-controls')}`);
      expect(region.attributes('role')).toBe('tabpanel');
      expect(region.attributes('aria-labelledby')).toBe(tab.attributes('id'));
      expect(tab.classes()).toContain('pointer-coarse:min-h-11');
    }
  });

  it('says where the owner goes from their own review page', async () => {
    setSiteLocale(locale);
    const wrapper = await open(ReviewPage, route, {
      target: async () => support.failed(403, 'review_own_resume'),
    });
    const link = wrapper.get('[data-testid="review-own"] a');
    expect(link.text()).toBe(copy.ownOpen);
    expect(link.attributes('href')).toBe('/app/resumes');
  });

  it('tells the writer that a review is gone', async () => {
    setSiteLocale(locale);
    const wrapper = await open(ReviewsPage, '/app/reviews', {
      written: async () => support.ok(
        [support.summary('review-1'), support.summary('review-2')]),
      writtenOne: async () => support.failed(404),
    });
    await wrapper.get('[data-action="written-toggle"]').trigger('click');
    await flushPromises();
    const note = wrapper.get('[data-review-gone]');
    expect(note.text()).toBe(copy.reviewGone);
    expect(document.activeElement).toBe(note.element);
    expect(note.element.nextElementSibling
      ?.getAttribute('data-written-review')).toBe('review-2');

    await wrapper.get('[data-action="written-toggle"]').trigger('click');
    await flushPromises();
    expect(wrapper.find('[data-testid="reviews-empty"]').exists()).toBe(true);
    expect(document.activeElement)
      .toBe(wrapper.get('[data-review-gone]').element);
  });
});
