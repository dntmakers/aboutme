<script setup lang="ts">
import type { KnowledgeSource } from '../../knowledge/types';

defineProps<{
  readonly heading: string;
  readonly sources: readonly KnowledgeSource[];
}>();
</script>

<template>
  <section
    aria-labelledby="knowledge-sources-heading"
    data-testid="knowledge-sources"
  >
    <h2
      id="knowledge-sources-heading"
      class="text-lg font-bold"
    >
      {{ heading }}
    </h2>
    <ul class="mt-3 grid gap-2">
      <li
        v-for="source in sources"
        :key="source.href"
      >
        <a
          class="inline-flex items-center text-base text-link underline
            underline-offset-4 wrap-anywhere pointer-coarse:min-h-11"
          :href="source.href"
          rel="noopener noreferrer"
        >{{ source.label }}</a>
      </li>
    </ul>
  </section>
</template>
