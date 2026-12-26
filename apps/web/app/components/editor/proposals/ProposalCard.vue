<script setup lang="ts">
import { Unlink } from '@lucide/vue';
import { computed, ref, useId } from 'vue';

import { Button } from '@/components/ui/button';
import { useActionFocus } from '../../../composables/useActionFocus';
import { displayParts, itemPlace } from '../../../editor/proposalParts';
import type {
  ProposalChange,
  ProposalContext,
} from '../../../editor/proposals/types';
import type {
  CardAlert,
  CardState,
  ProposalActionKind,
} from '../../../editor/proposalState';
import { editorProposalsCopy } from '../../../i18n/editor-proposals';
import { editorShellCopy } from '../../../i18n/editor-shell';
import StatusBanner from '../../app/StatusBanner.vue';
import {
  formatAbsolute,
  formatRelativeUnderWeek,
} from '../history/historyFormat';
import {
  changeTitle,
  openablePlace,
  visibleParts,
  type OpenablePlace,
} from './proposalFormat';
import ProposalPart from './ProposalPart.vue';
import ProposalClaims from '../ProposalClaims.vue';

const PART_LIMIT = 6;
const INFO_ALERTS: ReadonlySet<CardAlert> = new Set(
  ['changed', 'staleNow', 'revisionChanged'],
);

const props = defineProps<{
  readonly change: ProposalChange;
  readonly assistantName: string;
  readonly context: ProposalContext;
  readonly state?: CardState;
  readonly acceptBlocked: boolean;
  readonly blockedId: string;
  readonly offline: boolean;
  readonly offlineId: string;
  readonly locked: boolean;
  readonly now: Date;
}>();
const emit = defineEmits<{
  'accept': [changeId: string];
  'reject': [changeId: string];
  'dismiss': [changeId: string];
  'open-place': [place: OpenablePlace];
}>();

const { locale } = useLocale();
const copy = computed(() => editorProposalsCopy[locale.value]);
const titleId = `proposal-change-${useId()}`;
const claimsId = `${titleId}-claims`;
const checkingId = `${titleId}-checking`;
const unsourced = computed(
  () => props.change.claims.some((claim) => claim.source === null),
);
const root = ref<HTMLElement | null>(null);
useActionFocus(root, () => props.state?.busy, 'proposal');
const allParts = ref(false);
const stale = computed(() => props.change.status === 'stale');
const parts = computed(
  () => visibleParts(displayParts(props.change, props.context)),
);
const hidesWarning = computed(() => parts.value.slice(PART_LIMIT)
  .some((part) => 'pin' in part && part.pin.sharedPublic));
const showsAll = computed(() => allParts.value
  || parts.value.length <= PART_LIMIT
  || (!stale.value && hidesWarning.value));
const shown = computed(
  () => (showsAll.value ? parts.value : parts.value.slice(0, PART_LIMIT)),
);
const openEntry = computed(
  () => parts.value.filter((part) =>
    part.kind === 'entryInsert'
    || (part.kind === 'projectLink' && part.entry !== undefined),
  ).length === 1,
);
const places = computed(() => parts.value.length > 0
  ? parts.value.map((part) => part.place)
  : props.change.items.map(itemPlace));
const title = computed(() => changeTitle(places.value, locale.value));
const openable = computed(
  () => openablePlace(places.value, props.context.places),
);
const time = computed(
  () => formatAbsolute(props.change.updatedAt, locale.value, props.now),
);
const relative = computed(() => formatRelativeUnderWeek(
  props.change.updatedAt, locale.value, props.now,
));
const meta = computed(() => [props.assistantName, time.value, relative.value]
  .filter((item) => item !== null)
  .join(' · '));
const alertKind = computed(() =>
  props.state?.alert !== undefined && INFO_ALERTS.has(props.state.alert)
    ? 'info'
    : 'error');

function label(kind: ProposalActionKind): string {
  if (props.state?.busy === kind) {
    return copy.value[
      ({
        accept: 'accepting',
        reject: 'rejecting',
        dismiss: 'dismissing',
      } as const)[kind]
    ];
  }
  if (props.state?.retry === kind) {
    return editorShellCopy[locale.value].tryAgain;
  }
  return copy.value[kind];
}

const checking = computed(() => !stale.value && props.change.projects
  .some(({ id }) => props.context.checkingProjectIds.has(id)));
const acceptDisabled = computed(
  () => props.acceptBlocked || props.offline || checking.value);
const offlineIds = computed(() => (props.offline ? [props.offlineId] : []));
const acceptDescribedBy = computed(() => [
  titleId,
  ...(unsourced.value ? [claimsId] : []),
  ...(props.acceptBlocked ? [props.blockedId] : []),
  ...offlineIds.value,
  ...(checking.value ? [checkingId] : []),
].join(' '));
const describedBy = computed(() => [titleId, ...offlineIds.value].join(' '));
const disabled = computed(
  () => props.locked || props.state?.busy !== undefined,
);
const moreClass = 'h-auto min-h-9 justify-self-start px-0 text-left '
  + 'whitespace-normal';
const actionClass = 'h-9 max-[42rem]:h-10 max-[42rem]:flex-1 '
  + 'pointer-coarse:h-11';

const asked = ref<'accept' | 'reject' | null>(null);
const blockedNote = computed(() => {
  if (asked.value === null) return '';
  if (props.offline) return copy.value.offlineBlocked;
  return asked.value === 'accept' && props.acceptBlocked
    ? copy.value.acceptBlocked
    : '';
});

function accept(): void {
  asked.value = acceptDisabled.value ? 'accept' : null;
  if (!acceptDisabled.value) emit('accept', props.change.id);
}
function refuse(kind: 'reject' | 'dismiss'): void {
  asked.value = props.offline ? 'reject' : null;
  if (props.offline) return;
  if (kind === 'reject') emit('reject', props.change.id);
  else emit('dismiss', props.change.id);
}
</script>

<template>
  <article
    ref="root"
    :aria-busy="state?.busy !== undefined || undefined"
    :aria-labelledby="titleId"
    class="grid min-w-0 gap-3 rounded-[10px] border p-4 max-[42rem]:p-3"
    :class="stale ? 'border-dashed border-control' : 'border-border'"
    :data-change-id="change.id"
    :data-stale="stale ? '' : undefined"
  >
    <div class="min-w-0">
      <div class="flex min-w-0 items-start gap-2">
        <h4
          :id="titleId"
          class="-mt-[0.3em] line-clamp-2 min-w-0 scroll-mt-44 pt-[0.3em]
            text-sm leading-normal font-bold [overflow-wrap:anywhere]"
          :data-change-title="change.id"
          tabindex="-1"
          :title="title"
        >
          <bdi>{{ title }}</bdi>
        </h4>
        <span
          v-if="state?.updated"
          class="inline-flex h-5 shrink-0 items-center rounded-full
            bg-surface-mist px-2 text-xs font-semibold"
          data-updated-tag
        >{{ copy.updatedTag }}</span>
      </div>
      <p
        class="flex min-w-0 gap-x-1 text-xs leading-normal
          text-muted-foreground"
        data-change-meta
        :title="meta"
      >
        <bdi class="-mt-[0.3em] min-w-0 truncate pt-[0.3em]">{{
          assistantName
        }}</bdi>
        <span class="shrink-0">·
          <time :datetime="change.updatedAt">{{ time }}</time>
          <template v-if="relative !== null">
            · {{ relative }}
          </template>
        </span>
      </p>
      <Button
        v-if="openable !== null"
        :aria-describedby="titleId"
        class="h-auto min-h-6 px-0 text-left whitespace-normal
          pointer-coarse:min-h-11"
        data-action="proposal-open-place"
        size="sm"
        type="button"
        variant="link"
        @click="emit('open-place', openable)"
      >
        {{ openable.entryId === null ? copy.openSection : copy.openEntry }}
      </Button>
    </div>

    <template v-if="stale">
      <p class="flex items-start gap-2 text-sm">
        <Unlink
          :size="16"
          aria-hidden="true"
          class="mt-0.5 shrink-0 text-muted-foreground"
        />
        {{ copy.stale }}
      </p>
      <p
        v-if="parts.length === 0"
        class="text-sm text-muted-foreground"
      >
        {{ copy.staleUnreadable }}
      </p>
      <details
        v-else
        data-stale-proposed
      >
        <summary class="cursor-pointer text-sm font-semibold">
          {{ copy.staleShow }}
        </summary>
        <div class="mt-3 grid gap-3">
          <ProposalPart
            v-for="part in shown"
            :key="part.id"
            :context="context"
            :open-entry="openEntry"
            :part="part"
            proposed-only
          />
          <p
            v-if="change.unreadable"
            class="text-sm text-muted-foreground"
            data-stale-part-unreadable
          >
            {{ copy.stalePartUnreadable }}
          </p>
          <Button
            v-if="!showsAll"
            :class="moreClass"
            data-action="proposal-more-parts"
            size="sm"
            type="button"
            variant="link"
            @click="allParts = true"
          >
            {{ copy.moreParts(parts.length - PART_LIMIT) }}
          </Button>
        </div>
      </details>
    </template>
    <template v-else>
      <ProposalPart
        v-for="part in shown"
        :key="part.id"
        :context="context"
        :open-entry="openEntry"
        :part="part"
      />
      <Button
        v-if="!showsAll"
        :class="moreClass"
        data-action="proposal-more-parts"
        size="sm"
        type="button"
        variant="link"
        @click="allParts = true"
      >
        {{ copy.moreParts(parts.length - PART_LIMIT) }}
      </Button>
    </template>

    <ProposalClaims
      :claims="change.claims"
      :heading-id="claimsId"
      :stale="stale"
    />

    <StatusBanner
      v-if="state?.alert !== undefined"
      :kind="alertKind"
    >
      {{ copy[state.alert] }}
    </StatusBanner>

    <div class="mt-1 flex gap-2 max-[22.5rem]:flex-wrap">
      <Button
        v-if="stale"
        :aria-describedby="describedBy"
        :aria-disabled="offline ? 'true' : undefined"
        :class="actionClass"
        data-action="proposal-dismiss"
        :disabled="disabled"
        type="button"
        variant="outline"
        @click="refuse('dismiss')"
      >
        {{ label('dismiss') }}
      </Button>
      <template v-else>
        <Button
          :aria-describedby="acceptDescribedBy"
          :aria-disabled="acceptDisabled ? 'true' : undefined"
          :class="actionClass"
          data-action="proposal-accept"
          :disabled="disabled"
          type="button"
          @click="accept"
        >
          {{ label('accept') }}
        </Button>
        <Button
          :aria-describedby="describedBy"
          :aria-disabled="offline ? 'true' : undefined"
          :class="actionClass"
          data-action="proposal-reject"
          :disabled="disabled"
          type="button"
          variant="outline"
          @click="refuse('reject')"
        >
          {{ label('reject') }}
        </Button>
      </template>
    </div>
    <p
      v-if="checking"
      :id="checkingId"
      class="text-sm text-muted-foreground"
      data-project-checking
    >
      {{ copy.projectChecking }}
    </p>
    <p
      class="text-sm text-muted-foreground empty:hidden"
      data-blocked-note
      role="status"
    >
      {{ blockedNote }}
    </p>
  </article>
</template>
