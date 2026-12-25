import { mountSuspended } from '@nuxt/test-utils/runtime';
import { afterEach, beforeEach, describe, expect, it } from 'vitest';

import EditorRail from '../../../app/components/editor/EditorRail.vue';
import { editorProposalsCopy } from '../../../app/i18n/editor-proposals';
import { setSiteLocale } from '../../support/locale';

beforeEach(() => setSiteLocale('en'));
afterEach(() => setSiteLocale(undefined));

const mount = (props: Record<string, unknown> = {}) =>
  mountSuspended(EditorRail, {
    props: { active: 'personal', narrowActive: true, ...props } as never,
  });

const actions = (wrapper: Awaited<ReturnType<typeof mount>>) => wrapper
  .findAll('button')
  .map((button) => button.attributes('data-action'));

describe('editor rail', () => {
  it('has six tools and no live region while review is off', async () => {
    const wrapper = await mount();
    expect(actions(wrapper)).toEqual([
      'open-document', 'open-structure', 'open-design', 'open-templates',
      'open-photo', 'open-history',
    ]);
    expect(wrapper.find('[role="status"]').exists()).toBe(false);
    expect(wrapper.classes()).toContain('max-[22.5rem]:gap-1');
  });

  it('puts Proposed changes before History while review is on', async () => {
    const wrapper = await mount({ changeReview: true });
    expect(actions(wrapper).slice(-2))
      .toEqual(['open-proposals', 'open-history']);
    expect(wrapper.classes()).toContain('max-[22.5rem]:gap-0');
    expect(wrapper.find('[data-proposals-badge]').exists()).toBe(false);
    await wrapper.get('[data-action="open-proposals"]').trigger('click');
    expect(wrapper.emitted('open-proposals')).toHaveLength(1);
  });

  it('names the count and caps the hidden badge at 9+', async () => {
    const wrapper = await mount(
      { changeReview: true, pending: 12, active: 'proposals' });
    const tool = wrapper.get('[data-action="open-proposals"]');
    expect(tool.attributes('aria-label'))
      .toBe(editorProposalsCopy.en.toolName(12));
    expect(tool.attributes('aria-pressed')).toBe('true');
    const badge = wrapper.get('[data-proposals-badge]');
    expect(badge.text()).toBe('9+');
    expect(badge.attributes('aria-hidden')).toBe('true');
  });

  it('reads an announcement in a polite status', async () => {
    const wrapper = await mount(
      { changeReview: true, announcement: 'Two new changes' });
    const status = wrapper.get('[role="status"]');
    expect(status.attributes('aria-live')).toBe('polite');
    expect(status.text()).toBe('Two new changes');
  });
});
