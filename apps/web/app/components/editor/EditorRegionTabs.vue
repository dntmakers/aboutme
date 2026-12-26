<script setup lang="ts">
import { computed } from 'vue';
import { Button } from '@/components/ui/button';
import { editorProposalsCopy } from '../../i18n/editor-proposals';
import { editorShellCopy } from '../../i18n/editor-shell';
import WaitingBadge from './proposals/WaitingBadge.vue';

const props = defineProps<{ readonly waiting?: number }>();
const region = defineModel<'editor' | 'preview'>({ required: true });
const { locale } = useLocale();
const copy = computed(() => editorShellCopy[locale.value]);
const tabs = computed(() => [
  { region: 'editor', action: 'show-editor', label: copy.value.edit },
  { region: 'preview', action: 'show-preview', label: copy.value.preview },
] as const);
const waitingShown = computed(
  () => region.value === 'preview' && (props.waiting ?? 0) > 0,
);
const waitingName = computed(
  () => editorProposalsCopy[locale.value].countName(props.waiting ?? 0),
);
</script>

<template>
  <div
    :aria-label="copy.editorView"
    class="fixed inset-x-0 bottom-0 z-40 grid grid-cols-2 gap-1 border-t
      border-border bg-background p-2
      pb-[calc(0.5rem+env(safe-area-inset-bottom))] min-[72rem]:hidden"
    role="tablist"
  >
    <Button
      v-for="tab in tabs"
      :key="tab.region"
      :aria-pressed="region === tab.region"
      :aria-selected="region === tab.region"
      class="rounded-full font-semibold text-muted-foreground
        aria-selected:bg-foreground aria-selected:font-bold
        aria-selected:text-background"
      :data-action="tab.action"
      role="tab"
      type="button"
      variant="ghost"
      @click="region = tab.region"
    >
      {{ tab.label }}
      <template v-if="waitingShown && tab.region === 'editor'">
        <WaitingBadge
          :count="waiting ?? 0"
          data-tab-waiting
        />
        <span class="sr-only">, {{ waitingName }}</span>
      </template>
    </Button>
  </div>
</template>
