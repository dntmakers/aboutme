import { mountSuspended } from '@nuxt/test-utils/runtime';
import { flushPromises } from '@vue/test-utils';
import { afterEach, beforeEach, describe, expect, it } from 'vitest';

import ProposalsPanel
  from '../../../app/components/editor/proposals/ProposalsPanel.vue';
import { editorProposalsCopy } from '../../../app/i18n/editor-proposals';
import { editorShellCopy } from '../../../app/i18n/editor-shell';
import { setSiteLocale } from '../../support/locale';
import {
  NOW,
  change,
  context,
  deletedEntry,
  description,
  headline,
  proposal,
} from './support';

const copy = editorProposalsCopy.en;

beforeEach(() => setSiteLocale('en'));
afterEach(() => {
  document.body.innerHTML = '';
  setSiteLocale(undefined);
});

async function mountPanel(props: Record<string, unknown> = {}) {
  const wrapper = await mountSuspended(ProposalsPanel, {
    attachTo: document.body,
    props: {
      list: { kind: 'ready', revision: '4', proposals: [proposal()] },
      context,
      now: NOW,
      ...props,
    } as never,
  });
  await flushPromises();
  return wrapper;
}

const ready = (...proposals: ReturnType<typeof proposal>[]) => ({
  list: { kind: 'ready', revision: '4', proposals },
});

describe('proposals panel states', () => {
  it('shows three skeletons and no count while loading', async () => {
    const wrapper = await mountPanel({ list: { kind: 'loading' } });
    expect(wrapper.get('h2').text()).toBe(editorShellCopy.en.proposals);
    expect(wrapper.findAll('[data-proposals-skeleton]')).toHaveLength(3);
    expect(wrapper.find('[data-proposals-count]').exists()).toBe(false);
  });

  it('shows the failure with Try again and no cards', async () => {
    const wrapper = await mountPanel({ list: { kind: 'failed' } });
    expect(wrapper.text()).toContain(copy.loadFailed);
    await wrapper.get('[data-action="proposals-retry"]').trigger('click');
    expect(wrapper.emitted('retry-load')).toHaveLength(1);
    expect(wrapper.find('article').exists()).toBe(false);
  });

  it.each([
    ['on', copy.emptyOn],
    ['unpublished', copy.emptyUnpublished],
    ['off', copy.emptyOff],
  ])('explains the empty state when review is %s', async (review, body) => {
    const wrapper = await mountPanel({ ...ready(), review });
    const heading = wrapper.get('h3');
    expect(heading.text()).toBe(copy.emptyTitle);
    expect(heading.attributes('tabindex')).toBe('-1');
    expect(wrapper.text()).toContain(body);
    expect(wrapper.find('[data-action="proposals-open-publish"]').exists())
      .toBe(review === 'off');
  });

  it('states the public or private effect of accepting', async () => {
    const open = await mountPanel();
    expect(open.get('[data-proposals-effect]').text())
      .toBe(copy.publicNote('aboutme.vn/sample'));
    open.unmount();
    const closed = await mountPanel(
      { context: { ...context, publicLink: null } });
    expect(closed.get('[data-proposals-effect]').text())
      .toBe(copy.privateNote);
  });

  it('keeps cards readable and blocks actions offline', async () => {
    const wrapper = await mountPanel(
      { offlineSince: '2026-12-20T09:00:00Z' });
    expect(wrapper.find('article').exists()).toBe(true);
    const accept = wrapper.get('[data-action="proposal-accept"]');
    expect(accept.attributes('aria-disabled')).toBe('true');
    await accept.trigger('click');
    expect(wrapper.emitted('accept')).toBeUndefined();
  });

  it('counts changes across assistants', async () => {
    const wrapper = await mountPanel(ready(
      proposal([change('a'), change('b')]),
      proposal([change('c')], { id: 'p2' }),
    ));
    const count = wrapper.get('[data-proposals-count]');
    expect(count.text()).toBe(copy.count(3));
    expect(count.attributes('aria-label')).toBe(copy.countName(3));
  });
});

describe('proposals panel accessibility', () => {
  it('names each card and describes both actions by its title', async () => {
    const wrapper = await mountPanel();
    const card = wrapper.get('article');
    const title = wrapper.get('[data-change-title]');
    expect(card.attributes('aria-labelledby')).toBe(title.attributes('id'));
    expect(title.attributes('tabindex')).toBe('-1');
    for (const action of ['proposal-accept', 'proposal-reject']) {
      expect(wrapper.get(`[data-action="${action}"]`)
        .attributes('aria-describedby')).toBe(title.attributes('id'));
    }
  });

  it('keeps Accept focusable and describes why it is blocked', async () => {
    const wrapper = await mountPanel({ acceptBlocked: true });
    const accept = wrapper.get('[data-action="proposal-accept"]');
    expect(accept.attributes('aria-disabled')).toBe('true');
    expect(accept.attributes('disabled')).toBeUndefined();
    const line = wrapper.get('[data-accept-blocked]');
    expect(accept.attributes('aria-describedby'))
      .toContain(line.attributes('id'));
    await accept.trigger('click');
    expect(wrapper.emitted('accept')).toBeUndefined();
    await wrapper.get('[data-action="proposal-reject"]').trigger('click');
    expect(wrapper.emitted('reject')).toEqual([['p1', 'c1']]);
  });

  it('orders a card as title, parts, then Accept before Reject', async () => {
    const wrapper = await mountPanel();
    const order = [...wrapper.get('article').element
      .querySelectorAll('[data-change-title], [data-part-heading], button')]
      .map((element) => element.getAttribute('data-action')
        ?? element.tagName);
    expect(order).toEqual(
      ['H4', 'H5', 'proposal-accept', 'proposal-reject']);
  });

  it('announces arrivals in a polite live region', async () => {
    const wrapper = await mountPanel();
    const status = wrapper.get('[data-proposals-status]');
    expect(status.attributes('aria-live')).toBe('polite');
    expect(status.text()).toBe('');
    await wrapper.setProps(
      { announcement: { kind: 'arrived', count: 2, name: 'Sample agent' } });
    expect(status.text()).toBe(copy.arrived(2, 'Sample agent'));
    await wrapper.setProps({ announcement: { kind: 'withdrawn' } });
    expect(status.text()).toBe(copy.withdrawn);
  });

  it('moves focus where the controller asks', async () => {
    const wrapper = await mountPanel(
      ready(proposal([change('a'), change('b')])));
    await wrapper.setProps(
      { focusRequest: { kind: 'card', changeId: 'b' } });
    await flushPromises();
    expect(document.activeElement?.getAttribute('data-change-title'))
      .toBe('b');
    await wrapper.setProps(
      { focusRequest: { kind: 'group', proposalId: 'p1' } });
    await flushPromises();
    expect(document.activeElement?.getAttribute('data-group-title'))
      .toBe('p1');
    expect(wrapper.emitted('focus-handled')).toHaveLength(2);
  });
});

describe('proposal cards', () => {
  it('shows current and proposed with word marks', async () => {
    const wrapper = await mountPanel();
    expect(wrapper.get('[data-side="current"]').text()).toContain('Engineer');
    expect(wrapper.get('[data-side="proposed"] ins').text()).toBe('Senior');
    expect(wrapper.get('[data-mark-summary]').text())
      .toBe(copy.markSummary(1, 0));
  });

  it('marks changed rich text blocks and keeps links inert', async () => {
    const wrapper = await mountPanel(ready(proposal([change('c1', [
      description(
        '<p>Old</p>',
        '<p>New <a href="https://example.com">site</a></p>',
      ),
    ])])));
    const proposed = wrapper.get('[data-side="proposed"]');
    expect(proposed.find('a').exists()).toBe(false);
    expect(proposed.get('[data-link-address]').text())
      .toBe('https://example.com');
    expect(proposed.find('[data-mark="changed"]').exists()).toBe(true);
  });

  it('shows a deleted entry with its note and no proposed side', async () => {
    const wrapper = await mountPanel(ready(proposal(
      [change('c1', [deletedEntry()])])));
    expect(wrapper.get('[data-part-kind="entryDelete"]').text())
      .toContain(copy.deleteEntryNote);
    expect(wrapper.find('[data-proposal-object]').exists()).toBe(true);
    expect(wrapper.find('[data-side="proposed"]').exists()).toBe(false);
  });

  it('offers only Dismiss on a stale card and hides marks', async () => {
    const wrapper = await mountPanel(ready(proposal(
      [change('c1', [headline()], { status: 'stale' })])));
    expect(wrapper.get('article').text()).toContain(copy.stale);
    expect(wrapper.find('[data-action="proposal-accept"]').exists())
      .toBe(false);
    expect(wrapper.find('[data-action="proposal-reject"]').exists())
      .toBe(false);
    const details = wrapper.get('[data-stale-proposed]');
    expect(details.attributes('open')).toBeUndefined();
    expect(details.find('[data-side="current"]').exists()).toBe(false);
    expect(details.find('ins').exists()).toBe(false);
    await wrapper.get('[data-action="proposal-dismiss"]').trigger('click');
    expect(wrapper.emitted('dismiss')).toEqual([['p1', 'c1']]);
  });

  it.each(['vi', 'en'] as const)(
    'offers only Dismiss in %s on a change that cannot be read',
    async (locale) => {
      setSiteLocale(locale);
      const nothing = {
        key: 'section:work',
        kind: 'section',
        status: 'stale',
        target: {
          section: { key: 'work', sectionType: 'work', displayName: 'Jobs' },
          entry: null, field: null,
        },
        current: null,
        proposed: null,
      } as const;
      const wrapper = await mountPanel(ready(
        proposal([change('a', [nothing], { status: 'stale' })])));
      const shared = editorProposalsCopy[locale];
      const card = wrapper.get('article');
      expect(card.text()).toContain(shared.staleUnreadable);
      expect(card.find('[data-stale-proposed]').exists()).toBe(false);
      expect(card.get('h4').text())
        .toBe(editorShellCopy[locale].structure);
      expect(card.findAll('button').map((button) => button.text()))
        .toEqual([shared.dismiss]);
    });

  it('labels the pressed button by its state and shows alerts', async () => {
    const wrapper = await mountPanel(
      { cards: { c1: { busy: 'accept' } } });
    expect(wrapper.get('article').attributes('aria-busy')).toBe('true');
    expect(wrapper.get('[data-action="proposal-accept"]').text())
      .toBe(copy.accepting);
    await wrapper.setProps(
      { cards: { c1: { alert: 'network', retry: 'accept' } } });
    expect(wrapper.get('[role="alert"]').text()).toContain(copy.network);
    expect(wrapper.get('[data-action="proposal-accept"]').text())
      .toBe(editorShellCopy.en.tryAgain);
  });
});

describe('proposal groups and dialogs', () => {
  const two = () => ready(proposal([
    change('a'),
    change('b', [headline()], {
      claims: [{
        field: 'headline', line: 'Senior', reasons: ['fact'], numbers: [],
        source: null,
      }],
    }),
    change('c', [headline()], { status: 'stale' }),
  ]));

  const dialog = () => document.body.querySelector('[role="alertdialog"]');

  it('offers Accept all and Reject all and asks to open them', async () => {
    const wrapper = await mountPanel(two());
    await wrapper.get('[data-action="proposal-accept-all"]').trigger('click');
    await wrapper.get('[data-action="proposal-reject-all"]').trigger('click');
    expect(wrapper.emitted('accept-all')).toEqual([['p1']]);
    expect(wrapper.emitted('reject-all')).toEqual([['p1']]);
  });

  it('confirms Accept all with counts and focus on Cancel', async () => {
    await mountPanel({
      ...two(),
      dialog: { kind: 'accept', proposalId: 'p1', phase: 'confirm' },
    });
    const text = dialog()?.textContent ?? '';
    expect(text).toContain(copy.acceptAllTitle(2, 'Sample agent'));
    expect(text).toContain(copy.acceptAllPublic('aboutme.vn/sample'));
    expect(text).toContain(copy.acceptAllStale(1));
    expect(text).toContain(copy.acceptAllUnsourced(1));
    expect(text).toContain(copy.undoNote);
    expect(document.activeElement?.getAttribute('data-action'))
      .toBe('proposal-dialog-cancel');
  });

  it('counts every change in Reject all', async () => {
    await mountPanel({
      ...two(),
      dialog: { kind: 'reject', proposalId: 'p1', phase: 'confirm' },
    });
    expect(dialog()?.textContent)
      .toContain(copy.rejectAllTitle(3, 'Sample agent'));
    expect(dialog()?.textContent).toContain(copy.rejectAllBody);
  });

  it('disables both buttons while the request runs', async () => {
    await mountPanel({
      ...two(),
      dialog: { kind: 'accept', proposalId: 'p1', phase: 'busy' },
    });
    const buttons = [...document.body.querySelectorAll<HTMLButtonElement>(
      '[data-action^="proposal-dialog"]')];
    expect(buttons.map((button) => button.disabled)).toEqual([true, true]);
  });
});
