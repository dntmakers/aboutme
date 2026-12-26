import { flushPromises, mount } from '@vue/test-utils';
import { readdirSync, readFileSync } from 'node:fs';
import { join } from 'node:path';
import { defineComponent, h, nextTick, ref } from 'vue';
import { afterEach, describe, expect, it, vi } from 'vitest';

import ConfirmDialog from '../../app/components/app/ConfirmDialog.vue';
import FormDialog from '../../app/components/app/FormDialog.vue';
import StatusBanner from '../../app/components/app/StatusBanner.vue';
import { DialogBody } from '../../app/components/ui/dialog';

function vueFiles(dir: string): string[] {
  return readdirSync(dir, { withFileTypes: true }).flatMap((entry) =>
    entry.isDirectory()
      ? vueFiles(join(dir, entry.name))
      : entry.name.endsWith('.vue')
        ? [join(dir, entry.name)]
        : []);
}

const DIALOGS = vueFiles('app')
  .filter((file) => !file.startsWith(join('app', 'components', 'ui')))
  .flatMap((file) => {
    const source = readFileSync(file, 'utf8');
    return [...source.matchAll(
      /<((?:Alert)?Dialog)Content\b[\s\S]*?<\/\1Content>/gu)]
      .map(([block, kind]) => ({ file, block, kind: kind! }));
  });

afterEach(() => {
  document.body.innerHTML = '';
  vi.restoreAllMocks();
});

describe('dialog shell', () => {
  it('finds the dialogs it checks', () => {
    expect(DIALOGS.length).toBeGreaterThan(9);
  });

  it.each(DIALOGS)('$file scrolls between its title and its actions', ({
    block, kind,
  }) => {
    const header = new RegExp(
      `<${kind}Header>\\s*<${kind}Title>[^<]*</${kind}Title>`
      + `\\s*</${kind}Header>`, 'u').exec(block);
    const body = block.indexOf(`<${kind}Body>`);
    const footer = block.indexOf(`<${kind}Footer`);
    expect(header).not.toBeNull();
    expect(body).toBeGreaterThan(header!.index);
    expect(footer).toBeGreaterThan(block.indexOf(`</${kind}Body>`));
  });

  it.each([
    ['FormDialog', FormDialog, { submitLabel: 'Save' }],
    ['ConfirmDialog', ConfirmDialog, { confirmLabel: 'Delete' }],
  ] as const)('%s keeps only its body in the scroll region', async (
    _name, component, props,
  ) => {
    const wrapper = mount(component as typeof ConfirmDialog, {
      attachTo: document.body,
      props: {
        open: true, title: 'Long title', description: 'Text',
        confirmLabel: 'Delete', ...props,
      },
    });
    await nextTick();
    const body = document.body.querySelector('[data-slot="dialog-body"]')!;
    expect([...body.classList])
      .toEqual(expect.arrayContaining(['min-h-0', 'overflow-y-auto']));
    expect(body.textContent).toContain('Text');
    expect(body.textContent).not.toContain('Long title');
    expect(body.querySelector('[data-slot$="dialog-footer"]')).toBeNull();
    for (const part of ['header', 'footer']) {
      expect([...document.body.querySelector(
        `[data-slot$="dialog-${part}"]`)!.classList]).toContain('shrink-0');
    }
    wrapper.unmount();
  });

  it('marks the hidden side and takes focus only when it has no control',
    async () => {
      const sized = async (slot: () => unknown) => {
        const wrapper = mount(DialogBody, { slots: { default: slot } });
        Object.defineProperties(wrapper.element, {
          scrollHeight: { value: 300 }, clientHeight: { value: 100 },
        });
        await wrapper.trigger('scroll');
        return wrapper;
      };
      const wrapper = await sized(() => 'Text');
      expect(wrapper.attributes('tabindex')).toBe('0');
      expect(wrapper.attributes('data-above')).toBeUndefined();
      expect(wrapper.attributes('data-below')).toBe('');

      wrapper.element.scrollTop = 200;
      await wrapper.trigger('scroll');
      expect(wrapper.attributes('data-above')).toBe('');
      expect(wrapper.attributes('data-below')).toBeUndefined();

      const form = await sized(() => h('input'));
      expect(form.attributes('tabindex')).toBeUndefined();
    });

  it('brings a new error banner into view', async () => {
    const seen = vi.spyOn(Element.prototype, 'scrollIntoView')
      .mockImplementation(() => {});
    const failed = ref(false);
    const Host = defineComponent({
      setup: () => () => h(DialogBody, null, {
        default: () => failed.value
          ? h(StatusBanner, { kind: 'error' }, () => 'Failed')
          : h('p', 'Text'),
      }),
    });
    const wrapper = mount(Host, { attachTo: document.body });
    await flushPromises();
    expect(seen).not.toHaveBeenCalled();
    failed.value = true;
    await flushPromises();
    expect(seen).toHaveBeenCalledExactlyOnceWith({ block: 'nearest' });
    wrapper.unmount();
  });
});
