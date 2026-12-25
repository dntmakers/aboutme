<script setup lang="ts">
import type { KnowledgeSection } from '../../knowledge/types';

defineProps<{
  readonly label: string;
  readonly sections: readonly KnowledgeSection[];
}>();
</script>

<template>
  <nav
    aria-labelledby="knowledge-toc-label"
    class="rounded-[10px] bg-surface-mist p-4"
    data-testid="knowledge-toc"
  >
    <p
      id="knowledge-toc-label"
      class="text-sm font-semibold"
    >
      {{ label }}
    </p>
    <ol class="mt-2 grid gap-2">
      <li
        v-for="section in sections"
        :key="section.id"
      >
        <a
          class="inline-flex items-center text-base font-semibold wrap-anywhere
            underline-offset-4 hover:underline focus-visible:underline
            pointer-coarse:min-h-11"
          :href="`#${section.id}`"
        >{{ section.heading }}</a>
      </li>
    </ol>
  </nav>
</template>
