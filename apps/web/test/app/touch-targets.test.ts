import { mount } from '@vue/test-utils';
import { describe, expect, it } from 'vitest';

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
        .match(/pointer-coarse:h-11/gu)).toHaveLength(2);
    });

  it('a technology is removed with a 44 px button', () => {
    expect(webSource('app/components/projects/ProjectTechnologies.vue'))
      .toContain('pointer-coarse:size-11');
  });
});
