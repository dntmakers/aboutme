<script setup lang="ts">
import { computed } from 'vue';

import type {
  ProjectPin,
  ProposalContext,
} from '../../../editor/proposals/types';
import { editorFieldsCopy } from '../../../i18n/editor-fields';
import { editorProposalsCopy } from '../../../i18n/editor-proposals';
import { projectsCopy } from '../../../i18n/projects';
import { formatDateRange } from '../../resume/formatDate';
import { formatAbsolute } from '../history/historyFormat';
import ProposalRichText from './ProposalRichText.vue';

const props = defineProps<{
  readonly pin: ProjectPin;
  readonly context: ProposalContext;
  readonly proposedOnly?: boolean;
}>();
const { locale } = useLocale();
const copy = computed(() => editorProposalsCopy[locale.value]);
const project = computed(() => projectsCopy[locale.value]);
const isPublic = computed(() => props.context.publicLink !== null);
const rows = computed(() => {
  const content = props.pin.content;
  const labels = project.value.fields;
  const dates = content.dates === undefined
    ? undefined
    : formatDateRange(
        content.dates, props.context.dateFormat, props.context.lng);
  return [
    { key: 'name', label: labels.name, value: content.name },
    { key: 'role', label: labels.role, value: content.role },
    {
      key: 'dates',
      label: editorFieldsCopy[locale.value].dates.dateRange,
      value: dates,
    },
    {
      key: 'technologies',
      label: project.value.technologies,
      value: content.technologies.join(' · '),
    },
    { key: 'summary', label: labels.summary, value: content.summary },
    { key: 'outcome', label: labels.outcome, value: content.outcome },
    {
      key: 'repositoryUrl',
      label: project.value.repositoryUrl,
      value: content.repositoryUrl,
    },
    { key: 'demoUrl', label: project.value.demoUrl, value: content.demoUrl },
  ].filter((row) => row.value !== undefined && row.value !== '');
});
</script>

<template>
  <div class="grid min-w-0 gap-2 text-sm">
    <details data-project-content>
      <summary class="cursor-pointer font-semibold">
        {{ copy.projectContent }}
      </summary>
      <p class="mt-2 text-xs text-muted-foreground">
        {{ copy.projectPinned(
          formatAbsolute(pin.savedAt, locale, new Date()),
        ) }}
      </p>
      <dl class="mt-2 grid gap-2">
        <div
          v-for="row in rows"
          :key="row.key"
          :data-field="row.key"
        >
          <dt class="text-xs font-semibold text-muted-foreground">
            {{ row.label }}
          </dt>
          <dd
            class="[overflow-wrap:anywhere]"
            :lang="context.lng"
          >
            <bdi>{{ row.value }}</bdi>
          </dd>
        </div>
        <div
          v-if="pin.content.description"
          data-field="description"
        >
          <dt class="text-xs font-semibold text-muted-foreground">
            {{ project.fields.description }}
          </dt>
          <dd :lang="context.lng">
            <ProposalRichText :html="pin.content.description" />
          </dd>
        </div>
      </dl>
    </details>
    <template v-if="isPublic && !proposedOnly">
      <p data-project-public>
        {{ copy.projectLinkPublic }}
      </p>
      <p
        v-if="pin.sharedPublic"
        class="rounded-[10px] bg-surface-mist px-3 py-2.5"
        data-project-shared
      >
        {{ project.sharedPublic }} {{ project.sharedReader }}
      </p>
    </template>
  </div>
</template>
