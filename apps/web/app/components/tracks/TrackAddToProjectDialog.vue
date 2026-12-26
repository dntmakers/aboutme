<script setup lang="ts">
import { computed, ref, watch } from 'vue';

import CheckboxField from '@/components/app/CheckboxField.vue';
import FormDialog from '@/components/app/FormDialog.vue';
import OpenSignIn from '@/components/app/OpenSignIn.vue';
import SelectField from '@/components/app/SelectField.vue';
import StatusBanner from '@/components/app/StatusBanner.vue';
import { Button } from '@/components/ui/button';
import {
  projectName,
  TECHNOLOGY_LIMIT,
} from '@/components/projects/projectDocument';
import { useAccountChanged } from '@/composables/useAuth';
import {
  publicResumeCount,
  type TrackProjectsController,
} from '@/composables/useTrackProjects';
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

const chosen = ref<string | null>(null);
const addTechnologies = ref(false);
const addText = ref(false);
const language = ref('');

watch(() => props.entry, (entry, previous) => {
  if (entry === null || entry.id === previous?.id) return;
  chosen.value = null;
  addTechnologies.value = false;
  addText.value = false;
}, { immediate: true });

const library = computed(() => props.controller.library.value);
const loaded = computed(() => props.controller.loaded.value);
const suggested = computed(() => props.entry?.projectId
  ?? (library.value.length === 1 ? library.value[0]?.id : undefined));
const project = computed(() => library.value.find(
  (item) => item.id === (chosen.value ?? suggested.value)));
const options = computed(() => [
  ...(project.value === undefined
    ? [{ value: '', label: props.copy.chooseProject }]
    : []),
  ...library.value.map((item) => ({
    value: item.id,
    label: projectName(item).trim() || projectsCopy[props.locale].untitled,
  })),
]);

const unsaved = computed(() => props.entry !== null && (
  (chosen.value !== null && chosen.value !== suggested.value)
  || addTechnologies.value || addText.value));

const accountChanged = useAccountChanged();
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
const alreadyLinked = computed(() => project.value !== undefined
  && project.value.id === props.entry?.projectId && !writes.value);
const publicUnknown = computed(() => writes.value
  && props.controller.resumes.value === null
  && (project.value?.linkedResumeIds.length ?? 0) > 0);
const publicCount = computed(() =>
  project.value === undefined
    ? 0
    : publicResumeCount(
        project.value, props.controller.resumes.value ?? []));
const busy = computed(() => props.controller.busy.value);
const sessionLost = computed(
  () => props.controller.addNotice.value === 'session-lost');
const message = computed(() => {
  switch (props.controller.addNotice.value) {
    case 'changed': return props.copy.addChanged;
    case 'try-again': return props.copy.tryAgain;
    case 'session-lost': return props.copy.sessionLost;
    default: return null;
  }
});

async function submit(): Promise<void> {
  const entry = props.entry;
  if (
    entry === null
    || project.value === undefined
    || publicUnknown.value
    || alreadyLinked.value
  ) return;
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
    :submit-disabled="project === undefined || publicUnknown
      || alreadyLinked"
    :submit-label="copy.addAction"
    :submit-note="accountChanged ? copy.otherAccount : undefined"
    :title="copy.addTitle"
    :unsaved="unsaved"
    class="sm:max-w-[36rem]"
    actions-in-row
    submit-action="track-add-submit"
    @cancel="emit('close')"
    @submit="submit"
  >
    <SelectField
      v-if="library.length > 0"
      id="track-add-project"
      :disabled="busy"
      :label="copy.project"
      :model-value="project?.id ?? ''"
      :options="options"
      @update:model-value="chosen = $event"
    />
    <p
      v-else-if="loaded"
      class="text-sm text-muted-foreground"
      role="status"
    >
      {{ copy.noProjects }}
    </p>
    <StatusBanner
      v-else-if="controller.loadFailed.value"
      kind="error"
      testid="track-add-projects-failed"
    >
      <p>{{ copy.projectsFailed }}</p>
      <Button
        class="mt-2 pointer-coarse:h-11"
        data-action="track-add-retry"
        size="sm"
        type="button"
        variant="outline"
        @click="controller.load()"
      >
        {{ copy.retry }}
      </Button>
    </StatusBanner>
    <p
      v-else
      class="text-sm text-muted-foreground"
      role="status"
    >
      {{ copy.loading }}
    </p>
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
      v-if="project !== undefined && hasText"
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
    <p
      v-if="alreadyLinked"
      class="text-sm text-muted-foreground"
      role="status"
    >
      {{ copy.alreadyLinked }}
    </p>
    <StatusBanner
      v-if="writes && publicCount > 0"
      alert-icon
      kind="info"
      testid="track-add-public"
    >
      {{ copy.publicResumes(publicCount) }}
    </StatusBanner>
    <p
      v-if="publicUnknown && !sessionLost
        && controller.resumesLoading.value"
      class="text-sm text-muted-foreground"
      data-testid="track-add-checking"
      role="status"
    >
      {{ copy.resumesChecking }}
    </p>
    <StatusBanner
      v-else-if="publicUnknown && !sessionLost"
      kind="error"
      testid="track-add-resumes-failed"
    >
      <p>{{ copy.resumesFailed }}</p>
      <Button
        class="mt-2 pointer-coarse:h-11"
        data-action="track-add-resumes-retry"
        size="sm"
        type="button"
        variant="outline"
        @click="controller.loadResumes()"
      >
        {{ copy.retry }}
      </Button>
    </StatusBanner>
    <StatusBanner
      v-if="message !== null"
      kind="error"
      testid="track-add-error"
    >
      {{ message }}
      <OpenSignIn v-if="sessionLost" />
      <Button
        v-if="sessionLost && publicUnknown"
        class="mt-2 pointer-coarse:h-11"
        data-action="track-add-session-retry"
        :disabled="controller.resumesLoading.value"
        size="sm"
        type="button"
        variant="outline"
        @click="controller.loadResumes()"
      >
        {{ copy.retry }}
      </Button>
    </StatusBanner>
  </FormDialog>
</template>
