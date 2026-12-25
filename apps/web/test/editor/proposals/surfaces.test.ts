import { mountSuspended } from '@nuxt/test-utils/runtime';
import { afterEach, beforeEach, describe, expect, it } from 'vitest';

import ResumePendingMark
  from '../../../app/components/editor/list/ResumePendingMark.vue';
import PublishReview
  from '../../../app/components/editor/PublishReview.vue';
import { publishCopy } from '../../../app/i18n/publish';
import { resumeListCopy } from '../../../app/i18n/resume-list';
import { setSiteLocale } from '../../support/locale';

beforeEach(() => setSiteLocale('en'));
afterEach(() => setSiteLocale(undefined));

const copy = publishCopy.en;
const review = (props: Record<string, unknown> = {}) =>
  mountSuspended(PublishReview, {
    props: {
      modelValue: true,
      stored: true,
      waiting: 0,
      live: true,
      busy: false,
      copy,
      ...props,
    } as never,
  });

describe('resume list count', () => {
  it('links to the panel with a name that says which resume', async () => {
    const wrapper = await mountSuspended(ResumePendingMark, {
      props: { id: 'r1', title: 'My resume', count: 120 },
    });
    const link = wrapper.get('a');
    expect(link.attributes('href'))
      .toBe('/app/resumes/r1?panel=proposals');
    expect(link.attributes('aria-label'))
      .toBe(resumeListCopy.en.pendingName(120, 'My resume'));
    expect(link.text()).toContain('99+');
  });
});

describe('publish review switch', () => {
  it('is disabled until the resume is public and says why', async () => {
    const wrapper = await review({ live: false });
    expect(wrapper.get('[role="switch"]').attributes('disabled'))
      .toBeDefined();
    expect(wrapper.text()).toContain(copy.review.needsPublic);
  });

  it('warns only when the stored setting moves to off', async () => {
    const wrapper = await review({ waiting: 2 });
    expect(wrapper.find('[data-testid="publish-review-off"]').exists())
      .toBe(false);
    await wrapper.setProps({ modelValue: false });
    const note = wrapper.get('[data-testid="publish-review-off"]');
    expect(note.text()).toContain(copy.review.offWarning);
    expect(note.text()).toContain(copy.review.offWaiting(2));
    await wrapper.setProps({ stored: false });
    expect(wrapper.find('[data-testid="publish-review-off"]').exists())
      .toBe(false);
  });
});
