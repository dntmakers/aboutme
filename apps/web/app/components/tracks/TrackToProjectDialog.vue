<script setup lang="ts">
import { computed, ref, watch } from 'vue';

import CheckboxField from '@/components/app/CheckboxField.vue';
import FormDialog from '@/components/app/FormDialog.vue';
import SelectField from '@/components/app/SelectField.vue';
import StatusBanner from '@/components/app/StatusBanner.vue';
import TextField from '@/components/app/TextField.vue';
import ProjectTechnologies
  from '@/components/projects/ProjectTechnologies.vue';
import { PROJECT_LIMIT } from '@/components/projects/projectDocument';
import type { TrackProjectsController }
  from '@/composables/useTrackProjects';
import { useHeldWork } from '@/composables/useUnsavedNavigationGuard';
import type { Locale } from '@/i18n/locale';
import { projectsCopy } from '@/i18n/projects';
import type { TracksCopy } from '@/i18n/tracks';
import { linkText, type TrackEntry } from './trackDocument';
import {
  descriptionFits,
  descriptionFromText,
  projectFromTrack,
  validProjectName,
} from './trackToProject';

const props = defineProps<{
  readonly entry: TrackEntry | null;
  readonly controller: TrackProjectsController;
  readonly copy: TracksCopy;
  readonly locale: Locale;
}>();
const emit = defineEmits<{ close: [] }>();

const name = ref('');
const technologies = ref<string[]>([]);
const useText = ref(true);
const repository = ref('');
const demo = ref('');

watch(() => props.entry, (entry, previous) => {
  if (entry === null || entry.id === previous?.id) return;
  name.value = entry.title;
  technologies.value = [...entry.technologies];
  useText.value = entry.body !== '';
  repository.value = '';
  demo.value = '';
}, { immediate: true });

useHeldWork(() => props.entry !== null && (
  name.value !== props.entry.title
  || technologies.value.join('\n') !== props.entry.technologies.join('\n')
  || useText.value !== (props.entry.body !== '')
  || repository.value !== '' || demo.value !== ''));

const hasText = computed(() => (props.entry?.body ?? '') !== '');
const textFits = computed(() =>
  descriptionFits(descriptionFromText(props.entry?.body ?? '')));
const useDescription = computed(
  () => useText.value && hasText.value && textFits.value);
const linkOptions = computed(() => [
  { value: '', label: props.copy.noLink },
  ...(props.entry?.links ?? []).map((link) =>
    ({ value: link.url, label: linkText(link) })),
]);
const busy = computed(() => props.controller.busy.value);
const message = computed(() => {
  switch (props.controller.startNotice.value) {
    case 'limit': return props.copy.startLimit(PROJECT_LIMIT);
    case 'invalid': return props.copy.startInvalid;
    case 'try-again': return props.copy.tryAgain;
    case 'session-lost': return props.copy.sessionLost;
    default: return null;
  }
});

async function submit(): Promise<void> {
  const entry = props.entry;
  if (entry === null || !validProjectName(name.value)) return;
  const done = await props.controller.start(entry, projectFromTrack(entry, {
    name: name.value,
    technologies: technologies.value,
    useText: useDescription.value,
    repositoryUrl: repository.value,
    demoUrl: demo.value,
  }, props.locale));
  if (done) emit('close');
}
</script>

<template>
  <FormDialog
    :busy="busy"
    :cancel-label="copy.cancel"
    :close-label="copy.close"
    :description="copy.startDescription"
    :open="entry !== null"
    :restore-focus="false"
    :submit-disabled="!validProjectName(name)"
    :submit-label="copy.createProject"
    :title="copy.startTitle"
    class="sm:max-w-[36rem]"
    submit-action="track-project-create"
    @cancel="emit('close')"
    @submit="submit"
  >
    <TextField
      id="track-project-name"
      v-model="name"
      :disabled="busy"
      :error="name.trim() !== '' && !validProjectName(name)
        ? projectsCopy[locale].createInvalid
        : undefined"
      :label="copy.projectName"
      autocomplete="off"
      name="name"
      required
    />
    <ProjectTechnologies
      id="track-project-technologies"
      v-model="technologies"
      :copy="projectsCopy[locale]"
      ignore-case
    />
    <CheckboxField
      id="track-project-use-text"
      :description="hasText && !textFits ? copy.descriptionFull : undefined"
      :disabled="busy || !hasText || !textFits"
      :label="copy.useText"
      :model-value="useDescription"
      @update:model-value="useText = $event"
    />
    <SelectField
      id="track-project-repository"
      v-model="repository"
      :disabled="busy"
      :label="copy.repositoryLink"
      :options="linkOptions"
    />
    <SelectField
      id="track-project-demo"
      v-model="demo"
      :disabled="busy"
      :label="copy.demoLink"
      :options="linkOptions"
    />
    <StatusBanner
      v-if="message !== null"
      kind="error"
      testid="track-project-error"
    >
      {{ message }}
    </StatusBanner>
  </FormDialog>
</template>
