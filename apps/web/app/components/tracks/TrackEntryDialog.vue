<script setup lang="ts">
import { computed, nextTick, ref, watch } from 'vue';

import ConfirmDialog from '@/components/app/ConfirmDialog.vue';
import FormDialog from '@/components/app/FormDialog.vue';
import FormField from '@/components/app/FormField.vue';
import SelectField from '@/components/app/SelectField.vue';
import StatusBanner from '@/components/app/StatusBanner.vue';
import ProjectTechnologies
  from '@/components/projects/ProjectTechnologies.vue';
import { characterCount, COUNTER_WINDOW }
  from '@/components/projects/projectDocument';
import { Button } from '@/components/ui/button';
import { Input } from '@/components/ui/input';
import { Textarea } from '@/components/ui/textarea';
import type { TrackEditorController } from '@/composables/useTracks';
import type { Locale } from '@/i18n/locale';
import { projectsCopy } from '@/i18n/projects';
import type { TracksCopy } from '@/i18n/tracks';
import { formatRelativeTime } from '@/utils/relativeTime';
import {
  BODY_BYTES,
  BODY_WARNING_BYTES,
  ENTRY_TECHNOLOGY_LIMIT,
  FIRST_DATE,
  latestDate,
  TITLE_LENGTH,
  utf8Bytes,
  type TrackEntry,
  type TrackIssueField,
} from './trackDocument';
import TrackKindControl from './TrackKindControl.vue';
import TrackLinksField from './TrackLinksField.vue';

const props = defineProps<{
  readonly editor: TrackEditorController;
  readonly copy: TracksCopy;
  readonly locale: Locale;
  readonly now: Date;
  readonly projects: readonly { id: string; name: string }[];
  readonly suggestions: readonly string[];
}>();
const emit = defineEmits<{ closed: []; remove: [entry: TrackEntry] }>();

const discardOpen = ref(false);
const summary = ref<InstanceType<typeof StatusBanner> | null>(null);
const open = computed(() => props.editor.open.value);
const draft = computed(() => props.editor.draft.value);
const base = computed(() => props.editor.base.value);
const notice = computed(() => props.editor.notice.value);
const saving = computed(() => props.editor.saving.value);
const issues = computed(() => props.editor.issues.value);
const titleLength = computed(() => characterCount(draft.value.title));
const bytes = computed(() => utf8Bytes(draft.value.body));
const has = (field: TrackIssueField) =>
  issues.value.some((issue) => issue.field === field);
const bodyHint = computed(() =>
  bytes.value >= BODY_WARNING_BYTES && bytes.value <= BODY_BYTES
    ? `${props.copy.bodyHint} ${props.copy.bodyNearLimit}`
    : props.copy.bodyHint);
const agentLine = computed(() =>
  base.value !== null && base.value.updatedBy === 'agent'
    ? props.copy.editedByAssistant(
        formatRelativeTime(base.value.updatedAt, props.now, props.locale))
    : null);
const message = computed(() => {
  switch (notice.value) {
    case 'changed-elsewhere': return props.copy.changedElsewhere;
    case 'invalid': return props.copy.checkFields;
    case 'project-gone': return props.copy.projectGone;
    case 'full': return props.copy.full;
    case 'try-again': return props.copy.tryAgain;
    case 'session-lost': return props.copy.sessionLost;
    default: return null;
  }
});
const projectOptions = computed(() => {
  const chosen = draft.value.projectId;
  const known = chosen === null
    || props.projects.some((item) => item.id === chosen);
  return [
    { value: '', label: props.copy.noProject },
    ...props.projects.map((item) => ({ value: item.id, label: item.name })),
    ...(known ? [] : [{ value: chosen, label: props.copy.project }]),
  ];
});

watch(notice, async (next) => {
  if (next === null) return;
  await nextTick();
  summary.value?.focus();
});

function close(): void {
  discardOpen.value = false;
  props.editor.close();
  emit('closed');
}

function cancel(): void {
  if (props.editor.dirty.value) discardOpen.value = true;
  else close();
}

async function save(): Promise<void> {
  await props.editor.save();
  if (!props.editor.open.value) emit('closed');
}

async function reload(): Promise<void> {
  await props.editor.reload();
  if (!props.editor.open.value) emit('closed');
}
</script>

<template>
  <FormDialog
    :busy="saving"
    :cancel-label="copy.cancel"
    :close-label="copy.close"
    :open="open"
    :restore-focus="false"
    :submit-label="copy.save"
    :title="base === null ? copy.newTitle : copy.editTitle"
    class="sm:max-w-[36rem]"
    @cancel="cancel"
    @submit="save"
  >
    <p
      v-if="agentLine !== null"
      class="text-sm text-muted-foreground"
      data-testid="track-agent-line"
    >
      {{ agentLine }}
    </p>
    <StatusBanner
      v-if="message !== null"
      ref="summary"
      kind="error"
      testid="track-notice"
    >
      {{ message }}
      <Button
        v-if="notice === 'changed-elsewhere'"
        class="mt-2"
        data-action="track-reload"
        size="sm"
        type="button"
        variant="outline"
        @click="reload"
      >
        {{ copy.reload }}
      </Button>
    </StatusBanner>
    <FormField
      id="track-date"
      :error="has('date') ? copy.dateInvalid : undefined"
      :label="copy.date"
      name="date"
    >
      <template #default="{ id, describedBy, invalid }">
        <Input
          :id="id"
          v-model="draft.date"
          :aria-describedby="describedBy"
          :aria-invalid="invalid"
          :disabled="saving"
          :max="latestDate(now)"
          :min="FIRST_DATE"
          required
          type="date"
        />
      </template>
    </FormField>
    <div
      class="grid gap-1.5"
      data-field="kind"
    >
      <span
        aria-hidden="true"
        class="text-sm font-medium"
      >{{ copy.kind }}</span>
      <TrackKindControl
        :kinds="copy.kinds"
        :label="copy.kind"
        :model-value="draft.kind"
        @update:model-value="draft.kind = $event ?? draft.kind"
      />
    </div>
    <FormField
      id="track-title"
      :hint="copy.titleHint"
      :label="copy.entryTitle"
      name="title"
      required
    >
      <template #default="{ id, describedBy }">
        <Input
          :id="id"
          v-model="draft.title"
          :aria-describedby="describedBy"
          :aria-invalid="titleLength > TITLE_LENGTH || undefined"
          :disabled="saving"
          autocomplete="off"
          required
        />
        <span
          v-if="titleLength >= TITLE_LENGTH - COUNTER_WINDOW"
          :class="titleLength > TITLE_LENGTH
            ? 'text-destructive'
            : 'text-muted-foreground'"
          class="justify-self-end text-xs tabular-nums"
          data-testid="track-title-counter"
        >{{ copy.counter(titleLength, TITLE_LENGTH) }}</span>
      </template>
    </FormField>
    <FormField
      id="track-body"
      :error="has('body') ? copy.bodyOverLimit : undefined"
      :hint="bodyHint"
      :label="copy.body"
      name="body"
    >
      <template #default="{ id, describedBy, invalid }">
        <Textarea
          :id="id"
          v-model="draft.body"
          :aria-describedby="describedBy"
          :aria-invalid="invalid"
          :disabled="saving"
          :rows="6"
          class="max-h-[25rem] min-h-40"
        />
      </template>
    </FormField>
    <ProjectTechnologies
      id="track-technologies"
      v-model="draft.technologies"
      :copy="projectsCopy[locale]"
      :limit="ENTRY_TECHNOLOGY_LIMIT"
      :suggestions="suggestions"
      ignore-case
    />
    <TrackLinksField
      v-model="draft.links"
      :copy="copy"
      :disabled="saving"
      :issues="issues"
    />
    <SelectField
      id="track-project"
      :disabled="saving"
      :label="copy.project"
      :model-value="draft.projectId ?? ''"
      :options="projectOptions"
      name="projectId"
      @update:model-value="draft.projectId = $event === '' ? null : $event"
    />
    <template #footer>
      <Button
        v-if="base !== null"
        :disabled="saving"
        class="sm:mr-auto"
        data-action="track-dialog-delete"
        type="button"
        variant="destructive"
        @click="emit('remove', base)"
      >
        {{ copy.deleteEntry }}
      </Button>
      <Button
        :disabled="saving"
        data-action="track-cancel"
        type="button"
        variant="outline"
        @click="cancel"
      >
        {{ copy.cancel }}
      </Button>
      <Button
        :disabled="!editor.canSave.value"
        data-action="track-save"
        type="submit"
      >
        {{ copy.save }}
      </Button>
    </template>
  </FormDialog>
  <ConfirmDialog
    :cancel-label="copy.keepEditing"
    :confirm-label="copy.discard"
    :open="discardOpen"
    :title="copy.discardTitle"
    cancel-action="track-keep-editing"
    confirm-action="track-discard"
    destructive
    @cancel="discardOpen = false"
    @confirm="close"
  />
</template>
