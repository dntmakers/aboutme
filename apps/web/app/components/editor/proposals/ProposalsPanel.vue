<script setup lang="ts">
import { computed, nextTick, ref, watch } from 'vue';

import { Button } from '@/components/ui/button';
import { Skeleton } from '@/components/ui/skeleton';
import type { ProposalContext } from '../../../editor/proposals/types';
import type {
  AllDialog,
  Announcement,
  CardState,
  FocusRequest,
  GroupState,
  ProposalListState,
  ResultBanner,
  ReviewState,
} from '../../../editor/proposalState';
import { editorProposalsCopy } from '../../../i18n/editor-proposals';
import { editorShellCopy } from '../../../i18n/editor-shell';
import StatusBanner from '../../app/StatusBanner.vue';
import { formatAbsolute } from '../history/historyFormat';
import InspectorPanel from '../InspectorPanel.vue';
import ProposalAllDialog from './ProposalAllDialog.vue';
import { resultText, type OpenablePlace } from './proposalFormat';
import ProposalGroup from './ProposalGroup.vue';
import ProposalResult from './ProposalResult.vue';

defineOptions({ name: 'ProposalsPanel' });

const props = withDefaults(
  defineProps<{
    readonly list: ProposalListState;
    readonly context?: ProposalContext;
    readonly review?: ReviewState;
    readonly acceptBlocked?: boolean;
    readonly offlineSince?: string | null;
    readonly locked?: boolean;
    readonly cards?: Readonly<Record<string, CardState>>;
    readonly groups?: Readonly<Record<string, GroupState>>;
    readonly banner?: ResultBanner | null;
    readonly announcement?: Announcement | null;
    readonly dialog?: AllDialog | null;
    readonly focusRequest?: FocusRequest | null;
    readonly now?: Date;
  }>(),
  {
    context: undefined,
    review: 'on',
    acceptBlocked: false,
    offlineSince: null,
    locked: false,
    cards: () => ({}),
    groups: () => ({}),
    banner: null,
    announcement: null,
    dialog: null,
    focusRequest: null,
    now: undefined,
  },
);
const emit = defineEmits<{
  'accept': [proposalId: string, changeId: string];
  'reject': [proposalId: string, changeId: string];
  'dismiss': [proposalId: string, changeId: string];
  'accept-all': [proposalId: string];
  'reject-all': [proposalId: string];
  'confirm-all': [];
  'cancel-all': [];
  'retry-load': [];
  'open-history': [];
  'open-publish': [];
  'open-place': [place: OpenablePlace, changeId: string];
  'focus-handled': [];
}>();

const { locale } = useLocale();
const copy = computed(() => editorProposalsCopy[locale.value]);
const shell = computed(() => editorShellCopy[locale.value]);
const blockedId = 'proposals-accept-blocked';
const offlineId = 'proposals-offline';
const root = ref<HTMLElement | null>(null);
const emptyHeading = ref<HTMLElement | null>(null);
const clock = computed(() => props.now ?? new Date());
const proposals = computed(
  () => (props.list.kind === 'ready' ? props.list.proposals : []),
);
const count = computed(() => proposals.value
  .reduce((sum, proposal) => sum + proposal.changes.length, 0));
const pending = computed(() => proposals.value.some((proposal) =>
  proposal.changes.some((change) => change.status === 'pending')));
const offline = computed(() => props.offlineSince !== null);
const publicLink = computed(() => props.context?.publicLink ?? null);
const emptyBody = computed(() => ({
  on: copy.value.emptyOn,
  unpublished: copy.value.emptyUnpublished,
  off: copy.value.emptyOff,
})[props.review]);
const bannerText = computed(() => props.banner === null
  ? ''
  : resultText(props.banner, publicLink.value, locale.value));
const bannerGroup = computed(() => proposals.value
  .find((proposal) => proposal.id === props.banner?.at?.proposalId)?.id);
const speaking = ref<'news' | 'result' | null>(null);
const statusText = computed(() => {
  if (speaking.value === 'result') return bannerText.value;
  const value = props.announcement;
  if (speaking.value === null || value === null) return '';
  return value.kind === 'withdrawn'
    ? copy.value.withdrawn
    : copy.value.arrived(
        value.count, value.name || copy.value.assistantUnnamed);
});
const dialogProposal = computed(() => proposals.value
  .find((proposal) => proposal.id === props.dialog?.proposalId));

watch(() => props.announcement, () => {
  speaking.value = 'news';
});
watch(() => props.banner, (banner) => {
  speaking.value = banner === null || banner.kind === 'gone'
    ? null
    : 'result';
});
watch(() => props.focusRequest, async (request) => {
  if (request === null) return;
  if (request.kind === 'banner') speaking.value = null;
  await nextTick();
  if (request.kind === 'banner') {
    root.value?.querySelector<HTMLElement>('[data-proposals-banner]')
      ?.focus();
  } else if (request.kind === 'empty') emptyHeading.value?.focus();
  else {
    const attribute = request.kind === 'card'
      ? 'data-change-title'
      : 'data-group-title';
    const id = request.kind === 'card' ? request.changeId : request.proposalId;
    root.value?.querySelector<HTMLElement>(
      `[${attribute}="${CSS.escape(id)}"]`,
    )?.focus();
  }
  emit('focus-handled');
});
</script>

<template>
  <div
    ref="root"
    class="@container"
  >
    <InspectorPanel
      :title="shell.proposals"
      title-id="proposals-title"
    >
      <template
        v-if="list.kind === 'ready' && count > 0"
        #heading-end
      >
        <span
          :aria-label="copy.countName(count)"
          class="shrink-0 text-sm whitespace-nowrap text-muted-foreground
            max-[22.5rem]:text-xs"
          data-proposals-count
          role="img"
        >{{ copy.count(count) }}</span>
      </template>

      <p
        v-if="context && (list.kind === 'loading' || pending)"
        class="text-sm font-semibold [overflow-wrap:anywhere]"
        data-proposals-effect
      >
        {{ publicLink === null ? copy.privateNote
          : copy.publicNote(publicLink) }}
      </p>
      <p
        v-if="acceptBlocked && (list.kind !== 'ready' || pending)"
        :id="blockedId"
        class="text-sm text-muted-foreground"
        data-accept-blocked
      >
        {{ copy.acceptBlocked }}
      </p>
      <StatusBanner
        v-if="offlineSince !== null && list.kind === 'ready'"
        :id="offlineId"
        kind="info"
      >
        {{ copy.offline(formatAbsolute(offlineSince, locale, clock)) }}
      </StatusBanner>
      <StatusBanner
        v-if="review !== 'on' && count > 0"
        kind="info"
      >
        {{ review === 'off' ? copy.reviewOffNote : copy.unpublishedNote }}
      </StatusBanner>
      <ProposalResult
        v-if="banner !== null && bannerGroup === undefined"
        :banner="banner"
        :public-link="publicLink"
        @open-history="emit('open-history')"
      />
      <p
        aria-live="polite"
        class="sr-only"
        data-proposals-status
        role="status"
      >
        {{ statusText }}
      </p>

      <div
        v-if="list.kind === 'loading'"
        class="grid gap-3"
      >
        <span class="sr-only">{{ copy.loading }}</span>
        <Skeleton
          v-for="n in 3"
          :key="n"
          class="h-24 rounded-[10px]"
          data-proposals-skeleton
        />
      </div>
      <StatusBanner
        v-else-if="list.kind === 'failed'"
        kind="error"
      >
        {{ copy.loadFailed }}
        <Button
          class="mt-2 flex w-fit pointer-coarse:h-11"
          data-action="proposals-retry"
          size="sm"
          type="button"
          variant="outline"
          @click="emit('retry-load')"
        >
          {{ shell.tryAgain }}
        </Button>
      </StatusBanner>
      <section
        v-else-if="proposals.length === 0"
        class="grid justify-items-start gap-2 rounded-[10px] border
          border-border p-4"
        data-proposals-empty
      >
        <h3
          ref="emptyHeading"
          class="text-sm font-semibold"
          tabindex="-1"
        >
          {{ copy.emptyTitle }}
        </h3>
        <p class="text-sm text-muted-foreground">
          {{ emptyBody }}
        </p>
        <Button
          v-if="review === 'off'"
          data-action="proposals-open-publish"
          type="button"
          variant="outline"
          @click="emit('open-publish')"
        >
          {{ copy.openPublish }}
        </Button>
      </section>
      <template v-else-if="context">
        <div>
          <ProposalGroup
            v-for="proposal in proposals"
            :key="proposal.id"
            :accept-blocked="acceptBlocked"
            :blocked-id="blockedId"
            :cards="cards"
            class="[&+&]:mt-6 [&+&]:border-t [&+&]:border-border
              [&+&]:pt-4"
            :context="context"
            :locked="locked"
            :now="clock"
            :offline="offline"
            :offline-id="offlineId"
            :proposal="proposal"
            :result="proposal.id === bannerGroup ? banner : null"
            :reveal="focusRequest?.kind === 'card'
              ? focusRequest.changeId : undefined"
            :state="groups[proposal.id]"
            @accept="(p, c) => emit('accept', p, c)"
            @accept-all="emit('accept-all', $event)"
            @dismiss="(p, c) => emit('dismiss', p, c)"
            @open-history="emit('open-history')"
            @open-place="(place, c) => emit('open-place', place, c)"
            @reject="(p, c) => emit('reject', p, c)"
            @reject-all="emit('reject-all', $event)"
          />
        </div>
        <p class="mt-2 text-xs text-muted-foreground">
          {{ copy.retention }}
        </p>
      </template>

      <ProposalAllDialog
        :blocked="acceptBlocked"
        :dialog="dialog"
        :locked="locked"
        :offline="offline"
        :projects="context"
        :proposal="dialogProposal"
        :public-link="publicLink"
        @cancel="emit('cancel-all')"
        @confirm="emit('confirm-all')"
      />
    </InspectorPanel>
  </div>
</template>
