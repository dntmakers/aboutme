<script setup lang="ts">
import { Bot, Ellipsis, FolderOpen } from '@lucide/vue';
import { computed } from 'vue';

import IconButton from '@/components/app/IconButton.vue';
import { Badge } from '@/components/ui/badge';
import {
  DropdownMenu,
  DropdownMenuContent,
  DropdownMenuItem,
  DropdownMenuTrigger,
} from '@/components/ui/dropdown-menu';
import { PROJECT_LIMIT } from '@/components/projects/projectDocument';
import type { Locale } from '@/i18n/locale';
import type { TracksCopy } from '@/i18n/tracks';
import { dayOfMonth, shortDate, weekday } from './trackDates';
import { linkText, type TrackEntry } from './trackDocument';

const SHOWN_TECHNOLOGIES = 3;
const SHOWN_LINKS = 2;

const props = defineProps<{
  readonly entry: TrackEntry;
  readonly copy: TracksCopy;
  readonly locale: Locale;
  readonly projectName: string | undefined;
  readonly projectLimit: boolean;
  readonly noProjects: boolean;
}>();
const emit = defineEmits<{
  edit: [entry: TrackEntry];
  start: [entry: TrackEntry];
  add: [entry: TrackEntry];
  remove: [entry: TrackEntry];
}>();

const hiddenTechnologies = computed(() =>
  Math.max(0, props.entry.technologies.length - SHOWN_TECHNOLOGIES));
const hiddenLinks = computed(() =>
  Math.max(0, props.entry.links.length - SHOWN_LINKS));
const hasMeta = computed(() => props.entry.technologies.length > 0
  || props.entry.projectId !== null
  || props.entry.links.length > 0
  || props.entry.updatedBy === 'agent');
</script>

<template>
  <li
    :data-testid="`track-row-${entry.id}`"
    class="relative grid min-w-0 gap-1 p-4 pr-14
      sm:grid-cols-[3.5rem_minmax(0,1fr)] sm:gap-x-4 sm:p-5 sm:pr-16"
  >
    <time
      :datetime="entry.date"
      class="text-xs text-muted-foreground sm:row-span-2 sm:text-center"
      data-track-date
    >
      <span class="sm:hidden">
        {{ shortDate(entry.date, locale) }} · {{ weekday(entry.date, locale) }}
      </span>
      <span
        aria-hidden="true"
        class="block text-xl leading-[1.4] font-bold text-foreground
          max-sm:hidden"
      >{{ dayOfMonth(entry.date) }}</span>
      <span class="block max-sm:hidden">{{ weekday(entry.date, locale) }}</span>
    </time>
    <div class="min-w-0">
      <div class="flex min-w-0 items-center gap-2">
        <Badge
          class="shrink-0 border-transparent bg-surface-mist font-semibold
            text-foreground"
          data-track-kind
          variant="secondary"
        >
          {{ copy.kinds[entry.kind] }}
        </Badge>
        <h3 class="min-w-0 flex-1 text-base leading-[1.6] font-bold">
          <button
            :data-track-title="entry.id"
            aria-haspopup="dialog"
            class="-mt-[0.3em] block max-w-full truncate rounded-[var(--radius)]
              pt-[0.3em] text-left focus-visible:ring-2 focus-visible:ring-ring
              focus-visible:outline-none"
            type="button"
            @click="emit('edit', entry)"
          >
            {{ entry.title }}
          </button>
        </h3>
      </div>
      <p
        v-if="entry.body !== ''"
        class="-mt-[0.3em] line-clamp-2 pt-[0.3em] text-[15px] leading-normal
          break-words whitespace-pre-line text-muted-foreground"
        data-track-body
      >
        {{ entry.body }}
      </p>
      <div
        v-if="hasMeta"
        class="mt-2 flex min-w-0 flex-wrap items-center gap-2 text-sm"
        data-track-meta
      >
        <Badge
          v-for="name in entry.technologies.slice(0, SHOWN_TECHNOLOGIES)"
          :key="name"
          class="max-w-full"
          data-track-technology
          variant="outline"
        >
          <span class="truncate">{{ name }}</span>
        </Badge>
        <Badge
          v-if="hiddenTechnologies > 0"
          data-track-technology
          variant="outline"
        >
          {{ copy.moreTechnologies(hiddenTechnologies) }}
        </Badge>
        <NuxtLink
          v-if="entry.projectId !== null"
          :to="`/app/projects/${encodeURIComponent(entry.projectId)}`"
          class="inline-flex max-w-full items-center gap-1 rounded-full border
            border-border px-2 py-0.5 text-xs font-semibold hover:bg-accent
            pointer-coarse:min-h-11"
          data-track-project
        >
          <FolderOpen
            aria-hidden="true"
            class="size-3.5 shrink-0"
          />
          <span class="truncate">{{ projectName ?? copy.project }}</span>
        </NuxtLink>
        <a
          v-for="link in entry.links.slice(0, SHOWN_LINKS)"
          :key="link.url"
          :href="link.url"
          class="max-w-full truncate text-link underline
            pointer-coarse:inline-flex pointer-coarse:min-h-11
            pointer-coarse:items-center"
          data-track-link
          rel="noopener noreferrer nofollow"
          target="_blank"
        >{{ linkText(link) }}</a>
        <span
          v-if="hiddenLinks > 0"
          data-track-more-links
        >{{ copy.moreLinks(hiddenLinks) }}</span>
        <span
          v-if="entry.updatedBy === 'agent'"
          class="inline-flex items-center gap-1 text-xs text-muted-foreground"
          data-track-agent
        >
          <Bot
            aria-hidden="true"
            class="size-3.5"
          />
          {{ copy.byAssistant }}
        </span>
      </div>
    </div>
    <DropdownMenu>
      <DropdownMenuTrigger as-child>
        <IconButton
          :data-track-actions="entry.id"
          :label="copy.options(entry.title)"
          class="absolute top-3 right-3 pointer-coarse:size-11 sm:top-4"
          size="icon"
        >
          <Ellipsis aria-hidden="true" />
        </IconButton>
      </DropdownMenuTrigger>
      <DropdownMenuContent align="end">
        <DropdownMenuItem
          data-action="track-edit"
          @select="emit('edit', entry)"
        >
          {{ copy.edit }}
        </DropdownMenuItem>
        <DropdownMenuItem
          :disabled="projectLimit"
          data-action="track-start-project"
          @select="emit('start', entry)"
        >
          {{ projectLimit
            ? copy.projectLimit(PROJECT_LIMIT)
            : copy.startProject }}
        </DropdownMenuItem>
        <DropdownMenuItem
          :disabled="noProjects"
          data-action="track-add-project"
          @select="emit('add', entry)"
        >
          {{ noProjects ? copy.noProjects : copy.addToProject }}
        </DropdownMenuItem>
        <DropdownMenuItem
          class="text-destructive"
          data-action="track-delete"
          variant="destructive"
          @select="emit('remove', entry)"
        >
          {{ copy.delete }}
        </DropdownMenuItem>
      </DropdownMenuContent>
    </DropdownMenu>
  </li>
</template>
