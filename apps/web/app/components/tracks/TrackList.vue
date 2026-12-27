<script setup lang="ts">
import { Plus } from '@lucide/vue';
import { computed } from 'vue';

import StatusBanner from '@/components/app/StatusBanner.vue';
import { Button } from '@/components/ui/button';
import { Skeleton } from '@/components/ui/skeleton';
import type { TrackListView } from '@/composables/useTracks';
import type { Locale } from '@/i18n/locale';
import type { TracksCopy } from '@/i18n/tracks';
import { monthHeading, monthKey } from './trackDates';
import type { TrackEntry } from './trackDocument';
import TrackEntryRow from './TrackEntryRow.vue';

const props = defineProps<{
  readonly view: TrackListView;
  readonly entries: readonly TrackEntry[];
  readonly copy: TracksCopy;
  readonly locale: Locale;
  readonly filtered: boolean;
  readonly refreshing: boolean;
  readonly more: boolean;
  readonly loadingMore: boolean;
  readonly moreFailed: boolean;
  readonly projectNames: ReadonlyMap<string, string>;
  readonly projectLimit: boolean;
  readonly noProjects: boolean;
  readonly articlePath?: string;
}>();
const emit = defineEmits<{
  create: [];
  clear: [];
  retry: [];
  showMore: [];
  edit: [entry: TrackEntry];
  start: [entry: TrackEntry];
  add: [entry: TrackEntry];
  remove: [entry: TrackEntry];
}>();

const waiting = computed(() => props.view === 'waiting-auth'
  || props.view === 'loading'
  || (props.view === 'ready' && props.refreshing
    && props.entries.length === 0));

const months = computed(() => {
  const groups: { key: string; entries: TrackEntry[] }[] = [];
  for (const entry of props.entries) {
    const key = monthKey(entry.date);
    const last = groups.at(-1);
    if (last?.key === key) last.entries.push(entry);
    else groups.push({ key, entries: [entry] });
  }
  return groups;
});
</script>

<template>
  <div
    v-if="waiting"
    class="divide-y divide-hairline rounded-[var(--radius-card)] border
      border-border bg-card"
    data-testid="tracks-loading"
    role="status"
  >
    <span class="sr-only">{{ copy.loading }}</span>
    <div
      v-for="row in 3"
      :key="row"
      class="grid gap-2 p-4 sm:p-5"
    >
      <Skeleton class="h-4 w-2/5" />
      <Skeleton class="h-3 w-3/5" />
    </div>
  </div>
  <StatusBanner
    v-else-if="view === 'unavailable'"
    kind="error"
    testid="tracks-unavailable"
  >
    <p>{{ copy.loadFailed }}</p>
    <Button
      class="mt-2 pointer-coarse:h-11"
      data-action="tracks-retry"
      size="sm"
      type="button"
      variant="outline"
      @click="emit('retry')"
    >
      {{ copy.retry }}
    </Button>
  </StatusBanner>
  <div
    v-else-if="entries.length === 0 && filtered"
    class="rounded-[var(--radius-card)] border border-border bg-card p-8
      text-center"
    data-testid="tracks-no-match"
  >
    <p role="status">
      {{ copy.noMatch }}
    </p>
    <Button
      class="mt-4 pointer-coarse:h-11"
      data-action="tracks-clear"
      type="button"
      variant="outline"
      @click="emit('clear')"
    >
      {{ copy.clearFilters }}
    </Button>
  </div>
  <div
    v-else-if="entries.length === 0 && !more"
    class="rounded-[var(--radius-card)] border border-border bg-card p-8
      text-center"
    data-testid="tracks-empty"
  >
    <p
      class="font-medium"
      role="status"
    >
      {{ copy.empty }}
    </p>
    <p class="mt-1 text-muted-foreground">
      {{ copy.emptyLead }}
    </p>
    <Button
      class="mt-4 pointer-coarse:h-11"
      data-testid="new-entry-empty"
      type="button"
      @click="emit('create')"
    >
      <Plus aria-hidden="true" />
      {{ copy.newEntry }}
    </Button>
    <p
      v-if="articlePath !== undefined"
      class="mt-3"
    >
      <NuxtLink
        :to="articlePath"
        class="text-link underline pointer-coarse:inline-flex
          pointer-coarse:min-h-11 pointer-coarse:items-center"
        data-testid="tracks-article"
      >
        {{ copy.readArticle }}
      </NuxtLink>
    </p>
  </div>
  <div
    v-else
    class="grid gap-6 sm:gap-8"
    data-testid="track-list"
  >
    <section
      v-for="month in months"
      :key="month.key"
      :aria-labelledby="`tracks-${month.key}`"
    >
      <h2
        :id="`tracks-${month.key}`"
        class="mb-2 text-xl leading-[1.4] font-bold sm:mb-3"
      >
        {{ monthHeading(month.key, locale) }}
      </h2>
      <ul
        :aria-label="copy.listLabel(monthHeading(month.key, locale))"
        class="divide-y divide-hairline rounded-[var(--radius-card)] border
          border-border bg-card"
      >
        <TrackEntryRow
          v-for="entry in month.entries"
          :key="entry.id"
          :copy="copy"
          :entry="entry"
          :locale="locale"
          :no-projects="noProjects"
          :project-limit="projectLimit"
          :project-name="entry.projectId === null
            ? undefined
            : projectNames.get(entry.projectId)"
          @add="emit('add', $event)"
          @edit="emit('edit', $event)"
          @remove="emit('remove', $event)"
          @start="emit('start', $event)"
        />
      </ul>
    </section>
    <StatusBanner
      v-if="moreFailed"
      kind="error"
      testid="tracks-more-failed"
    >
      {{ copy.loadFailed }}
    </StatusBanner>
    <div
      v-if="more"
      class="-mt-2 flex justify-center"
    >
      <Button
        :aria-disabled="loadingMore || undefined"
        class="aria-disabled:opacity-50 pointer-coarse:h-11"
        data-action="tracks-more"
        type="button"
        variant="outline"
        @click="emit('showMore')"
      >
        {{ loadingMore ? copy.loading : copy.showMore }}
      </Button>
    </div>
  </div>
</template>
