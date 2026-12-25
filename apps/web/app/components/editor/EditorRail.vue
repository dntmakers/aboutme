<script setup lang="ts">
import {
  FileDiff,
  FileText,
  History as HistoryIcon,
  Image,
  LayoutList,
  Palette,
  Sparkles,
} from '@lucide/vue';
import { computed } from 'vue';

import { editorProposalsCopy } from '../../i18n/editor-proposals';
import { editorShellCopy } from '../../i18n/editor-shell';
import IconButton from '../app/IconButton.vue';
import FeedbackTool from './feedback/FeedbackTool.vue';

type RailTool
  = | 'personal'
    | 'section'
    | 'structure'
    | 'customization'
    | 'templates'
    | 'photo'
    | 'feedback'
    | 'history'
    | 'proposals';

const BADGE_LIMIT = 9;

const props = withDefaults(
  defineProps<{
    readonly resumeId: string;
    readonly active: RailTool;
    readonly narrowActive: boolean;
    readonly changeReview?: boolean;
    readonly pending?: number;
    readonly announcement?: string;
  }>(),
  { changeReview: false, pending: 0, announcement: '' },
);
const emit = defineEmits<{
  'select': [
    kind: Exclude<RailTool, 'section' | 'history' | 'proposals'>,
  ];
  'open-history': [];
  'open-proposals': [];
}>();

const { locale } = useLocale();
const copy = computed(() => editorShellCopy[locale.value]);
const proposalsLabel = computed(() => props.pending > 0
  ? editorProposalsCopy[locale.value].toolName(props.pending)
  : copy.value.proposals);
const badge = computed(() => props.pending > BADGE_LIMIT
  ? `${BADGE_LIMIT}+`
  : String(props.pending));

const railButtonClass
  = 'size-11 max-[27.5rem]:w-10 rounded-full text-muted-foreground '
    + 'hover:text-foreground '
    + 'aria-pressed:bg-foreground aria-pressed:text-background';
</script>

<template>
  <aside
    class="editor-app-rail col-start-1 row-start-2 flex flex-col items-center
      gap-2 max-[27.5rem]:gap-1 max-[23.5rem]:gap-0 max-[23.5rem]:px-0
      border-r border-border bg-background p-2
      max-[72rem]:col-start-2
      max-[72rem]:z-20 max-[72rem]:h-14 max-[72rem]:flex-row
      max-[72rem]:border-b max-[72rem]:border-r-0 max-[72rem]:px-3
      max-[72rem]:py-0 max-[42rem]:col-start-1
      max-[72rem]:data-[narrow-active=false]:pointer-events-none
      max-[72rem]:data-[narrow-active=false]:invisible
      max-[72rem]:data-[narrow-active=false]:opacity-0"
    :aria-label="copy.editorTools"
    :data-narrow-active="narrowActive"
    data-region="app-rail"
    role="toolbar"
  >
    <IconButton
      :class="railButtonClass"
      data-action="open-document"
      :pressed="active === 'personal' || active === 'section'"
      :label="copy.document"
      @click="emit('select', 'personal')"
    >
      <FileText
        :size="20"
        aria-hidden="true"
      />
    </IconButton>
    <IconButton
      :class="railButtonClass"
      data-action="open-structure"
      :pressed="active === 'structure'"
      :label="copy.structure"
      @click="emit('select', 'structure')"
    >
      <LayoutList
        :size="20"
        aria-hidden="true"
      />
    </IconButton>
    <IconButton
      :class="railButtonClass"
      data-action="open-design"
      :pressed="active === 'customization'"
      :label="copy.design"
      @click="emit('select', 'customization')"
    >
      <Palette
        :size="20"
        aria-hidden="true"
      />
    </IconButton>
    <IconButton
      :class="railButtonClass"
      data-action="open-templates"
      :pressed="active === 'templates'"
      :label="copy.templates"
      @click="emit('select', 'templates')"
    >
      <Sparkles
        :size="20"
        aria-hidden="true"
      />
    </IconButton>
    <IconButton
      :class="railButtonClass"
      data-action="open-photo"
      :pressed="active === 'photo'"
      :label="copy.photo"
      @click="emit('select', 'photo')"
    >
      <Image
        :size="20"
        aria-hidden="true"
      />
    </IconButton>
    <FeedbackTool
      :class="railButtonClass"
      :pressed="active === 'feedback'"
      :resume-id="resumeId"
      @open="emit('select', 'feedback')"
    />
    <span class="flex-1" />
    <IconButton
      v-if="changeReview"
      :class="`${railButtonClass} relative`"
      data-action="open-proposals"
      :pressed="active === 'proposals'"
      :label="proposalsLabel"
      @click="emit('open-proposals')"
    >
      <FileDiff
        :size="20"
        aria-hidden="true"
      />
      <span
        v-if="pending > 0"
        aria-hidden="true"
        class="absolute top-0.5 right-0.5 inline-flex h-[18px] min-w-[18px]
          items-center justify-center rounded-full border
          border-coin-edge bg-coin px-1 text-[11px]
          font-bold text-coin-ink"
        data-proposals-badge
      >{{ badge }}</span>
    </IconButton>
    <IconButton
      :class="railButtonClass"
      data-action="open-history"
      :pressed="active === 'history'"
      :label="copy.history"
      @click="emit('open-history')"
    >
      <HistoryIcon
        :size="20"
        aria-hidden="true"
      />
    </IconButton>
    <span
      v-if="changeReview"
      aria-live="polite"
      class="sr-only"
      data-rail-status
      role="status"
    >{{ announcement }}</span>
  </aside>
</template>
