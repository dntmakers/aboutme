<script setup lang="ts">
import { computed } from 'vue';

import type {
  EntrySnapshot,
  ProposalContext,
} from '../../../editor/proposals/types';
import { editorFieldsCopy } from '../../../i18n/editor-fields';
import { editorProposalsCopy } from '../../../i18n/editor-proposals';
import { entryFields, entryTitle, namedEntry } from './proposalFormat';
import ProposalRichText from './ProposalRichText.vue';

const props = defineProps<{
  readonly snapshot: EntrySnapshot;
  readonly context: ProposalContext;
  readonly open?: boolean;
}>();
const { locale } = useLocale();
const copy = computed(() => editorProposalsCopy[locale.value]);
const card = computed(() => editorFieldsCopy[locale.value].entryCard);
const title = computed(
  () => namedEntry(entryTitle(props.snapshot.entry), locale.value),
);
const fields = computed(
  () => entryFields(props.snapshot, props.context, locale.value),
);
</script>

<template>
  <details
    class="group/entry min-w-0 rounded-[10px] border border-border px-3
      py-2.5 text-sm"
    data-proposal-object
    :open="open"
  >
    <summary class="cursor-pointer [overflow-wrap:anywhere]">
      <bdi
        class="font-semibold"
        :lang="context.lng"
      >{{ title }}</bdi>
      <span
        class="ml-2 text-muted-foreground group-open/entry:hidden"
      >{{ copy.entryDetails }}</span>
    </summary>
    <p
      v-if="snapshot.entry.isHidden"
      class="mt-2 inline-block rounded-full bg-surface-mist px-2 text-xs
        font-semibold"
    >
      {{ card.hidden }}
    </p>
    <p
      v-if="snapshot.projectName"
      class="mt-2 text-muted-foreground"
    >
      {{ card.libraryMark }}: <bdi>{{ snapshot.projectName }}</bdi>
    </p>
    <dl class="mt-2 grid gap-2">
      <div
        v-for="field in fields"
        :key="field.key"
        :data-field="field.key"
      >
        <dt class="text-xs font-semibold text-muted-foreground">
          {{ field.label }}
        </dt>
        <dd
          class="[overflow-wrap:anywhere]"
          :lang="context.lng"
        >
          <ProposalRichText
            v-if="field.rich"
            :html="field.value"
          />
          <bdi v-else>{{ field.value }}</bdi>
        </dd>
      </div>
    </dl>
  </details>
</template>
