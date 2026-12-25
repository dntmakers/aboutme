import { mountSuspended } from '@nuxt/test-utils/runtime';
import { beforeEach, describe, expect, it } from 'vitest';

import FeedbackCard
  from '../../app/components/editor/feedback/FeedbackCard.vue';
import { sharedReviewCopy } from '../../app/i18n/shared-review';
import { setSiteLocale } from '../support/locale';
import { comment, published, received } from './support';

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
