<script setup lang="ts">
defineProps<{
  readonly to: string;
  readonly title: string;
  readonly summary: string;
  readonly testId: string;
  readonly date?: { readonly value: string; readonly label: string };
}>();
</script>

<template>
  <NuxtLink
    class="flex h-full flex-col rounded-[var(--radius-card)] border bg-card
      p-5 transition-colors hover:bg-accent focus-visible:outline-2
      focus-visible:outline-offset-2 focus-visible:outline-ring
      min-[42rem]:p-7"
    :data-testid="testId"
    :to="to"
  >
    <h3 class="text-md font-bold text-foreground wrap-anywhere">
      {{ title }}
    </h3>
    <div class="mt-2">
      <p
        class="-mt-[0.3em] pt-[0.3em] text-base min-[42rem]:line-clamp-3
          text-muted-foreground"
      >
        {{ summary }}
      </p>
    </div>
    <p
      v-if="date"
      class="mt-3 text-xs font-medium text-muted-foreground"
    >
      <time :datetime="date.value">{{ date.label }}</time>
    </p>
  </NuxtLink>
</template>
