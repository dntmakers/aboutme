<script setup lang="ts">
import {
  computed,
  onBeforeMount,
  ref,
  useId,
  watch,
} from 'vue';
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
import { Input } from '@/components/ui/input';
import { Label } from '@/components/ui/label';
import { cn } from '@/lib/utils';
import HeldWorkNotice from './HeldWorkNotice.vue';
import StatusBanner from './StatusBanner.vue';

const props = withDefaults(
  defineProps<{
    readonly open: boolean;
    readonly title: string;
    readonly description?: string;
    readonly confirmLabel: string;
    readonly cancelLabel?: string;
    readonly destructive?: boolean;
    readonly busy?: boolean;
    readonly busyLabel?: string;
    readonly error?: string;
    readonly confirmText?: string;
    readonly confirmInputLabel?: string;
    readonly confirmAction?: string;
    readonly cancelAction?: string;
    readonly class?: string;
  }>(),
  { cancelLabel: 'Cancel' },
);
const emit = defineEmits<{ confirm: []; cancel: [] }>();
const typed = ref('');
const confirmId = `confirm-${useId()}`;
const confirmButton = ref<{ $el?: HTMLElement } | null>(null);
const cancelButton = ref<{ $el?: HTMLElement } | null>(null);
const opener = ref<HTMLElement | null>(null);
const restorePending = ref(false);
const inputLabel = computed(
  () => props.confirmInputLabel ?? `Type ${props.confirmText ?? ''} to confirm`,
);
const canConfirm = computed(
  () =>
    !props.busy
    && (props.confirmText === undefined || typed.value === props.confirmText),
);
function captureOpener(): void {
  if (typeof document === 'undefined') return;
  const active = document.activeElement;
  opener.value = active instanceof HTMLElement ? active : null;
}
function restoreOpener(): void {
  const element = opener.value;
  const closing = Boolean(element?.closest(
    '[data-slot="dialog-content"][data-state="closed"]'));
  if (!element?.isConnected || closing) {
    restorePending.value = false;
    return;
  }
  element.focus();
  restorePending.value = document.activeElement !== element;
}
onBeforeMount(() => {
  if (props.open) captureOpener();
});
watch(
  () => props.open,
  (open, wasOpen) => {
    if (open && !wasOpen) captureOpener();
    if (!open) typed.value = '';
  },
);
watch(
  () => props.busy,
  (busy, wasBusy) => {
    if (!busy && wasBusy && !props.open && restorePending.value) {
      restoreOpener();
    }
  },
  { flush: 'post' },
);
function onOpenChange(open: boolean): void {
  if (!open && !props.busy) emit('cancel');
}
function onOpenAutoFocus(event: Event): void {
  event.preventDefault();
  (props.destructive ? cancelButton.value : confirmButton.value)?.$el?.focus();
}
function onCloseAutoFocus(event: Event): void {
  event.preventDefault();
  restoreOpener();
}
function onEscape(event: Event): void {
  if (props.busy) event.preventDefault();
}
</script>

<template>
  <AlertDialog
    :open="open"
    @update:open="onOpenChange"
  >
    <AlertDialogContent
      :class="cn(props.class)"
      :aria-busy="busy || undefined"
      v-bind="description === undefined
        ? { 'aria-describedby': undefined }
        : {}"
      @close-auto-focus="onCloseAutoFocus"
      @escape-key-down="onEscape"
      @open-auto-focus="onOpenAutoFocus"
    >
      <AlertDialogHeader>
        <AlertDialogTitle>{{ title }}</AlertDialogTitle>
      </AlertDialogHeader>
      <AlertDialogBody>
        <AlertDialogIntro>
          <AlertDialogDescription v-if="description !== undefined">
            {{ description }}
          </AlertDialogDescription>
          <div
            v-if="$slots['header-actions']"
            class="flex justify-center sm:justify-start"
          >
            <slot name="header-actions" />
          </div>
          <HeldWorkNotice />
        </AlertDialogIntro>
        <StatusBanner
          v-if="error !== undefined"
          kind="error"
        >
          {{ error }}
          <slot name="error-action" />
        </StatusBanner>
        <div
          v-if="confirmText !== undefined"
          class="grid gap-1.5"
        >
          <Label :for="confirmId">{{ inputLabel }}</Label>
          <Input
            :id="confirmId"
            v-model="typed"
            autocomplete="off"
            :disabled="busy"
          />
        </div>
      </AlertDialogBody>
      <AlertDialogFooter>
        <Button
          ref="cancelButton"
          class="pointer-coarse:min-h-11"
          :data-action="cancelAction"
          :disabled="busy"
          type="button"
          variant="outline"
          @click="emit('cancel')"
        >
          {{ cancelLabel }}
        </Button>
        <Button
          ref="confirmButton"
          class="pointer-coarse:min-h-11"
          :data-action="confirmAction"
          :disabled="!canConfirm"
          type="button"
          :variant="destructive ? 'destructive' : 'default'"
          @click="emit('confirm')"
        >
          {{ busy && busyLabel !== undefined ? busyLabel : confirmLabel }}
        </Button>
      </AlertDialogFooter>
    </AlertDialogContent>
  </AlertDialog>
</template>
