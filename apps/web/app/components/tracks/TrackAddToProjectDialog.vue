<script setup lang="ts">
import { computed, ref, watch } from 'vue';

import CheckboxField from '@/components/app/CheckboxField.vue';
import FormDialog from '@/components/app/FormDialog.vue';
import SelectField from '@/components/app/SelectField.vue';
import StatusBanner from '@/components/app/StatusBanner.vue';
import {
  projectName,
  TECHNOLOGY_LIMIT,
} from '@/components/projects/projectDocument';
import {
  publicResumeCount,
  type TrackProjectsController,
} from '@/composables/useTrackProjects';
import { useHeldWork } from '@/composables/useUnsavedNavigationGuard';
import type { Locale } from '@/i18n/locale';
import { projectsCopy } from '@/i18n/projects';
import type { TracksCopy } from '@/i18n/tracks';
import type { TrackEntry } from './trackDocument';
import {
  appendedDescription,
  descriptionFits,
  missingTechnologies,
  technologiesFit,
} from './trackToProject';

const props = defineProps<{
  readonly entry: TrackEntry | null;
  readonly controller: TrackProjectsController;
  readonly copy: TracksCopy;
  readonly locale: Locale;
}>();
const emit = defineEmits<{ close: []; linked: [name: string] }>();

const projectId = ref('');
const addTechnologies = ref(false);
const addText = ref(false);
const language = ref('');

watch(() => props.entry, (entry, previous) => {
  if (entry === null || entry.id === previous?.id) return;
  projectId.value = entry.projectId ?? '';
  addTechnologies.value = false;
  addText.value = false;
}, { immediate: true });

useHeldWork(() => props.entry !== null && (
  projectId.value !== (props.entry.projectId ?? '')
  || addTechnologies.value || addText.value));

const library = computed(() => props.controller.library.value);
const project = computed(() =>
  library.value.find((item) => item.id === projectId.value));
const options = computed(() => [
  ...(project.value === undefined ? [{ value: '', label: '' }] : []),
  ...library.value.map((item) =>
    ({ value: item.id, label: projectName(item) })),
]);
const languages = computed(() => {
  const current = project.value;
  if (current === undefined) return [];
  return [
    current.defaultLanguage,
    ...Object.keys(current.text)
      .filter((key) => key !== current.defaultLanguage),
  ];
});
const chosenLanguage = computed(() =>
  languages.value.includes(language.value)
    ? language.value
    : languages.value[0] ?? '');
const missing = computed(() =>
  project.value === undefined || props.entry === null
    ? []
    : missingTechnologies(project.value, props.entry));
const technologiesBlocked = computed(() =>
  project.value !== undefined && props.entry !== null
  && !technologiesFit(project.value, props.entry));
const hasText = computed(() => (props.entry?.body ?? '') !== '');
const textBlocked = computed(() =>
  project.value !== undefined && props.entry !== null
  && !descriptionFits(appendedDescription(
    project.value, props.entry, chosenLanguage.value)));
const withTechnologies = computed(() => addTechnologies.value
  && missing.value.length > 0 && !technologiesBlocked.value);
const withText = computed(
  () => addText.value && hasText.value && !textBlocked.value);
const writes = computed(() => withTechnologies.value || withText.value);
const publicUnknown = computed(() => writes.value
  && props.controller.resumes.value === null
  && (project.value?.linkedResumeIds.length ?? 0) > 0);
const publicCount = computed(() =>
  project.value === undefined
    ? 0
    : publicResumeCount(
        project.value, props.controller.resumes.value ?? []));
const busy = computed(() => props.controller.busy.value);
const message = computed(() => {
  switch (props.controller.addNotice.value) {
    case 'changed': return props.copy.addChanged;
    case 'try-again': return props.copy.tryAgain;
    case 'session-lost': return props.copy.sessionLost;
    default: return publicUnknown.value ? props.copy.tryAgain : null;
  }
});

async function submit(): Promise<void> {
  const entry = props.entry;
  if (entry === null || project.value === undefined || publicUnknown.value) {
    return;
  }
  const outcome = await props.controller.add(entry, project.value.id, {
    technologies: withTechnologies.value,
    text: withText.value,
    language: chosenLanguage.value,
  });
  if (outcome.kind === 'open') return;
  if (outcome.kind === 'linked') emit('linked', outcome.name);
  emit('close');
}
</script>

<template>
  <FormDialog
    :busy="busy"
    :cancel-label="copy.cancel"
    :close-label="copy.close"
    :open="entry !== null"
    :restore-focus="false"
    :submit-disabled="project === undefined || publicUnknown"
    :submit-label="copy.addToProject"
    :title="copy.addTitle"
    class="sm:max-w-[36rem]"
    submit-action="track-add-submit"
    @cancel="emit('close')"
    @submit="submit"
  >
    <SelectField
      id="track-add-project"
      v-model="projectId"
      :disabled="busy"
      :label="copy.project"
      :options="options"
    />
    <CheckboxField
      v-if="missing.length > 0"
      id="track-add-technologies"
      :description="technologiesBlocked
        ? copy.technologiesFull(TECHNOLOGY_LIMIT)
        : undefined"
      :disabled="busy || technologiesBlocked"
      :label="copy.addMissing(missing.join(', '))"
      :model-value="withTechnologies"
      @update:model-value="addTechnologies = $event"
    />
    <CheckboxField
      v-if="hasText"
      id="track-add-text"
      :description="textBlocked ? copy.descriptionFull : undefined"
      :disabled="busy || textBlocked"
      :label="copy.appendText"
      :model-value="withText"
      @update:model-value="addText = $event"
    />
    <SelectField
      v-if="languages.length > 1"
      id="track-add-language"
      :disabled="busy"
      :label="copy.descriptionLanguage"
      :model-value="chosenLanguage"
      :options="languages.map((key) => ({
        value: key, label: projectsCopy[locale].languageName(key),
      }))"
      @update:model-value="language = $event"
    />
    <StatusBanner
      v-if="writes && publicCount > 0"
      alert-icon
      kind="info"
      testid="track-add-public"
    >
      {{ copy.publicResumes(publicCount) }}
    </StatusBanner>
    <StatusBanner
      v-if="message !== null"
      kind="error"
      testid="track-add-error"
    >
      {{ message }}
    </StatusBanner>
  </FormDialog>
</template>
