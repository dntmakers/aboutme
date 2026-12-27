<script setup lang="ts">
import { useId } from 'vue';

import { TRACK_KINDS, type TrackKind } from './trackDocument';

defineProps<{
  readonly label: string;
  readonly kinds: Readonly<Record<TrackKind, string>>;
  readonly modelValue: TrackKind | undefined;
  readonly allLabel?: string;
  readonly disabled?: boolean;
}>();
const emit = defineEmits<{
  'update:modelValue': [value: TrackKind | undefined];
}>();
const name = `track-kind-${useId()}`;
const pill = 'inline-flex h-9 cursor-pointer items-center rounded-full '
  + 'border border-input px-2 text-sm font-semibold whitespace-nowrap '
  + 'hover:bg-accent pointer-coarse:h-11 peer-checked:border-foreground '
  + 'peer-checked:bg-foreground peer-checked:text-background '
  + 'peer-focus-visible:ring-2 peer-focus-visible:ring-ring '
  + 'peer-disabled:cursor-not-allowed peer-disabled:opacity-50';
</script>

<template>
  <div
    :aria-label="label"
    class="flex flex-wrap items-center gap-1"
    role="radiogroup"
  >
    <label
      v-if="allLabel !== undefined"
      class="relative inline-flex"
    >
      <input
        :checked="modelValue === undefined"
        :disabled="disabled"
        :name="name"
        class="peer sr-only"
        type="radio"
        value=""
        @change="emit('update:modelValue', undefined)"
      >
      <span :class="pill">{{ allLabel }}</span>
    </label>
    <label
      v-for="kind in TRACK_KINDS"
      :key="kind"
      class="relative inline-flex"
    >
      <input
        :checked="modelValue === kind"
        :disabled="disabled"
        :name="name"
        :value="kind"
        class="peer sr-only"
        type="radio"
        @change="emit('update:modelValue', kind)"
      >
      <span :class="pill">{{ kinds[kind] }}</span>
    </label>
  </div>
</template>
