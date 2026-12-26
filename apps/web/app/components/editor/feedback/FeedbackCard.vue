<script setup lang="ts">
import { Ellipsis } from '@lucide/vue';
import { computed } from 'vue';

import IconButton from '@/components/app/IconButton.vue';
import ReviewText from '@/components/shared-review/ReviewText.vue';
import { Badge } from '@/components/ui/badge';
import { Button } from '@/components/ui/button';
import {
  DropdownMenu,
  DropdownMenuContent,
  DropdownMenuItem,
  DropdownMenuTrigger,
} from '@/components/ui/dropdown-menu';
import type {
  ReceivedReview,
  ReviewComment,
} from '../../../composables/sharedReviewApi';
import type {
  CardBadge,
  CardNote,
} from '../../../composables/useReceivedReviews';
import type { Locale } from '../../../i18n/locale';
import { sharedReviewCopy } from '../../../i18n/shared-review';
import { type AnchorDocument, shownPart } from '../../../shared-review/anchors';
import { formatRelativeTime } from '../../../utils/relativeTime';
import { formatAbsolute } from '../history/historyFormat';

const props = defineProps<{
  readonly review: ReceivedReview;
  readonly document: AnchorDocument;
  readonly badge: CardBadge | undefined;
  readonly note: CardNote | undefined;
  readonly resolving: string | null;
  readonly locale: Locale;
}>();
const emit = defineEmits<{
  open: [comment: ReviewComment];
  resolve: [comment: ReviewComment];
  report: [];
  delete: [];
  block: [];
}>();

const copy = computed(() => sharedReviewCopy[props.locale]);
const saved = computed(() => {
  const now = new Date();
  return {
    relative: formatRelativeTime(props.review.updatedAt, now, props.locale),
    absolute: formatAbsolute(props.review.updatedAt, props.locale, now),
  };
});
const comments = computed(() => props.review.comments.map((comment) => ({
  comment,
  part: comment.anchor === null
    ? null
    : shownPart(props.document, comment.anchor, props.locale),
})));
</script>

<template>
  <article
    class="grid gap-3 rounded-[var(--radius)] border border-border bg-card
      p-4"
    :data-feedback-card="review.id"
  >
    <header class="flex items-start justify-between gap-2">
      <div class="min-w-0">
        <h3
          class="break-words text-base font-bold"
          tabindex="-1"
        >
          {{ review.reviewerName }}
        </h3>
        <p
          class="flex flex-wrap items-center gap-2 text-sm
          text-muted-foreground"
        >
          <time
            :datetime="review.updatedAt"
            :title="saved.absolute"
          >{{ saved.relative }}</time>
          <Badge
            v-if="badge !== undefined"
            data-badge
            variant="outline"
          >
            {{ badge === 'new' ? copy.badgeNew : copy.badgeEdited }}
          </Badge>
        </p>
      </div>
      <DropdownMenu>
        <DropdownMenuTrigger as-child>
          <IconButton
            class="size-9 pointer-coarse:size-11"
            data-action="feedback-menu"
            :label="copy.menuLabel(review.reviewerName)"
          >
            <Ellipsis aria-hidden="true" />
          </IconButton>
        </DropdownMenuTrigger>
        <DropdownMenuContent align="end">
          <DropdownMenuItem
            data-action="feedback-report"
            @select="emit('report')"
          >
            {{ copy.report }}
          </DropdownMenuItem>
          <DropdownMenuItem
            data-action="feedback-delete"
            variant="destructive"
            @select="emit('delete')"
          >
            {{ copy.delete }}
          </DropdownMenuItem>
          <DropdownMenuItem
            data-action="feedback-block"
            variant="destructive"
            @select="emit('block')"
          >
            {{ copy.block }}
          </DropdownMenuItem>
        </DropdownMenuContent>
      </DropdownMenu>
    </header>
    <p
      v-if="note !== undefined"
      class="text-sm"
      data-card-note
      role="status"
    >
      {{ copy[note] }}
    </p>
    <div
      v-for="{ comment, part } in comments"
      :key="comment.id"
      class="grid gap-2 border-t border-hairline pt-3"
      :data-feedback-comment="comment.id"
    >
      <span
        v-if="part === null"
        class="text-sm font-semibold"
      >{{ copy.overallLabel }}</span>
      <Button
        v-else-if="part.present && comment.anchor !== null"
        :aria-label="copy.openPart(part.label)"
        class="h-auto min-h-10 justify-self-start whitespace-normal rounded-sm
          p-0 text-left underline [overflow-wrap:anywhere]
          pointer-coarse:min-h-11"
        data-action="feedback-open-part"
        type="button"
        variant="link"
        @click="emit('open', comment)"
      >
        {{ part.label }}
      </Button>
      <span
        v-else
        class="text-sm font-semibold"
        data-part-gone
      >{{ part.label }}</span>
      <ReviewText :text="comment.body" />
      <div class="flex flex-wrap items-center gap-2">
        <Badge
          v-if="comment.resolved"
          data-resolved
          variant="outline"
        >
          {{ copy.resolved }}
        </Badge>
        <Button
          :aria-disabled="resolving !== null || undefined"
          :aria-label="copy.actionOn(
            comment.resolved ? copy.reopen : copy.markDone,
            part?.label ?? copy.overallLabel,
          )"
          class="min-h-9 rounded-full aria-disabled:cursor-not-allowed
            aria-disabled:opacity-50 pointer-coarse:min-h-11"
          data-action="feedback-resolve"
          type="button"
          :variant="comment.resolved ? 'ghost' : 'outline'"
          @click="emit('resolve', comment)"
        >
          {{ comment.resolved ? copy.reopen : copy.markDone }}
        </Button>
      </div>
    </div>
  </article>
</template>
