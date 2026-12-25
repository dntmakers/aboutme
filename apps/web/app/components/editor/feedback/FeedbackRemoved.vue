<script setup lang="ts">
import { ChevronDown } from '@lucide/vue';
import { computed, ref } from 'vue';

import { Button } from '@/components/ui/button';
import type { RemovedReview } from '../../../composables/sharedReviewApi';
import type { Locale } from '../../../i18n/locale';
import { sharedReviewCopy } from '../../../i18n/shared-review';
import { formatRelativeTime } from '../../../utils/relativeTime';
import { formatAbsolute } from '../history/historyFormat';

const props = defineProps<{
  readonly removed: readonly RemovedReview[];
  readonly busy: boolean;
  readonly locale: Locale;
}>();
const emit = defineEmits<{ block: [row: RemovedReview] }>();

const copy = computed(() => sharedReviewCopy[props.locale]);
const open = ref(false);

const rows = computed(() => {
  const now = new Date();
  return props.removed.map((row) => {
    const time = formatRelativeTime(row.removedAt, now, props.locale);
    return {
      row,
      line: row.removedBy === 'writer'
        ? copy.value.removedByWriter(time)
        : copy.value.removedByOwner(time),
      absolute: formatAbsolute(row.removedAt, props.locale, now),
    };
  });
});
</script>

<template>
  <div
    class="grid gap-2"
    data-testid="feedback-removed"
  >
    <Button
      :aria-expanded="open"
      class="justify-start"
      data-action="feedback-removed"
      type="button"
      variant="ghost"
      @click="open = !open"
    >
      <ChevronDown
        aria-hidden="true"
        :class="open ? '' : '-rotate-90'"
      />
      {{ copy.removedTitle(removed.length) }}
    </Button>
    <template v-if="open">
      <p
        class="text-sm text-muted-foreground"
        data-removed-lead
      >
        {{ copy.removedLead }}
      </p>
      <ul class="grid gap-2">
        <li
          v-for="item in rows"
          :key="item.row.id"
          class="flex flex-wrap items-center justify-between gap-2"
          :data-removed="item.row.id"
        >
          <span class="min-w-0 break-words">
            {{ item.row.reviewerName }}
            <time
              class="block text-xs text-muted-foreground"
              :datetime="item.row.removedAt"
              :title="item.absolute"
            >{{ item.line }}</time>
          </span>
          <Button
            :aria-label="copy.actionOn(copy.block, item.row.reviewerName)"
            class="min-h-10 rounded-full pointer-coarse:min-h-11"
            data-action="feedback-removed-block"
            :disabled="busy"
            type="button"
            variant="outline"
            @click="emit('block', item.row)"
          >
            {{ copy.block }}
          </Button>
        </li>
      </ul>
    </template>
  </div>
</template>
