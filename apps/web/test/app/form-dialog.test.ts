import { flushPromises, mount } from '@vue/test-utils';
import { defineComponent, h, nextTick, ref } from 'vue';
import { describe, expect, it, vi } from 'vitest';

import FormDialog from '../../app/components/app/FormDialog.vue';
import { Dialog, DialogContent } from '../../app/components/ui/dialog';
import {
  holdsUnsavedWork,
} from '../../app/composables/useUnsavedNavigationGuard';

function open(
  props: Record<string, unknown> = {},
  withHeaderActions = true,
) {
  return mount(FormDialog, {
    attachTo: document.body,
    props: {
      open: true,
      title: 'Edit resume',
      submitLabel: 'Save',
      ...props,
    },
    slots: withHeaderActions
      ? {
          'default': '<input id="title">',
          'header-actions':
            '<button type="button" data-action="locale">Language</button>',
        }
      : { default: '<input id="title">' },
  });
}
describe('FormDialog', () => {
  it('emits submit once and ignores submit while busy', async () => {
    const wrapper = open();
    await nextTick();
    const form = document.body.querySelector('[novalidate]')!;
    form.dispatchEvent(
      new Event('submit', { bubbles: true, cancelable: true }),
    );
    await nextTick();
    expect(wrapper.emitted('submit')).toHaveLength(1);
    await wrapper.setProps({ busy: true });
    form.dispatchEvent(
      new Event('submit', { bubbles: true, cancelable: true }),
    );
    await nextTick();
    expect(wrapper.emitted('submit')).toHaveLength(1);
    wrapper.unmount();
  });
  it('sets short actions side by side on a phone', async () => {
    const wrapper = open({ actionsInRow: true });
    await nextTick();
    const actions = document.body.querySelector(
      '[data-slot="dialog-footer"]')!;

    expect([...actions.classList]).toEqual(
      expect.arrayContaining(['flex-row', 'flex-wrap']));
    expect([...actions.classList]).not.toContain('flex-col-reverse');
    expect(actions.querySelectorAll('button')).toHaveLength(2);
    wrapper.unmount();
  });
  it('emits cancel from close unless busy and overlay click', async () => {
    const wrapper = open();
    await nextTick();
    const overlay = document.body.querySelector<HTMLElement>(
      '[data-slot="dialog-overlay"]',
    )!;
    await new Promise((resolve) => setTimeout(resolve, 0));
    overlay.dispatchEvent(
      new PointerEvent('pointerdown', {
        bubbles: true,
        button: 0,
        cancelable: true,
      }),
    );
    await nextTick();
    expect(wrapper.emitted('cancel')).toHaveLength(1);

    await wrapper.setProps({ open: true });
    await nextTick();
    wrapper.findComponent(Dialog).vm.$emit('update:open', false);
    await nextTick();
    expect(wrapper.emitted('cancel')).toHaveLength(2);
    await wrapper.setProps({ busy: true, open: true });
    wrapper.findComponent(Dialog).vm.$emit('update:open', false);
    await nextTick();
    expect(wrapper.emitted('cancel')).toHaveLength(2);
    wrapper.unmount();
  });
  it('renders without header actions for ordinary callers', async () => {
    const wrapper = open({}, false);
    await nextTick();
    expect(wrapper.find('[data-action="locale"]').exists()).toBe(false);
    wrapper.unmount();
  });
  it('focuses the first focusable control on open', async () => {
    const wrapper = open();
    await nextTick();
    await nextTick();
    expect(document.activeElement?.id).toBe('title');
    wrapper.unmount();
  });
  it(
    'keeps the form field focused when a header action is present',
    async () => {
      const wrapper = open();
      await wrapper.setProps({ open: true });
      await nextTick();
      expect(document.activeElement?.id).toBe('title');
      wrapper.unmount();
    },
  );
  it('opens a filled field at the start of its text', async () => {
    const focus = vi.spyOn(HTMLElement.prototype, 'focus');
    const wrapper = open();
    await nextTick();
    await nextTick();
    const field = document.getElementById('title');
    const call = focus.mock.instances.findIndex((item) => item === field);
    expect(focus.mock.calls[call]).toEqual([{ preventScroll: true }]);
    focus.mockRestore();
    wrapper.unmount();
  });
  it('skips a disabled control when it opens', async () => {
    const wrapper = mount(FormDialog, {
      attachTo: document.body,
      props: { open: true, title: 'Confirm', submitLabel: 'Save' },
      slots: { default: '<input id="locked" disabled><input id="password">' },
    });
    await nextTick();
    await nextTick();
    expect(document.activeElement?.id).toBe('password');
    wrapper.unmount();
  });
  it('keeps focus in the dialog when the focused control goes', async () => {
    const step = ref('ask');
    const Host = defineComponent({
      setup: () => () => h(FormDialog, {
        open: true, title: 'Confirm', submitLabel: 'Save',
      }, {
        default: () => h('input', {
          id: 'field', disabled: step.value === 'busy',
        }),
        footer: () => step.value === 'done'
          ? []
          : h('button', {
              id: 'send', type: 'button', disabled: step.value === 'busy',
            }),
      }),
    });
    const wrapper = mount(Host, { attachTo: document.body });
    await flushPromises();
    const dialog = document.body.querySelector('[role="dialog"]');
    document.getElementById('send')!.focus();
    step.value = 'busy';
    await flushPromises();
    expect(document.activeElement).toBe(dialog);
    step.value = 'ask';
    await flushPromises();
    expect(document.activeElement?.id).toBe('send');
    step.value = 'done';
    await flushPromises();
    expect(document.activeElement?.id).toBe('field');
    wrapper.unmount();
  });
  it('can leave focus for a caller-selected control after close', () => {
    const wrapper = open({ restoreFocus: false });
    const event = { preventDefault: vi.fn() };
    wrapper.findComponent(DialogContent).vm.$emit('closeAutoFocus', event);
    expect(event.preventDefault).toHaveBeenCalledOnce();
    wrapper.unmount();
  });

  it('asks before it drops unsaved work, whichever way it closes',
    async () => {
      const wrapper = open({ unsaved: true, cancelAction: 'cancel' }, false);
      await nextTick();
      expect(holdsUnsavedWork()).toBe(true);
      const ask = () => document.body.querySelector('[role="alertdialog"]');
      const press = async (selector: string) => {
        document.body.querySelector<HTMLElement>(selector)!.click();
        await flushPromises();
      };
      await press('[data-action="cancel"]');
      expect(ask()).not.toBeNull();
      await press('[data-action="dialog-keep-editing"]');
      expect(ask()).toBeNull();
      expect(wrapper.emitted('cancel')).toBeUndefined();

      await press('[data-slot="dialog-close"]');
      expect(ask()).not.toBeNull();
      await press('[data-action="dialog-discard"]');
      expect(wrapper.emitted('cancel')).toHaveLength(1);

      await wrapper.setProps({ open: false });
      expect(holdsUnsavedWork()).toBe(false);
      wrapper.unmount();
    });
});
