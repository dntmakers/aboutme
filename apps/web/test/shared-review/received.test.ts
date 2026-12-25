import {
  mockNuxtImport,
  mountSuspended,
} from '@nuxt/test-utils/runtime';
import { flushPromises, type VueWrapper } from '@vue/test-utils';
import { beforeEach, describe, expect, it } from 'vitest';
import { nextTick, ref } from 'vue';

import FeedbackBlocked
  from '../../app/components/editor/feedback/FeedbackBlocked.vue';
import FeedbackCard
  from '../../app/components/editor/feedback/FeedbackCard.vue';
import FeedbackPanel
  from '../../app/components/editor/feedback/FeedbackPanel.vue';
import WrittenReviewRow
  from '../../app/components/shared-review/WrittenReviewRow.vue';
import { sharedReviewCopy } from '../../app/i18n/shared-review';
import { setSiteLocale } from '../support/locale';
import {
  comment,
  fakeApi,
  inbox,
  published,
  received,
  removedReview,
  summary,
  written,
} from './support';

mockNuxtImport('useAuth', () => () => ({
  user: ref({ id: 'user-1', name: 'Owner' }),
  csrfToken: ref('token'),
  authState: ref('authenticated'),
  refresh: async () => {},
  recheckAccount: () => null,
}));

const HOSTILE = [
  '<img src=x onerror=alert(1)>',
  'https://evil.example/a',
  'www.evil.example',
  'javascript:alert(1)',
];

function expectInert(root: Element, text: string): void {
  expect(root.textContent).toContain(text);
  expect(root.querySelector('img, script, iframe')).toBeNull();
  for (const link of root.querySelectorAll('a')) {
    expect(link.getAttribute('href')).not.toMatch(/evil|javascript/);
    expect(link.textContent).not.toContain(text);
  }
}

function element(wrapper: VueWrapper): Element {
  return wrapper.element as Element;
}

function panel(
  reviews: ReturnType<typeof received>[],
  removed: ReturnType<typeof removedReview>[] = [],
  api = fakeApi({ received: async () => inbox(reviews, removed) }),
) {
  return mountSuspended(FeedbackPanel, {
    props: {
      record: {
        accepted: {
          metadata: {
            id: 'resume-1',
            live: true,
            slug: 'sample-person',
            signInToView: false,
            feedbackEnabled: true,
          },
        },
        current: { document: published.document },
        sessionLost: false,
      } as never,
      api,
    },
  });
}

function dialog(): Element | null {
  return document.querySelector('[role="alertdialog"]')
    ?? document.querySelector('[role="dialog"]');
}

describe.each(['en', 'vi'] as const)('removed feedback (%s)', (locale) => {
  const copy = sharedReviewCopy[locale];
  beforeEach(() => setSiteLocale(locale));

  it('shows with no review left and tells who deleted it', async () => {
    const wrapper = await panel([], [
      removedReview('a', 'writer'),
      removedReview('b', 'owner'),
    ]);
    await flushPromises();
    expect(wrapper.find('[data-testid="feedback-empty"]').exists())
      .toBe(true);
    const toggle = wrapper.get('[data-action="feedback-removed"]');
    expect(toggle.text()).toBe(copy.removedTitle(2));
    expect(wrapper.find('[data-removed]').exists()).toBe(false);
    await toggle.trigger('click');
    expect(wrapper.get('[data-removed-lead]').text()).toBe(copy.removedLead);
    const [first, second] = wrapper.findAll('[data-removed]');
    expect(first!.text()).toContain('Reader a');
    expect(first!.text()).toContain(copy.removedByWriter('').trim());
    expect(second!.text()).toContain(copy.removedByOwner('').trim());
    wrapper.unmount();
  });

  it('blocks the writer of a removed row after a confirm', async () => {
    const api = fakeApi({
      received: async () => inbox([], [removedReview('a')]),
    });
    const wrapper = await panel([], [], api);
    await flushPromises();
    await wrapper.get('[data-action="feedback-removed"]').trigger('click');
    await wrapper.get('[data-action="feedback-removed-block"]')
      .trigger('click');
    await flushPromises();
    expect(api.block).not.toHaveBeenCalled();
    expect(dialog()?.textContent).toContain(copy.blockTitle('Reader a'));
    document.querySelector<HTMLElement>(
      '[data-action="feedback-remove-confirm"]',
    )!.click();
    await flushPromises();
    expect(api.block).toHaveBeenCalledWith('resume-1', 'a', 'token');
    wrapper.unmount();
  });
});

describe.each(HOSTILE)('a writer who types %s', (text) => {
  beforeEach(() => setSiteLocale('en'));

  it('stays text on the received card', async () => {
    const wrapper = await mountSuspended(FeedbackCard, {
      props: {
        review: {
          ...received('a', 'new', [comment('c1', text)]),
          reviewerName: text,
        },
        document: published.document,
        badge: 'new',
        note: undefined,
        resolving: null,
        locale: 'en',
      },
    });
    expect(wrapper.get('h3').text()).toBe(text);
    expectInert(wrapper.get('[data-review-text]').element, text);
    expectInert(element(wrapper), text);
  });

  it('stays text on the written row', async () => {
    const wrapper = await mountSuspended(WrittenReviewRow, {
      props: {
        item: summary('review-1', false),
        detail: {
          kind: 'ready',
          review: written([comment('c1', text)]),
        },
        expanded: true,
        locale: 'en',
      },
    });
    expectInert(element(wrapper), text);
  });

  it('stays text in the block list', async () => {
    const wrapper = await mountSuspended(FeedbackBlocked, {
      props: {
        blocks: [{
          id: 'block-1',
          name: text,
          createdAt: '2026-12-01T00:00:00Z',
        }],
        busy: false,
        locale: 'en',
      },
    });
    await wrapper.get('[data-action="feedback-blocked"]').trigger('click');
    expectInert(element(wrapper), text);
  });

  it('stays text in the removed list', async () => {
    const wrapper = await panel([], [
      { ...removedReview('a'), reviewerName: text },
    ]);
    await flushPromises();
    await wrapper.get('[data-action="feedback-removed"]').trigger('click');
    expectInert(wrapper.get('[data-removed]').element, text);
    wrapper.unmount();
  });

  it('stays text in the block dialog title', async () => {
    const review = { ...received('a'), reviewerName: text };
    const wrapper = await panel([review]);
    await flushPromises();
    wrapper.findComponent(FeedbackCard).vm.$emit('block');
    await nextTick();
    await flushPromises();
    expect(dialog()).not.toBeNull();
    expectInert(dialog()!, sharedReviewCopy.en.blockTitle(text));
    wrapper.unmount();
  });
});

describe.each(['en', 'vi'] as const)('a received review (%s)', (locale) => {
  const copy = sharedReviewCopy[locale];
  beforeEach(() => setSiteLocale(locale));

  async function card(comments = [comment('c1', '<b>x</b>', 'gone')]) {
    return mountSuspended(FeedbackCard, {
      props: {
        review: received('a', 'new', comments),
        document: published.document,
        badge: 'new',
        note: undefined,
        resolving: null,
        locale,
      },
    });
  }

  it('names the writer, the badge and the menu', async () => {
    const wrapper = await card();
    expect(wrapper.get('h3').text()).toBe('Reader a');
    expect(wrapper.get('[data-badge]').text()).toBe(copy.badgeNew);
    expect(wrapper.get('[data-action="feedback-menu"]')
      .attributes('aria-label')).toBe(copy.menuLabel('Reader a'));
  });

  it('keeps a removed part as plain text and markup as text', async () => {
    const wrapper = await card();
    expect(wrapper.find('[data-action="feedback-open-part"]').exists())
      .toBe(false);
    expect(wrapper.find('[data-part-gone]').exists()).toBe(true);
    expect(wrapper.find('b').exists()).toBe(false);
  });

  it('asks to resolve a comment', async () => {
    const note = comment('c1', 'Text');
    const wrapper = await card([note]);
    const button = wrapper.get('[data-action="feedback-resolve"]');
    expect(button.text()).toBe(copy.markDone);
    await button.trigger('click');
    expect(wrapper.emitted('resolve')).toEqual([[note]]);
  });
});
