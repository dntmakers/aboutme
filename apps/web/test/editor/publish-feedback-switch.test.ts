import { mountSuspended } from '@nuxt/test-utils/runtime';
import { beforeEach, describe, expect, it } from 'vitest';

import PublishFeedbackSwitch
  from '../../app/components/editor/PublishFeedbackSwitch.vue';
import { publishCopy } from '../../app/i18n/publish';
import { setSiteLocale } from '../support/locale';

describe.each(['en', 'vi'] as const)('accept feedback (%s)', (locale) => {
  const copy = publishCopy[locale];
  beforeEach(() => setSiteLocale(locale));

  it.each([
    [null, copy.feedback.help],
    ['public', copy.feedback.needsPublic],
    ['open-view', copy.feedback.needsOpenView],
  ] as const)('explains the reason %s', async (reason, text) => {
    const wrapper = await mountSuspended(PublishFeedbackSwitch, {
      props: {
        modelValue: false,
        reason,
        stored: null,
        resumeId: 'resume-1',
        busy: false,
        copy,
      },
    });
    expect(copy.feedback.help).toContain(
      locale === 'vi' ? 'nút Góp ý' : 'a Feedback button');
    expect(wrapper.text()).toContain(copy.feedback.label);
    expect(wrapper.get('[data-testid="publish-feedback-description"]').text())
      .toBe(text);
    expect(wrapper.get('[data-action="publish-feedback"]')
      .attributes('disabled') !== undefined).toBe(reason !== null);
  });
});
