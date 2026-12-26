import { mount } from '@vue/test-utils';
import { nextTick } from 'vue';
import { describe, expect, it } from 'vitest';

import FormDialog from '../../app/components/app/FormDialog.vue';
import CheckboxField from '../../app/components/app/CheckboxField.vue';
import { declared, sfcRules, webSource } from '../support/sfcStyles';

const COARSE = ['@media (pointer: coarse)'];

describe('touch targets under a coarse pointer', () => {
  it.each([
    'dropdown-menu/DropdownMenuItem.vue',
    'dropdown-menu/DropdownMenuCheckboxItem.vue',
    'dropdown-menu/DropdownMenuRadioItem.vue',
  ])('%s is at least 44 px high', (path) => {
    expect(webSource(`app/components/ui/${path}`))
      .toContain('pointer-coarse:min-h-11');
  });

  it.each(['.showcase-chip', '.showcase-clear-all'])(
    'the filter control %s is 44 px high', (selector) => {
      const rules = sfcRules('app/components/app/ActiveFilters.vue');
      expect(declared(rules, selector).height).toBe('36px');
      expect(declared(rules, selector, COARSE).height).toBe('44px');
    });

  it('a checkbox row is one 44 px target with its label', () => {
    const wrapper = mount(CheckboxField, {
      props: { id: 'use', label: 'Use', modelValue: false, disabled: true },
    });

    expect(wrapper.get('label').classes())
      .toEqual(expect.arrayContaining([
        'pointer-coarse:min-h-11', 'opacity-50',
      ]));
    expect(wrapper.get('[role="checkbox"]').classes())
      .toContain('pointer-coarse:after:-inset-3.5');
  });

  it.each(['FormDialog.vue', 'ConfirmDialog.vue'])(
    'the actions of %s are 44 px high', (path) => {
      expect(webSource(`app/components/app/${path}`)
        .match(/pointer-coarse:min-h-11/gu)).toHaveLength(2);
    });

  it('a dialog is closed with a 44 px button its title stays clear of',
    async () => {
      const wrapper = mount(FormDialog, {
        attachTo: document.body,
        props: { open: true, title: 'New entry', submitLabel: 'Save' },
      });
      await nextTick();
      const close = document.body.querySelector(
        '[data-slot="dialog-close"]')!;
      expect([...close.classList]).toEqual(expect.arrayContaining([
        'inline-flex', 'size-8', 'top-2', 'right-2',
        'pointer-coarse:size-11', 'pointer-coarse:top-0.5',
        'pointer-coarse:right-0.5',
      ]));
      const title = document.body.querySelector(
        '[data-slot="dialog-title"]')!;
      expect([...title.classList])
        .toEqual(expect.arrayContaining(['px-6', 'sm:pl-0']));
      wrapper.unmount();
    });

  it('the built-in close of a sheet is 44 px', () => {
    expect(webSource('app/components/ui/sheet/SheetContent.vue'))
      .toContain('pointer-coarse:size-11');
  });

  it.each([
    ['projects/ProjectTracks.vue', 'pointer-coarse:min-h-11'],
    ['projects/ProjectList.vue', 'pointer-coarse:size-11'],
    ['projects/ProjectProposals.vue', 'mt-2 flex w-fit pointer-coarse:h-11'],
    ['editor/proposals/ProposalsPanel.vue',
      'mt-2 flex w-fit pointer-coarse:h-11'],
    ['editor/proposals/ProposalResult.vue',
      'mt-2 flex w-fit pointer-coarse:h-11'],
  ])('%s has a 44 px control', (path, name) => {
    expect(webSource(`app/components/${path}`)).toContain(name);
  });

  it.each([
    'editor/proposals/ProposalCard.vue',
    'editor/proposals/ProposalGroup.vue',
    'projects/ProjectProposalCard.vue',
  ])('the decisions of %s are 44 px high', (path) => {
    expect(webSource(`app/components/${path}`))
      .toMatch(/actionClass = 'h-9 [^;]*pointer-coarse:h-11/u);
  });

  it('a technology is removed with a 44 px target on a short chip', () => {
    expect(webSource('app/components/projects/ProjectTechnologies.vue'))
      .toContain('pointer-coarse:after:-inset-2.5');
  });
});
