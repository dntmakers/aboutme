<script setup lang="ts">
import { Ellipsis, Plus } from '@lucide/vue';
import { nextTick, ref, watch } from 'vue';

import IconButton from '@/components/app/IconButton.vue';
import PageHeader from '@/components/app/PageHeader.vue';
import { shellGutters } from '@/components/app/shellGutters';
import StateMark from '@/components/app/StateMark.vue';
import { Button } from '@/components/ui/button';
import {
  DropdownMenu,
  DropdownMenuContent,
  DropdownMenuItem,
  DropdownMenuTrigger,
} from '@/components/ui/dropdown-menu';
import { twinTarget } from '../../../editor/languageTwin';
import type { ResumeSummary } from '../../../editor/resumeApi';
import {
  RESUME_CAP,
  type ResumeCardSaveState,
} from '../../../composables/useResumeList';
import ResumePendingMark from './ResumePendingMark.vue';
import { languageTwinCopy } from '@/i18n/language-twin';
import { resumeCreateCopy } from '@/i18n/resume-create';
import { resumeListCopy } from '@/i18n/resume-list';
import { sharedReviewCopy } from '@/i18n/shared-review';
import { formatRelativeTime } from '../../../utils/relativeTime';
import { useNow } from '../../../composables/useNow';

const props = withDefaults(
  defineProps<{
    items: readonly ResumeSummary[];
    busyIds: readonly string[];
    removalFocusId: string | null;
    removalFocusVersion: number;
    saveStates?: Readonly<Record<string, ResumeCardSaveState>>;
    newFeedback?: Readonly<Record<string, number>>;
    now?: Date;
  }>(),
  { now: undefined, newFeedback: () => ({}), saveStates: () => ({}) },
);
const emit = defineEmits<{
  create: [];
  otherLanguage: [item: ResumeSummary];
  rename: [item: ResumeSummary];
  remove: [item: ResumeSummary];
  retry: [id: string];
}>();
const root = ref<HTMLElement | null>(null);
const now = props.now ?? useNow();
const locale = useRouteLocale();
const copy = computed(() => resumeListCopy[locale.value]);
const feedbackCopy = computed(() => sharedReviewCopy[locale.value]);
const twinCopy = computed(() => languageTwinCopy[locale.value]);
const atCap = computed(() => props.items.length >= RESUME_CAP);

function pendingCount(item: ResumeSummary): number {
  return item.pendingChangeCount ?? 0;
}

function twinMenu(lng: string): string {
  const target = twinTarget(lng);
  if (target === null) return '';
  return twinCopy.value.action[target];
}

function focusMenuTrigger(id: string): void {
  const selector
    = `[data-testid="resume-row-${CSS.escape(id)}"]`
      + ' [data-resume-actions]';
  (
    root.value?.querySelector<HTMLElement>(selector)
    ?? document.querySelector<HTMLElement>(selector)
  )?.focus();
}

function onMenuOpen(id: string, open: boolean): void {
  if (!open) void nextTick(() => focusMenuTrigger(id));
}

watch(
  () => props.removalFocusVersion,
  () => {
    void nextTick(() => {
      const selector
        = props.removalFocusId === null
          ? '[data-testid="create-resume"]'
          : `[data-testid="resume-row-${CSS.escape(props.removalFocusId)}"]`
            + ' [data-resume-actions]';
      (
        root.value?.querySelector<HTMLElement>(selector)
        ?? document.querySelector<HTMLElement>(selector)
      )?.focus();
    });
  },
);
</script>

<template>
  <section
    ref="root"
    aria-labelledby="resume-list-title"
    :class="shellGutters"
    class="w-full space-y-8 py-10 sm:py-12"
    data-testid="resume-list"
  >
    <PageHeader
      :title="copy.title"
      actions-class="max-[22.5rem]:w-full max-[22.5rem]:justify-between"
      class="flex-wrap items-center gap-y-1"
      title-id="resume-list-title"
    >
      <template #actions>
        <span
          class="text-sm whitespace-nowrap text-muted-foreground tabular-nums"
          data-testid="resume-count"
        >{{ copy.count(items.length, RESUME_CAP) }}</span>
        <Button
          :aria-describedby="atCap ? 'resume-limit' : undefined"
          data-testid="create-resume"
          :disabled="atCap"
          size="lg"
          type="button"
          @click="emit('create')"
        >
          <Plus aria-hidden="true" />
          {{ copy.create }}
        </Button>
      </template>
    </PageHeader>
    <p
      v-if="atCap"
      id="resume-limit"
      class="-mt-6 text-sm text-muted-foreground"
      data-testid="resume-limit"
    >
      {{ resumeCreateCopy[locale].cap(RESUME_CAP) }}
    </p>
    <ul
      :aria-label="copy.listLabel"
      class="grid gap-6 md:grid-cols-3 md:gap-8"
    >
      <li
        v-for="item in items"
        :key="item.id"
        :data-testid="`resume-row-${item.id}`"
        class="sheet paper-surface relative flex min-h-40 flex-col
          rounded-[var(--radius-sheet)] shadow-[var(--shadow-paper)]
          transition-transform duration-200 ease-out hover:-translate-y-1
          motion-reduce:transition-none motion-reduce:hover:translate-y-0"
      >
        <NuxtLink
          :to="`/app/resumes/${encodeURIComponent(item.id)}`"
          class="sheet-face block p-6 pb-3 -outline-offset-4
            after:absolute after:inset-0"
          data-sheet-link
        >
          <span class="block pr-8 text-lg font-semibold">{{ item.title }}</span>
          <time
            class="block text-xs tabular-nums text-paper-muted"
            :datetime="item.updatedAt"
          >
            {{ copy.updated(formatRelativeTime(item.updatedAt, now, locale)) }}
          </time>
        </NuxtLink>
        <ResumePendingMark
          v-if="pendingCount(item) > 0"
          :id="item.id"
          :count="pendingCount(item)"
          :title="item.title"
        />
        <NuxtLink
          v-if="(newFeedback[item.id] ?? 0) > 0"
          class="relative z-10 mx-6 flex min-h-10 items-center self-start
            text-sm font-semibold underline-offset-4 hover:underline
            focus-visible:underline pointer-coarse:min-h-11"
          data-new-feedback
          :to="`/app/resumes/${encodeURIComponent(item.id)}?panel=feedback`"
        >
          {{ feedbackCopy.cardNew(newFeedback[item.id]!) }}
        </NuxtLink>
        <span
          class="relative z-10 mt-auto block px-6 pb-5"
          :class="{
            'pointer-events-none': saveStates[item.id] !== 'rename-held'
              && (!item.live || !item.slug),
          }"
        >
          <StateMark
            v-if="saveStates[item.id] === 'saving'"
            state="saving"
          />
          <span
            v-else-if="saveStates[item.id] === 'rename-held'"
            class="flex flex-wrap items-center gap-2 text-sm text-destructive"
            data-rename-held
            role="alert"
          >
            {{ copy.renameHeld }}
            <Button
              data-action="retry-rename"
              size="sm"
              type="button"
              variant="outline"
              @click="emit('retry', item.id)"
            >
              {{ copy.tryAgain }}
            </Button>
          </span>
          <StateMark
            v-else-if="item.live && item.slug"
            state="public"
            :link="`/${item.slug}`"
            wrap
          />
          <StateMark
            v-else
            state="draft"
          />
        </span>
        <DropdownMenu @update:open="onMenuOpen(item.id, $event)">
          <DropdownMenuTrigger as-child>
            <IconButton
              class="absolute top-3 right-3 z-10"
              :disabled="busyIds.includes(item.id)"
              :label="copy.moreActions(item.title)"
              data-resume-actions
              size="icon-sm"
            >
              <Ellipsis aria-hidden="true" />
            </IconButton>
          </DropdownMenuTrigger>
          <DropdownMenuContent align="end">
            <DropdownMenuItem
              v-if="twinTarget(item.lng) !== null"
              data-testid="create-other-language"
              :disabled="atCap"
              @select="emit('otherLanguage', item)"
            >
              <span class="grid">
                <span>{{ twinMenu(item.lng) }}</span>
                <span
                  v-if="atCap"
                  class="text-xs"
                >{{ copy.atCap(RESUME_CAP) }}</span>
              </span>
            </DropdownMenuItem>
            <DropdownMenuItem
              :aria-label="copy.rename(item.title)"
              @select="emit('rename', item)"
            >
              {{ copy.renameAction }}
            </DropdownMenuItem>
            <DropdownMenuItem
              class="text-destructive"
              :aria-label="copy.delete(item.title)"
              variant="destructive"
              @select="emit('remove', item)"
            >
              {{ copy.deleteAction }}
            </DropdownMenuItem>
          </DropdownMenuContent>
        </DropdownMenu>
      </li>
      <li
        v-for="n in Math.max(0, RESUME_CAP - items.length)"
        :key="`slot-${n}`"
        :data-testid="`resume-slot-${n}`"
        class="sheet sheet--empty flex min-h-40 flex-col justify-center
          gap-1 rounded-[var(--radius-sheet)] border-2 border-dashed
          border-control bg-transparent p-6 text-sm text-muted-foreground"
      >
        <template v-if="items.length === 0 && n === 1">
          <span
            class="text-foreground"
            role="status"
          >{{ copy.empty }}</span>
          <span>{{ copy.emptyHelp }}</span>
        </template>
        <span v-else>{{ copy.emptySlot }}</span>
      </li>
    </ul>
  </section>
</template>
