<script setup lang="ts">
import { computed, ref, watch } from 'vue';

import HeldWorkNotice from '@/components/app/HeldWorkNotice.vue';
import { Button, buttonVariants } from '@/components/ui/button';
import {
  Dialog,
  DialogBody,
  DialogContent,
  DialogDescription,
  DialogFooter,
  DialogHeader,
  DialogIntro,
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
const copied = ref<'id' | 'address' | null>(null);
const copyLabels = computed(() => ({
  id: copied.value === 'id'
    ? publishCopy[props.locale].copied
    : copy.value.copyId,
  address: copied.value === 'address'
    ? publishCopy[props.locale].copied
    : copy.value.copyAddress,
}));
const mail = computed(() => `mailto:${REPORT_ADDRESS}?subject=${
  encodeURIComponent(`Report feedback: ${props.reviewId ?? ''}`)}`);

watch(() => props.reviewId, () => {
  copied.value = null;
});

async function copyText(kind: 'id' | 'address'): Promise<void> {
  try {
    await navigator.clipboard.writeText(
      kind === 'id' ? props.reviewId ?? '' : REPORT_ADDRESS,
    );
    copied.value = kind;
  } catch {
    copied.value = null;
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
      </DialogHeader>
      <DialogBody>
        <DialogIntro>
          <DialogDescription>{{ copy.reportBody }}</DialogDescription>
          <HeldWorkNotice />
        </DialogIntro>
        <dl class="grid gap-3">
          <div class="grid gap-1">
            <dt class="text-sm font-medium">
              {{ copy.reportTo }}
            </dt>
            <dd class="flex flex-wrap items-center gap-2">
              <span
                class="min-w-0 flex-1 basis-48 select-all break-all rounded-md
                  bg-surface-mist px-3 py-2 text-sm"
                data-report-address
              >{{ REPORT_ADDRESS }}</span>
              <Button
                class="pointer-coarse:min-h-11"
                data-action="feedback-copy-address"
                type="button"
                variant="outline"
                @click="copyText('address')"
              >
                {{ copyLabels.address }}
              </Button>
            </dd>
          </div>
          <div class="grid gap-1">
            <dt class="text-sm font-medium">
              {{ copy.reportId }}
            </dt>
            <dd class="flex flex-wrap items-center gap-2">
              <code
                class="min-w-0 flex-1 basis-48 select-all break-all rounded-md
                  bg-surface-mist px-3 py-2 text-sm"
                data-report-id
              >{{ reviewId }}</code>
              <Button
                class="pointer-coarse:min-h-11"
                data-action="feedback-copy-id"
                type="button"
                variant="outline"
                @click="copyText('id')"
              >
                {{ copyLabels.id }}
              </Button>
            </dd>
          </div>
        </dl>
        <p
          class="sr-only"
          role="status"
        >
          {{ copied === null ? '' : publishCopy[locale].copied }}
        </p>
      </DialogBody>
      <DialogFooter>
        <a
          :class="[buttonVariants(), 'pointer-coarse:min-h-11']"
          data-action="feedback-email"
          :href="mail"
        >{{ copy.openEmail }}</a>
      </DialogFooter>
    </DialogContent>
  </Dialog>
</template>
