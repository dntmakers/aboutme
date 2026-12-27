<script setup lang="ts">
import { computed } from 'vue';

import { richTextMarks } from '../../../editor/proposalMarks';
import { editorProposalsCopy } from '../../../i18n/editor-proposals';
import { sanitizeRichText } from '../../../utils/sanitizeRichText';
import ProposalRichText from './ProposalRichText.vue';
import ProposalValuePair from './ProposalValuePair.vue';

const props = defineProps<{
  readonly current: string | null;
  readonly proposed: string | null;
  readonly lang: string;
  readonly proposedOnly?: boolean;
}>();
const { locale } = useLocale();
const copy = computed(() => editorProposalsCopy[locale.value]);
const marks = computed(() => {
  if (props.proposedOnly || !import.meta.client) return undefined;
  return richTextMarks(
    sanitizeRichText(props.current ?? ''),
    sanitizeRichText(props.proposed ?? ''),
  );
});
const summary = computed(() => {
  const value = marks.value;
  if (value === undefined || value.skipped) return undefined;
  return copy.value.blockSummary(value.changed, value.added, value.removed);
});
</script>

<template>
  <ProposalValuePair
    :lang="lang"
    :proposed-only="proposedOnly"
    :skipped="marks?.skipped === true"
    :summary="summary"
  >
    <template #current>
      <span
        v-if="!current"
        class="text-muted-foreground"
      >{{ copy.empty }}</span>
      <ProposalRichText
        v-else
        :marked="marks?.current"
      />
    </template>
    <template #proposed>
      <span
        v-if="!proposed"
        class="text-muted-foreground"
      >{{ copy.empty }}</span>
      <ProposalRichText
        v-else
        :html="proposed"
        :marked="marks?.proposed"
      />
    </template>
  </ProposalValuePair>
</template>
