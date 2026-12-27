import { mountSuspended } from '@nuxt/test-utils/runtime';
import { beforeEach, describe, expect, it, vi } from 'vitest';
import { ref } from 'vue';

import FeedbackTool
  from '../../app/components/editor/feedback/FeedbackTool.vue';
import { setSiteLocale } from '../support/locale';

const unseen = vi.hoisted(() => ({ count: 0 }));
vi.mock('../../app/composables/useReviewCounts', () => ({
  useReviewCounts: () => ({
    state: ref({ counts: { 'resume-1': { unseen: unseen.count } } }),
    watchPage: () => {},
  }),
}));

function mountTool(pressed: boolean) {
  return mountSuspended(FeedbackTool, {
    props: { resumeId: 'resume-1', pressed },
  });
}

describe('the feedback tool', () => {
  beforeEach(() => {
    setSiteLocale('en');
    unseen.count = 2;
  });

  it('draws the dot inside the pressed disk, ringed in its own color',
    async () => {
      const dot = (await mountTool(true)).get('[data-unseen-dot]');
      expect(dot.classes()).toEqual(expect.arrayContaining([
        'top-2', 'right-2', 'bg-background', 'ring-foreground',
      ]));
      expect(dot.classes()).not.toContain('ring-background');
    });

  it('draws an ink dot on the rail while the tool is not pressed', async () => {
    const wrapper = await mountTool(false);
    expect(wrapper.get('[data-unseen-dot]').classes())
      .toEqual(expect.arrayContaining(['bg-foreground', 'ring-background']));
    expect(wrapper.get('button').attributes('aria-label'))
      .toBe('Feedback, 2 new');
  });

  it('draws no dot when nothing is new', async () => {
    unseen.count = 0;
    expect((await mountTool(true)).find('[data-unseen-dot]').exists())
      .toBe(false);
  });
});
