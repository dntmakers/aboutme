<script setup lang="ts">
import { FileDiff } from '@lucide/vue';
import { computed } from 'vue';

import { resumeListCopy } from '@/i18n/resume-list';
import { useCapabilities } from '../../../composables/useCapabilities';

const props = defineProps<{
  readonly id: string;
  readonly title: string;
  readonly count: number;
}>();
const locale = useRouteLocale();
const copy = computed(() => resumeListCopy[locale.value]);
const { changeReview } = useCapabilities();
</script>

<template>
  <NuxtLink
    v-if="changeReview"
    :aria-label="copy.pendingName(props.count, props.title)"
    class="relative z-10 mx-6 flex min-h-8 items-center gap-1.5 self-start
      text-sm font-semibold text-link hover:underline
      focus-visible:underline pointer-coarse:min-h-11"
    data-pending-changes
    :to="`/app/resumes/${encodeURIComponent(props.id)}?panel=proposals`"
  >
    <FileDiff
      :size="16"
      aria-hidden="true"
      class="shrink-0"
    />
    {{ copy.pending(props.count) }}
  </NuxtLink>
</template>
