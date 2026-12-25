<script setup lang="ts">
import { FileDiff } from '@lucide/vue';
import { computed } from 'vue';

import { resumeListCopy } from '@/i18n/resume-list';

const props = defineProps<{
  readonly id: string;
  readonly title: string;
  readonly count: number;
}>();
const locale = useRouteLocale();
const copy = computed(() => resumeListCopy[locale.value]);
</script>

<template>
  <span class="relative z-10 block px-6 pt-1">
    <NuxtLink
      :aria-label="copy.pendingName(props.count, props.title)"
      class="inline-flex items-center gap-1.5 text-xs font-semibold
        text-link hover:underline focus-visible:underline"
      data-pending-changes
      :to="`/app/resumes/${encodeURIComponent(props.id)}?panel=proposals`"
    >
      <FileDiff
        :size="14"
        aria-hidden="true"
      />
      {{ copy.pending(props.count) }}
    </NuxtLink>
  </span>
</template>
