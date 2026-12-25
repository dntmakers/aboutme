<script setup lang="ts">
import { computed, ref, watch } from 'vue';

import HeldWorkNotice from '@/components/app/HeldWorkNotice.vue';
import { Button, buttonVariants } from '@/components/ui/button';
import {
  Dialog,
  DialogContent,
  DialogDescription,
  DialogFooter,
  DialogHeader,
  DialogTitle,
} from '@/components/ui/dialog';
import { editorShellCopy } from '../../../i18n/editor-shell';
import type { Locale } from '../../../i18n/locale';
import { publishCopy } from '../../../i18n/publish';
import { sharedReviewCopy } from '../../../i18n/shared-review';

const REPORT_ADDRESS = 'danny@aboutme.vn';

const props = defineProps<{
  readonly reviewId: string | null;
  readonly locale: Locale;
}>();
const emit = defineEmits<{ close: [] }>();

const copy = computed(() => sharedReviewCopy[props.locale]);
const copied = ref(false);
const mail = computed(() => `mailto:${REPORT_ADDRESS}?subject=${
  encodeURIComponent(`Report feedback: ${props.reviewId ?? ''}`)}`);

watch(() => props.reviewId, () => {
  copied.value = false;
});

async function copyId(): Promise<void> {
  try {
    await navigator.clipboard.writeText(props.reviewId ?? '');
    copied.value = true;
  } catch {
    copied.value = false;
  }
}
</script>

<template>
  <Dialog
    :open="reviewId !== null"
    @update:open="(open) => { if (!open) emit('close'); }"
  >
    <DialogContent
      :close-label="editorShellCopy[locale].close"
    >
      <DialogHeader>
        <DialogTitle>{{ copy.reportTitle }}</DialogTitle>
        <DialogDescription>{{ copy.reportBody }}</DialogDescription>
        <HeldWorkNotice />
      </DialogHeader>
      <div class="grid gap-1">
        <span class="text-sm font-medium">{{ copy.reportId }}</span>
        <code
          class="select-all break-all rounded-md bg-surface-mist px-3 py-2
            text-sm"
          data-report-id
        >{{ reviewId }}</code>
      </div>
      <p
        class="sr-only"
        role="status"
      >
        {{ copied ? publishCopy[locale].copied : '' }}
      </p>
      <DialogFooter>
        <Button
          data-action="feedback-copy-id"
          type="button"
          variant="outline"
          @click="copyId"
        >
          {{ copied ? publishCopy[locale].copied : copy.copyId }}
        </Button>
        <a
          :class="buttonVariants()"
          data-action="feedback-email"
          :href="mail"
        >{{ copy.openEmail }}</a>
      </DialogFooter>
    </DialogContent>
  </Dialog>
</template>
