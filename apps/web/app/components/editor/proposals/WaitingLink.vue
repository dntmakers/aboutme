<script setup lang="ts">
import { FileDiff } from '@lucide/vue';
import { computed } from 'vue';

import { Button } from '@/components/ui/button';
import { resumeListCopy } from '../../../i18n/resume-list';

defineProps<{ readonly count: number }>();
const emit = defineEmits<{ open: [] }>();
const { locale } = useLocale();
const copy = computed(() => resumeListCopy[locale.value]);
</script>

<template>
  <Button
    class="h-auto min-h-9 justify-start px-0 text-left whitespace-normal
      min-[72rem]:hidden pointer-coarse:min-h-11"
    data-action="open-waiting-changes"
    size="sm"
    type="button"
    variant="link"
    @click="emit('open')"
  >
    <FileDiff
      :size="16"
      aria-hidden="true"
    />
    {{ copy.pending(count) }}
  </Button>
</template>
