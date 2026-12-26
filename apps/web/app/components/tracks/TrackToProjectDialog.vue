<script setup lang="ts">
import { computed, nextTick, ref, watch } from 'vue';

import CheckboxField from '@/components/app/CheckboxField.vue';
import FormDialog from '@/components/app/FormDialog.vue';
import OpenSignIn from '@/components/app/OpenSignIn.vue';
import SelectField from '@/components/app/SelectField.vue';
import StatusBanner from '@/components/app/StatusBanner.vue';
import TextField from '@/components/app/TextField.vue';
import ProjectTechnologies
  from '@/components/projects/ProjectTechnologies.vue';
import { PROJECT_LIMIT } from '@/components/projects/projectDocument';
import { useAccountChanged } from '@/composables/useAuth';
import type { TrackProjectsController }
  from '@/composables/useTrackProjects';
import { useRevealedKeys } from '@/composables/useRevealedKeys';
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
const technologyText = ref('');
const technologyField
  = ref<InstanceType<typeof ProjectTechnologies> | null>(null);
const validName = computed(() => validProjectName(name.value));
const revealed = useRevealedKeys(() => validName.value ? [] : ['name']);
const useText = ref(true);
const repository = ref('');
const demo = ref('');

watch(() => props.entry, (entry, previous) => {
  if (entry === null || entry.id === previous?.id) return;
  name.value = entry.title;
  technologies.value = [...entry.technologies];
  technologyText.value = '';
  revealed.reset();
  useText.value = entry.body !== '';
  repository.value = '';
  demo.value = '';
}, { immediate: true });

const unsaved = computed(() => props.entry !== null && (
  name.value !== props.entry.title
  || technologyText.value.trim() !== ''
  || technologies.value.join('\n') !== props.entry.technologies.join('\n')
  || useText.value !== (props.entry.body !== '')
  || repository.value !== '' || demo.value !== ''));

const accountChanged = useAccountChanged();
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
  if (entry === null) return;
  revealed.reveal('name');
  const held = technologyField.value?.commit() ?? null;
  if (!validName.value || held !== null) {
    await nextTick();
    document.getElementById(
      validName.value ? 'track-project-technologies' : 'track-project-name',
    )?.focus();
    return;
  }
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
    :submit-disabled="name.trim() === ''"
    :submit-label="copy.createProject"
    :submit-note="accountChanged ? copy.otherAccount : undefined"
    :title="copy.startTitle"
    :unsaved="unsaved"
    class="sm:max-w-[36rem]"
    actions-in-row
    submit-action="track-project-create"
    @cancel="emit('close')"
    @submit="submit"
  >
    <TextField
      id="track-project-name"
      v-model="name"
      :disabled="busy"
      :error="revealed.shows('name')
        ? projectsCopy[locale].createInvalid
        : undefined"
      :label="copy.projectName"
      autocomplete="off"
      name="name"
      required
      @focusout="name.trim() !== '' && revealed.reveal('name')"
    />
    <ProjectTechnologies
      id="track-project-technologies"
      ref="technologyField"
      v-model="technologies"
      v-model:text="technologyText"
      :copy="projectsCopy[locale]"
      :disabled="busy"
      ignore-case
    />
    <CheckboxField
      v-if="hasText"
      id="track-project-use-text"
      :description="textFits ? undefined : copy.descriptionFull"
      :disabled="busy || !textFits"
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
      <OpenSignIn
        v-if="controller.startNotice.value === 'session-lost'"
      />
    </StatusBanner>
  </FormDialog>
</template>
