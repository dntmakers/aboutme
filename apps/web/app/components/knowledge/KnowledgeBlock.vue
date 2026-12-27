<script setup lang="ts">
import { Info } from '@lucide/vue';

import GuideRichText from '@/components/guide/GuideRichText.vue';
import { knowledgeCopy } from '@/i18n/knowledge';
import type { Locale } from '@/i18n/locale';
import type { KnowledgeBlock } from '../../knowledge/types';
import KnowledgeExample from './KnowledgeExample.vue';
import KnowledgeTable from './KnowledgeTable.vue';

defineProps<{
  readonly block: KnowledgeBlock;
  readonly locale: Locale;
}>();
</script>

<template>
  <p
    v-if="block.kind === 'paragraph'"
    class="text-md wrap-anywhere"
  >
    <GuideRichText :line="block.runs" />
  </p>
  <component
    :is="block.ordered ? 'ol' : 'ul'"
    v-else-if="block.kind === 'list'"
    class="grid gap-2 pl-5 text-md wrap-anywhere"
    :class="block.ordered ? 'list-decimal' : 'list-disc'"
  >
    <li
      v-for="(item, index) in block.items"
      :key="index"
    >
      <GuideRichText :line="item" />
    </li>
  </component>
  <KnowledgeExample
    v-else-if="block.kind === 'example'"
    :label="knowledgeCopy[locale].verdicts[block.verdict]"
    :note="block.note"
    :text="block.text"
    :verdict="block.verdict"
  />
  <KnowledgeTable
    v-else-if="block.kind === 'table'"
    :caption="block.caption"
    :head="block.head"
    :rows="block.rows"
  />
  <aside
    v-else
    class="rounded-[10px] bg-surface-mist p-4"
  >
    <p class="flex items-center gap-2 text-xs font-semibold">
      <Info
        aria-hidden="true"
        class="size-4 text-muted-foreground"
      />
      {{ knowledgeCopy[locale].note }}
    </p>
    <p class="mt-1 text-base wrap-anywhere">
      <GuideRichText :line="block.runs" />
    </p>
  </aside>
</template>
