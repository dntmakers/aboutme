<script setup lang="ts">
import { ChevronDown } from '@lucide/vue';
import { computed } from 'vue';

import StatusBanner from '@/components/app/StatusBanner.vue';
import { Badge } from '@/components/ui/badge';
import { Button } from '@/components/ui/button';
import { Skeleton } from '@/components/ui/skeleton';
import type { WrittenReviewSummary } from '../../composables/sharedReviewApi';
import type { WrittenDetail } from '../../composables/useWrittenReviews';
import { editorShellCopy } from '../../i18n/editor-shell';
import type { Locale } from '../../i18n/locale';
import { sharedReviewCopy } from '../../i18n/shared-review';
import { typeLabel } from '../../shared-review/anchors';
import { formatAbsolute } from '../editor/history/historyFormat';
import ReviewText from './ReviewText.vue';

const props = defineProps<{
  readonly item: WrittenReviewSummary;
  readonly detail: WrittenDetail | undefined;
  readonly expanded: boolean;
  readonly locale: Locale;
}>();
const emit = defineEmits<{ toggle: []; retry: []; delete: [] }>();

const copy = computed(() => sharedReviewCopy[props.locale]);
const panelId = computed(() => `written-${props.item.id}`);
const rowDetail = computed(() => copy.value.rowDetail(
  props.item.commentCount,
  props.item.resolvedCount,
  formatAbsolute(props.item.updatedAt, props.locale, new Date()),
));
</script>

<template>
  <li
    class="grid gap-3 px-4 py-4"
    :data-written-review="item.id"
  >
    <div
      class="flex items-center justify-between gap-4 max-[42rem]:flex-col
        max-[42rem]:items-stretch"
    >
      <div class="grid min-w-0 gap-1">
        <NuxtLink
          v-if="item.open"
          class="truncate font-bold underline-offset-4 hover:underline"
          data-written-link
          :to="`/app/review/${encodeURIComponent(item.slug)}`"
        >
          aboutme.vn/{{ item.slug }}
        </NuxtLink>
        <span
          v-else
          class="truncate font-bold"
        >aboutme.vn/{{ item.slug }}</span>
        <button
          :aria-controls="panelId"
          :aria-expanded="expanded"
          class="flex min-h-10 items-center gap-1 text-left text-sm
            text-muted-foreground pointer-coarse:min-h-11"
          data-action="written-toggle"
          type="button"
          @click="emit('toggle')"
        >
          <ChevronDown
            aria-hidden="true"
            class="size-4 shrink-0"
            :class="expanded ? '' : '-rotate-90'"
          />
          <span>{{ rowDetail }}</span>
        </button>
        <Badge
          v-if="!item.open"
          data-closed
          variant="outline"
        >
          {{ copy.closed }}
        </Badge>
      </div>
      <Button
        class="min-h-10 rounded-full"
        data-action="written-delete"
        type="button"
        variant="destructive"
        @click="emit('delete')"
      >
        {{ copy.delete }}
      </Button>
    </div>
    <div
      v-if="expanded"
      :id="panelId"
      class="grid gap-3"
    >
      <div
        v-if="detail === undefined || detail.kind === 'loading'"
        class="grid gap-2"
        role="status"
      >
        <span class="sr-only">{{ copy.loading }}</span>
        <Skeleton class="h-10 w-full" />
      </div>
      <StatusBanner
        v-else-if="detail.kind === 'failed'"
        kind="error"
      >
        {{ copy.loadFailed }}
        <Button
          class="ml-2"
          size="sm"
          type="button"
          variant="outline"
          @click="emit('retry')"
        >
          {{ editorShellCopy[locale].tryAgain }}
        </Button>
      </StatusBanner>
      <template v-else>
        <div
          v-for="comment in detail.review.comments"
          :key="comment.id"
          class="grid gap-1 border-t border-hairline pt-3"
        >
          <p class="flex flex-wrap items-center gap-2 text-sm font-semibold">
            <span>{{
              comment.anchor === null
                ? copy.overallLabel
                : typeLabel(comment.anchor, locale)
            }}</span>
            <Badge
              v-if="comment.resolved"
              variant="outline"
            >
              {{ copy.resolved }}
            </Badge>
          </p>
          <ReviewText :text="comment.body" />
        </div>
      </template>
    </div>
  </li>
</template>
