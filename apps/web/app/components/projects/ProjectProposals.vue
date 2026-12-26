<script setup lang="ts">
import { computed, nextTick, ref, useId, watch } from 'vue';

import { Button } from '@/components/ui/button';
import { Skeleton } from '@/components/ui/skeleton';
import type {
  ProjectCardState,
  ProjectFocusRequest,
  ProjectProposalListState,
  ProjectResultBanner,
} from '../../editor/proposalState';
import { editorProposalsCopy } from '../../i18n/editor-proposals';
import { editorShellCopy } from '../../i18n/editor-shell';
import { projectProposalsCopy } from '../../i18n/project-proposals';
import StatusBanner from '../app/StatusBanner.vue';
import ProjectProposalCard from './ProjectProposalCard.vue';

const props = withDefaults(
  defineProps<{
    readonly list: ProjectProposalListState;
    readonly publicTitles?: readonly string[];
    readonly linkedCount?: number;
    readonly cards?: Readonly<Record<string, ProjectCardState>>;
    readonly acceptBlocked?: boolean;
    readonly locked?: boolean;
    readonly banner?: ProjectResultBanner | null;
    readonly status?: 'rejected' | 'dismissed' | null;
    readonly focusRequest?: ProjectFocusRequest | null;
    readonly now?: Date;
  }>(),
  {
    publicTitles: () => [],
    linkedCount: 0,
    cards: () => ({}),
    acceptBlocked: false,
    locked: false,
    banner: null,
    status: null,
    focusRequest: null,
    now: undefined,
  },
);
const emit = defineEmits<{
  'accept': [proposalId: string];
  'reject': [proposalId: string];
  'dismiss': [proposalId: string];
  'retry-load': [];
  'focus-heading': [];
  'focus-handled': [];
}>();

const { locale } = useLocale();
const copy = computed(() => projectProposalsCopy[locale.value]);
const shared = computed(() => editorProposalsCopy[locale.value]);
const headingId = `project-proposals-title-${useId()}`;
const blockedId = `project-proposals-blocked-${useId()}`;
const root = ref<HTMLElement | null>(null);
const bannerRef = ref<InstanceType<typeof StatusBanner> | null>(null);
const clock = computed(() => props.now ?? new Date());
const proposals = computed(
  () => (props.list.kind === 'ready' ? props.list.proposals : []),
);
const pending = computed(() => proposals.value
  .filter((proposal) => proposal.status === 'pending').length);
const shown = computed(() => props.list.kind === 'loading'
  || props.list.kind === 'failed'
  || proposals.value.length > 0
  || props.banner !== null);
const bannerText = computed(() => {
  const banner = props.banner;
  if (banner === null) return '';
  if (banner.kind === 'gone') return shared.value.gone;
  return banner.publicCount > 0
    ? copy.value.acceptedPublic(banner.publicCount)
    : copy.value.accepted;
});

const bannerSpoken = ref(false);
const statusText = computed(() => {
  if (props.status !== null) return copy.value[props.status];
  return props.banner?.kind === 'accepted' && !bannerSpoken.value
    ? bannerText.value
    : '';
});

watch(() => props.focusRequest, async (request) => {
  if (request === null) return;
  bannerSpoken.value = request.kind === 'banner';
  await nextTick();
  if (request.kind === 'banner') bannerRef.value?.focus();
  else if (request.kind === 'heading') emit('focus-heading');
  else {
    const card = `[data-proposal-id="${CSS.escape(request.proposalId)}"]`;
    const part = request.kind === 'card'
      ? '[data-change-title]'
      : '[data-action="project-proposal-accept"]';
    root.value?.querySelector<HTMLElement>(`${card} ${part}`)?.focus();
  }
  emit('focus-handled');
}, { immediate: true });
</script>

<template>
  <div>
    <p
      aria-live="polite"
      class="sr-only"
      data-project-proposals-status
      role="status"
    >
      {{ statusText }}
    </p>
    <section
      v-if="shown"
      id="project-proposals"
      ref="root"
      :aria-labelledby="headingId"
      class="mb-8 grid min-w-0 gap-3"
    >
      <h2
        :id="headingId"
        class="text-xl leading-[1.4] font-bold"
      >
        {{ copy.title }}
      </h2>
      <p
        v-if="acceptBlocked && pending > 0"
        :id="blockedId"
        class="text-sm text-muted-foreground"
        data-accept-blocked
      >
        {{ copy.acceptBlockedDirty }}
      </p>
      <StatusBanner
        v-if="banner !== null"
        ref="bannerRef"
        :key="banner.id"
        data-project-proposals-banner
        :kind="banner.kind === 'gone' ? 'error' : 'success'"
        :role="banner.kind === 'gone' ? 'alert' : 'group'"
      >
        {{ bannerText }}
      </StatusBanner>
      <Skeleton
        v-if="list.kind === 'loading'"
        class="h-24 rounded-[10px]"
        data-project-proposals-skeleton
      />
      <StatusBanner
        v-else-if="list.kind === 'failed'"
        kind="error"
      >
        {{ copy.loadFailed }}
        <Button
          class="mt-2 flex w-fit pointer-coarse:h-11"
          data-action="project-proposals-retry"
          size="sm"
          type="button"
          variant="outline"
          @click="emit('retry-load')"
        >
          {{ editorShellCopy[locale].tryAgain }}
        </Button>
      </StatusBanner>
      <template v-else-if="list.kind === 'ready'">
        <ProjectProposalCard
          v-for="proposal in list.proposals"
          :key="proposal.id"
          :accept-blocked="acceptBlocked"
          :blocked-id="blockedId"
          :current="list.current"
          :linked-count="linkedCount"
          :locked="locked"
          :now="clock"
          :proposal="proposal"
          :public-titles="publicTitles"
          :several="pending > 1"
          :state="cards[proposal.id]"
          @accept="emit('accept', $event)"
          @dismiss="emit('dismiss', $event)"
          @reject="emit('reject', $event)"
        />
      </template>
    </section>
  </div>
</template>
