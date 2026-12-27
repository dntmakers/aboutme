<script setup lang="ts">
import { ref } from 'vue';

import HeldWorkNotice from '@/components/app/HeldWorkNotice.vue';
import {
  AlertDialog,
  AlertDialogBody,
  AlertDialogContent,
  AlertDialogDescription,
  AlertDialogFooter,
  AlertDialogHeader,
  AlertDialogIntro,
  AlertDialogTitle,
} from '@/components/ui/alert-dialog';
import { Button } from '@/components/ui/button';

defineProps<{
  readonly open: boolean;
  readonly title: string;
  readonly question: string;
  readonly linkLabel: string;
  readonly addLabel: string;
  readonly cancelLabel: string;
}>();
const emit = defineEmits<{ link: []; add: []; cancel: [] }>();

const linkButton = ref<{ $el?: HTMLElement } | null>(null);

function onOpenAutoFocus(event: Event): void {
  event.preventDefault();
  linkButton.value?.$el?.focus();
}

function onOpenChange(open: boolean): void {
  if (!open) emit('cancel');
}
</script>

<template>
  <AlertDialog
    :open="open"
    @update:open="onOpenChange"
  >
    <AlertDialogContent @open-auto-focus="onOpenAutoFocus">
      <AlertDialogHeader>
        <AlertDialogTitle>{{ title }}</AlertDialogTitle>
      </AlertDialogHeader>
      <AlertDialogBody>
        <AlertDialogIntro>
          <AlertDialogDescription class="break-words">
            {{ question }}
          </AlertDialogDescription>
          <HeldWorkNotice />
        </AlertDialogIntro>
      </AlertDialogBody>
      <AlertDialogFooter>
        <Button
          data-action="cancel-duplicate-entry"
          type="button"
          variant="ghost"
          @click="emit('cancel')"
        >
          {{ cancelLabel }}
        </Button>
        <Button
          data-action="add-duplicate-entry"
          type="button"
          variant="outline"
          @click="emit('add')"
        >
          {{ addLabel }}
        </Button>
        <Button
          ref="linkButton"
          data-action="link-duplicate-entry"
          type="button"
          @click="emit('link')"
        >
          {{ linkLabel }}
        </Button>
      </AlertDialogFooter>
    </AlertDialogContent>
  </AlertDialog>
</template>
