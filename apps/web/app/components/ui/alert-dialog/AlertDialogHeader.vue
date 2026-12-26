<script setup lang="ts">
import type { HTMLAttributes } from 'vue';
import { ref } from 'vue';
import { cn } from '@/lib/utils';
import { headerClass, useScrollRegion } from '../dialog/shell';

const props = defineProps<{
  class?: HTMLAttributes['class'];
}>();
const region = ref<HTMLElement | null>(null);
const { tabStop } = useScrollRegion(region);
</script>

<template>
  <div
    ref="region"
    data-slot="alert-dialog-header"
    :class="cn(headerClass, props.class)"
    :tabindex="tabStop ? 0 : undefined"
  >
    <slot />
  </div>
</template>
