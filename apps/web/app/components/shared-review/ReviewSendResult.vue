<script setup lang="ts">
import { computed } from 'vue';

import HeldWorkNotice from '@/components/app/HeldWorkNotice.vue';
import StatusBanner from '@/components/app/StatusBanner.vue';
import { Button } from '@/components/ui/button';
import type { ReviewBanner } from '../../composables/useSharedReview';
import type { Locale } from '../../i18n/locale';
import { sharedReviewCopy } from '../../i18n/shared-review';
import { shellCopy } from '../../i18n/shell';

export type SendResult = Exclude<
  ReviewBanner,
  'sent' | 'updated' | 'fixErrors'
>;

const props = defineProps<{
  readonly result: SendResult;
  readonly locale: Locale;
}>();
const emit = defineEmits<{ loadSaved: []; keepMine: [] }>();

const copy = computed(() => sharedReviewCopy[props.locale]);
</script>

<template>
  <HeldWorkNotice v-if="result === 'accountChanged'" />
  <StatusBanner
    v-else
    :data-banner="result"
    focus-on-mount
    kind="error"
  >
    {{ copy[result] }}
    <span
      v-if="result === 'changed'"
      class="mt-2 flex flex-wrap gap-2"
    >
      <Button
        class="pointer-coarse:min-h-11"
        data-action="review-load-saved"
        size="sm"
        type="button"
        variant="outline"
        @click="emit('loadSaved')"
      >{{ copy.loadSaved }}</Button>
      <Button
        class="pointer-coarse:min-h-11"
        data-action="review-keep-mine"
        size="sm"
        type="button"
        variant="outline"
        @click="emit('keepMine')"
      >{{ copy.keepMine }}</Button>
    </span>
    <NuxtLink
      v-else-if="result === 'accountFull'"
      class="underline underline-offset-4"
      to="/app/reviews"
    >{{ copy.written }}</NuxtLink>
    <a
      v-else-if="result === 'sessionEnded'"
      class="underline underline-offset-4"
      data-action="review-sign-in"
      href="/login"
      rel="noopener noreferrer"
      target="_blank"
    >{{ shellCopy[locale].signIn }}</a>
  </StatusBanner>
</template>
