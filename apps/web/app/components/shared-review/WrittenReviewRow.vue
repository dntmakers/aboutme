<script setup lang="ts">
import { ChevronDown } from '@lucide/vue';
import { computed } from 'vue';

import StatusBanner from '@/components/app/StatusBanner.vue';
import { Badge } from '@/components/ui/badge';
import { Button, buttonVariants } from '@/components/ui/button';
import { Skeleton } from '@/components/ui/skeleton';
import type { WrittenReviewSummary } from '../../composables/sharedReviewApi';
import type { WrittenDetail } from '../../composables/useWrittenReviews';
import { editorShellCopy } from '../../i18n/editor-shell';
import type { Locale } from '../../i18n/locale';
import { sharedReviewCopy } from '../../i18n/shared-review';
import {
  type AnchorDocument,
  shownPart,
  typeLabel,
} from '../../shared-review/anchors';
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
const address = computed(() => `aboutme.vn/${props.item.slug}`);
const reviewPath = computed(
  () => `/app/review/${encodeURIComponent(props.item.slug)}`,
);
const comments = computed(() => {
  const { detail } = props;
  if (detail?.kind !== 'ready') return [];
  const document = detail.document as AnchorDocument | undefined;
  return detail.review.comments.map((comment) => ({
    comment,
    label: comment.anchor === null
      ? copy.value.overallLabel
      : document === undefined
        ? typeLabel(comment.anchor, props.locale)
        : shownPart(document, comment.anchor, props.locale).label,
  }));
});
const rowDetail = computed(() => copy.value.rowDetail(
  props.item.commentCount,
  props.item.resolvedCount,
  formatAbsolute(props.item.updatedAt, props.locale, new Date()),
));
</script>

<template>
  <li
    class="grid items-center gap-x-4 gap-y-3 px-4 py-4
      min-[42rem]:grid-cols-[minmax(0,1fr)_auto]"
    :data-written-review="item.id"
  >
    <div class="grid min-w-0 gap-1">
      <NuxtLink
        v-if="item.open"
        class="truncate font-bold text-link underline underline-offset-4"
        data-written-link
        :to="reviewPath"
      >
        {{ address }}
      </NuxtLink>
      <span
        v-else
        class="truncate font-bold"
      >{{ address }}</span>
      <p
        class="text-sm text-muted-foreground"
        data-written-detail
      >
        {{ rowDetail }}
      </p>
      <button
        :aria-controls="panelId"
        :aria-expanded="expanded"
        :aria-label="copy.actionOn(copy.rowComments, address)"
        class="flex min-h-10 items-center gap-1 justify-self-start p-0
          text-left text-sm font-semibold hover:underline
          pointer-coarse:min-h-11"
        data-action="written-toggle"
        type="button"
        @click="emit('toggle')"
      >
        <ChevronDown
          aria-hidden="true"
          class="size-4 shrink-0"
          :class="expanded ? '' : '-rotate-90'"
        />
        <span>{{ copy.rowComments }}</span>
      </button>
      <Badge
        v-if="!item.open"
        data-closed
        variant="outline"
      >
        {{ copy.closed }}
      </Badge>
    </div>
    <div
      v-if="expanded"
      :id="panelId"
      class="grid gap-3 min-[42rem]:col-span-2 min-[42rem]:row-start-2"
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
          v-for="{ comment, label } in comments"
          :key="comment.id"
          class="grid gap-1 border-t border-hairline pt-3"
        >
          <p class="flex flex-wrap items-center gap-2 text-sm font-semibold">
            <span
              class="min-w-0 break-words"
              data-written-part
            >{{ label }}</span>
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
    <div
      class="flex gap-2 max-[42rem]:flex-col min-[42rem]:col-start-2
        min-[42rem]:row-start-1"
      data-written-actions
    >
      <NuxtLink
        v-if="item.open"
        :aria-label="copy.actionOn(copy.edit, address)"
        :class="[
          buttonVariants({ variant: 'outline' }),
          'pointer-coarse:min-h-11',
        ]"
        data-action="written-edit"
        :to="reviewPath"
      >
        {{ copy.edit }}
      </NuxtLink>
      <Button
        :aria-label="copy.actionOn(copy.delete, address)"
        class="pointer-coarse:min-h-11"
        data-action="written-delete"
        type="button"
        variant="destructive"
        @click="emit('delete')"
      >
        {{ copy.delete }}
      </Button>
    </div>
  </li>
</template>
