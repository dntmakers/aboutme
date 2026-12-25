<script setup lang="ts">
import { Bot } from '@lucide/vue';
import { computed, ref, useId } from 'vue';

import { Button } from '@/components/ui/button';
import type {
  Proposal,
  ProposalContext,
} from '../../../editor/proposals/types';
import type { CardState, GroupState } from '../../../editor/proposalState';
import { editorProposalsCopy } from '../../../i18n/editor-proposals';
import StatusBanner from '../../app/StatusBanner.vue';
import ProposalCard from './ProposalCard.vue';

const PAGE = 20;
const DAY_MS = 24 * 60 * 60 * 1000;

const props = defineProps<{
  readonly proposal: Proposal;
  readonly context: ProposalContext;
  readonly cards: Readonly<Record<string, CardState>>;
  readonly state?: GroupState;
  readonly acceptBlocked: boolean;
  readonly blockedId: string;
  readonly offline: boolean;
  readonly locked: boolean;
  readonly now: Date;
}>();
const emit = defineEmits<{
  'accept': [proposalId: string, changeId: string];
  'reject': [proposalId: string, changeId: string];
  'dismiss': [proposalId: string, changeId: string];
  'accept-all': [proposalId: string];
  'reject-all': [proposalId: string];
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
const expiry = computed(() => {
  const end = new Date(props.proposal.expiresAt);
  if (end.toDateString() === props.now.toDateString()) {
    return copy.value.expiresToday;
  }
  const days = Math.ceil((end.getTime() - props.now.getTime()) / DAY_MS);
  return days <= 0 ? copy.value.expiresToday : copy.value.expires(days);
});
const alert = computed(() => {
  const value = props.state?.alert;
  if (value === undefined) return undefined;
  switch (value.kind) {
    case 'staleAll':
      return { kind: 'info' as const, text: copy.value.staleAll(value.count) };
    case 'invalidAll':
    case 'failed':
      return { kind: 'error' as const, text: copy.value[value.kind] };
    default:
      return { kind: 'info' as const, text: copy.value[value.kind] };
  }
});
const acceptDisabled = computed(() => props.acceptBlocked || props.offline);
const actionClass = 'h-9 max-[42rem]:h-10 max-[42rem]:flex-1';

function acceptAll(): void {
  if (!acceptDisabled.value) emit('accept-all', props.proposal.id);
}
function rejectAll(): void {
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
      <p class="text-xs text-muted-foreground">
        {{ expiry }}
        <template v-if="!proposal.assistant.connected">
          {{ copy.disconnected }}
        </template>
      </p>
      <div
        v-if="proposal.changes.length >= 2"
        class="flex gap-2 max-[22.5rem]:flex-wrap"
      >
        <Button
          v-if="pendingCount >= 2"
          :aria-describedby="acceptBlocked ? blockedId : undefined"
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
        class="min-w-0"
      >
        <ProposalCard
          :accept-blocked="acceptBlocked"
          :assistant-name="name"
          :blocked-id="blockedId"
          :change="change"
          :context="context"
          :locked="locked"
          :now="now"
          :offline="offline"
          :state="cards[change.id]"
          @accept="emit('accept', proposal.id, $event)"
          @dismiss="emit('dismiss', proposal.id, $event)"
          @reject="emit('reject', proposal.id, $event)"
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
  </section>
</template>
