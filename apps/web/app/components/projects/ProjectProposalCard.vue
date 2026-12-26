<script setup lang="ts">
import { Bot, Unlink } from '@lucide/vue';
import { computed, ref, useId } from 'vue';

import { Button } from '@/components/ui/button';
import { useActionFocus } from '../../composables/useActionFocus';
import type {
  ProjectProposal,
  ProjectProposalContent,
} from '../../editor/proposals/types';
import type {
  ProjectCardAlert,
  ProjectCardState,
} from '../../editor/proposalState';
import { editorProposalsCopy } from '../../i18n/editor-proposals';
import { editorShellCopy } from '../../i18n/editor-shell';
import { projectProposalsCopy } from '../../i18n/project-proposals';
import { projectsCopy } from '../../i18n/projects';
import StatusBanner from '../app/StatusBanner.vue';
import ProposalClaims from '../editor/ProposalClaims.vue';
import { formatAbsolute } from '../editor/history/historyFormat';
import { expiryText } from '../editor/proposals/proposalFormat';
import ProposalRichPair from '../editor/proposals/ProposalRichPair.vue';
import ProposalRichText from '../editor/proposals/ProposalRichText.vue';
import ProposalShortRow from '../editor/proposals/ProposalShortRow.vue';
import ProposalValuePair from '../editor/proposals/ProposalValuePair.vue';
import {
  projectProposalParts,
  type ProjectPartRow,
} from './projectProposalParts';

const INFO_ALERTS: ReadonlySet<ProjectCardAlert> = new Set(
  ['changed', 'staleNow'],
);

const props = defineProps<{
  readonly proposal: ProjectProposal;
  readonly current: ProjectProposalContent;
  readonly publicTitles: readonly string[];
  readonly linkedCount: number;
  readonly several: boolean;
  readonly state?: ProjectCardState;
  readonly acceptBlocked: boolean;
  readonly blockedId: string;
  readonly locked: boolean;
  readonly now: Date;
}>();
const emit = defineEmits<{
  accept: [proposalId: string];
  reject: [proposalId: string];
  dismiss: [proposalId: string];
}>();

const { locale } = useLocale();
const copy = computed(() => projectProposalsCopy[locale.value]);
const shared = computed(() => editorProposalsCopy[locale.value]);
const project = computed(() => projectsCopy[locale.value]);
const titleId = `project-proposal-${useId()}`;
const stale = computed(() => props.proposal.status === 'stale');
const name = computed(
  () => props.proposal.assistant.name || shared.value.assistantUnnamed,
);
const lead = computed(() => {
  const { kind } = props.proposal;
  if (stale.value) return copy.value.leadStale(name.value, kind);
  return kind === 'delete'
    ? copy.value.leadDelete(name.value)
    : copy.value.leadUpdate(name.value);
});
const time = computed(() => formatAbsolute(
  props.proposal.updatedAt, locale.value, props.now,
));
const effect = computed(() => {
  const titles = props.publicTitles;
  if (titles.length === 0) return copy.value.privateEffect;
  return props.proposal.kind === 'delete'
    ? copy.value.deleteEffect(titles.length, titles)
    : copy.value.publicEffect(titles.length, titles);
});
const standing = computed(() => [
  expiryText(props.proposal.expiresAt, props.now, locale.value),
  ...(props.proposal.assistant.connected ? [] : [shared.value.disconnected]),
].join(' · '));
const rows = computed(() => props.proposal.proposed === null
  ? []
  : projectProposalParts(
      props.current, props.proposal.proposed, locale.value));
const alertKind = computed(() =>
  props.state?.alert !== undefined && INFO_ALERTS.has(props.state.alert)
    ? 'info'
    : 'error');
const alertText = computed(() => {
  const alert = props.state?.alert;
  if (alert === undefined) return '';
  if (alert === 'staleNow') return copy.value.staleNow;
  if (alert === 'invalid') return copy.value.invalid;
  if (alert === 'slugTaken' || alert === 'slugHeld') {
    return project.value[alert];
  }
  return shared.value[alert];
});
const disabled = computed(
  () => props.locked || props.state?.busy !== undefined,
);
const claimsId = `${titleId}-claims`;
const unsourced = computed(
  () => props.proposal.claims.some((claim) => claim.source === null),
);
const describedBy = computed(() => [
  titleId,
  ...(unsourced.value ? [claimsId] : []),
  ...(props.acceptBlocked ? [props.blockedId] : []),
].join(' '));
const actionClass = 'h-9 max-sm:h-10 max-sm:flex-1 pointer-coarse:h-11';

function label(kind: 'accept' | 'reject' | 'dismiss'): string {
  if (props.state?.busy === kind) {
    return shared.value[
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
  return shared.value[kind];
}

const root = ref<HTMLElement | null>(null);
useActionFocus(root, () => props.state?.busy, 'project-proposal');
const asked = ref(false);
const blockedNote = computed(() => (asked.value && props.acceptBlocked
  ? copy.value.acceptBlockedDirty
  : ''));

function technologySummary(
  row: Extract<ProjectPartRow, { form: 'technologies' }>,
): string {
  const marked = (side: typeof row.current) =>
    side.filter((item) => item.marked).length;
  return shared.value.itemSummary(marked(row.proposed), 0, marked(row.current));
}

function accept(): void {
  asked.value = props.acceptBlocked;
  if (!props.acceptBlocked) emit('accept', props.proposal.id);
}
</script>

<template>
  <article
    ref="root"
    :aria-busy="state?.busy !== undefined || undefined"
    :aria-labelledby="titleId"
    class="grid min-w-0 gap-3 rounded-[10px] border p-4 max-sm:p-3"
    :class="stale ? 'border-dashed border-control' : 'border-border'"
    :data-proposal-id="proposal.id"
    :data-stale="stale ? '' : undefined"
  >
    <div class="flex items-center gap-2 text-xs text-muted-foreground">
      <Bot
        :size="16"
        aria-hidden="true"
        class="shrink-0"
      />
      <p class="flex min-w-0 flex-1 gap-x-1">
        <bdi class="-mt-[0.3em] min-w-0 truncate pt-[0.3em]">{{ name }}</bdi>
        <span class="shrink-0">·
          <time :datetime="proposal.updatedAt">{{ time }}</time>
        </span>
      </p>
      <span
        v-if="state?.updated"
        class="inline-flex h-5 shrink-0 items-center rounded-full
          bg-surface-mist px-2 font-semibold text-foreground"
        data-updated-tag
      >{{ shared.updatedTag }}</span>
    </div>
    <p
      class="-mt-2 text-xs text-muted-foreground"
      data-proposal-standing
    >
      {{ standing }}
    </p>
    <h3
      :id="titleId"
      class="scroll-mt-44 text-sm leading-normal font-bold
        [overflow-wrap:anywhere]"
      :data-change-title="proposal.id"
      tabindex="-1"
    >
      {{ lead }}
    </h3>

    <p
      v-if="stale"
      class="flex items-start gap-2 text-sm"
    >
      <Unlink
        :size="16"
        aria-hidden="true"
        class="mt-0.5 shrink-0 text-muted-foreground"
      />
      {{ copy.stale }}
    </p>

    <template v-if="proposal.kind === 'delete'">
      <p
        v-if="linkedCount > 0 && !stale"
        class="text-sm"
      >
        {{ project.deleteLinked(linkedCount) }}
      </p>
    </template>
    <p
      v-else-if="proposal.proposed === null"
      class="text-sm text-muted-foreground"
    >
      {{ shared.staleUnreadable }}
    </p>
    <component
      :is="stale ? 'details' : 'div'"
      v-else
      class="@container min-w-0"
      data-project-changes
    >
      <summary
        v-if="stale"
        class="cursor-pointer text-sm font-semibold"
      >
        {{ shared.staleShow }}
      </summary>
      <div class="grid gap-3">
        <p class="text-xs text-muted-foreground">
          {{ copy.changedFields(rows.length) }}
        </p>
        <div
          v-for="row in rows"
          :key="row.id"
          class="grid min-w-0 gap-2"
          :data-row="row.id"
        >
          <h4 class="text-sm font-semibold [overflow-wrap:anywhere]">
            {{ row.heading }}
          </h4>
          <ProposalValuePair
            v-if="row.form === 'plain'"
            :lang="row.lang"
            :plain="{ current: row.current, proposed: row.proposed }"
            :proposed-only="stale"
          />
          <ProposalRichPair
            v-else-if="row.form === 'richText'"
            :current="row.current"
            :lang="row.lang"
            :proposed="row.proposed"
            :proposed-only="stale"
          />
          <ProposalShortRow
            v-else-if="row.form === 'short'"
            :absent="shared.empty"
            :current="row.current === null ? null : { text: row.current }"
            :proposed="row.proposed === null ? null : { text: row.proposed }"
            :proposed-only="stale"
          />
          <ProposalValuePair
            v-else-if="row.form === 'technologies'"
            :lang="current.defaultLanguage"
            :proposed-only="stale"
            :summary="technologySummary(row)"
          >
            <template
              v-for="side in (['current', 'proposed'] as const)"
              :key="side"
              #[side]
            >
              <ul class="flex flex-wrap gap-1.5">
                <li
                  v-for="item in row[side]"
                  :key="item.name"
                  class="rounded-full border border-border px-2 text-xs"
                  :data-mark="!item.marked || stale ? undefined
                    : side === 'current' ? 'removed' : 'changed'"
                >
                  <component
                    :is="!item.marked || stale ? 'span'
                      : side === 'current' ? 'del' : 'ins'"
                    :class="item.marked && side === 'current'
                      ? 'text-muted-foreground line-through'
                      : item.marked && !stale
                        ? 'bg-accent font-semibold underline '
                          + 'decoration-foreground decoration-2 '
                          + 'underline-offset-[3px]'
                        : 'no-underline'"
                  >
                    <bdi>{{ item.name }}</bdi>
                  </component>
                </li>
                <li
                  v-if="row[side].length === 0"
                  class="text-muted-foreground"
                >
                  {{ shared.empty }}
                </li>
              </ul>
            </template>
          </ProposalValuePair>
          <component
            :is="row.form === 'languageRemoved' ? 'details' : 'div'"
            v-else-if="(row.form === 'languageAdded'
              || (row.form === 'languageRemoved' && !stale))
              && row.fields.length > 0"
            class="min-w-0 text-sm"
            :data-language-fields="row.form"
          >
            <summary
              v-if="row.form === 'languageRemoved'"
              class="cursor-pointer font-semibold"
            >
              {{ copy.languageRemovedShow }}
            </summary>
            <dl
              class="grid gap-2"
              :class="row.form === 'languageRemoved' ? 'mt-2' : ''"
            >
              <div
                v-for="field in row.fields"
                :key="field.key"
              >
                <dt class="text-xs font-semibold text-muted-foreground">
                  {{ field.label }}
                </dt>
                <dd
                  class="[overflow-wrap:anywhere]"
                  :lang="row.lang"
                >
                  <ProposalRichText
                    v-if="field.rich"
                    :html="field.value"
                  />
                  <bdi v-else>{{ field.value }}</bdi>
                </dd>
              </div>
            </dl>
          </component>
        </div>
      </div>
    </component>

    <ProposalClaims
      :claims="proposal.claims"
      :heading-id="claimsId"
      heading-tag="h4"
      :stale="stale"
    />

    <div
      v-if="!stale"
      class="grid gap-1"
    >
      <p class="text-sm font-semibold [overflow-wrap:anywhere]">
        {{ effect }}
      </p>
      <p class="text-sm text-muted-foreground">
        {{ copy.noUndo }}
      </p>
      <p
        v-if="several"
        class="text-sm text-muted-foreground"
      >
        {{ copy.several }}
      </p>
    </div>

    <StatusBanner
      v-if="state?.alert !== undefined"
      :kind="alertKind"
    >
      {{ alertText }}
    </StatusBanner>

    <div class="flex gap-2 max-[22.5rem]:flex-wrap">
      <Button
        v-if="stale"
        :aria-describedby="titleId"
        :class="actionClass"
        data-action="project-proposal-dismiss"
        :disabled="disabled"
        type="button"
        variant="outline"
        @click="emit('dismiss', proposal.id)"
      >
        {{ label('dismiss') }}
      </Button>
      <template v-else>
        <Button
          :aria-describedby="describedBy"
          :aria-disabled="acceptBlocked ? 'true' : undefined"
          :class="actionClass"
          data-action="project-proposal-accept"
          :disabled="disabled"
          type="button"
          @click="accept"
        >
          {{ label('accept') }}
        </Button>
        <Button
          :aria-describedby="titleId"
          :class="actionClass"
          data-action="project-proposal-reject"
          :disabled="disabled"
          type="button"
          variant="outline"
          @click="emit('reject', proposal.id)"
        >
          {{ label('reject') }}
        </Button>
      </template>
    </div>
    <p
      class="text-sm text-muted-foreground empty:hidden"
      data-blocked-note
      role="status"
    >
      {{ blockedNote }}
    </p>
  </article>
</template>
