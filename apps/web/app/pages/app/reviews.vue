<script setup lang="ts">
import { nextTick } from 'vue';

import ConfirmDialog from '@/components/app/ConfirmDialog.vue';
import PageHeader from '@/components/app/PageHeader.vue';
import { shellGutters } from '@/components/app/shellGutters';
import StatusBanner from '@/components/app/StatusBanner.vue';
import WrittenReviewRow
  from '@/components/shared-review/WrittenReviewRow.vue';
import { Button } from '@/components/ui/button';
import { Skeleton } from '@/components/ui/skeleton';
import { followSession } from '@/composables/useProjects';
import { useWrittenReviews } from '@/composables/useWrittenReviews';
import { editorShellCopy } from '@/i18n/editor-shell';
import { publishCopy } from '@/i18n/publish';
import { sharedReviewCopy } from '@/i18n/shared-review';
import { pageTitle } from '@/i18n/meta';
import { signedOutRedirect } from '@/utils/returnPath';

const locale = useRouteLocale();
const copy = computed(() => sharedReviewCopy[locale.value]);
useHead({ title: computed(() => pageTitle(copy.value.written)) });

const auth = useAuth();
const list = useWrittenReviews({
  auth,
  onSignedOut: () => void navigateTo(signedOutRedirect('/app/reviews')),
});
const {
  view, items, details, deleting, deleteFailed, deleted, gone,
} = list;
const expanded = ref<ReadonlySet<string>>(new Set());
const pending = ref<string | null>(null);
const heading = ref<HTMLElement | null>(null);
const root = ref<HTMLElement | null>(null);

async function read(id: string): Promise<void> {
  await list.open(id);
  if (gone.value === null) return;
  await nextTick();
  root.value?.querySelector<HTMLElement>('[data-review-gone]')?.focus();
}

function toggle(id: string): void {
  const next = new Set(expanded.value);
  if (!next.delete(id)) {
    next.add(id);
    void read(id);
  }
  expanded.value = next;
}

async function remove(): Promise<void> {
  const id = pending.value;
  if (id === null || !(await list.remove(id))) return;
  pending.value = null;
  await nextTick();
  heading.value?.focus();
}

onMounted(() => {
  followSession(auth.authState, {
    waiting: () => {},
    signedIn: () => void list.load(),
    failed: () => {
      view.value = 'failed';
    },
    lost: () => {},
    kept: list.keep,
  });
});
</script>

<template>
  <main
    ref="root"
    :class="shellGutters"
    class="w-full space-y-6 py-10 sm:py-12"
    data-testid="reviews-page"
  >
    <div
      ref="heading"
      tabindex="-1"
    >
      <PageHeader
        :description="copy.writtenLead"
        :title="copy.written"
        title-id="reviews-title"
      />
    </div>
    <div
      v-if="view === 'loading'"
      class="grid gap-3"
      data-testid="reviews-loading"
      role="status"
    >
      <span class="sr-only">{{ copy.loading }}</span>
      <Skeleton
        v-for="row in 3"
        :key="row"
        class="h-16"
        data-reviews-skeleton
      />
    </div>
    <StatusBanner
      v-else-if="view === 'failed'"
      kind="error"
      testid="reviews-unavailable"
    >
      {{ copy.loadFailed }}
      <Button
        class="mt-2"
        data-action="reviews-retry"
        size="sm"
        type="button"
        variant="outline"
        @click="list.load()"
      >
        {{ editorShellCopy[locale].tryAgain }}
      </Button>
    </StatusBanner>
    <template v-else>
      <p
        v-if="gone !== null && items.length === 0"
        class="rounded-[var(--radius)] bg-surface-mist px-4 py-3 text-sm"
        data-review-gone
        tabindex="-1"
      >
        {{ copy.reviewGone }}
      </p>
      <div
        v-if="items.length === 0"
        class="rounded-[var(--radius-card)] border border-border bg-card p-8
          text-center"
        data-testid="reviews-empty"
      >
        <p class="font-medium">
          {{ copy.writtenEmptyTitle }}
        </p>
        <p class="mt-1 text-muted-foreground">
          {{ copy.writtenEmptyBody }}
        </p>
      </div>
      <ul
        v-else
        class="divide-y divide-hairline rounded-[var(--radius-card)] border
          border-border bg-card"
      >
        <template
          v-for="item in items"
          :key="item.id"
        >
          <li
            v-if="gone?.before === item.id"
            class="bg-surface-mist px-4 py-3 text-sm"
            data-review-gone
            tabindex="-1"
          >
            {{ copy.reviewGone }}
          </li>
          <WrittenReviewRow
            :detail="details[item.id]"
            :expanded="expanded.has(item.id)"
            :item="item"
            :locale="locale"
            @delete="pending = item.id"
            @retry="read(item.id)"
            @toggle="toggle(item.id)"
          />
        </template>
        <li
          v-if="gone !== null && gone.before === null"
          class="rounded-b-[var(--radius-card)] bg-surface-mist px-4 py-3
            text-sm"
          data-review-gone
          tabindex="-1"
        >
          {{ copy.reviewGone }}
        </li>
      </ul>
    </template>
    <p
      aria-live="polite"
      class="sr-only"
      role="status"
    >
      {{ deleted ? copy.deleted : '' }}
    </p>
    <ConfirmDialog
      :busy="deleting !== null"
      :cancel-label="publishCopy[locale].cancel"
      confirm-action="written-delete-confirm"
      :confirm-label="copy.delete"
      :description="copy.deleteOwnBody"
      destructive
      :error="deleteFailed ? copy.actionFailed : undefined"
      :open="pending !== null"
      :title="copy.deleteTitle"
      @cancel="pending = null"
      @confirm="remove"
    />
  </main>
</template>
