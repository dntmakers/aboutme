<script setup lang="ts">
import HeldWorkNotice from './HeldWorkNotice.vue';
import { useMutationObserver } from '@vueuse/core';
import { ref } from 'vue';
import { Button } from '@/components/ui/button';
import {
  Dialog,
  DialogContent,
  DialogDescription,
  DialogFooter,
  DialogHeader,
  DialogTitle,
} from '@/components/ui/dialog';
import { cn } from '@/lib/utils';

const props = withDefaults(
  defineProps<{
    readonly open: boolean;
    readonly title: string;
    readonly description?: string;
    readonly submitLabel: string;
    readonly cancelLabel?: string;
    readonly closeLabel?: string;
    readonly busy?: boolean;
    readonly submitDisabled?: boolean;
    readonly restoreFocus?: boolean;
    readonly showCloseButton?: boolean;
    readonly submitAction?: string;
    readonly cancelAction?: string;
    readonly class?: string;
  }>(),
  {
    cancelLabel: 'Cancel',
    closeLabel: 'Close',
    restoreFocus: true,
    showCloseButton: true,
  },
);
const emit = defineEmits<{ submit: []; cancel: [] }>();
const form = ref<HTMLFormElement | null>(null);
function onSubmit(): void {
  if (!props.busy) emit('submit');
}
function onOpenChange(open: boolean): void {
  if (!open && !props.busy) emit('cancel');
}
let lastFocused: HTMLElement | null = null;

function firstEnabled(): HTMLElement | null {
  return form.value?.querySelector<HTMLElement>(
    ':is(input:not([type="hidden"]), select, textarea, button)'
    + ':not(:disabled)',
  ) ?? null;
}
function onOpenAutoFocus(event: Event): void {
  lastFocused = null;
  const first = firstEnabled();
  if (first === null) return;
  event.preventDefault();
  first.focus();
}
function onFocusIn(event: FocusEvent): void {
  if (event.target instanceof HTMLElement) lastFocused = event.target;
}
function keepFocus(): void {
  const dialog = form.value?.closest<HTMLElement>(
    '[data-slot="dialog-content"]');
  if (!props.open || !dialog) return;
  const active = document.activeElement;
  const lost = active === null || active === document.body
    || active === dialog || active.matches(':disabled');
  if (!lost) return;
  const last = lastFocused?.isConnected && !lastFocused.matches(':disabled')
    ? lastFocused
    : null;
  (last ?? firstEnabled() ?? dialog).focus();
}
useMutationObserver(form, keepFocus, {
  attributes: true,
  attributeFilter: ['disabled'],
  childList: true,
  subtree: true,
});
function onCloseAutoFocus(event: Event): void {
  if (!props.restoreFocus) event.preventDefault();
}
</script>

<template>
  <Dialog
    :open="open"
    @update:open="onOpenChange"
  >
    <DialogContent
      :class="cn('max-h-[calc(100dvh-2rem)] overflow-y-auto', props.class)"
      :close-label="closeLabel"
      :show-close-button="showCloseButton && !busy"
      @close-auto-focus="onCloseAutoFocus"
      @open-auto-focus="onOpenAutoFocus"
    >
      <DialogHeader>
        <DialogTitle>{{ title }}</DialogTitle>
        <DialogDescription v-if="description">
          {{
            description
          }}
        </DialogDescription>
        <div
          v-if="$slots['header-actions']"
          class="flex justify-center sm:justify-start"
        >
          <slot name="header-actions" />
        </div>
        <HeldWorkNotice />
      </DialogHeader>
      <form
        ref="form"
        class="grid gap-4 [&_[data-slot=native-select-wrapper]]:w-full"
        novalidate
        @focusin="onFocusIn"
        @submit.prevent="onSubmit"
      >
        <slot />
        <DialogFooter class="mt-2">
          <slot name="footer">
            <Button
              :data-action="cancelAction"
              :disabled="busy"
              type="button"
              variant="outline"
              @click="emit('cancel')"
            >
              {{ cancelLabel }}
            </Button>
            <Button
              :data-action="submitAction"
              :disabled="busy || submitDisabled"
              type="submit"
            >
              {{ submitLabel }}
            </Button>
          </slot>
        </DialogFooter>
      </form>
    </DialogContent>
  </Dialog>
</template>
