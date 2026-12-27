import { mountSuspended } from '@nuxt/test-utils/runtime';
import { flushPromises } from '@vue/test-utils';
import { beforeEach, describe, expect, it } from 'vitest';
import { defineComponent, h } from 'vue';

import ReviewForm from '../../app/components/shared-review/ReviewForm.vue';
import {
  useSharedReview,
  type SharedReviewController,
} from '../../app/composables/useSharedReview';
import type { Locale } from '../../app/i18n/locale';
import { sharedReviewCopy } from '../../app/i18n/shared-review';
import { setSiteLocale } from '../support/locale';
import { comment, fakeApi, fakeAuth, ok, written } from './support';

async function mountForm(locale: Locale, api = fakeApi()) {
  let controller!: SharedReviewController;
  const wrapper = await mountSuspended(defineComponent({
    async setup() {
      controller = useSharedReview({
        slug: 'sample-person',
        auth: fakeAuth(),
        api,
      });
      await controller.load();
      return () => h(ReviewForm, {
        controller,
        locale,
        options: [{ value: 'work', label: 'Work', sectionType: 'work' }],
      });
    },
  }), { attachTo: document.body });
  await flushPromises();
  return { wrapper, controller: () => controller };
}

describe.each(['en', 'vi'] as const)('the feedback form (%s)', (locale) => {
  const copy = sharedReviewCopy[locale];
  beforeEach(() => setSiteLocale(locale));

  it('labels every field and offers Send', async () => {
    const { wrapper } = await mountForm(locale);
    expect(wrapper.text()).toContain(copy.name);
    expect(wrapper.text()).toContain(copy.overall);
    expect(wrapper.text()).toContain(copy.privacyNote);
    expect(wrapper.get('[data-action="review-send"]').text()).toBe(copy.send);
    expect(wrapper.find('[data-action="review-delete"]').exists())
      .toBe(false);
    wrapper.unmount();
  });

  it('lists the errors of an empty review', async () => {
    const { wrapper } = await mountForm(locale);
    await wrapper.get('[data-action="review-send"]').trigger('click');
    await flushPromises();
    expect(wrapper.get('[data-banner="fixErrors"]').text())
      .toContain(copy.emptyReview);
    wrapper.unmount();
  });

  it('adds a comment, focuses its part and removes it', async () => {
    const { wrapper } = await mountForm(locale);
    await wrapper.get('[data-action="review-add-comment"]').trigger('click');
    await flushPromises();
    expect(document.activeElement?.hasAttribute('data-review-part'))
      .toBe(true);
    expect(wrapper.get('legend').text()).toBe(copy.commentLabel(1));
    await wrapper.get('[data-action="review-remove-comment"]')
      .trigger('click');
    await flushPromises();
    expect(wrapper.find('legend').exists()).toBe(false);
    expect(wrapper.get('[data-review-status]').text())
      .toBe(copy.commentRemoved);
    wrapper.unmount();
  });

  it('shows a stored review with Save and Delete', async () => {
    const { wrapper } = await mountForm(locale, fakeApi({
      target: async () => ok({
        review: written([comment('c1', '<b>bold</b>', 'work', true)]),
      }),
    }));
    expect(wrapper.get('[data-action="review-send"]').text()).toBe(copy.save);
    expect(wrapper.find('[data-action="review-delete"]').exists()).toBe(true);
    expect(wrapper.find('[data-resolved]').text()).toBe(copy.resolved);
    expect(wrapper.find('b').exists()).toBe(false);
    wrapper.unmount();
  });
});
