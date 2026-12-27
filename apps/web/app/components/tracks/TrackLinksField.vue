<script setup lang="ts">
import { Plus, X } from '@lucide/vue';
import { nextTick, ref } from 'vue';

import FormField from '@/components/app/FormField.vue';
import IconButton from '@/components/app/IconButton.vue';
import { Button } from '@/components/ui/button';
import { Input } from '@/components/ui/input';
import type { TracksCopy } from '@/i18n/tracks';
import {
  LINK_LIMIT,
  type TrackLinkDraft,
  type TrackLinkPart,
} from './trackDocument';

const props = defineProps<{
  readonly modelValue: readonly TrackLinkDraft[];
  readonly copy: TracksCopy;
  readonly errorFor: (
    index: number,
    part: TrackLinkPart,
  ) => string | undefined;
  readonly disabled?: boolean;
}>();
const emit = defineEmits<{
  'update:modelValue': [value: TrackLinkDraft[]];
  'left': [index: number, part: TrackLinkPart];
  'removing': [index: number];
}>();
const root = ref<HTMLElement | null>(null);

function change(
  index: number,
  field: keyof TrackLinkDraft,
  value: string | number,
): void {
  emit('update:modelValue', props.modelValue.map((link, position) =>
    position === index ? { ...link, [field]: String(value) } : link));
}

async function add(): Promise<void> {
  emit('update:modelValue', [...props.modelValue, { url: '', label: '' }]);
  await nextTick();
  root.value?.querySelector<HTMLElement>(
    `[data-link-row="${props.modelValue.length - 1}"] input`)?.focus();
}

async function remove(index: number): Promise<void> {
  emit('removing', index);
  emit('update:modelValue',
    props.modelValue.filter((_, position) => position !== index));
  await nextTick();
  root.value?.querySelector<HTMLElement>('[data-action="track-link-add"]')
    ?.focus();
}
</script>

<template>
  <fieldset
    ref="root"
    class="grid min-w-0 gap-3"
    data-field="links"
  >
    <legend class="mb-1 text-sm font-medium">
      {{ copy.links }}
    </legend>
    <div
      v-for="(link, index) in modelValue"
      :key="index"
      :data-link-row="index"
      class="grid min-w-0 grid-cols-[minmax(0,1fr)_auto] items-start gap-2
        sm:grid-cols-[minmax(0,2fr)_minmax(0,1fr)_auto]"
    >
      <FormField
        :id="`track-link-url-${index}`"
        :error="errorFor(index, 'url')"
        :label="copy.linkAddress(index + 1)"
        class="max-sm:col-span-2"
      >
        <template #default="{ id, describedBy, invalid: bad }">
          <Input
            :id="id"
            :aria-describedby="describedBy"
            :aria-invalid="bad"
            :disabled="disabled"
            :model-value="link.url"
            autocomplete="off"
            inputmode="url"
            type="url"
            @blur="emit('left', index, 'url')"
            @update:model-value="change(index, 'url', $event)"
          />
        </template>
      </FormField>
      <FormField
        :id="`track-link-label-${index}`"
        :error="errorFor(index, 'label')"
        :label="copy.linkLabel(index + 1)"
      >
        <template #default="{ id, describedBy, invalid: bad }">
          <Input
            :id="id"
            :aria-describedby="describedBy"
            :aria-invalid="bad"
            :disabled="disabled"
            :model-value="link.label"
            autocomplete="off"
            @blur="emit('left', index, 'label')"
            @update:model-value="change(index, 'label', $event)"
          />
        </template>
      </FormField>
      <IconButton
        :disabled="disabled"
        :label="copy.removeLink(index + 1)"
        class="mt-6 pointer-coarse:size-11"
        @click="remove(index)"
      >
        <X aria-hidden="true" />
      </IconButton>
    </div>
    <div v-if="modelValue.length < LINK_LIMIT">
      <Button
        :disabled="disabled"
        class="pointer-coarse:h-11"
        data-action="track-link-add"
        size="sm"
        type="button"
        variant="ghost"
        @click="add"
      >
        <Plus aria-hidden="true" />
        {{ copy.addLink }}
      </Button>
    </div>
    <p
      v-else
      class="text-sm text-muted-foreground"
      data-testid="track-links-full"
    >
      {{ copy.linksFull(LINK_LIMIT) }}
    </p>
  </fieldset>
</template>
