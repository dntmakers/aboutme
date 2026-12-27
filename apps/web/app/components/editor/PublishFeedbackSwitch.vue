<script setup lang="ts">
import { computed, onMounted, useId, watch } from 'vue';

import SwitchField from '@/components/app/SwitchField.vue';
import { useReviewCounts } from '../../composables/useReviewCounts';
import type { FeedbackBlockReason } from '../../editor/publishFeedbackSwitch';
import type { PublishCopy } from '../../i18n/publish';

const props = defineProps<{
  readonly modelValue: boolean;
  readonly reason: FeedbackBlockReason | null;
  readonly stored: boolean | null;
  readonly resumeId: string;
  readonly busy: boolean;
  readonly copy: PublishCopy;
}>();
const emit = defineEmits<{ 'update:modelValue': [value: boolean] }>();

const helpId = `publish-feedback-help-${useId()}`;
const counts = useReviewCounts();
const turningOff = computed(
  () => props.stored === true && props.reason === null && !props.modelValue,
);
const keeps = computed(() => turningOff.value
  && (counts.state.value.counts[props.resumeId]?.total ?? 0) > 0);
const help = computed(() => {
  if (props.reason === 'public') return props.copy.feedback.needsPublic;
  if (props.reason === 'open-view') return props.copy.feedback.needsOpenView;
  return props.copy.feedback.help;
});

function refresh(): void {
  if (turningOff.value) void counts.refresh();
}
watch(turningOff, refresh);
onMounted(refresh);
</script>

<template>
  <div
    class="grid gap-1"
    data-testid="publish-feedback"
  >
    <SwitchField
      :aria-describedby="helpId"
      data-action="publish-feedback"
      :disabled="busy || reason !== null"
      :label="copy.feedback.label"
      :model-value="modelValue"
      name="feedbackEnabled"
      @update:model-value="(value) => emit('update:modelValue', value)"
    />
    <p
      :id="helpId"
      class="ml-10 text-sm text-muted-foreground"
      data-testid="publish-feedback-description"
    >
      {{ help }}
    </p>
    <p
      v-if="keeps"
      class="ml-10 text-sm text-foreground"
      data-testid="publish-feedback-keeps"
    >
      {{ copy.feedback.offKeeps }}
    </p>
  </div>
</template>
