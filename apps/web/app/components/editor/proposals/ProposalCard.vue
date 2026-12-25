<script setup lang="ts">
import { Unlink } from '@lucide/vue';
import { computed, ref, useId } from 'vue';

import { Button } from '@/components/ui/button';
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
import { changeTitle, visibleParts } from './proposalFormat';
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
  readonly locked: boolean;
  readonly now: Date;
}>();
const emit = defineEmits<{
  accept: [changeId: string];
  reject: [changeId: string];
  dismiss: [changeId: string];
}>();

const { locale } = useLocale();
const copy = computed(() => editorProposalsCopy[locale.value]);
const titleId = `proposal-change-${useId()}`;
const claimsId = `${titleId}-claims`;
const unsourced = computed(
  () => props.change.claims.some((claim) => claim.source === null),
);
const allParts = ref(false);
const stale = computed(() => props.change.status === 'stale');
const parts = computed(
  () => visibleParts(displayParts(props.change, props.context)),
);
const shown = computed(
  () => (allParts.value ? parts.value : parts.value.slice(0, PART_LIMIT)),
);
const openEntry = computed(
  () => parts.value.filter((part) =>
    part.kind === 'entryInsert'
    || (part.kind === 'projectLink' && part.entry !== undefined),
  ).length === 1,
);
const title = computed(() => changeTitle(
  parts.value.length > 0
    ? parts.value.map((part) => part.place)
    : props.change.items.map(itemPlace),
  locale.value,
));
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

const acceptDisabled = computed(() => props.acceptBlocked || props.offline);
const acceptDescribedBy = computed(() => [
  titleId,
  ...(unsourced.value ? [claimsId] : []),
  ...(props.acceptBlocked ? [props.blockedId] : []),
].join(' '));
const disabled = computed(
  () => props.locked || props.state?.busy !== undefined,
);
const actionClass = 'h-9 max-[42rem]:h-10 max-[42rem]:flex-1';

function accept(): void {
  if (!acceptDisabled.value) emit('accept', props.change.id);
}
function reject(): void {
  if (!props.offline) emit('reject', props.change.id);
}
function dismiss(): void {
  if (!props.offline) emit('dismiss', props.change.id);
}
</script>

<template>
  <article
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
          class="-mt-[0.3em] line-clamp-2 min-w-0 pt-[0.3em] text-sm
            leading-normal font-bold [overflow-wrap:anywhere]"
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
        class="truncate text-xs leading-normal text-muted-foreground"
        data-change-meta
        :title="meta"
      >
        <bdi>{{ assistantName }}</bdi>
        ·
        <time :datetime="change.updatedAt">{{ time }}</time>
        <template v-if="relative !== null">
          · {{ relative }}
        </template>
      </p>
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
    </template>
    <Button
      v-if="!allParts && parts.length > PART_LIMIT"
      class="justify-self-start"
      data-action="proposal-more-parts"
      size="sm"
      type="button"
      variant="link"
      @click="allParts = true"
    >
      {{ copy.moreParts(parts.length - PART_LIMIT) }}
    </Button>

    <ProposalClaims
      :claims="change.claims"
      :heading-id="claimsId"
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
        :aria-describedby="titleId"
        :aria-disabled="offline ? 'true' : undefined"
        :class="actionClass"
        data-action="proposal-dismiss"
        :disabled="disabled"
        type="button"
        variant="outline"
        @click="dismiss"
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
          :aria-describedby="titleId"
          :aria-disabled="offline ? 'true' : undefined"
          :class="actionClass"
          data-action="proposal-reject"
          :disabled="disabled"
          type="button"
          variant="outline"
          @click="reject"
        >
          {{ label('reject') }}
        </Button>
      </template>
    </div>
  </article>
</template>
