import { mountSuspended } from '@nuxt/test-utils/runtime';
import { flushPromises } from '@vue/test-utils';
import { afterEach, beforeEach, describe, expect, it } from 'vitest';

import ProjectProposals
  from '../../../app/components/projects/ProjectProposals.vue';
import { editorProposalsCopy } from '../../../app/i18n/editor-proposals';
import { projectProposalsCopy } from '../../../app/i18n/project-proposals';
import { projectsCopy } from '../../../app/i18n/projects';
import { proposalClaimsCopy } from '../../../app/i18n/proposal-claims';
import { setSiteLocale } from '../../support/locale';

const copy = projectProposalsCopy.en;
const current = {
  slug: 'shop',
  defaultLanguage: 'en',
  text: { en: { name: 'Shop' } },
};
const proposal = {
  id: 'p1',
  assistant: { name: 'Sample agent', connected: true },
  createdAt: '2026-12-19T08:00:00Z',
  updatedAt: '2026-12-19T08:00:00Z',
  expiresAt: '2027-01-02T08:00:00Z',
  sequence: 1,
  kind: 'update',
  status: 'pending',
  proposed: { ...current, slug: 'store', text: { en: { name: 'Store' } } },
  claims: [],
};

beforeEach(() => setSiteLocale('en'));
afterEach(() => {
  document.body.innerHTML = '';
  setSiteLocale(undefined);
});

async function mount(props: Record<string, unknown> = {}) {
  const wrapper = await mountSuspended(ProjectProposals, {
    attachTo: document.body,
    props: {
      list: { kind: 'ready', revision: '7', publishedResumeIds: [], current,
        proposals: [proposal] },
      ...props,
    } as never,
  });
  await flushPromises();
  return wrapper;
}

describe('project proposals', () => {
  it('is absent when nothing waits', async () => {
    const wrapper = await mount({ list: { kind: 'none' } });
    expect(wrapper.find('#project-proposals').exists()).toBe(false);
  });

  it('shows changed fields and a proposed address', async () => {
    const wrapper = await mount();
    expect(wrapper.text()).toContain(copy.changedFields(2));
    expect(wrapper.get('[data-project-changes]').classes())
      .toContain('@container');
    expect(wrapper.get('[data-row="address"]').text()).toContain('store');
    expect(wrapper.text()).toContain(copy.privateEffect);
    await wrapper.get('[data-action="project-proposal-accept"]')
      .trigger('click');
    expect(wrapper.emitted('accept')).toEqual([['p1']]);
  });

  it('says when a proposal expires and that its assistant left', async () => {
    const wrapper = await mount({
      now: new Date('2026-12-20T10:00:00Z'),
      list: {
        kind: 'ready', revision: '7', publishedResumeIds: [], current,
        proposals: [{
          ...proposal, assistant: { name: 'Sample agent', connected: false },
        }],
      },
    });
    const shared = editorProposalsCopy.en;
    expect(wrapper.get('[data-proposal-standing]').text())
      .toBe(`${shared.expires(13)} · ${shared.disconnected}`);
  });

  it('lets the owner read a language before it is deleted', async () => {
    const both = {
      ...current,
      technologies: ['Go', 'Vue'],
      text: { ...current.text, vi: { name: 'Cửa hàng', role: 'Trưởng nhóm' } },
    };
    const wrapper = await mount({
      list: {
        kind: 'ready', revision: '7', publishedResumeIds: [], current: both,
        proposals: [{
          ...proposal, proposed: { ...current, technologies: ['Go', 'Nuxt'] },
        }],
      },
    });
    const removed = wrapper.get('[data-language-fields="languageRemoved"]');
    expect(removed.element.tagName).toBe('DETAILS');
    expect(removed.attributes('open')).toBeUndefined();
    expect(removed.text()).toContain(copy.languageRemovedShow);
    expect(removed.findAll('dd').map((field) => field.text()))
      .toEqual(['Cửa hàng', 'Trưởng nhóm']);
    const technologies = wrapper.get('[data-row="technologies"]');
    expect(technologies.get('del').text()).toBe('Vue');
    expect(technologies.get('ins').text()).toBe('Nuxt');
    expect(technologies.get('ins').classes()).toContain('underline');
    expect(technologies.html()).not.toContain('border-l-[3px]');
    expect(technologies.get('[data-mark-summary]').text())
      .toBe('The proposal adds 1 item and removes 1 item.');
  });

  it('blocks Accept while the form is unsaved', async () => {
    const wrapper = await mount({ acceptBlocked: true });
    const accept = wrapper.get('[data-action="project-proposal-accept"]');
    expect(accept.attributes('aria-disabled')).toBe('true');
    expect(accept.attributes('aria-describedby')).toContain(
      wrapper.get('[data-accept-blocked]').attributes('id'));
    await accept.trigger('click');
    expect(wrapper.emitted('accept')).toBeUndefined();
    expect(wrapper.get('article [data-blocked-note]').text())
      .toBe(copy.acceptBlockedDirty);
  });

  it('names the public resumes and what a deletion removes', async () => {
    const wrapper = await mount({
      list: {
        kind: 'ready',
        revision: '4',
        publishedResumeIds: [],
        current,
        proposals: [{ ...proposal, kind: 'delete', proposed: null }],
      },
      publicTitles: ['My resume'],
      linkedCount: 1,
    });
    expect(wrapper.text()).toContain(copy.deleteEffect(1, ['My resume']));
    expect(wrapper.text()).not.toContain(copy.publicEffect(1, ['My resume']));
  });

  it('offers only Dismiss on a stale proposal', async () => {
    const wrapper = await mount({
      list: {
        kind: 'ready',
        revision: '4',
        publishedResumeIds: [],
        current,
        proposals: [{ ...proposal, status: 'stale' }],
      },
    });
    expect(wrapper.text()).toContain(copy.stale);
    expect(wrapper.text()).toContain(editorProposalsCopy.en.staleShow);
    expect(wrapper.find('[data-action="project-proposal-accept"]').exists())
      .toBe(false);
    await wrapper.get('[data-action="project-proposal-dismiss"]')
      .trigger('click');
    expect(wrapper.emitted('dismiss')).toEqual([['p1']]);
  });

  it.each(['vi', 'en'] as const)(
    'says so in %s when a stale proposal cannot be read', async (locale) => {
      setSiteLocale(locale);
      const wrapper = await mount({
        list: {
          kind: 'ready',
          revision: '4',
          publishedResumeIds: [],
          current,
          proposals: [{ ...proposal, status: 'stale', proposed: null }],
        },
      });
      const shared = editorProposalsCopy[locale];
      expect(wrapper.text()).toContain(shared.staleUnreadable);
      expect(wrapper.text()).not.toContain(shared.staleShow);
      expect(wrapper.find('[data-action="project-proposal-dismiss"]').exists())
        .toBe(true);
    });

  it('lists the new content of a project change with its source', async () => {
    const wrapper = await mount({
      list: {
        kind: 'ready',
        revision: '7',
        publishedResumeIds: [],
        current,
        proposals: [{
          ...proposal,
          claims: [
            { field: 'role', line: 'Lead', reasons: ['fact'], numbers: [],
              source: { kind: 'owner_statement' } },
            { field: 'text.en.outcome', line: 'Cut cost by 40%',
              reasons: ['number'], numbers: ['40%'], source: null },
          ],
        }],
      },
    });
    expect(wrapper.findAll('[data-claim-line]').map((line) => line.text()))
      .toEqual(['Cut cost by 40%', 'Lead']);
    expect(wrapper.find('[data-proposal-claims] h4').exists()).toBe(true);
    expect(wrapper.get('[data-action="project-proposal-accept"]')
      .attributes('aria-disabled')).toBeUndefined();
  });

  const listed = (proposals: readonly unknown[]) => ({ list: {
    kind: 'ready', revision: '4', publishedResumeIds: [], current, proposals,
  } });
  const unsourced = [{
    field: 'role', line: 'Lead', reasons: ['fact'], numbers: [], source: null,
  }];

  it.each(['update', 'delete'] as const)(
    'promises nothing about accepting on a stale %s', async (kind) => {
      const wrapper = await mount({
        ...listed([{
          ...proposal,
          kind,
          status: 'stale',
          proposed: kind === 'delete' ? null : proposal.proposed,
          claims: unsourced,
        }]),
        acceptBlocked: true,
        publicTitles: ['My resume'],
        linkedCount: 2,
      });
      const text = wrapper.text();
      expect(text).toContain(copy.stale);
      expect(text).toContain('Lead');
      for (const promise of [
        copy.publicEffect(1, ['My resume']),
        copy.deleteEffect(1, ['My resume']),
        copy.noUndo,
        copy.acceptBlockedDirty,
        projectsCopy.en.deleteLinked(2),
        proposalClaimsCopy.en.check,
        'until you accept',
      ]) expect(text).not.toContain(promise);
    });

  it('counts only pending proposals as invalidated by an accept',
    async () => {
      const stale = { ...proposal, id: 'p2', status: 'stale' };
      const one = await mount(listed([proposal, stale]));
      expect(one.text()).not.toContain(copy.several);
      one.unmount();
      const two = await mount(listed([proposal, { ...proposal, id: 'p2' }]));
      expect(two.text()).toContain(copy.several);
    });

  it('reads out an accept when focus goes to the next card', async () => {
    const banner = { kind: 'accepted', publicCount: 0, id: 1 };
    const wrapper = await mount(listed([proposal]));
    const status = wrapper.get('[data-project-proposals-status]');
    expect(status.text()).toBe('');
    await wrapper.setProps({
      banner, focusRequest: { kind: 'card', proposalId: 'p1' },
    } as never);
    await flushPromises();
    expect(status.text()).toBe(copy.accepted);
    expect(wrapper.get('[data-project-proposals-banner]').attributes('role'))
      .toBe('group');
  });

  it('leaves the accept to the banner when the banner takes focus',
    async () => {
      const wrapper = await mount(listed([proposal]));
      await wrapper.setProps({
        list: { kind: 'none' },
        banner: { kind: 'accepted', publicCount: 0, id: 1 },
        focusRequest: { kind: 'banner' },
      } as never);
      await flushPromises();
      expect(wrapper.get('[data-project-proposals-status]').text()).toBe('');
      expect(document.activeElement
        ?.hasAttribute('data-project-proposals-banner')).toBe(true);
    });
});
