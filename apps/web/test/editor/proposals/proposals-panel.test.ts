import { mountSuspended } from '@nuxt/test-utils/runtime';
import { flushPromises } from '@vue/test-utils';
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest';

import ProposalsPanel
  from '../../../app/components/editor/proposals/ProposalsPanel.vue';
import { editorProposalsCopy } from '../../../app/i18n/editor-proposals';
import { editorShellCopy } from '../../../app/i18n/editor-shell';
import { projectsCopy } from '../../../app/i18n/projects';
import { proposalClaimsCopy } from '../../../app/i18n/proposal-claims';
import { setSiteLocale } from '../../support/locale';
import {
  NOW,
  change,
  context,
  deletedEntry,
  description,
  headline,
  projectLink,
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
    const offline = document.getElementById('proposals-offline')!;
    expect(offline.textContent).toContain('offline');
    for (const action of ['proposal-accept', 'proposal-reject']) {
      expect(wrapper.get(`[data-action="${action}"]`)
        .attributes('aria-describedby')).toContain(offline.id);
    }
    await accept.trigger('click');
    expect(wrapper.emitted('accept')).toBeUndefined();
    expect(wrapper.get('article [data-blocked-note]').text())
      .toBe(copy.offlineBlocked);
  });

  it('keeps the effect line for a list with changes', async () => {
    const wrapper = await mountPanel(ready());
    expect(wrapper.find('[data-proposals-effect]').exists()).toBe(false);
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
    const note = wrapper.get('article [data-blocked-note]');
    expect(note.text()).toBe('');
    await accept.trigger('click');
    expect(wrapper.emitted('accept')).toBeUndefined();
    expect(note.text()).toBe(copy.acceptBlocked);
    await wrapper.setProps({ acceptBlocked: false });
    expect(note.text()).toBe('');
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
    await wrapper.setProps(
      { announcement: { kind: 'arrived', count: 1, name: '' } });
    expect(status.text()).toBe(copy.arrived(1, copy.assistantUnnamed));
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
  it('names the resume title in the words of its field', async () => {
    setSiteLocale('vi');
    const wrapper = await mountPanel(ready(proposal([change('c1', [{
      key: 'metadata:title',
      kind: 'title',
      status: 'pending',
      target: { section: null, entry: null, field: null },
      current: 'CV cũ',
      proposed: 'CV mới',
    }])])));
    expect(wrapper.get('[data-change-title]').text())
      .toBe('Tên và ngôn ngữ CV');
    expect(wrapper.get('[data-part-heading]').text()).toBe('Tên CV');
  });

  const contact = (id: string, value: string) =>
    ({ id, type: 'email', value, isHidden: false }) as const;

  it('says in text which contact details change', async () => {
    const wrapper = await mountPanel(ready(proposal([change('c1', [{
      key: 'personal:details',
      kind: 'details',
      status: 'pending',
      target: { section: null, entry: null, field: null },
      current: [
        contact('a', 'a@one.example'), contact('b', 'b@one.example'),
        contact('c', 'c@one.example'),
      ],
      proposed: [
        contact('a', 'a@one.example'), contact('b', 'b@two.example'),
        contact('d', 'd@one.example'),
      ],
    }])])));
    expect(wrapper.findAll('del').map((row) => row.text()))
      .toEqual([expect.stringContaining('c@one.example')]);
    expect(wrapper.findAll('ins').map((row) => row.text())).toEqual([
      expect.stringContaining('b@two.example'),
      expect.stringContaining('d@one.example'),
    ]);
    expect(wrapper.get('[data-mark-summary]').text())
      .toBe('The proposal adds 1 item, changes 1 item and removes 1 item.');
  });

  it('opens the place of a card that still exists', async () => {
    const wrapper = await mountPanel(ready(proposal([
      change('entry', [description('<p>a</p>', '<p>b</p>')]),
      change('personal'),
    ])));
    const open = wrapper.findAll('[data-action="proposal-open-place"]');
    expect(open.map((button) => button.text())).toEqual([copy.openEntry]);
    await open[0]!.trigger('click');
    expect(wrapper.emitted('open-place')).toEqual([
      [{ sectionKey: 'work', entryId: 'one' }, 'entry'],
    ]);
    await wrapper.setProps({
      context: { ...context, places: new Map([['work', new Set()]]) },
    } as never);
    expect(wrapper.get('[data-action="proposal-open-place"]').text())
      .toBe(copy.openSection);
    await wrapper.setProps(
      { context: { ...context, places: new Map() } } as never);
    expect(wrapper.find('[data-action="proposal-open-place"]').exists())
      .toBe(false);
  });

  it('shows the result where the decided card was', async () => {
    const wrapper = await mountPanel({
      ...ready(proposal([change('a'), change('b')])),
      banner: {
        id: 1, kind: 'accepted', count: 1,
        at: { proposalId: 'p1', before: 'b' },
      },
    });
    const items = () => wrapper.findAll('section ul > li').map((row) => [
      row.find('[data-proposals-banner]').exists(),
      row.find('[data-change-title]').attributes('data-change-title'),
    ]);
    expect(wrapper.findAll('[data-proposals-banner]')).toHaveLength(1);
    expect(items()).toEqual([[false, 'a'], [true, 'b']]);
    await wrapper.get('[data-action="proposal-open-history"]')
      .trigger('click');
    expect(wrapper.emitted('open-history')).toHaveLength(1);
    await wrapper.setProps({ banner: {
      id: 2, kind: 'rejected', count: 1,
      at: { proposalId: 'p1', before: null },
    } } as never);
    expect(wrapper.findAll('[data-proposals-banner]')).toHaveLength(1);
    expect(wrapper.findAll('section ul > li').at(-1)!
      .find('[data-proposals-banner]').exists()).toBe(true);
  });

  it('keeps the rest of a long stale card inside its disclosure',
    async () => {
      const items = Array.from({ length: 8 }, (_, index) => ({
        ...headline(), key: `personal:headline-${index}`,
      }));
      const wrapper = await mountPanel(ready(proposal(
        [change('c1', items, { status: 'stale', unreadable: true })])));
      const details = wrapper.get('[data-stale-proposed]');
      const more = wrapper.findAll('[data-action="proposal-more-parts"]');
      expect(more).toHaveLength(1);
      expect(details.element.contains(more[0]!.element)).toBe(true);
      expect(details.get('[data-stale-part-unreadable]').text())
        .toBe(copy.stalePartUnreadable);
    });

  it('claims no effect of accepting on a stale photo or project card',
    async () => {
      const photo = {
        key: 'photo:crop',
        kind: 'photoCrop',
        status: 'stale',
        target: { section: null, entry: null, field: null },
        current: null,
        proposed: { x: 0, y: 0, width: 1, height: 1 },
      } as const;
      const linked = {
        ...description('<p>a</p>', '<p>b</p>'), status: 'stale' as const,
      };
      const wrapper = await mountPanel(ready(proposal([
        change('photo', [photo], { status: 'stale' }),
        change('project', [linked], { status: 'stale', projects: [{
          id: 'p', entryId: 'one', slug: 'shop', revision: '1',
          updatedAt: '2026-12-01T00:00:00Z', status: 'missing',
          defaultLanguage: 'en', text: { en: { name: 'Shop' } },
        }] as never }),
      ])));
      expect(wrapper.get('[data-photo-unavailable]').text())
        .toBe(copy.photoLoadFailed);
      expect(wrapper.find('[data-project-content]').exists()).toBe(true);
      expect(wrapper.find('[data-project-public]').exists()).toBe(false);
      expect(wrapper.text()).not.toContain(copy.projectRefreshNote);
    });

  it('says only that the photo did not load on a removal', async () => {
    const wrapper = await mountPanel(ready(proposal([change('c1', [{
      key: 'photo:object',
      kind: 'photo',
      status: 'pending',
      target: { section: null, entry: null, field: null },
      current: true,
      proposed: false,
    }])])));
    expect(wrapper.get('[data-photo-unavailable]').text())
      .toBe(copy.photoLoadFailed);
  });

  it('hides Show details while an entry is open', async () => {
    const wrapper = await mountPanel(ready(proposal(
      [change('c1', [deletedEntry()])])));
    const object = wrapper.get('[data-proposal-object]');
    expect(object.classes()).toContain('group/entry');
    expect(object.get('summary span').classes())
      .toContain('group-open/entry:hidden');
  });

  it('counts a mark that ends below the cut', async () => {
    const real = HTMLElement.prototype.getBoundingClientRect;
    vi.spyOn(HTMLElement.prototype, 'getBoundingClientRect')
      .mockImplementation(function (this: HTMLElement) {
        return this.tagName === 'INS'
          ? { top: 200, bottom: 280 } as DOMRect
          : { ...real.call(this), top: 0, bottom: 300 };
      });
    vi.spyOn(HTMLElement.prototype, 'scrollHeight', 'get')
      .mockReturnValue(300);
    const wrapper = await mountPanel();
    expect(wrapper.get('[data-action="proposal-show-more"]').text())
      .toBe(`${copy.showMore} · ${copy.marksBelow}`);
    vi.restoreAllMocks();
  });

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

  it('tells the expiry, the unsourced count and a lost connection apart',
    async () => {
      const [group] = two().list.proposals;
      const wrapper = await mountPanel(ready({
        ...group!, assistant: { name: 'Sample agent', connected: false },
      }));
      expect(wrapper.get('[data-group-meta]').text()).toBe([
        copy.expires(13),
        proposalClaimsCopy.en.count(1),
        copy.disconnected,
      ].join(' · '));
    });

  it('shows the first card before anything that acts on the group',
    async () => {
      const wrapper = await mountPanel(two());
      const order = wrapper.findAll('button, article')
        .map((element) => element.attributes('data-action')
          ?? element.element.tagName);
      expect(order[0]).toBe('ARTICLE');
      expect(order.slice(-2))
        .toEqual(['proposal-accept-all', 'proposal-reject-all']);
    });

  it('renders a card past the first page when it is asked for', async () => {
    const wrapper = await mountPanel(ready(proposal(
      Array.from({ length: 45 }, (_, index) => change(`c${index}`)))));
    expect(wrapper.findAll('article')).toHaveLength(20);
    await wrapper.setProps(
      { focusRequest: { kind: 'card', changeId: 'c30' } } as never);
    await flushPromises();
    expect(wrapper.findAll('article')).toHaveLength(40);
    expect(document.activeElement?.getAttribute('data-change-title'))
      .toBe('c30');
  });

  it('says why a blocked confirmation cannot be pressed', async () => {
    await mountPanel({
      ...two(),
      acceptBlocked: true,
      dialog: { kind: 'accept', proposalId: 'p1', phase: 'confirm' },
    });
    const confirm = document.body.querySelector(
      '[data-action="proposal-dialog-confirm"]')!;
    expect(document.getElementById(
      confirm.getAttribute('aria-describedby')!)?.textContent?.trim())
      .toBe(copy.acceptBlocked);
  });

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

describe('a project another public resume may show', () => {
  const checking = {
    ...context, checkingProjectIds: new Set(['p']),
  };
  const shared = { ...context, sharedProjectIds: new Set(['p']) };
  const confirm = () => document.body.querySelector<HTMLButtonElement>(
    '[data-action="proposal-dialog-confirm"]')!;

  it('holds Accept with the reason beside it until the check ends',
    async () => {
      const wrapper = await mountPanel({
        ...ready(proposal([projectLink('a'), change('b')])),
        context: checking,
      });
      const [link, other] = wrapper.findAll('article');
      const accept = link!.get('[data-action="proposal-accept"]');
      expect(accept.attributes('aria-disabled')).toBe('true');
      const reason = document.getElementById(
        accept.attributes('aria-describedby')!.split(' ').at(-1)!)!;
      expect(reason.textContent?.trim()).toBe(copy.projectChecking);
      expect(reason.closest('article')).toBe(link!.element);
      await accept.trigger('click');
      expect(wrapper.emitted('accept')).toBeUndefined();
      expect(link!.get('[data-action="proposal-reject"]')
        .attributes('aria-disabled')).toBeUndefined();
      expect(other!.get('[data-action="proposal-accept"]')
        .attributes('aria-disabled')).toBeUndefined();

      const all = wrapper.get('[data-action="proposal-accept-all"]');
      expect(all.attributes('aria-disabled')).toBe('true');
      await all.trigger('click');
      expect(wrapper.emitted('accept-all')).toBeUndefined();

      await wrapper.setProps({ context: shared } as never);
      expect(link!.get('[data-project-shared]').text())
        .toContain(projectsCopy.en.sharedPublic);
      await accept.trigger('click');
      expect(wrapper.emitted('accept')).toEqual([['p1', 'a']]);
    });

  it('names it in Accept all, though its card is not on the page yet',
    async () => {
      const many = Array.from(
        { length: 20 }, (_, index) => change(`c${index}`));
      const wrapper = await mountPanel({
        ...ready(proposal([...many, projectLink('late')])),
        context: shared,
        dialog: { kind: 'accept', proposalId: 'p1', phase: 'confirm' },
      });
      expect(wrapper.find('[data-project-shared]').exists()).toBe(false);
      const question = document.body.querySelector('[role="alertdialog"]')!;
      expect(question.textContent)
        .toContain(copy.acceptAllShared(['Shop']));
      expect(question.textContent).toContain(projectsCopy.en.sharedReader);
      expect(confirm().disabled).toBe(false);
    });

  it('leaves the warning out of Reject all and of a private resume',
    async () => {
      const base = ready(proposal([projectLink('a'), change('b')]));
      const reject = await mountPanel({
        ...base,
        context: shared,
        dialog: { kind: 'reject', proposalId: 'p1', phase: 'confirm' },
      });
      expect(document.body.querySelector('[role="alertdialog"]')!.textContent)
        .not.toContain(projectsCopy.en.sharedReader);
      reject.unmount();
      await mountPanel({
        ...base,
        context: { ...shared, publicLink: null },
        dialog: { kind: 'accept', proposalId: 'p1', phase: 'confirm' },
      });
      expect(document.body.querySelector('[role="alertdialog"]')!.textContent)
        .not.toContain(projectsCopy.en.sharedReader);
    });

  it('holds an open confirmation and says why', async () => {
    await mountPanel({
      ...ready(proposal([projectLink('a'), change('b')])),
      context: checking,
      dialog: { kind: 'accept', proposalId: 'p1', phase: 'confirm' },
    });
    expect(confirm().disabled).toBe(true);
    expect(document.getElementById(
      confirm().getAttribute('aria-describedby')!)?.textContent?.trim())
      .toBe(copy.projectChecking);
  });

  it('opens the parts that hold the warning', async () => {
    const fields = Array.from({ length: 7 }, (_, index) => ({
      ...headline(), key: `personal:headline:${index}`,
    }));
    const link = projectLink('a');
    const wrapper = await mountPanel({
      ...ready(proposal([
        { ...link, items: [...fields, ...link.items] },
      ])),
      context: shared,
    });
    expect(wrapper.find('[data-project-shared]').exists()).toBe(true);
  });
});

describe('a list that holds only changes that no longer apply', () => {
  it('says nothing about accepting', async () => {
    const wrapper = await mountPanel({
      ...ready(proposal([change('a', [headline()], {
        status: 'stale',
        claims: [{
          field: 'headline', line: 'Senior', reasons: ['fact'], numbers: [],
          source: null,
        }],
      })])),
      acceptBlocked: true,
    });
    expect(wrapper.find('[data-proposals-effect]').exists()).toBe(false);
    expect(wrapper.find('[data-accept-blocked]').exists()).toBe(false);
    expect(wrapper.find('[data-claim-line]').exists()).toBe(true);
    expect(wrapper.find('[data-claims-check]').exists()).toBe(false);
  });
});
