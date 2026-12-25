<script setup lang="ts">
import { computed, nextTick, onMounted, ref, watch } from 'vue';

import ConfirmDialog from '@/components/app/ConfirmDialog.vue';
import StatusBanner from '@/components/app/StatusBanner.vue';
import { Button } from '@/components/ui/button';
import { Skeleton } from '@/components/ui/skeleton';
import type {
  ReceivedReview,
  SharedReviewApi,
} from '../../../composables/sharedReviewApi';
import {
  useReceivedReviews,
  type ReviewWriter,
} from '../../../composables/useReceivedReviews';
import { useReviewCounts } from '../../../composables/useReviewCounts';
import { canonicalPublicPath } from '../../../editor/publishApi';
import { editorShellCopy } from '../../../i18n/editor-shell';
import { publishCopy } from '../../../i18n/publish';
import { sharedReviewCopy } from '../../../i18n/shared-review';
import { useResumeStore, type ResumeRecord } from '../../../stores/resumes';
import InspectorPanel from '../InspectorPanel.vue';
import FeedbackBlocked from './FeedbackBlocked.vue';
import FeedbackCard from './FeedbackCard.vue';
import FeedbackRemoved from './FeedbackRemoved.vue';
import FeedbackReportDialog from './FeedbackReportDialog.vue';

const REVIEW_LIMIT = 50;

const props = defineProps<{
  readonly record: ResumeRecord;
  readonly api?: SharedReviewApi;
}>();
const emit = defineEmits<{
  openPublish: [];
  openPart: [sectionKey: string, entryId: string | null];
}>();

const { locale } = useLocale();
const copy = computed(() => sharedReviewCopy[locale.value]);
const shell = computed(() => editorShellCopy[locale.value]);
const metadata = computed(() => props.record.accepted.metadata);
const resumeId = props.record.accepted.metadata.id;
const store = useResumeStore();
const counts = useReviewCounts(props.api === undefined
  ? {}
  : {
      api: props.api,
    });
const panel = useReceivedReviews({
  resumeId,
  auth: useAuth(),
  ...(props.api === undefined ? {} : { api: props.api }),
  onSessionLost: () => store.markSessionLost(resumeId),
  onSeen: () => void counts.refresh(),
});
const {
  view, reviews, removed, blocks, badges, notes, resolving, busy, status,
} = panel;

const open = computed(() => metadata.value.live
  && !metadata.value.signInToView
  && metadata.value.feedbackEnabled === true);
const ready = computed(() => view.value === 'ready');
const empty = computed(() => ready.value && reviews.value.length === 0);
const count = computed(() => `${reviews.value.length} / ${REVIEW_LIMIT}`);
const publicPath = computed(() => (metadata.value.live
  ? canonicalPublicPath(metadata.value.slug)
  : null));

const root = ref<HTMLElement | null>(null);
const reporting = ref<string | null>(null);
const removing = ref<
  | { kind: 'delete'; review: ReceivedReview }
  | { kind: 'block'; review: ReviewWriter }
  | null
>(null);
const removeError = ref<string>();
const linkCopied = ref(false);

const statusText = computed(() => {
  const current = status.value;
  if (current === null) return '';
  if (current.kind === 'blocked') return copy.value.blocked(current.name);
  return current.kind === 'gone' ? copy.value.reviewGone : copy.value.deleted;
});

function ask(kind: 'delete', review: ReceivedReview): void;
function ask(kind: 'block', review: ReviewWriter): void;
function ask(kind: 'delete' | 'block', review: ReviewWriter): void {
  removeError.value = undefined;
  removing.value = kind === 'delete'
    ? { kind, review: review as ReceivedReview }
    : { kind, review };
}

function focusAfter(id: string | null): void {
  const selector = id === null
    ? '#feedback-title'
    : `[data-feedback-card="${CSS.escape(id)}"] h3`;
  const target = root.value?.querySelector<HTMLElement>(selector)
    ?? document.querySelector<HTMLElement>(selector);
  if (target === null) return;
  target.tabIndex = -1;
  target.focus();
}

async function confirmRemove(): Promise<void> {
  const current = removing.value;
  if (current === null) return;
  const result = current.kind === 'delete'
    ? await panel.remove(current.review)
    : await panel.block(current.review);
  if (result.kind === 'done') {
    removing.value = null;
    await nextTick();
    focusAfter(result.focus);
  } else if (result.kind === 'session-lost') {
    removing.value = null;
  } else {
    removeError.value = result.kind === 'limit'
      ? copy.value.blockLimit
      : copy.value.actionFailed;
  }
}

async function copyLink(): Promise<void> {
  if (publicPath.value === null) return;
  try {
    await navigator.clipboard.writeText(
      `${location.origin}${publicPath.value}`);
    linkCopied.value = true;
  } catch {
    linkCopied.value = false;
  }
}

watch(() => props.record.sessionLost, (lost, was) => {
  if (was && !lost) void panel.load();
});
onMounted(() => void panel.load());
</script>

<template>
  <div ref="root">
    <InspectorPanel
      :description="copy.panelLead"
      :title="copy.tool"
      title-id="feedback-title"
    >
      <template
        v-if="ready && !empty"
        #heading-end
      >
        <span
          class="text-sm text-muted-foreground"
          data-feedback-count
        >{{ count }}</span>
      </template>

      <div
        v-if="!open && !empty"
        class="grid gap-3 rounded-[var(--radius)] bg-surface-mist p-4"
        data-testid="feedback-closed"
      >
        <p class="text-sm">
          {{ copy.panelClosed }}
        </p>
        <Button
          class="justify-self-start rounded-full"
          data-action="feedback-publish"
          type="button"
          variant="outline"
          @click="emit('openPublish')"
        >
          {{ copy.openPublish }}
        </Button>
      </div>
      <p
        v-if="reviews.length >= REVIEW_LIMIT"
        class="text-sm text-muted-foreground"
        data-testid="feedback-full"
      >
        {{ copy.panelFull }}
      </p>
      <p
        aria-live="polite"
        class="sr-only"
        data-feedback-status
        role="status"
      >
        {{ statusText }}
      </p>

      <div
        v-if="view === 'loading'"
        class="grid gap-3"
      >
        <span class="sr-only">{{ copy.loading }}</span>
        <Skeleton
          v-for="n in 3"
          :key="n"
          class="h-24"
          data-feedback-skeleton
        />
      </div>
      <StatusBanner
        v-else-if="view === 'failed'"
        kind="error"
      >
        {{ copy.loadFailed }}
        <Button
          class="ml-2"
          data-action="feedback-retry"
          size="sm"
          type="button"
          variant="outline"
          @click="panel.retry()"
        >
          {{ shell.tryAgain }}
        </Button>
      </StatusBanner>
      <section
        v-else-if="empty"
        class="grid gap-3 rounded-[var(--radius)] border border-border p-4"
        data-testid="feedback-empty"
      >
        <h3 class="text-sm font-semibold">
          {{ copy.emptyTitle }}
        </h3>
        <p class="text-sm text-muted-foreground">
          {{ open ? copy.emptyOpen : copy.panelClosed }}
        </p>
        <Button
          v-if="open && publicPath !== null"
          class="justify-self-start rounded-full"
          data-action="feedback-copy-link"
          type="button"
          variant="outline"
          @click="copyLink"
        >
          {{ linkCopied ? publishCopy[locale].copied : copy.copyLink }}
        </Button>
        <Button
          v-if="!open"
          class="justify-self-start rounded-full"
          data-action="feedback-publish"
          type="button"
          variant="outline"
          @click="emit('openPublish')"
        >
          {{ copy.openPublish }}
        </Button>
      </section>
      <template v-else>
        <div class="grid gap-3">
          <FeedbackCard
            v-for="review in reviews"
            :key="review.id"
            :badge="badges[review.id]"
            :document="record.current.document"
            :locale="locale"
            :note="notes[review.id]"
            :resolving="resolving"
            :review="review"
            @block="ask('block', review)"
            @delete="ask('delete', review)"
            @open="(key, entry) => emit('openPart', key, entry)"
            @report="reporting = review.id"
            @resolve="(comment) => panel.resolve(review, comment)"
          />
        </div>
        <p
          class="text-xs text-muted-foreground"
          data-feedback-retention
        >
          {{ copy.retention }}
        </p>
      </template>
      <FeedbackRemoved
        v-if="ready && removed.length > 0"
        :busy="busy"
        :locale="locale"
        :removed="removed"
        @block="ask('block', $event)"
      />
      <FeedbackBlocked
        v-if="ready && blocks.length > 0"
        :blocks="blocks"
        :busy="busy"
        :locale="locale"
        @unblock="panel.unblock($event)"
      />
    </InspectorPanel>

    <FeedbackReportDialog
      :locale="locale"
      :review-id="reporting"
      @close="reporting = null"
    />
    <ConfirmDialog
      :busy="busy"
      :cancel-label="publishCopy[locale].cancel"
      confirm-action="feedback-remove-confirm"
      :confirm-label="
        removing?.kind === 'block' ? copy.block : copy.delete
      "
      :description="
        removing?.kind === 'block' ? copy.blockBody : copy.deleteReceivedBody
      "
      destructive
      :error="removeError"
      :open="removing !== null"
      :title="
        removing?.kind === 'block'
          ? copy.blockTitle(removing.review.reviewerName)
          : copy.deleteTitle
      "
      @cancel="removing = null"
      @confirm="confirmRemove"
    />
  </div>
</template>
