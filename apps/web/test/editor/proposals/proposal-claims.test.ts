import { mountSuspended } from '@nuxt/test-utils/runtime';
import { flushPromises } from '@vue/test-utils';
import { afterEach, beforeEach, describe, expect, it } from 'vitest';

import ProposalClaims
  from '../../../app/components/editor/ProposalClaims.vue';
import ProposalsPanel
  from '../../../app/components/editor/proposals/ProposalsPanel.vue';
import type { ProposalClaim } from '../../../app/editor/proposals/types';
import { proposalClaimsCopy } from '../../../app/i18n/proposal-claims';
import { setSiteLocale } from '../../support/locale';
import { NOW, change, context, headline, proposal } from './support';

const copy = proposalClaimsCopy.en;
const claim = (
  line: string,
  source: ProposalClaim['source'] = null,
): ProposalClaim => ({
  field: 'description', line, reasons: ['number'], numbers: ['40%'], source,
});

beforeEach(() => setSiteLocale('en'));
afterEach(() => {
  document.body.innerHTML = '';
  setSiteLocale(undefined);
});

const mount = (claims?: readonly ProposalClaim[]) =>
  mountSuspended(ProposalClaims, {
    attachTo: document.body,
    props: { claims, headingId: 'claims' },
  });

describe('new content marks', () => {
  it('renders nothing without claims', async () => {
    for (const claims of [undefined, []]) {
      const wrapper = await mount(claims);
      expect(wrapper.find('[data-proposal-claims]').exists()).toBe(false);
    }
  });

  it('lists unsourced claims first, then five, then more', async () => {
    const sourced = claim('sourced', {
      kind: 'owner_document', note: '2025 report',
    });
    const wrapper = await mount([
      sourced,
      ...['a', 'b', 'c', 'd', 'e'].map((line) => claim(line)),
    ]);
    expect(wrapper.findAll('[data-claim-line]').map((item) => item.text()))
      .toEqual(['a', 'b', 'c', 'd', 'e']);
    expect(wrapper.get('[data-claim-numbers]').text()).toBe('40%');
    const more = wrapper.get('[data-action="proposal-claims-more"]');
    expect(more.text()).toBe(copy.more(1));
    await more.trigger('click');
    await flushPromises();
    expect(document.activeElement?.textContent).toContain('sourced');
    expect(wrapper.get('[data-claim-source]').text())
      .toBe(copy.source.owner_document('2025 report'));
  });

  it('shows a note and a line as text, never as markup', async () => {
    const wrapper = await mount([
      claim('<img src=x>', { kind: 'resume', note: '<b>CV</b>' }),
    ]);
    expect(wrapper.find('img').exists()).toBe(false);
    expect(wrapper.find('b').exists()).toBe(false);
    expect(wrapper.text()).toContain('<b>CV</b>');
  });

  it('summarizes unsourced changes and describes Accept', async () => {
    const wrapper = await mountSuspended(ProposalsPanel, {
      props: {
        list: {
          kind: 'ready',
          revision: '4',
          proposals: [proposal([
            change('a', [headline()], { claims: [claim('new')] }),
          ])],
        },
        context,
        now: NOW,
      },
    });
    const summary = wrapper.get('[data-claims-summary]');
    expect(summary.text()).toBe(copy.summary(1));
    expect(summary.attributes('role')).toBe('status');
    const heading = wrapper.get('[data-proposal-claims] h4');
    expect(wrapper.get('[data-action="proposal-accept"]')
      .attributes('aria-describedby'))
      .toContain(heading.attributes('id'));
  });
});
