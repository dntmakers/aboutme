<script setup lang="ts">
import { computed } from 'vue';

import ConfirmDialog from '@/components/app/ConfirmDialog.vue';
import OpenSignIn from '@/components/app/OpenSignIn.vue';
import type { TrackDeleteController } from '@/composables/useTracks';
import type { TracksCopy } from '@/i18n/tracks';

const props = defineProps<{
  readonly controller: TrackDeleteController;
  readonly copy: TracksCopy;
}>();
const emit = defineEmits<{ deleted: [id: string]; cancel: [] }>();

const target = computed(() => props.controller.target.value);
const error = computed(() => {
  switch (props.controller.error.value) {
    case 'changed-elsewhere': return props.copy.changedElsewhere;
    case 'try-again': return props.copy.tryAgain;
    case 'session-lost': return props.copy.sessionLost;
    default: return undefined;
  }
});

async function confirm(): Promise<void> {
  const id = await props.controller.confirm();
  if (id !== null) emit('deleted', id);
}

function cancel(): void {
  props.controller.cancel();
  emit('cancel');
}
</script>

<template>
  <ConfirmDialog
    :busy="controller.busy.value"
    :cancel-label="copy.cancel"
    :confirm-label="copy.deleteEntry"
    :description="copy.deleteBody(target?.title ?? '')"
    :error="error"
    :open="target !== null"
    :title="copy.deleteTitle"
    cancel-action="track-delete-cancel"
    confirm-action="track-delete-confirm"
    destructive
    @cancel="cancel"
    @confirm="confirm"
  >
    <template #error-action>
      <OpenSignIn v-if="controller.error.value === 'session-lost'" />
    </template>
  </ConfirmDialog>
</template>
