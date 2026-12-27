<script setup lang="ts">
import { ChevronDown } from '@lucide/vue';
import { computed, nextTick, ref, useTemplateRef, watch } from 'vue';

import { Button } from '@/components/ui/button';
import type { ReviewBlock } from '../../../composables/sharedReviewApi';
import type { Locale } from '../../../i18n/locale';
import { sharedReviewCopy } from '../../../i18n/shared-review';
import { formatAbsolute } from '../history/historyFormat';

const props = defineProps<{
  readonly blocks: readonly ReviewBlock[];
  readonly busy: boolean;
  readonly failed: string | null;
  readonly unblocked: string | null;
  readonly locale: Locale;
}>();
const emit = defineEmits<{ unblock: [id: string] }>();

const copy = computed(() => sharedReviewCopy[props.locale]);
const open = ref(false);
const root = useTemplateRef<HTMLElement>('root');

watch(() => props.unblocked, async (name) => {
  if (name === null) return;
  await nextTick();
  root.value?.querySelector<HTMLElement>(
    props.blocks.length > 0
      ? '[data-action="feedback-blocked"]'
      : '[data-unblocked]',
  )?.focus();
}, { immediate: true });

function date(value: string): string {
  return formatAbsolute(value, props.locale, new Date());
}
</script>

<template>
  <div
    ref="root"
    class="grid gap-2"
    data-testid="feedback-blocked"
  >
    <Button
      v-if="blocks.length > 0"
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
    <p
      v-if="unblocked !== null"
      class="text-sm"
      data-unblocked
      tabindex="-1"
    >
      {{ copy.unblocked(unblocked) }}
    </p>
    <ul
      v-if="open && blocks.length > 0"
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
          :aria-label="copy.actionOn(copy.unblock, block.name)"
          class="min-h-10 rounded-full pointer-coarse:min-h-11"
          data-action="feedback-unblock"
          :disabled="busy"
          type="button"
          variant="outline"
          @click="emit('unblock', block.id)"
        >
          {{ copy.unblock }}
        </Button>
        <p
          v-if="failed === block.id"
          class="w-full text-sm text-destructive"
          data-unblock-failed
          role="alert"
        >
          {{ copy.actionFailed }}
        </p>
      </li>
    </ul>
  </div>
</template>
