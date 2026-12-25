import {
  mockNuxtImport,
  mountSuspended,
} from '@nuxt/test-utils/runtime';
import { flushPromises, type VueWrapper } from '@vue/test-utils';
import { beforeEach, describe, expect, it, vi } from 'vitest';
import { defineComponent, h, nextTick, ref } from 'vue';

import FeedbackBlocked
  from '../../app/components/editor/feedback/FeedbackBlocked.vue';
import FeedbackCard
  from '../../app/components/editor/feedback/FeedbackCard.vue';
import FeedbackPanel
  from '../../app/components/editor/feedback/FeedbackPanel.vue';
import FeedbackReportDialog
  from '../../app/components/editor/feedback/FeedbackReportDialog.vue';
import WrittenReviewRow
  from '../../app/components/shared-review/WrittenReviewRow.vue';
import { useFeedbackSession } from '../../app/composables/useFeedbackSession';
import { sharedReviewCopy } from '../../app/i18n/shared-review';
import { setSiteLocale } from '../support/locale';
import {
  comment,
  failed,
  fakeApi,
  inbox,
  ok,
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

const record = {
  accepted: {
    metadata: {
      id: 'resume-1',
      live: true,
      slug: 'sample-person',
      signInToView: false,
      feedbackEnabled: true,
    },
  },
  current: {
    document: {
      ...published.document,
      content: {
        work: { sectionType: 'work', displayName: 'Work', entries: [] },
      },
    },
  },
  sessionLost: false,
} as never;

const shown = ref(true);

function panel(
  reviews: ReturnType<typeof received>[],
  removed: ReturnType<typeof removedReview>[] = [],
  api = fakeApi({ received: async () => inbox(reviews, removed) }),
) {
  shown.value = true;
  return mountSuspended(defineComponent({
    setup() {
      const session = useFeedbackSession('resume-1', api);
      return () => h('aside', { 'data-region': 'inspector' }, [
        shown.value ? h(FeedbackPanel, { record, session }) : null,
      ]);
    },
  }), { attachTo: document.body });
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
        failed: null,
        unblocked: null,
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

describe.each(['en', 'vi'] as const)('the feedback panel (%s)', (locale) => {
  const copy = sharedReviewCopy[locale];
  const work = (id: string) => received(id, 'new', [
    comment(`${id}-1`, 'Text', 'work'),
    comment(`${id}-2`, 'More', 'work'),
  ]);
  beforeEach(() => setSiteLocale(locale));

  it('keeps badges, place and the card while a part is open', async () => {
    const received = vi.fn()
      .mockResolvedValueOnce(inbox([work('a'), work('b')]))
      .mockResolvedValue(inbox([work('a'), work('b')].map(
        (item) => ({ ...item, state: 'seen' as const }))));
    const wrapper = await panel([], [], fakeApi({ received }));
    await flushPromises();
    const inspector = wrapper.get('[data-region="inspector"]').element;
    inspector.scrollTop = 120;
    const part = '[data-feedback-comment="b-2"] '
      + '[data-action="feedback-open-part"]';
    await wrapper.get(part).trigger('click');
    expect(wrapper.findComponent(FeedbackPanel).emitted('openPart'))
      .toEqual([['work', null]]);
    shown.value = false;
    await flushPromises();
    inspector.scrollTop = 0;

    shown.value = true;
    await nextTick();

    expect(wrapper.findAll('[data-feedback-card]')).toHaveLength(2);
    expect(wrapper.find('[data-feedback-skeleton]').exists()).toBe(false);
    expect(inspector.scrollTop).toBe(120);
    expect(document.activeElement).toBe(wrapper.get(part).element);
    await flushPromises();
    expect(received).toHaveBeenCalledTimes(2);
    expect(wrapper.findAll('[data-badge]').map((badge) => badge.text()))
      .toEqual([copy.badgeNew, copy.badgeNew]);
    wrapper.unmount();
  });

  it('says in view that a review is gone, where its card was', async () => {
    const list = [work('a'), work('b')];
    const wrapper = await panel([], [], fakeApi({
      received: vi.fn()
        .mockResolvedValueOnce(inbox(list))
        .mockResolvedValue(inbox([list[1]!])),
      resolve: async () => failed(404),
    }));
    await flushPromises();
    await wrapper.get('[data-action="feedback-resolve"]').trigger('click');
    await flushPromises();
    const note = wrapper.get('[data-review-gone]');
    expect(note.text()).toBe(copy.reviewGone);
    expect(note.classes()).not.toContain('sr-only');
    expect(note.element.nextElementSibling?.getAttribute('data-feedback-card'))
      .toBe('b');
    expect(document.activeElement).toBe(note.element);
    wrapper.unmount();
  });

  it('shows a failed and a finished unblock', async () => {
    const block = (id: string) => (
      { id, name: `Reader ${id}`, createdAt: '2026-12-01T00:00:00Z' });
    const unblock = vi.fn()
      .mockResolvedValueOnce(failed(500))
      .mockResolvedValue(ok(undefined));
    const wrapper = await panel([], [], fakeApi({
      received: async () => inbox(),
      blocks: vi.fn()
        .mockResolvedValueOnce(ok([block('x'), block('y')]))
        .mockResolvedValueOnce(ok([block('y')]))
        .mockResolvedValue(ok([])),
      unblock,
    }));
    await flushPromises();
    await wrapper.get('[data-action="feedback-blocked"]').trigger('click');
    const row = wrapper.get('[data-block="x"]');
    const button = row.get('[data-action="feedback-unblock"]');
    expect(button.attributes('aria-label')).toContain('Reader x');
    await button.trigger('click');
    await flushPromises();
    expect(row.get('[data-unblock-failed]').text()).toBe(copy.actionFailed);

    await button.trigger('click');
    await flushPromises();
    expect(wrapper.find('[data-unblock-failed]').exists()).toBe(false);
    expect(wrapper.get('[data-unblocked]').text())
      .toBe(copy.unblocked('Reader x'));
    expect(document.activeElement)
      .toBe(wrapper.get('[data-action="feedback-blocked"]').element);

    await wrapper.get('[data-action="feedback-unblock"]').trigger('click');
    await flushPromises();
    expect(wrapper.find('[data-action="feedback-blocked"]').exists())
      .toBe(false);
    expect(document.activeElement)
      .toBe(wrapper.get('[data-unblocked]').element);
    wrapper.unmount();
  });

  it('disables every resolve button while one is in flight', async () => {
    let finish = (_value: ReturnType<typeof ok>): void => {};
    const wrapper = await panel([], [], fakeApi({
      received: async () => inbox([work('a')]),
      resolve: vi.fn(() => new Promise((done) => {
        finish = done as typeof finish;
      })),
    } as never));
    await flushPromises();
    const buttons = () =>
      wrapper.findAll<HTMLElement>('[data-action="feedback-resolve"]');
    const blocked = () =>
      buttons().map((button) => button.attributes('aria-disabled'));
    buttons()[0]!.element.focus();
    await buttons()[0]!.trigger('click');
    expect(blocked()).toEqual(['true', 'true']);
    expect(document.activeElement).toBe(buttons()[0]!.element);
    finish(ok(work('a')));
    await flushPromises();
    expect(blocked()).toEqual([undefined, undefined]);
    wrapper.unmount();
  });

  it('names the part in every resolve button', async () => {
    const wrapper = await panel([received('a', 'new', [
      comment('o', 'Fine'), comment('c', 'Text', 'work'),
    ])]);
    await flushPromises();
    expect(wrapper.findAll('[data-action="feedback-resolve"]')
      .map((button) => button.attributes('aria-label'))).toEqual([
      `${copy.markDone}: ${copy.overallLabel}`,
      `${copy.markDone}: Work`,
    ]);
    wrapper.unmount();
  });
});

describe('the report dialog', () => {
  it('shows the address and copies it', async () => {
    setSiteLocale('vi');
    const copy = sharedReviewCopy.vi;
    const writeText = vi.fn(async () => {});
    vi.stubGlobal('navigator', { ...navigator, clipboard: { writeText } });
    const wrapper = await mountSuspended(FeedbackReportDialog, {
      props: { reviewId: 'review-1', locale: 'vi' },
      attachTo: document.body,
    });
    await flushPromises();
    const text = dialog()?.textContent;
    expect(text).toContain(copy.reportTitle);
    expect(copy.reportTitle).not.toContain('?');
    expect(text).toContain(copy.reportTo);
    expect(dialog()?.querySelector('[data-report-address]')?.textContent)
      .toBe('danny@aboutme.vn');
    document.querySelector<HTMLElement>(
      '[data-action="feedback-copy-address"]')!.click();
    await flushPromises();
    expect(writeText).toHaveBeenCalledWith('danny@aboutme.vn');
    vi.unstubAllGlobals();
    wrapper.unmount();
  });
});
