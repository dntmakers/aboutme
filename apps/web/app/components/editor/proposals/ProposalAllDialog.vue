<script setup lang="ts">
import { computed, onBeforeMount, ref, useId, watch } from 'vue';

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
import type {
  Proposal,
  ProposalContext,
} from '../../../editor/proposals/types';
import type { AllDialog } from '../../../editor/proposalState';
import { editorProposalsCopy } from '../../../i18n/editor-proposals';
import { editorShellCopy } from '../../../i18n/editor-shell';
import { projectsCopy } from '../../../i18n/projects';
import StatusBanner from '../../app/StatusBanner.vue';

const props = defineProps<{
  readonly dialog: AllDialog | null;
  readonly proposal: Proposal | undefined;
  readonly publicLink: string | null;
  readonly projects?: Pick<
    ProposalContext, 'checkingProjectIds' | 'sharedProjectIds'>;
  readonly blocked: boolean;
  readonly offline: boolean;
  readonly locked: boolean;
}>();
const emit = defineEmits<{ confirm: []; cancel: [] }>();

const { locale } = useLocale();
const copy = computed(() => editorProposalsCopy[locale.value]);
const shell = computed(() => editorShellCopy[locale.value]);
const cancelButton = ref<{ $el?: HTMLElement } | null>(null);
const reasonId = `proposal-dialog-reason-${useId()}`;
let opener: HTMLElement | null = null;
let cancelled = false;

const accepting = computed(() => props.dialog?.kind === 'accept');
const busy = computed(() => props.dialog?.phase === 'busy');
const changes = computed(() => props.proposal?.changes ?? []);
const selected = computed(() => accepting.value
  ? changes.value.filter((change) => change.status === 'pending')
  : changes.value);
const staleCount = computed(
  () => changes.value.filter((change) => change.status === 'stale').length,
);
const unsourced = computed(() => selected.value
  .filter((change) => change.claims.some((claim) => claim.source === null))
  .length);
const linked = computed(() => accepting.value
  ? selected.value.flatMap((change) => change.projects)
  : []);
const checking = computed(() => linked.value
  .some(({ id }) => props.projects?.checkingProjectIds.has(id)));
const sharedNames = computed(() => props.publicLink === null
  ? []
  : [...new Map(linked.value
      .filter(({ id }) => props.projects?.sharedProjectIds.has(id))
      .map((project) => [
        project.id,
        project.text[project.defaultLanguage]?.name?.trim()
        || projectsCopy[locale.value].untitled,
      ])).values()]);
const name = computed(
  () => props.proposal?.assistant.name || copy.value.assistantUnnamed,
);
const title = computed(() => accepting.value
  ? copy.value.acceptAllTitle(selected.value.length, name.value)
  : copy.value.rejectAllTitle(selected.value.length, name.value));
const confirmLabel = computed(() => {
  if (busy.value) {
    return accepting.value ? copy.value.accepting : copy.value.rejecting;
  }
  if (props.dialog?.phase === 'network') return shell.value.tryAgain;
  return accepting.value ? copy.value.acceptAll : copy.value.rejectAll;
});
const reason = computed(() => {
  if (props.offline) return copy.value.offlineBlocked;
  if (accepting.value && props.blocked) return copy.value.acceptBlocked;
  return checking.value ? copy.value.projectChecking : '';
});
const confirmDisabled = computed(() => busy.value
  || props.locked
  || props.offline
  || checking.value
  || (accepting.value && props.blocked));

function capture(): void {
  const active = typeof document === 'undefined'
    ? null
    : document.activeElement;
  opener = active instanceof HTMLElement ? active : null;
  cancelled = false;
}
onBeforeMount(() => {
  if (props.dialog !== null) capture();
});
watch(() => props.dialog !== null, (open) => {
  if (open) capture();
});

function cancel(): void {
  cancelled = true;
  emit('cancel');
}
function onOpenChange(open: boolean): void {
  if (!open && !busy.value) cancel();
}
function guardBusy(event: Event): void {
  if (busy.value) event.preventDefault();
}
function onOpenAutoFocus(event: Event): void {
  event.preventDefault();
  cancelButton.value?.$el?.focus();
}
function onCloseAutoFocus(event: Event): void {
  event.preventDefault();
  if (cancelled && opener?.isConnected) opener.focus();
}
</script>

<template>
  <AlertDialog
    :open="dialog !== null"
    @update:open="onOpenChange"
  >
    <AlertDialogContent
      :aria-busy="busy || undefined"
      class="[overflow-wrap:anywhere] sm:max-w-[32rem]"
      @close-auto-focus="onCloseAutoFocus"
      @escape-key-down="guardBusy"
      @interact-outside="guardBusy"
      @open-auto-focus="onOpenAutoFocus"
    >
      <AlertDialogHeader>
        <AlertDialogTitle>{{ title }}</AlertDialogTitle>
      </AlertDialogHeader>
      <AlertDialogBody>
        <AlertDialogIntro>
          <AlertDialogDescription
            as="div"
            class="grid gap-3 text-left text-sm leading-normal"
          >
            <template v-if="accepting">
              <p class="font-semibold text-foreground">
                {{ publicLink === null ? copy.acceptAllPrivate
                  : copy.acceptAllPublic(publicLink) }}
              </p>
              <p v-if="staleCount > 0">
                {{ copy.acceptAllStale(staleCount) }}
              </p>
              <p v-if="unsourced > 0">
                {{ copy.acceptAllUnsourced(unsourced) }}
              </p>
              <p
                v-if="sharedNames.length > 0"
                class="rounded-[10px] bg-surface-mist px-3 py-2.5
                  text-foreground"
                data-dialog-shared
              >
                {{ copy.acceptAllShared(sharedNames) }}
                {{ projectsCopy[locale].sharedReader }}
              </p>
              <p>{{ copy.undoNote }}</p>
            </template>
            <p v-else>
              {{ copy.rejectAllBody }}
            </p>
          </AlertDialogDescription>
          <HeldWorkNotice />
        </AlertDialogIntro>
        <StatusBanner
          v-if="dialog?.phase === 'network' || dialog?.phase === 'later'"
          class="mt-0"
          kind="error"
        >
          {{ dialog.phase === 'network' ? copy.network : copy.busy }}
        </StatusBanner>
        <p
          :id="reasonId"
          class="text-sm text-muted-foreground empty:hidden"
          data-dialog-blocked
          role="status"
        >
          {{ reason }}
        </p>
      </AlertDialogBody>
      <AlertDialogFooter>
        <Button
          ref="cancelButton"
          data-action="proposal-dialog-cancel"
          :disabled="busy"
          type="button"
          variant="outline"
          @click="cancel"
        >
          {{ copy.cancel }}
        </Button>
        <Button
          :aria-describedby="reason === '' ? undefined : reasonId"
          data-action="proposal-dialog-confirm"
          :disabled="confirmDisabled"
          type="button"
          :variant="accepting ? 'default' : 'destructive'"
          @click="emit('confirm')"
        >
          {{ confirmLabel }}
        </Button>
      </AlertDialogFooter>
    </AlertDialogContent>
  </AlertDialog>
</template>
