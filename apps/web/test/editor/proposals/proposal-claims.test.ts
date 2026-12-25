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

const mount = (claims: readonly ProposalClaim[]) =>
  mountSuspended(ProposalClaims, {
    attachTo: document.body,
    props: { claims, headingId: 'claims' },
  });

describe('new content marks', () => {
  it('renders nothing without claims', async () => {
    const wrapper = await mount([]);
    expect(wrapper.find('[data-proposal-claims]').exists()).toBe(false);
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
      .toBe('Source named by the assistant: a document you gave, '
        + '“2025 report”');
  });

  it.each([
    ['vi', 'owner_statement', undefined,
      'Nguồn trợ lý nêu: bạn nói trong cuộc trò chuyện'],
    ['vi', 'owner_document', 'Báo cáo năm',
      'Nguồn trợ lý nêu: tài liệu bạn đưa, “Báo cáo năm”'],
    ['vi', 'resume', 'CV cũ', 'Nguồn trợ lý nêu: CV khác của bạn, “CV cũ”'],
    ['vi', 'library_project', 'Shop',
      'Nguồn trợ lý nêu: dự án “Shop” trong thư viện'],
    ['en', 'owner_statement', undefined,
      'Source named by the assistant: you said it in the chat'],
    ['en', 'owner_document', 'Year report',
      'Source named by the assistant: a document you gave, “Year report”'],
    ['en', 'resume', 'Old CV',
      'Source named by the assistant: another resume of yours, “Old CV”'],
    ['en', 'library_project', 'Shop',
      'Source named by the assistant: library project “Shop”'],
  ] as const)('names the source in %s for %s', async (
    locale, kind, note, text,
  ) => {
    setSiteLocale(locale);
    const wrapper = await mount([claim('line', { kind, note })]);
    expect(wrapper.get('[data-claim-source]').text()).toBe(text);
    expect(wrapper.find('[data-unsourced-chip]').exists()).toBe(false);
  });

  it.each(['vi', 'en'] as const)('marks a claim without a source in %s',
    async (locale) => {
      setSiteLocale(locale);
      const wrapper = await mount([claim('line')]);
      expect(wrapper.get('[data-unsourced-chip]').text())
        .toBe(locale === 'vi' ? 'Trợ lý chưa nêu nguồn' : 'No source named');
      expect(wrapper.find('[data-unsourced-chip] svg').exists()).toBe(false);
      expect(wrapper.get('[data-claims-check]').text())
        .toBe(proposalClaimsCopy[locale].check);
      expect(wrapper.find('[data-claim-source]').exists()).toBe(false);
    });

  it('bounds a line and a note past their limits', async () => {
    const wrapper = await mount([
      claim('đ'.repeat(500), { kind: 'resume', note: 'n'.repeat(500) }),
    ]);
    expect([...wrapper.get('[data-claim-line]').text()]).toHaveLength(200);
    expect([...wrapper.get('[data-claim-source] bdi').text()])
      .toHaveLength(80);
  });

  it('shows a note and a line as text, never as markup', async () => {
    const wrapper = await mount([
      claim('<img src=x>', { kind: 'resume', note: '<b>CV</b>' }),
    ]);
    expect(wrapper.find('img').exists()).toBe(false);
    expect(wrapper.find('b').exists()).toBe(false);
    expect(wrapper.text()).toContain('<b>CV</b>');
  });

  it('counts unsourced changes by assistant and describes Accept', async () => {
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
    expect(wrapper.get('[data-group-meta]').text()).toContain(copy.count(1));
    const heading = wrapper.get('[data-proposal-claims] h5');
    const accept = wrapper.get('[data-action="proposal-accept"]');
    expect(accept.attributes('aria-describedby'))
      .toContain(heading.attributes('id'));
    await accept.trigger('click');
    expect(wrapper.emitted('accept')).toEqual([['p1', 'a']]);
  });

  it('needs no source to stay quiet about a sourced change', async () => {
    const sourced = claim('new', { kind: 'owner_statement' });
    const wrapper = await mountSuspended(ProposalsPanel, {
      props: {
        list: {
          kind: 'ready',
          revision: '4',
          proposals: [proposal([
            change('a', [headline()], { claims: [sourced] }),
          ])],
        },
        context,
        now: NOW,
      },
    });
    expect(wrapper.get('[data-group-meta]').text())
      .not.toContain('source');
    expect(wrapper.find('[data-claims-check]').exists()).toBe(false);
    expect(wrapper.find('[data-proposal-claims]').exists()).toBe(true);
  });
});
