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
import { useRevealedKeys } from '@/composables/useRevealedKeys';
import type { TrackEditorController } from '@/composables/useTracks';
import type { Locale } from '@/i18n/locale';
import { projectsCopy } from '@/i18n/projects';
import type { TracksCopy } from '@/i18n/tracks';
import { trimText } from '@/utils/plainText';
import { formatRelativeTime } from '@/utils/relativeTime';
import { useDialogAccountChange } from './accountChange';
import {
  BODY_BYTES,
  BODY_WARNING_BYTES,
  ENTRY_TECHNOLOGY_LIMIT,
  FIRST_DATE,
  TITLE_LENGTH,
  utf8Bytes,
  type TrackEntry,
  type TrackIssue,
  type TrackLinkPart,
} from './trackDocument';
import {
  issueControl,
  issueKey,
  issueMessage,
  keyAfterLinkRemoval,
  linkKey,
} from './trackIssues';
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
const latest = computed(() => props.editor.latest.value);
const { technologyText } = props.editor;
const { changed: accountChanged, showNotice }
  = useDialogAccountChange(() => open.value);
const technologies
  = ref<InstanceType<typeof ProjectTechnologies> | null>(null);
const revealed = useRevealedKeys(() => issues.value.map(issueKey));
const titleLength = computed(
  () => characterCount(trimText(draft.value.title)));
const bytes = computed(() => utf8Bytes(draft.value.body));
const bodyHint = computed(() => {
  if (bytes.value < BODY_WARNING_BYTES || errorOf('body') !== undefined) {
    return props.copy.bodyHint;
  }
  return `${props.copy.bodyHint} ${bytes.value > BODY_BYTES
    ? props.copy.bodyOverLimit
    : props.copy.bodyNearLimit}`;
});
const technologiesError = computed(() => {
  const issue = issueOf('technologies');
  return issue === undefined ? undefined : messageOf(issue);
});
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

function issueOf(key: string): TrackIssue | undefined {
  return issues.value.find((issue) => issueKey(issue) === key);
}

function messageOf(issue: TrackIssue): string {
  return issueMessage(issue, props.copy, latest.value, props.locale);
}

function errorOf(key: string): string | undefined {
  const issue = issueOf(key);
  return issue !== undefined && revealed.shows(key)
    ? messageOf(issue)
    : undefined;
}

function left(key: string): void {
  if (issueOf(key)?.code !== 'required') revealed.reveal(key);
}

function linkRemoving(index: number): void {
  revealed.rename((key) => keyAfterLinkRemoval(key, index));
}

function linkError(index: number, part: TrackLinkPart): string | undefined {
  return errorOf(linkKey(index, part));
}

watch([open, base], () => revealed.reset());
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

function firstBlocked(): string | null {
  const held = technologies.value?.commit() ?? null;
  const first = issues.value[0];
  if (held !== null && (first === undefined || first.field === 'links')) {
    return 'track-technologies';
  }
  return first === undefined ? null : issueControl(first);
}

async function save(): Promise<void> {
  const blocked = firstBlocked();
  if (blocked !== null) {
    revealed.reveal(...issues.value.map(issueKey));
    await nextTick();
    document.getElementById(blocked)?.focus();
    return;
  }
  await props.editor.save();
  showNotice();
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
    :submit-note="accountChanged ? copy.otherAccount : undefined"
    :submit-label="copy.save"
    :title="base === null ? copy.newTitle : copy.editTitle"
    class="sm:max-w-[36rem]"
    pinned-actions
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
      <p>{{ message }}</p>
      <Button
        v-if="notice === 'changed-elsewhere'"
        class="mt-2 pointer-coarse:h-11"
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
      :error="errorOf('date')"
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
          :max="latest"
          :min="FIRST_DATE"
          required
          type="date"
          @blur="left('date')"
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
        :disabled="saving"
        :kinds="copy.kinds"
        :label="copy.kind"
        :model-value="draft.kind"
        @update:model-value="draft.kind = $event ?? draft.kind"
      />
    </div>
    <FormField
      id="track-title"
      :error="errorOf('title')"
      :hint="copy.titleHint"
      :label="copy.entryTitle"
      name="title"
      required
    >
      <template #default="{ id, describedBy, invalid }">
        <Input
          :id="id"
          v-model="draft.title"
          :aria-describedby="describedBy"
          :aria-invalid="invalid"
          :disabled="saving"
          autocomplete="off"
          required
          @blur="left('title')"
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
      :error="errorOf('body')"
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
          :rows="4"
          class="max-h-[25rem] min-h-28"
          @blur="left('body')"
        />
      </template>
    </FormField>
    <ProjectTechnologies
      id="track-technologies"
      ref="technologies"
      v-model="draft.technologies"
      v-model:text="technologyText"
      :copy="projectsCopy[locale]"
      :disabled="saving"
      :error="technologiesError"
      :limit="ENTRY_TECHNOLOGY_LIMIT"
      :suggestions="suggestions"
      ignore-case
    />
    <TrackLinksField
      v-model="draft.links"
      :copy="copy"
      :disabled="saving"
      :error-for="linkError"
      @left="(index, part) => left(linkKey(index, part))"
      @removing="linkRemoving"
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
    <template #footer="{ noteId }">
      <Button
        v-if="base !== null"
        :disabled="saving"
        class="pointer-coarse:h-11 sm:mr-auto"
        data-action="track-dialog-delete"
        type="button"
        variant="destructive"
        @click="emit('remove', base)"
      >
        {{ copy.deleteEntry }}
      </Button>
      <Button
        :disabled="saving"
        class="pointer-coarse:h-11"
        data-action="track-cancel"
        type="button"
        variant="outline"
        @click="cancel"
      >
        {{ copy.cancel }}
      </Button>
      <Button
        :aria-describedby="noteId"
        :aria-disabled="accountChanged || undefined"
        :disabled="!editor.canSave.value"
        class="aria-disabled:opacity-50 pointer-coarse:h-11"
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
