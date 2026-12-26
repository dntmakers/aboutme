<script setup lang="ts">
import { computed, onMounted, ref, shallowRef, watch } from 'vue';

import StatusBanner from '@/components/app/StatusBanner.vue';
import { Button } from '@/components/ui/button';
import { Skeleton } from '@/components/ui/skeleton';
import { fullDate } from '@/components/tracks/trackDates';
import type { TrackEntry } from '@/components/tracks/trackDocument';
import { createTracksApi } from '@/composables/tracksApi';
import { useAccountChanged } from '@/composables/useAuth';
import { useDisposed } from '@/composables/useProjects';
import type { Locale } from '@/i18n/locale';
import { tracksCopy } from '@/i18n/tracks';

const SHOWN = 5;

const props = defineProps<{
  readonly projectId: string;
  readonly locale: Locale;
}>();

const api = createTracksApi();
const copy = computed(() => tracksCopy[props.locale]);
const state = ref<'loading' | 'ready' | 'failed'>('loading');
const entries = shallowRef<readonly TrackEntry[]>([]);
const accountChanged = useAccountChanged();
const disposed = useDisposed();
let reads = 0;

async function load(): Promise<void> {
  if (accountChanged.value) return;
  const mine = ++reads;
  state.value = 'loading';
  const result = await api.list({ projectId: props.projectId, limit: SHOWN });
  if (disposed.value || mine !== reads) return;
  if (accountChanged.value || result.kind !== 'ok') {
    state.value = 'failed';
    return;
  }
  entries.value = result.value.entries.slice(0, SHOWN);
  state.value = 'ready';
}

onMounted(() => void load());
watch(() => props.projectId, () => void load());
</script>

<template>
  <section
    aria-labelledby="project-tracks-title"
    class="grid gap-3 border-t py-8"
    data-testid="project-tracks"
  >
    <h2
      id="project-tracks-title"
      class="text-lg font-bold"
    >
      {{ copy.relatedTitle }}
    </h2>
    <div
      v-if="state === 'loading'"
      role="status"
    >
      <span class="sr-only">{{ copy.loading }}</span>
      <Skeleton class="h-4 w-3/5" />
    </div>
    <StatusBanner
      v-else-if="state === 'failed'"
      kind="error"
      testid="project-tracks-failed"
    >
      <p>{{ copy.relatedFailed }}</p>
      <Button
        class="mt-2 pointer-coarse:h-11"
        data-action="project-tracks-retry"
        size="sm"
        type="button"
        variant="outline"
        @click="load"
      >
        {{ copy.retry }}
      </Button>
    </StatusBanner>
    <p
      v-else-if="entries.length === 0"
      class="text-sm text-muted-foreground"
    >
      {{ copy.noRelated }}
    </p>
    <ul
      v-else
      class="grid gap-2"
    >
      <li
        v-for="entry in entries"
        :key="entry.id"
        class="flex min-w-0 flex-wrap items-baseline gap-x-3"
        data-project-track
      >
        <time
          :datetime="entry.date"
          class="shrink-0 text-sm text-muted-foreground tabular-nums"
        >{{ fullDate(entry.date, locale) }}</time>
        <span class="min-w-0 break-words">{{ entry.title }}</span>
      </li>
    </ul>
    <NuxtLink
      v-if="state === 'ready' && entries.length > 0"
      :to="{ path: '/app/tracks', query: { projectId } }"
      class="justify-self-start text-sm text-link underline
        pointer-coarse:inline-flex pointer-coarse:min-h-11
        pointer-coarse:items-center"
      data-testid="project-tracks-all"
    >
      {{ copy.seeAll }}
    </NuxtLink>
  </section>
</template>
