<script setup lang="ts">
import { X } from '@lucide/vue';
import { computed, nextTick, ref } from 'vue';

import FormField from '@/components/app/FormField.vue';
import { Input } from '@/components/ui/input';
import { useHeldWork } from '@/composables/useUnsavedNavigationGuard';
import type { ProjectsCopy } from '@/i18n/projects';
import {
  characterCount,
  TECHNOLOGY_LENGTH,
  TECHNOLOGY_LIMIT,
} from './projectDocument';

type TechnologyProblem = 'maxLength' | 'maxItems';

const props = withDefaults(defineProps<{
  readonly id: string;
  readonly modelValue: readonly string[];
  readonly copy: Pick<ProjectsCopy,
  | 'technologies' | 'technologiesHint' | 'technologiesFull'
  | 'technologyTooLong' | 'removeTechnology'>;
  readonly error?: string;
  readonly limit?: number;
  readonly suggestions?: readonly string[];
  readonly ignoreCase?: boolean;
  readonly disabled?: boolean;
}>(), { limit: TECHNOLOGY_LIMIT });
const emit = defineEmits<{ 'update:modelValue': [value: string[]] }>();
const entry = defineModel<string>('text', { default: '' });

const problem = ref<TechnologyProblem | null>(null);
const input = ref<{ $el?: HTMLInputElement } | null>(null);
const full = computed(() => props.modelValue.length >= props.limit);
const fullText = computed(() => props.copy.technologiesFull(props.limit));
const shownError = computed(() => {
  if (props.error !== undefined) return props.error;
  switch (problem.value) {
    case 'maxLength': return props.copy.technologyTooLong(TECHNOLOGY_LENGTH);
    case 'maxItems': return fullText.value;
    default: return undefined;
  }
});
const hint = computed(() => {
  if (!full.value) return props.copy.technologiesHint;
  return shownError.value === fullText.value ? undefined : fullText.value;
});

useHeldWork(() => entry.value.trim() !== '');

function has(items: readonly string[], value: string): boolean {
  if (!props.ignoreCase) return items.includes(value);
  return items.some((item) => item.toLowerCase() === value.toLowerCase());
}

function add(values: readonly string[], rest = ''): TechnologyProblem | null {
  const next = [...props.modelValue];
  let found: TechnologyProblem | null = null;
  let held = rest;
  for (const [index, raw] of values.entries()) {
    const value = raw.trim();
    if (value === '' || has(next, value)) continue;
    if (characterCount(value) > TECHNOLOGY_LENGTH) found = 'maxLength';
    else if (next.length >= props.limit) found = 'maxItems';
    if (found !== null) {
      held = [value, ...values.slice(index + 1), rest]
        .map((item) => item.trim())
        .filter((item) => item !== '')
        .join(', ');
      break;
    }
    next.push(value);
  }
  problem.value = found;
  entry.value = held;
  if (next.length !== props.modelValue.length) {
    emit('update:modelValue', next);
  }
  return found;
}

function commit(): TechnologyProblem | null {
  return add(entry.value.split(','));
}

function onInput(value: string | number): void {
  const parts = String(value).split(',');
  const last = parts.pop() ?? '';
  problem.value = null;
  if (parts.length === 0) entry.value = last;
  else add(parts, last);
}

function onKeydown(event: KeyboardEvent): void {
  if (event.isComposing) return;
  if (event.key === 'Enter' || event.key === ',') {
    event.preventDefault();
    commit();
  } else if (
    event.key === 'Backspace'
    && entry.value === ''
    && props.modelValue.length > 0
  ) {
    event.preventDefault();
    emit('update:modelValue', props.modelValue.slice(0, -1));
  }
}

function remove(index: number): void {
  emit('update:modelValue',
    props.modelValue.filter((_, position) => position !== index));
  void nextTick(() => input.value?.$el?.focus());
}

defineExpose({ commit });
</script>

<template>
  <FormField
    :id="id"
    :label="copy.technologies"
    :hint="hint"
    :error="shownError"
    name="technologies"
  >
    <template #default="{ id: inputId, describedBy, invalid }">
      <ul
        v-if="modelValue.length > 0"
        :aria-label="copy.technologies"
        class="flex flex-wrap gap-1.5 pointer-coarse:gap-y-3.5"
        data-testid="project-technology-chips"
      >
        <li
          v-for="(item, index) in modelValue"
          :key="`${index}-${item}`"
          class="inline-flex max-w-full items-center gap-1 rounded-full
            border border-border bg-secondary py-0.5 pr-1 pl-2.5 text-sm
            text-secondary-foreground"
          data-technology
        >
          <span class="min-w-0 break-all">{{ item }}</span>
          <button
            type="button"
            :aria-label="copy.removeTechnology(item)"
            :disabled="disabled"
            class="relative inline-flex size-6 shrink-0 items-center
              justify-center rounded-full p-0 hover:bg-accent
              focus-visible:ring-2 focus-visible:ring-ring
              focus-visible:outline-none pointer-coarse:after:absolute
              pointer-coarse:after:-inset-2.5"
            @click="remove(index)"
          >
            <X
              aria-hidden="true"
              class="size-3.5"
            />
          </button>
        </li>
      </ul>
      <Input
        :id="inputId"
        ref="input"
        :model-value="entry"
        :aria-describedby="describedBy"
        :aria-invalid="invalid"
        :disabled="disabled"
        autocomplete="off"
        :list="suggestions === undefined ? undefined : `${inputId}-names`"
        data-testid="project-technology-input"
        @update:model-value="onInput"
        @keydown="onKeydown"
        @blur="commit"
      />
      <datalist
        v-if="suggestions !== undefined"
        :id="`${inputId}-names`"
      >
        <option
          v-for="name in suggestions"
          :key="name"
          :value="name"
        />
      </datalist>
    </template>
  </FormField>
</template>
