<script setup lang="ts">
import { computed, onMounted, useId, watch } from 'vue';

import SwitchField from '@/components/app/SwitchField.vue';
import { useReviewCounts } from '../../composables/useReviewCounts';
import type { ReviewsBlockReason } from '../../editor/publishReviews';
import type { PublishCopy } from '../../i18n/publish';

const props = defineProps<{
  readonly modelValue: boolean;
  readonly reason: ReviewsBlockReason | null;
  readonly stored: boolean | null;
  readonly resumeId: string;
  readonly busy: boolean;
  readonly copy: PublishCopy;
}>();
const emit = defineEmits<{ 'update:modelValue': [value: boolean] }>();

const helpId = `publish-reviews-help-${useId()}`;
const counts = useReviewCounts();
const turningOff = computed(
  () => props.stored === true && props.reason === null && !props.modelValue,
);
const keeps = computed(() => turningOff.value
  && (counts.state.value.counts[props.resumeId]?.total ?? 0) > 0);
const help = computed(() => {
  if (props.reason === 'public') return props.copy.reviews.needsPublic;
  if (props.reason === 'open-view') return props.copy.reviews.needsOpenView;
  return props.copy.reviews.help;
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
    data-testid="publish-reviews"
  >
    <SwitchField
      :aria-describedby="helpId"
      data-action="publish-reviews"
      :disabled="busy || reason !== null"
      :label="copy.reviews.label"
      :model-value="modelValue"
      name="reviewsEnabled"
      @update:model-value="(value) => emit('update:modelValue', value)"
    />
    <p
      :id="helpId"
      class="ml-10 text-sm text-muted-foreground"
      data-testid="publish-reviews-description"
    >
      {{ help }}
    </p>
    <p
      v-if="keeps"
      class="ml-10 text-sm text-foreground"
      data-testid="publish-reviews-keeps"
    >
      {{ copy.reviews.offKeeps }}
    </p>
  </div>
</template>
