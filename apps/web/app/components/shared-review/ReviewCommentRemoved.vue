<script setup lang="ts">
import { computed } from 'vue';

import { Button } from '@/components/ui/button';
import type { Locale } from '../../i18n/locale';
import { sharedReviewCopy } from '../../i18n/shared-review';

const props = defineProps<{
  readonly undoable: boolean;
  readonly locale: Locale;
}>();
const emit = defineEmits<{ undo: [] }>();

const copy = computed(() => sharedReviewCopy[props.locale]);
</script>

<template>
  <div
    class="flex flex-wrap items-center justify-between gap-2
      rounded-[var(--radius)] bg-surface-mist px-4 py-2 text-sm"
    data-comment-removed
  >
    <span>{{ copy.commentRemoved }}</span>
    <Button
      v-if="undoable"
      class="pointer-coarse:min-h-11"
      data-action="review-undo-remove"
      size="sm"
      type="button"
      variant="outline"
      @click="emit('undo')"
    >
      {{ copy.undo }}
    </Button>
  </div>
</template>
