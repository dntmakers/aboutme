<script setup lang="ts">
import { buttonVariants } from '@/components/ui/button';
import { cn } from '@/lib/utils';
import type { KnowledgeAction } from '../../knowledge/types';

defineProps<{
  readonly heading: string;
  readonly actions: readonly KnowledgeAction[];
}>();
</script>

<template>
  <section
    aria-labelledby="knowledge-actions-heading"
    class="rounded-[var(--radius-card)] bg-surface-blush p-6
      min-[42rem]:p-8"
    data-testid="knowledge-actions"
  >
    <h2
      id="knowledge-actions-heading"
      class="text-lg font-bold"
    >
      {{ heading }}
    </h2>
    <div class="mt-4 flex flex-col gap-3 sm:flex-row sm:flex-wrap">
      <NuxtLink
        v-for="(action, index) in actions"
        :key="action.to"
        :class="cn(
          buttonVariants({ variant: index === 0 ? 'default' : 'outline' }),
          'h-auto min-h-10 text-center whitespace-normal',
          'pointer-coarse:min-h-11',
        )"
        :to="action.to"
      >{{ action.label }}</NuxtLink>
    </div>
  </section>
</template>
