<script setup lang="ts">
import { ListFilter, Search } from '@lucide/vue';
import { useMediaQuery } from '@vueuse/core';
import { computed, nextTick, onBeforeUnmount, ref, watch } from 'vue';

import ActiveFilters from '@/components/app/ActiveFilters.vue';
import FilterSheet from '@/components/app/FilterSheet.vue';
import SelectField from '@/components/app/SelectField.vue';
import { Button } from '@/components/ui/button';
import { Input } from '@/components/ui/input';
import {
  NativeSelect,
  NativeSelectOption,
} from '@/components/ui/native-select';
import { Sheet, SheetTrigger } from '@/components/ui/sheet';
import { filterControls } from '@/i18n/filters';
import type { Locale } from '@/i18n/locale';
import type { TracksCopy } from '@/i18n/tracks';
import TrackKindControl from './TrackKindControl.vue';
import {
  SEARCH_LENGTH,
  type TrackFilterKey,
  type TrackFilterValues,
} from './trackQuery';

const SEARCH_DELAY_MS = 300;

const props = defineProps<{
  readonly filters: TrackFilterValues;
  readonly technologies: readonly string[];
  readonly projects: readonly { id: string; name: string }[];
  readonly copy: TracksCopy;
  readonly locale: Locale;
}>();
const emit = defineEmits<{ change: [filters: TrackFilterValues] }>();

const controls = computed(() => filterControls[props.locale]);
const search = ref(props.filters.q ?? '');
const sheetOpen = ref(false);
const openButton = ref<{ $el?: HTMLElement } | null>(null);
const wide = useMediaQuery('(width >= 1024px)');
let timer: ReturnType<typeof setTimeout> | undefined;

watch(wide, (isWide) => {
  if (isWide) sheetOpen.value = false;
});
watch(() => props.filters.q, (next) => {
  if ((next ?? '') !== search.value.trim()) search.value = next ?? '';
});
onBeforeUnmount(() => clearTimeout(timer));

const technologyOptions = computed(() => {
  const chosen = props.filters.technology;
  const known = chosen === undefined
    || props.technologies.includes(chosen);
  return known ? props.technologies : [chosen, ...props.technologies];
});
const chips = computed(() => {
  const { kind, technology, projectId } = props.filters;
  const project = props.projects.find((item) => item.id === projectId);
  return [
    ...(kind === undefined
      ? []
      : [{ kind: 'kind', label: props.copy.kinds[kind] }]),
    ...(technology === undefined
      ? []
      : [{ kind: 'technology', label: technology }]),
    ...(projectId === undefined
      ? []
      : [{ kind: 'projectId',
          label: project?.name ?? props.copy.projectFilter }]),
  ];
});

function set(key: TrackFilterKey, value: string | undefined): void {
  emit('change', { ...props.filters, [key]: value === '' ? undefined : value });
}

function commit(): void {
  clearTimeout(timer);
  const q = search.value.trim();
  if (q !== (props.filters.q ?? '')) set('q', q);
}

function onSearch(value: string | number): void {
  search.value = String(value);
  clearTimeout(timer);
  timer = setTimeout(commit, SEARCH_DELAY_MS);
}

function selected(event: Event): string {
  return (event.target as HTMLSelectElement).value;
}

function clearSheet(): void {
  emit('change', { q: props.filters.q });
}

function remove(key: string, last: boolean): void {
  set(key as TrackFilterKey, undefined);
  if (last) void nextTick(() => openButton.value?.$el?.focus());
}
</script>

<template>
  <Sheet v-model:open="sheetOpen">
    <div
      class="flex min-w-0 flex-wrap items-center gap-2"
      data-testid="tracks-filters"
    >
      <TrackKindControl
        :all-label="copy.allKinds"
        :kinds="copy.kinds"
        :label="copy.kindLabel"
        :model-value="filters.kind"
        class="mr-auto max-lg:hidden"
        @update:model-value="set('kind', $event)"
      />
      <label class="max-lg:hidden">
        <span class="sr-only">{{ copy.technologyFilter }}</span>
        <NativeSelect
          :model-value="filters.technology ?? ''"
          class="max-w-36"
          data-testid="tracks-technology"
          @change="set('technology', selected($event))"
        >
          <NativeSelectOption value="">
            {{ copy.allTechnologies }}
          </NativeSelectOption>
          <NativeSelectOption
            v-for="name in technologyOptions"
            :key="name"
            :value="name"
          >
            {{ name }}
          </NativeSelectOption>
        </NativeSelect>
      </label>
      <label class="max-lg:hidden">
        <span class="sr-only">{{ copy.projectFilter }}</span>
        <NativeSelect
          :model-value="filters.projectId ?? ''"
          class="max-w-36"
          data-testid="tracks-project"
          @change="set('projectId', selected($event))"
        >
          <NativeSelectOption value="">
            {{ copy.allProjects }}
          </NativeSelectOption>
          <NativeSelectOption
            v-for="project in projects"
            :key="project.id"
            :value="project.id"
          >
            {{ project.name }}
          </NativeSelectOption>
        </NativeSelect>
      </label>
      <form
        class="relative min-w-0 flex-1 lg:max-w-64 lg:min-w-40"
        role="search"
        @submit.prevent="commit"
      >
        <Search
          aria-hidden="true"
          class="pointer-events-none absolute top-1/2 left-3 size-4
            -translate-y-1/2 text-muted-foreground"
        />
        <Input
          :aria-label="copy.search"
          :maxlength="SEARCH_LENGTH"
          :model-value="search"
          :placeholder="copy.search"
          autocomplete="off"
          class="pl-9 pointer-coarse:h-11"
          data-testid="tracks-search"
          enterkeyhint="search"
          type="search"
          @update:model-value="onSearch"
        />
      </form>
      <SheetTrigger as-child>
        <Button
          ref="openButton"
          :aria-label="chips.length > 0
            ? controls.filtersActive(chips.length)
            : undefined"
          class="h-11 lg:hidden"
          data-action="tracks-filters-open"
          type="button"
          variant="outline"
        >
          <ListFilter aria-hidden="true" />
          {{ controls.filters }}
          <span
            v-if="chips.length > 0"
            aria-hidden="true"
            class="inline-flex h-[22px] min-w-[22px] items-center
              justify-center rounded-full bg-foreground px-1.5 text-xs
              font-bold text-background"
            data-testid="tracks-filters-badge"
          >{{ chips.length }}</span>
        </Button>
      </SheetTrigger>
    </div>
    <ActiveFilters
      v-if="chips.length > 0"
      :chips="chips"
      :copy="controls"
      class="mt-2 lg:hidden"
      prefix="tracks"
      @clear-all="clearSheet"
      @remove="remove"
    />
    <FilterSheet
      :announce-key="0"
      :copy="controls"
      :results-label="copy.showResults"
      prefix="tracks"
      status=""
      @clear="clearSheet"
    >
      <div class="grid gap-4">
        <TrackKindControl
          :all-label="copy.allKinds"
          :kinds="copy.kinds"
          :label="copy.kindLabel"
          :model-value="filters.kind"
          @update:model-value="set('kind', $event)"
        />
        <SelectField
          :label="copy.technologyFilter"
          :model-value="filters.technology ?? ''"
          :options="[
            { value: '', label: copy.allTechnologies },
            ...technologyOptions.map((name) => ({ value: name, label: name })),
          ]"
          @update:model-value="set('technology', $event)"
        />
        <SelectField
          :label="copy.projectFilter"
          :model-value="filters.projectId ?? ''"
          :options="[
            { value: '', label: copy.allProjects },
            ...projects.map((item) => ({ value: item.id, label: item.name })),
          ]"
          @update:model-value="set('projectId', $event)"
        />
      </div>
    </FilterSheet>
  </Sheet>
</template>
