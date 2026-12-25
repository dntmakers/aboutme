import { mountSuspended } from '@nuxt/test-utils/runtime';
import { beforeEach, describe, expect, it } from 'vitest';

import PublishReviews
  from '../../app/components/editor/PublishReviews.vue';
import { publishCopy } from '../../app/i18n/publish';
import { setSiteLocale } from '../support/locale';

describe.each(['en', 'vi'] as const)('accept feedback (%s)', (locale) => {
  const copy = publishCopy[locale];
  beforeEach(() => setSiteLocale(locale));

  it.each([
    [null, copy.reviews.help],
    ['public', copy.reviews.needsPublic],
    ['open-view', copy.reviews.needsOpenView],
  ] as const)('explains the reason %s', async (reason, text) => {
    const wrapper = await mountSuspended(PublishReviews, {
      props: {
        modelValue: false,
        reason,
        stored: null,
        resumeId: 'resume-1',
        busy: false,
        copy,
      },
    });
    expect(wrapper.text()).toContain(copy.reviews.label);
    expect(wrapper.get('[data-testid="publish-reviews-description"]').text())
      .toBe(text);
    expect(wrapper.get('[data-action="publish-reviews"]')
      .attributes('disabled') !== undefined).toBe(reason !== null);
  });
});
