<script setup lang="ts">
import { cn } from '@/lib/utils';

const props = withDefaults(
  defineProps<{
    readonly title: string;
    readonly description?: string;
    readonly titleId?: string;
    readonly class?: string;
    readonly descriptionClass?: string;
    readonly focusableTitle?: boolean;
    readonly actionsClass?: string;
  }>(),
  { titleId: 'page-title' },
);
</script>

<template>
  <div :class="cn('flex items-start justify-between gap-4', props.class)">
    <div class="min-w-0">
      <h1
        :id="titleId"
        class="text-2xl font-extrabold tracking-[-0.02em]"
        :tabindex="focusableTitle ? -1 : undefined"
      >
        {{ title }}
      </h1>
      <p
        v-if="description"
        :class="cn('mt-2 text-muted-foreground', props.descriptionClass)"
      >
        {{ description }}
      </p>
    </div>
    <div :class="cn('ml-auto flex items-center gap-2', props.actionsClass)">
      <slot name="actions" />
    </div>
  </div>
</template>
