<script setup lang="ts">
import { Plus } from '@lucide/vue';
import { computed, nextTick, ref, watch } from 'vue';

import ConfirmDialog from '@/components/app/ConfirmDialog.vue';
import PageHeader from '@/components/app/PageHeader.vue';
import StatusBanner from '@/components/app/StatusBanner.vue';
import { projectName } from '@/components/projects/projectDocument';
import TrackAddToProjectDialog
  from '@/components/tracks/TrackAddToProjectDialog.vue';
import TrackDeleteDialog from '@/components/tracks/TrackDeleteDialog.vue';
import TrackEntryDialog from '@/components/tracks/TrackEntryDialog.vue';
import TrackFilters from '@/components/tracks/TrackFilters.vue';
import TrackList from '@/components/tracks/TrackList.vue';
import TrackToProjectDialog
  from '@/components/tracks/TrackToProjectDialog.vue';
import { ENTRY_LIMIT, type TrackEntry }
  from '@/components/tracks/trackDocument';
import {
  hasTrackFilters,
  isCanonicalTrackQuery,
  parseTrackQuery,
  trackRouteQuery,
  type TrackFilterValues,
} from '@/components/tracks/trackQuery';
import { Button } from '@/components/ui/button';
import { Skeleton } from '@/components/ui/skeleton';
import { useTrackProjects } from '@/composables/useTrackProjects';
import { useLeaveGuard } from '@/composables/useUnsavedNavigationGuard';
import {
  useTrackDelete,
  useTrackEditor,
  useTrackList,
  type TrackStatus,
} from '@/composables/useTracks';
import { workspaceTitles } from '@/i18n/meta';
import { projectsCopy } from '@/i18n/projects';
import { tracksCopy } from '@/i18n/tracks';
import { signedOutRedirect } from '@/utils/returnPath';
import { knowledgePath } from '../../../knowledge/paths';

const locale = useRouteLocale();
const copy = computed(() => tracksCopy[locale.value]);
useHead({ title: computed(() => workspaceTitles[locale.value].tracks) });

const route = useRoute();
const router = useRouter();
const auth = useAuth();
const now = ref(useNow());
const filters = computed(() => parseTrackQuery(route.query));
const list = useTrackList(filters);
const projects = useTrackProjects(list);
const status = ref('');
const filterBar = ref<InstanceType<typeof TrackFilters> | null>(null);
const editor = useTrackEditor(list, onStatus);
const remover = useTrackDelete(list, onStatus);
const starting = ref<TrackEntry | null>(null);
const adding = ref<TrackEntry | null>(null);
const leaving = ref<((leave: boolean) => void) | null>(null);
let returnId: string | null = null;
let afterDelete: string | null = null;
let deleting: string | null = null;

const projectList = computed(() => projects.library.value.map((project) => ({
  id: project.id,
  name: projectName(project).trim() || projectsCopy[locale.value].untitled,
})));
const projectNames = computed(() =>
  new Map(projectList.value.map((item) => [item.id, item.name])));
const atLimit = computed(() => (list.total.value ?? 0) >= ENTRY_LIMIT);
const suggestions = computed(() => list.technologies.value);
const hasEntries = computed(() => (list.total.value ?? 0) > 0);

function replaceFilters(next: TrackFilterValues): void {
  void router.replace({ path: '/app/tracks', query: trackRouteQuery(next) });
}

function clearFilters(): void {
  filterBar.value?.clearSearch();
  replaceFilters({});
}

watch(() => route.query, (query) => {
  if (route.path === '/app/tracks' && !isCanonicalTrackQuery(query)) {
    replaceFilters(parseTrackQuery(query));
  }
}, { immediate: true });
watch([() => projects.loaded.value, () => filters.value.projectId], () => {
  const id = filters.value.projectId;
  if (
    projects.loaded.value
    && id !== undefined
    && !projects.library.value.some((project) => project.id === id)
  ) {
    replaceFilters({ ...filters.value, projectId: undefined });
  }
});
watch(() => auth.authState.value, (state, previous) => {
  if (state === 'authenticated') {
    void projects.load();
  } else if (
    state === 'anonymous'
    && previous === 'authenticated'
    && !editor.dirty.value
  ) {
    void navigateTo(signedOutRedirect(route.fullPath));
  }
}, { immediate: true });

useLeaveGuard(
  () => editor.dirty.value,
  () => new Promise<boolean>((resolve) => {
    leaving.value = resolve;
  }),
);

function answerLeave(leave: boolean): void {
  const resolve = leaving.value;
  leaving.value = null;
  resolve?.(leave);
}

function onStatus(next: TrackStatus): void {
  status.value = {
    'saved': copy.value.saved,
    'saved-outside': copy.value.savedOutside,
    'deleted': copy.value.deleted,
    'gone': copy.value.gone,
  }[next];
}

function focusLater(...selectors: string[]): void {
  void nextTick(() => setTimeout(() => {
    for (const selector of selectors) {
      const element = document.querySelector<HTMLElement>(selector);
      if (element !== null) {
        element.focus();
        return;
      }
    }
  }));
}

const NEW_ENTRY = [
  '[data-testid="new-entry"]', '[data-testid="new-entry-empty"]',
];

function titleSelector(id: string): string {
  return `[data-track-title="${CSS.escape(id)}"]`;
}

function openEditor(entry: TrackEntry | null): void {
  status.value = '';
  returnId = entry?.id ?? null;
  now.value = useNow();
  editor.show(entry);
}

function editorClosed(): void {
  focusLater(
    ...(returnId === null ? [] : [titleSelector(returnId)]), ...NEW_ENTRY);
}

function requestDelete(entry: TrackEntry): void {
  status.value = '';
  const entries = list.entries.value;
  const index = entries.findIndex((item) => item.id === entry.id);
  afterDelete = (entries[index + 1] ?? entries[index - 1])?.id ?? null;
  deleting = entry.id;
  remover.request(entry);
}

function deleteCancelled(): void {
  if (editor.open.value || deleting === null) return;
  focusLater(`[data-track-actions="${CSS.escape(deleting)}"]`, ...NEW_ENTRY);
}

function deleted(): void {
  if (editor.open.value) editor.close();
  focusLater(
    ...(afterDelete === null ? [] : [titleSelector(afterDelete)]),
    ...NEW_ENTRY,
  );
}

function openStart(entry: TrackEntry): void {
  status.value = '';
  returnId = entry.id;
  projects.reset();
  void projects.load();
  starting.value = entry;
}

function openAdd(entry: TrackEntry): void {
  status.value = '';
  returnId = entry.id;
  projects.reset();
  void projects.load();
  void projects.loadResumes();
  adding.value = entry;
}

function closeProjectDialog(): void {
  starting.value = null;
  adding.value = null;
  if (returnId !== null) {
    focusLater(`[data-track-actions="${CSS.escape(returnId)}"]`, ...NEW_ENTRY);
  }
}

function linked(name: string): void {
  status.value = copy.value.added(
    name.trim() || projectsCopy[locale.value].untitled);
}

async function linkAgain(): Promise<void> {
  const name = await projects.linkAgain();
  if (name !== null) linked(name);
}

async function showMore(): Promise<void> {
  const first = await list.showMore();
  const next = first ?? (list.nextCursor.value === null
    ? list.entries.value.at(-1)?.id
    : undefined);
  if (next !== undefined) focusLater(titleSelector(next));
}
</script>

<template>
  <main
    class="mx-auto w-full max-w-[78rem] space-y-4 px-4 pt-6 pb-10 sm:space-y-6
      sm:py-12"
    data-testid="tracks-page"
  >
    <div class="space-y-1 sm:space-y-2">
      <PageHeader
        :title="copy.title"
        class="flex-wrap items-center gap-x-2 gap-y-1 sm:gap-x-4"
        title-id="tracks-title"
      >
        <template #actions>
          <span
            v-if="list.total.value !== null"
            class="text-xs leading-normal text-muted-foreground tabular-nums
              sm:text-sm"
            data-testid="track-count"
          >{{ copy.count(list.total.value, ENTRY_LIMIT) }}</span>
          <Skeleton
            v-else-if="list.view.value !== 'unavailable'"
            class="h-4 w-24"
          />
          <Button
            :disabled="atLimit || list.view.value !== 'ready'"
            class="pointer-coarse:h-11"
            data-testid="new-entry"
            type="button"
            @click="openEditor(null)"
          >
            <Plus aria-hidden="true" />
            {{ copy.newEntry }}
          </Button>
        </template>
      </PageHeader>
      <p class="text-sm text-muted-foreground sm:text-base">
        {{ copy.lead }}
      </p>
    </div>
    <p
      v-if="atLimit"
      class="text-sm text-muted-foreground"
      data-testid="track-limit"
      role="status"
    >
      {{ copy.limitReached(ENTRY_LIMIT) }}
    </p>

    <TrackFilters
      v-if="hasEntries"
      ref="filterBar"
      :copy="copy"
      :filters="filters"
      :locale="locale"
      :projects="projectList"
      :technologies="list.technologies.value"
      @change="replaceFilters"
    />

    <StatusBanner
      v-if="projects.unlinked.value !== null"
      kind="error"
      testid="track-unlinked"
    >
      <p>
        {{ projects.unlinked.value.kind === 'created'
          ? copy.startLinkFailed(projects.unlinked.value.name)
          : copy.addLinkFailed }}
      </p>
      <Button
        :disabled="projects.busy.value"
        class="mt-2 pointer-coarse:h-11"
        data-action="track-link-again"
        size="sm"
        type="button"
        variant="outline"
        @click="linkAgain"
      >
        {{ copy.linkAgain }}
      </Button>
    </StatusBanner>
    <p
      :class="status === '' && 'sr-only'"
      class="text-sm text-muted-foreground"
      data-testid="track-status"
      role="status"
    >
      {{ status }}
    </p>

    <TrackList
      :article-path="knowledgePath('keep-a-record', locale)"
      :copy="copy"
      :entries="list.entries.value"
      :filtered="hasEntries && hasTrackFilters(filters)"
      :loading-more="list.loadingMore.value"
      :locale="locale"
      :more="list.nextCursor.value !== null"
      :more-failed="list.moreFailed.value"
      :no-projects="projects.loaded.value
        && projects.library.value.length === 0"
      :project-limit="projects.atLimit.value"
      :project-names="projectNames"
      :view="list.view.value"
      @add="openAdd"
      @clear="clearFilters"
      @create="openEditor(null)"
      @edit="openEditor"
      @remove="requestDelete"
      @retry="list.retry()"
      @show-more="showMore"
      @start="openStart"
    />

    <TrackEntryDialog
      :copy="copy"
      :editor="editor"
      :locale="locale"
      :now="now"
      :projects="projectList"
      :suggestions="suggestions"
      @closed="editorClosed"
      @remove="requestDelete"
    />
    <TrackDeleteDialog
      :controller="remover"
      :copy="copy"
      @cancel="deleteCancelled"
      @deleted="deleted"
    />
    <TrackToProjectDialog
      :controller="projects"
      :copy="copy"
      :entry="starting"
      :locale="locale"
      @close="closeProjectDialog"
    />
    <TrackAddToProjectDialog
      :controller="projects"
      :copy="copy"
      :entry="adding"
      :locale="locale"
      @close="closeProjectDialog"
      @linked="linked"
    />
    <ConfirmDialog
      :cancel-label="copy.keepEditing"
      :confirm-label="copy.discard"
      :open="leaving !== null"
      :title="copy.discardTitle"
      destructive
      @cancel="answerLeave(false)"
      @confirm="answerLeave(true)"
    />
  </main>
</template>
