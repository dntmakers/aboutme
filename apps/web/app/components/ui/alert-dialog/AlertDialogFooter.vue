<script setup lang="ts">
import type { HTMLAttributes } from 'vue';
import { cn } from '@/lib/utils';
import { footerClass } from '../dialog/shell';

const props = defineProps<{
  class?: HTMLAttributes['class'];
}>();
</script>

<template>
  <div
    data-slot="alert-dialog-footer"
    :class="cn(footerClass, props.class)"
  >
    <slot />
  </div>
</template>
