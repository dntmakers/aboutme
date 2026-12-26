<script setup lang="ts">
import { computed } from 'vue';

import { Button } from '@/components/ui/button';
import type { ResultBanner } from '../../../editor/proposalState';
import { editorProposalsCopy } from '../../../i18n/editor-proposals';
import StatusBanner from '../../app/StatusBanner.vue';
import { resultText } from './proposalFormat';

defineProps<{
  readonly banner: ResultBanner;
  readonly publicLink: string | null;
}>();
const emit = defineEmits<{ 'open-history': [] }>();
const { locale } = useLocale();
const copy = computed(() => editorProposalsCopy[locale.value]);
</script>

<template>
  <StatusBanner
    :key="banner.id"
    data-proposals-banner
    :kind="banner.kind === 'gone' ? 'error' : 'success'"
    :role="banner.kind === 'gone' ? 'alert' : 'group'"
  >
    {{ resultText(banner, publicLink, locale) }}
    <Button
      v-if="banner.kind === 'accepted'"
      class="mt-2 flex w-fit pointer-coarse:h-11"
      data-action="proposal-open-history"
      size="sm"
      type="button"
      variant="outline"
      @click="emit('open-history')"
    >
      {{ copy.openHistory }}
    </Button>
  </StatusBanner>
</template>
