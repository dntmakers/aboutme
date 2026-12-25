<script setup lang="ts">
import { MessageSquare } from '@lucide/vue';
import { computed, onMounted } from 'vue';

import IconButton from '@/components/app/IconButton.vue';
import { useReviewCounts } from '../../../composables/useReviewCounts';
import { sharedReviewCopy } from '../../../i18n/shared-review';

const props = defineProps<{
  readonly resumeId: string;
  readonly pressed: boolean;
}>();
const emit = defineEmits<{ open: [] }>();

const { locale } = useLocale();
const copy = computed(() => sharedReviewCopy[locale.value]);
const counts = useReviewCounts();
const unseen = computed(
  () => counts.state.value.counts[props.resumeId]?.unseen ?? 0,
);
const label = computed(() => (unseen.value > 0
  ? copy.value.toolUnseen(unseen.value)
  : copy.value.tool));

onMounted(() => counts.watchPage());
</script>

<template>
  <IconButton
    class="relative"
    data-action="open-feedback"
    :label="label"
    :pressed="pressed"
    @click="emit('open')"
  >
    <MessageSquare
      :size="20"
      aria-hidden="true"
    />
    <span
      v-if="unseen > 0"
      aria-hidden="true"
      class="absolute top-1 right-1 size-2 rounded-full bg-foreground
        ring-2 ring-background"
      :class="pressed ? '!bg-background' : ''"
      data-unseen-dot
    />
  </IconButton>
</template>
