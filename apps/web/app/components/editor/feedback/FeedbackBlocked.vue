<script setup lang="ts">
import { ChevronDown } from '@lucide/vue';
import { computed, ref } from 'vue';

import { Button } from '@/components/ui/button';
import type { ReviewBlock } from '../../../composables/sharedReviewApi';
import type { Locale } from '../../../i18n/locale';
import { sharedReviewCopy } from '../../../i18n/shared-review';
import { formatAbsolute } from '../history/historyFormat';

const props = defineProps<{
  readonly blocks: readonly ReviewBlock[];
  readonly busy: boolean;
  readonly locale: Locale;
}>();
const emit = defineEmits<{ unblock: [id: string] }>();

const copy = computed(() => sharedReviewCopy[props.locale]);
const open = ref(false);

function date(value: string): string {
  return formatAbsolute(value, props.locale, new Date());
}
</script>

<template>
  <div
    class="grid gap-2"
    data-testid="feedback-blocked"
  >
    <Button
      :aria-expanded="open"
      class="justify-start"
      data-action="feedback-blocked"
      type="button"
      variant="ghost"
      @click="open = !open"
    >
      <ChevronDown
        aria-hidden="true"
        :class="open ? '' : '-rotate-90'"
      />
      {{ copy.blockedTitle(blocks.length) }}
    </Button>
    <ul
      v-if="open"
      class="grid gap-2"
    >
      <li
        v-for="block in blocks"
        :key="block.id"
        class="flex flex-wrap items-center justify-between gap-2"
        :data-block="block.id"
      >
        <span class="min-w-0 break-words">
          {{ block.name }}
          <time
            class="block text-xs text-muted-foreground"
            :datetime="block.createdAt"
          >{{ date(block.createdAt) }}</time>
        </span>
        <Button
          class="min-h-10 rounded-full pointer-coarse:min-h-11"
          data-action="feedback-unblock"
          :disabled="busy"
          type="button"
          variant="outline"
          @click="emit('unblock', block.id)"
        >
          {{ copy.unblock }}
        </Button>
      </li>
    </ul>
  </div>
</template>
