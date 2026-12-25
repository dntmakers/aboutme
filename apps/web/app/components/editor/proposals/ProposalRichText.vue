<script setup lang="ts">
import { computed } from 'vue';

import { inertRichText } from '../../../editor/proposalMarks';
import { sanitizeRichText } from '../../../utils/sanitizeRichText';

const props = defineProps<{
  readonly html?: string;
  readonly marked?: string;
}>();
const content = computed(() => {
  if (props.marked !== undefined) return props.marked;
  if (!import.meta.client) return '';
  return inertRichText(sanitizeRichText(props.html ?? ''));
});
</script>

<template>
  <!-- eslint-disable vue/no-v-html -->
  <div
    class="proposal-rich-text [overflow-wrap:anywhere]"
    v-html="content"
  />
  <!-- eslint-enable vue/no-v-html -->
</template>

<style scoped>
.proposal-rich-text :deep(p + p) {
  margin-top: 0.5em;
}

.proposal-rich-text :deep(ul),
.proposal-rich-text :deep(ol) {
  padding-inline-start: 1.25rem;
}

.proposal-rich-text :deep(ul) {
  list-style: disc;
}

.proposal-rich-text :deep(ol) {
  list-style: decimal;
}

.proposal-rich-text :deep([data-link]) {
  text-decoration: underline;
}

.proposal-rich-text :deep([data-link-address]) {
  color: var(--muted-foreground);
}

.proposal-rich-text:has([data-mark]) {
  padding-inline-start: 12px;
}

.proposal-rich-text :deep([data-mark]) {
  margin-inline-start: -12px;
  padding-inline-start: 9px;
  border-inline-start: 3px solid var(--foreground);
}

.proposal-rich-text :deep([data-mark='removed']) {
  border-inline-start-color: var(--control);
}

.proposal-rich-text :deep(li[data-mark]) {
  margin-inline-start: 0;
}
</style>
