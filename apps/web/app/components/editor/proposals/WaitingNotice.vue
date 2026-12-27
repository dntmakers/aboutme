<script setup lang="ts">
import { computed, inject } from 'vue';

import { Button } from '@/components/ui/button';
import { WaitingNoticesKey } from '../../../editor/proposals/waiting';
import { editorProposalsCopy } from '../../../i18n/editor-proposals';

const props = defineProps<{ readonly entryId?: string }>();
const { locale } = useLocale();
const copy = computed(() => editorProposalsCopy[locale.value]);
const notices = inject(WaitingNoticesKey, undefined);
const changeId = computed(() => {
  const places = notices?.places.value;
  return (props.entryId === undefined
    ? places?.personal
    : places?.entries.get(props.entryId)) ?? null;
});
</script>

<template>
  <div
    v-if="changeId !== null"
    class="rounded-[10px] bg-surface-mist px-3 py-2.5 text-sm"
    data-waiting-notice
  >
    <p>
      {{ entryId === undefined ? copy.personalWaiting : copy.entryWaiting }}
    </p>
    <Button
      class="h-auto min-h-6 px-0 text-left whitespace-normal
        pointer-coarse:min-h-11"
      data-action="show-waiting-change"
      size="sm"
      type="button"
      variant="link"
      @click="notices?.show(changeId)"
    >
      {{ copy.showChange }}
    </Button>
  </div>
</template>
