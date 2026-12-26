<script setup lang="ts">
import type { HTMLAttributes } from 'vue';
import { useMutationObserver } from '@vueuse/core';
import { ref } from 'vue';
import { cn } from '@/lib/utils';
import { useScrollRegion } from './shell';

const props = defineProps<{
  class?: HTMLAttributes['class'];
}>();
const region = ref<HTMLElement | null>(null);
const { above, below, measure, tabStop } = useScrollRegion(region);
const ALERT = '[data-slot="alert"][role="alert"]';

useMutationObserver(region, (records) => {
  const alert = records.flatMap(({ addedNodes }) => [...addedNodes])
    .filter((node) => node instanceof Element)
    .map((node) => node.matches(ALERT) ? node : node.querySelector(ALERT))
    .find((node) => node !== null);
  alert?.scrollIntoView({ block: 'nearest' });
}, { childList: true, subtree: true });
</script>

<template>
  <div
    ref="region"
    class="min-h-0 flex-auto scroll-py-2 overflow-y-auto border-y
      border-transparent not-has-[>div>:not(:empty)]:hidden
      data-[above]:border-t-hairline data-[below]:border-b-hairline
      [@media(height<26rem)]:shrink-0 [@media(height<26rem)]:overflow-visible"
    :data-above="above ? '' : undefined"
    :data-below="below ? '' : undefined"
    data-slot="dialog-body"
    :tabindex="tabStop ? 0 : undefined"
    @scroll.passive="measure"
  >
    <div
      :class="cn(
        `grid grid-cols-1 gap-6 px-6 pt-4.5 pb-1.5
          has-[>[data-slot=dialog-intro]>[data-slot$=dialog-description]]:pt-0`,
        props.class,
      )"
    >
      <slot />
    </div>
  </div>
</template>
