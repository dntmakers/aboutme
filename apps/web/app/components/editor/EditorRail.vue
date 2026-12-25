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
import WaitingBadge from './proposals/WaitingBadge.vue';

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

const railButtonClass
  = 'size-11 max-[72rem]:@max-[27.5rem]:w-10 rounded-full '
    + 'text-muted-foreground hover:text-foreground '
    + 'aria-pressed:bg-foreground aria-pressed:text-background';
</script>

<template>
  <aside
    class="editor-app-rail @container col-start-1 row-start-2 border-r
      border-border bg-background max-[72rem]:col-start-2 max-[72rem]:z-20
      max-[72rem]:h-14 max-[72rem]:border-r-0 max-[72rem]:border-b
      max-[42rem]:col-start-1
      max-[72rem]:data-[narrow-active=false]:pointer-events-none
      max-[72rem]:data-[narrow-active=false]:invisible
      max-[72rem]:data-[narrow-active=false]:opacity-0"
    :aria-label="copy.editorTools"
    :data-narrow-active="narrowActive"
    data-region="app-rail"
    role="toolbar"
  >
    <div
      class="flex h-full flex-col items-center gap-2 p-2 max-[72rem]:flex-row
        max-[72rem]:px-3 max-[72rem]:py-0 max-[72rem]:@max-[27.5rem]:gap-1
        max-[72rem]:@max-[23.5rem]:gap-0 max-[72rem]:@max-[23.5rem]:px-0"
      data-rail-tools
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
        <WaitingBadge
          v-if="pending > 0"
          class="absolute top-0.5 right-0.5"
          :count="pending"
          data-proposals-badge
        />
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
    </div>
  </aside>
  <span
    v-if="changeReview"
    aria-live="polite"
    class="sr-only"
    data-rail-status
    role="status"
  >{{ announcement }}</span>
</template>
