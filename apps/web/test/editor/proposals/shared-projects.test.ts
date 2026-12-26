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
  const result = scope.run(() => useSharedProjects({
    resumeId: 'r1',
    active: () => active.value,
    live: () => live.value,
    projectIds: () => ids.value,
    library: library as never,
  }))!;
  return { active, live, ids, library, scope, ...result };
}

describe('projects another public resume shows', () => {
  it('says nothing until the answers arrive', async () => {
    const t = setup(async (id) => id === 'one' ? ['r1', 'r2'] : ['r1']);
    expect(t.shared.value.size).toBe(0);
    expect([...t.checking.value]).toEqual(['one', 'two']);
    await flushPromises();
    expect([...t.shared.value]).toEqual(['one']);
    expect(t.checking.value.size).toBe(0);
    expect(t.library.linkedTo).toHaveBeenCalledTimes(2);
    t.ids.value = ['one', 'three'];
    expect([...t.checking.value]).toEqual(['three']);
    await nextTick();
    expect([...t.shared.value]).toEqual(['one']);
    expect([...t.checking.value]).toEqual(['three']);
    await flushPromises();
    expect(t.checking.value.size).toBe(0);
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

  it.each(['published', 'linkedTo'] as const)(
    'counts a %s read that throws as shown', async (read) => {
      const t = setup(async () => ['r1']);
      t.library[read].mockRejectedValue(new Error('offline'));
      t.ids.value = ['three'];
      await flushPromises();
      expect([...t.shared.value]).toEqual(['three']);
      expect(t.checking.value.size).toBe(0);
      t.scope.stop();
    });

  it('checks again, from the first moment, once the resume is public',
    async () => {
      const t = setup(async () => ['r1']);
      await flushPromises();
      t.live.value = false;
      await flushPromises();
      expect(t.checking.value.size).toBe(0);
      t.live.value = true;
      expect([...t.checking.value]).toEqual(['one', 'two']);
      t.scope.stop();
    });
});
