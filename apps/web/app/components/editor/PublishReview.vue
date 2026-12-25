<script setup lang="ts">
import { computed } from 'vue';

import SwitchField from '@/components/app/SwitchField.vue';
import type { PublishCopy } from '../../i18n/publish';

const props = defineProps<{
  readonly modelValue: boolean;
  readonly stored: boolean;
  readonly waiting: number;
  readonly live: boolean;
  readonly busy: boolean;
  readonly copy: PublishCopy;
}>();
const emit = defineEmits<{ 'update:modelValue': [value: boolean] }>();

const review = computed(() => props.copy.review);
const description = computed(() => (props.live
  ? review.value.help
  : `${review.value.help} ${review.value.needsPublic}`));
const turningOff = computed(() => props.stored && !props.modelValue);
</script>

<template>
  <div
    class="grid gap-2 border-t border-border pt-3"
    data-testid="publish-review"
  >
    <SwitchField
      data-action="publish-assistant-review"
      :description="description"
      :disabled="busy || !live"
      :label="review.label"
      :model-value="modelValue"
      name="assistantReview"
      @update:model-value="(value) => emit('update:modelValue', value)"
    />
    <div
      v-if="turningOff"
      class="grid gap-1 rounded-[10px] bg-surface-mist px-3 py-2.5 text-sm"
      data-testid="publish-review-off"
    >
      <p>{{ review.offWarning }}</p>
      <p v-if="waiting > 0">
        {{ review.offWaiting(waiting) }}
      </p>
    </div>
  </div>
</template>
