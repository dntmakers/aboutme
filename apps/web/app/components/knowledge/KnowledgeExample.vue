<script setup lang="ts">
import { Check, X } from '@lucide/vue';

import GuideRichText from '@/components/guide/GuideRichText.vue';
import type { KnowledgeRuns } from '../../knowledge/types';

defineProps<{
  readonly verdict: 'good' | 'avoid';
  readonly label: string;
  readonly text: string;
  readonly note?: KnowledgeRuns;
}>();
</script>

<template>
  <figure
    class="rounded-[10px] border px-4 py-3"
    :data-verdict="verdict"
  >
    <figcaption class="flex items-center gap-2 text-xs font-semibold">
      <span
        aria-hidden="true"
        class="flex size-5 shrink-0 items-center justify-center rounded-full"
        :class="verdict === 'good'
          ? 'bg-foreground text-background'
          : 'border-[1.5px] border-foreground text-foreground'"
      >
        <Check
          v-if="verdict === 'good'"
          class="size-3"
        />
        <X
          v-else
          class="size-3"
        />
      </span>
      {{ label }}
    </figcaption>
    <p
      class="mt-2 font-[family-name:var(--font-paper)] text-base leading-[1.6]
        whitespace-pre-line wrap-anywhere"
    >
      {{ text }}
    </p>
    <p
      v-if="note"
      class="mt-2 text-sm text-muted-foreground wrap-anywhere"
    >
      <GuideRichText :line="note" />
    </p>
  </figure>
</template>
