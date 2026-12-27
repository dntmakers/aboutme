<script setup lang="ts">
import { ArrowRight } from '@lucide/vue';
import { computed } from 'vue';

import { editorProposalsCopy } from '../../../i18n/editor-proposals';
import { iconFor } from '../../resume/icons';
import type { ShortText } from './proposalFormat';

const props = defineProps<{
  readonly current: ShortText | null;
  readonly proposed: ShortText | null;
  readonly absent: string;
  readonly proposedOnly?: boolean;
}>();
const { locale } = useLocale();
const copy = computed(() => editorProposalsCopy[locale.value]);
const sides = computed(() => [
  ...(props.proposedOnly ? [] : [{ side: 'current', value: props.current }]),
  { side: 'proposed', value: props.proposed },
]);
</script>

<template>
  <p
    class="flex min-w-0 flex-wrap items-center gap-2 text-sm
      [overflow-wrap:anywhere]"
  >
    <template
      v-for="(item, index) in sides"
      :key="item.side"
    >
      <template v-if="index > 0">
        <ArrowRight
          :size="14"
          aria-hidden="true"
          class="shrink-0"
        />
        <span class="sr-only">{{ copy.becomes }}</span>
      </template>
      <span
        class="inline-flex min-w-0 items-center gap-1.5"
        :class="item.side === 'current'
          ? 'text-muted-foreground' : 'font-semibold'"
        :data-side="item.side"
      >
        <span
          v-if="item.value?.swatch"
          aria-hidden="true"
          class="size-4 shrink-0 rounded-full border border-input"
          data-swatch
          :style="{ backgroundColor: item.value.swatch }"
        />
        <component
          :is="iconFor(item.value.iconKey)"
          v-if="item.value?.iconKey && iconFor(item.value.iconKey)"
          :size="16"
          aria-hidden="true"
          class="shrink-0"
        />
        <bdi>{{ item.value?.text || absent }}</bdi>
      </span>
    </template>
  </p>
</template>
