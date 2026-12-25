// @vitest-environment jsdom

import { HOSTILE_CORPUS } from '@aboutme/schema/sanitizer';
import { mount } from '@vue/test-utils';
import { ref } from 'vue';
import { describe, expect, it, vi } from 'vitest';

import ProposalRichPair
  from '../../../app/components/editor/proposals/ProposalRichPair.vue';
import { expectNeutralized } from '../../sanitizer/neutralization';

vi.mock('../../../app/composables/useLocale', () => ({
  useLocale: () => ({ locale: ref('en') }),
}));

const sides = (props: Record<string, unknown>) => {
  const wrapper = mount(ProposalRichPair, {
    props: { lang: 'en', ...props } as never,
  });
  return wrapper.findAll('.proposal-rich-text').map((side) => side.element);
};

function withoutMarks(side: Element): string {
  const copy = side.cloneNode(true) as Element;
  const links = copy.querySelectorAll('[data-link], [data-link-address]');
  for (const link of links) {
    link.replaceWith(...link.childNodes);
  }
  for (const block of copy.querySelectorAll('[data-mark]')) {
    block.removeAttribute('data-mark');
  }
  return copy.innerHTML;
}

describe('rich text in a proposal card', () => {
  it.each(HOSTILE_CORPUS)('neutralizes $id on both sides', ({ payload }) => {
    const html = `<p>Text</p>${payload}`;
    for (const side of [
      ...sides({ current: html, proposed: '<p>Text</p>' }),
      ...sides({ current: '<p>Text</p>', proposed: html }),
      ...sides({ current: null, proposed: html, proposedOnly: true }),
    ]) {
      expectNeutralized(withoutMarks(side));
      expect(side.querySelector('a, img, script')).toBeNull();
    }
  });
});
