// @vitest-environment jsdom

import { HOSTILE_CORPUS } from '@aboutme/schema/sanitizer';
import { mount } from '@vue/test-utils';
import { ref } from 'vue';
import { describe, expect, it, vi } from 'vitest';

import ProposalClaims
  from '../../../app/components/editor/ProposalClaims.vue';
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

describe('claims in a proposal card', () => {
  const clipped = (text: string, limit: number) =>
    [...text].slice(0, limit - 1).join('');

  it.each(HOSTILE_CORPUS)('shows $id as text in a line and a note', (
    { payload },
  ) => {
    const wrapper = mount(ProposalClaims, {
      props: {
        headingId: 'claims',
        claims: [{
          field: 'description',
          line: payload,
          reasons: ['number'],
          numbers: [payload],
          source: null,
        }, {
          field: 'description',
          line: 'Line',
          reasons: ['fact'],
          numbers: [],
          source: { kind: 'owner_document', note: payload },
        }],
      },
    });
    const line = wrapper.get('[data-claim-line] bdi').element;
    const note = wrapper.get('[data-claim-source] bdi').element;
    expect(line.textContent).toContain(clipped(payload, 200));
    expect(note.textContent).toContain(clipped(payload, 80));
    for (const element of [
      line, note, wrapper.get('[data-claim-numbers]').element,
    ]) {
      expect(element.childElementCount).toBe(0);
    }
    expect(wrapper.element.querySelector('a, img, script, iframe'))
      .toBeNull();
  });
});
