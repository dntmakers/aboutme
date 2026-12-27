<script setup lang="ts">
import ConfirmDialog from './ConfirmDialog.vue';
import HeldWorkNotice from './HeldWorkNotice.vue';
import { useMutationObserver } from '@vueuse/core';
import { computed, ref, useId, watch } from 'vue';
import { Button } from '@/components/ui/button';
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
import { useHeldWork } from '@/composables/useUnsavedNavigationGuard';
import { shellCopy } from '@/i18n/shell';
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
    readonly submitNote?: string;
    readonly actionsInRow?: boolean;
    readonly unsaved?: boolean;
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
const fields = ref<HTMLElement | null>(null);
const noteId = useId();
const { locale } = useLocale();
const copy = computed(() => shellCopy[locale.value]);
const asking = ref(false);
useHeldWork(() => props.open && props.unsaved);
watch(() => props.open, () => {
  asking.value = false;
});
function requestCancel(): void {
  if (props.busy) return;
  if (props.unsaved) asking.value = true;
  else emit('cancel');
}
function discard(): void {
  asking.value = false;
  emit('cancel');
}
function onSubmit(): void {
  if (!props.busy) emit('submit');
}
function onOpenChange(open: boolean): void {
  if (!open) requestCancel();
}
let lastFocused: HTMLElement | null = null;

function firstEnabled(): HTMLElement | null {
  const control = ':is(input:not([type="hidden"]), select, textarea, button)'
    + ':not(:disabled)';
  return fields.value?.querySelector<HTMLElement>(control)
    ?? form.value?.querySelector<HTMLElement>(
      `[data-testid="dialog-actions"] ${control}`)
    ?? null;
}
function onOpenAutoFocus(event: Event): void {
  lastFocused = null;
  const first = firstEnabled();
  if (first === null) return;
  event.preventDefault();
  first.focus({ preventScroll: true });
  first.scrollIntoView({ block: 'nearest' });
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
      :class="props.class"
      :close-label="closeLabel"
      :show-close-button="showCloseButton && !busy"
      @close-auto-focus="onCloseAutoFocus"
      @open-auto-focus="onOpenAutoFocus"
    >
      <DialogHeader>
        <DialogTitle>{{ title }}</DialogTitle>
      </DialogHeader>
      <form
        ref="form"
        class="flex min-h-0 flex-auto flex-col
          [@media(height<26rem)]:shrink-0"
        novalidate
        @focusin="onFocusIn"
        @submit.prevent="onSubmit"
      >
        <DialogBody>
          <DialogIntro>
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
          </DialogIntro>
          <div
            ref="fields"
            class="grid gap-4 empty:hidden
              [&_[data-slot=native-select-wrapper]]:w-full"
            data-testid="dialog-fields"
          >
            <slot />
          </div>
        </DialogBody>
        <div
          class="shrink-0"
          data-testid="dialog-actions"
        >
          <p
            v-if="submitNote !== undefined"
            :id="noteId"
            class="px-6 pt-3 text-sm"
            data-testid="dialog-submit-note"
          >
            {{ submitNote }}
          </p>
          <DialogFooter
            :class="cn(
              submitNote !== undefined && 'pt-2',
              actionsInRow
                && 'flex-row flex-wrap *:grow *:basis-auto sm:*:grow-0',
            )"
          >
            <slot
              name="footer"
              :cancel="requestCancel"
              :note-id="submitNote === undefined ? undefined : noteId"
            >
              <Button
                class="pointer-coarse:min-h-11"
                :data-action="cancelAction"
                :disabled="busy"
                type="button"
                variant="outline"
                @click="requestCancel"
              >
                {{ cancelLabel }}
              </Button>
              <Button
                class="aria-disabled:opacity-50 pointer-coarse:min-h-11"
                :aria-describedby="submitNote === undefined
                  ? undefined
                  : noteId"
                :aria-disabled="submitNote !== undefined || undefined"
                :data-action="submitAction"
                :disabled="busy || submitDisabled"
                type="submit"
              >
                {{ submitLabel }}
              </Button>
            </slot>
          </DialogFooter>
        </div>
      </form>
    </DialogContent>
  </Dialog>
  <ConfirmDialog
    :cancel-label="copy.keepEditing"
    :confirm-label="copy.discard"
    :open="open && asking"
    :title="copy.discardTitle"
    cancel-action="dialog-keep-editing"
    confirm-action="dialog-discard"
    destructive
    @cancel="asking = false"
    @confirm="discard"
  />
</template>
