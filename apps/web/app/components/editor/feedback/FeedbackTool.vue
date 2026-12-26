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
      class="absolute size-2 rounded-full ring-2"
      :class="pressed
        ? 'top-2 right-2 bg-background ring-foreground'
        : 'top-1 right-1 bg-foreground ring-background'"
      data-unseen-dot
    />
  </IconButton>
</template>
