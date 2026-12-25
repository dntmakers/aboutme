import { flushPromises } from '@vue/test-utils';
import { describe, expect, it, vi } from 'vitest';
import { effectScope, nextTick, ref } from 'vue';

import { useSharedProjects } from '../../../app/composables/useSharedProjects';

function setup(linkedTo: (id: string) => Promise<readonly string[] | null>) {
  const active = ref(true);
  const live = ref(true);
  const ids = ref<string[]>(['one', 'two', 'one']);
  const library = {
    published: vi.fn(async () => [
      { id: 'r1', live: true }, { id: 'r2', live: true },
    ] as never),
    linkedTo: vi.fn(linkedTo as never),
  };
  const scope = effectScope();
  const shared = scope.run(() => useSharedProjects({
    resumeId: 'r1',
    active: () => active.value,
    live: () => live.value,
    projectIds: () => ids.value,
    library: library as never,
  }))!;
  return { active, live, ids, library, scope, shared };
}

describe('projects another public resume shows', () => {
  it('says nothing until the answers arrive', async () => {
    const t = setup(async (id) => id === 'one' ? ['r1', 'r2'] : ['r1']);
    expect(t.shared.value.size).toBe(0);
    await flushPromises();
    expect([...t.shared.value]).toEqual(['one']);
    expect(t.library.linkedTo).toHaveBeenCalledTimes(2);
    t.ids.value = ['one', 'three'];
    await nextTick();
    expect([...t.shared.value]).toEqual(['one']);
    t.scope.stop();
  });

  it('keeps a project whose links are unknown as shared', async () => {
    const t = setup(async () => null);
    await flushPromises();
    expect([...t.shared.value]).toEqual(['one', 'two']);
    t.scope.stop();
  });

  it('is empty while the panel is closed or the resume is private',
    async () => {
      const t = setup(async () => ['r1', 'r2']);
      await flushPromises();
      t.live.value = false;
      await flushPromises();
      expect(t.shared.value.size).toBe(0);
      t.live.value = true;
      t.active.value = false;
      await flushPromises();
      expect(t.shared.value.size).toBe(0);
      t.scope.stop();
    });
});
