<script setup lang="ts">
import { Bot } from '@lucide/vue';
import { computed, ref, useId, watch } from 'vue';

import { Button } from '@/components/ui/button';
import type {
  Proposal,
  ProposalContext,
} from '../../../editor/proposals/types';
import type {
  CardState,
  GroupState,
  ResultBanner,
} from '../../../editor/proposalState';
import { editorProposalsCopy } from '../../../i18n/editor-proposals';
import { proposalClaimsCopy } from '../../../i18n/proposal-claims';
import StatusBanner from '../../app/StatusBanner.vue';
import ProposalCard from './ProposalCard.vue';
import { expiryText, type OpenablePlace } from './proposalFormat';
import ProposalResult from './ProposalResult.vue';

const PAGE = 20;

const props = defineProps<{
  readonly proposal: Proposal;
  readonly context: ProposalContext;
  readonly cards: Readonly<Record<string, CardState>>;
  readonly state?: GroupState;
  readonly acceptBlocked: boolean;
  readonly blockedId: string;
  readonly offline: boolean;
  readonly offlineId: string;
  readonly result: ResultBanner | null;
  readonly reveal?: string;
  readonly locked: boolean;
  readonly now: Date;
}>();
const emit = defineEmits<{
  'accept': [proposalId: string, changeId: string];
  'reject': [proposalId: string, changeId: string];
  'dismiss': [proposalId: string, changeId: string];
  'accept-all': [proposalId: string];
  'reject-all': [proposalId: string];
  'open-history': [];
  'open-place': [place: OpenablePlace, changeId: string];
}>();

const { locale } = useLocale();
const copy = computed(() => editorProposalsCopy[locale.value]);
const headingId = `proposal-group-${useId()}`;
const limit = ref(PAGE);
const name = computed(
  () => props.proposal.assistant.name || copy.value.assistantUnnamed,
);
const shown = computed(() => props.proposal.changes.slice(0, limit.value));
const pendingCount = computed(() => props.proposal.changes
  .filter((change) => change.status === 'pending').length);
const unsourcedCount = computed(() => props.proposal.changes
  .filter((change) => change.status === 'pending'
    && change.claims.some((claim) => claim.source === null)).length);
const meta = computed(() => [
  expiryText(props.proposal.expiresAt, props.now, locale.value),
  ...(unsourcedCount.value > 0
    ? [proposalClaimsCopy[locale.value].count(unsourcedCount.value)]
    : []),
  ...(props.proposal.assistant.connected ? [] : [copy.value.disconnected]),
].join(' · '));
const resultAtEnd = computed(() => props.result !== null
  && !shown.value.some((change) => change.id === props.result?.at?.before));
watch(() => props.reveal, (id) => {
  const at = props.proposal.changes.findIndex((change) => change.id === id);
  if (at >= limit.value) limit.value = Math.ceil((at + 1) / PAGE) * PAGE;
}, { immediate: true });
const alert = computed(() => {
  const value = props.state?.alert;
  if (value === undefined) return undefined;
  switch (value.kind) {
    case 'staleAll':
      return { kind: 'info' as const, text: copy.value.staleAll(value.count) };
    case 'invalidAll':
    case 'projectLinkedAll':
    case 'failed':
      return { kind: 'error' as const, text: copy.value[value.kind] };
    default:
      return { kind: 'info' as const, text: copy.value[value.kind] };
  }
});
const checkingId = `${headingId}-checking`;
const checking = computed(() => props.proposal.changes
  .some((change) => change.status === 'pending' && change.projects
    .some(({ id }) => props.context.checkingProjectIds.has(id))));
const acceptDisabled = computed(
  () => props.acceptBlocked || props.offline || checking.value);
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
const reasonIds = (accept: boolean) => [
  ...(accept && props.acceptBlocked ? [props.blockedId] : []),
  ...(props.offline ? [props.offlineId] : []),
  ...(accept && checking.value ? [checkingId] : []),
].join(' ') || undefined;

function acceptAll(): void {
  asked.value = acceptDisabled.value ? 'accept' : null;
  if (!acceptDisabled.value) emit('accept-all', props.proposal.id);
}
function rejectAll(): void {
  asked.value = props.offline ? 'reject' : null;
  if (!props.offline) emit('reject-all', props.proposal.id);
}
</script>

<template>
  <section
    :aria-labelledby="headingId"
    class="grid min-w-0 gap-3"
    :data-proposal-id="proposal.id"
  >
    <div class="grid min-w-0 gap-1">
      <h3
        :id="headingId"
        class="flex min-w-0 items-center gap-2 text-sm"
        :data-group-title="proposal.id"
        tabindex="-1"
      >
        <Bot
          :size="16"
          aria-hidden="true"
          class="shrink-0 text-muted-foreground"
        />
        <bdi
          class="min-w-0 truncate font-bold"
          :title="name"
        >{{ name }}</bdi>
        <span class="shrink-0 font-normal text-muted-foreground">
          {{ copy.groupCount(proposal.changes.length) }}
        </span>
      </h3>
      <p
        class="text-xs text-muted-foreground"
        data-group-meta
      >
        {{ meta }}
      </p>
    </div>
    <StatusBanner
      v-if="alert"
      :kind="alert.kind"
    >
      {{ alert.text }}
    </StatusBanner>
    <ul
      :aria-label="copy.groupLabel(name)"
      class="m-0 grid list-none gap-3 p-0"
    >
      <li
        v-for="change in shown"
        :key="change.id"
        class="grid min-w-0 gap-3"
      >
        <ProposalResult
          v-if="result !== null && result.at?.before === change.id"
          :banner="result"
          :public-link="context.publicLink"
          @open-history="emit('open-history')"
        />
        <ProposalCard
          :accept-blocked="acceptBlocked"
          :assistant-name="name"
          :blocked-id="blockedId"
          :change="change"
          :context="context"
          :locked="locked"
          :now="now"
          :offline="offline"
          :offline-id="offlineId"
          :state="cards[change.id]"
          @accept="emit('accept', proposal.id, $event)"
          @dismiss="emit('dismiss', proposal.id, $event)"
          @open-place="emit('open-place', $event, change.id)"
          @reject="emit('reject', proposal.id, $event)"
        />
      </li>
      <li
        v-if="result !== null && resultAtEnd"
        class="min-w-0"
      >
        <ProposalResult
          :banner="result"
          :public-link="context.publicLink"
          @open-history="emit('open-history')"
        />
      </li>
    </ul>
    <Button
      v-if="proposal.changes.length > limit"
      class="justify-self-start"
      data-action="proposal-more-cards"
      type="button"
      variant="outline"
      @click="limit += PAGE"
    >
      {{ copy.moreCards(proposal.changes.length - limit) }}
    </Button>
    <div
      v-if="proposal.changes.length >= 2"
      class="flex gap-2 max-[22.5rem]:flex-wrap"
    >
      <Button
        v-if="pendingCount >= 2"
        :aria-describedby="reasonIds(true)"
        :aria-disabled="acceptDisabled ? 'true' : undefined"
        :class="actionClass"
        data-action="proposal-accept-all"
        :disabled="locked"
        type="button"
        variant="outline"
        @click="acceptAll"
      >
        {{ copy.acceptAll }}
      </Button>
      <Button
        :aria-describedby="reasonIds(false)"
        :aria-disabled="offline ? 'true' : undefined"
        :class="actionClass"
        data-action="proposal-reject-all"
        :disabled="locked"
        type="button"
        variant="ghost"
        @click="rejectAll"
      >
        {{ copy.rejectAll }}
      </Button>
    </div>
    <p
      v-if="checking && pendingCount >= 2"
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
  </section>
</template>
