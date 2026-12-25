<script setup lang="ts">
import SelectField from '@/components/app/SelectField.vue';
import type { SkillsCopy } from '@/i18n/skills';
import type { SkillEvidenceResume } from './skillEvidence';
import {
  availableFilters,
  type EvidenceFilter,
} from './skillEvidenceState';

const props = defineProps<{
  readonly copy: SkillsCopy;
  readonly resumes: readonly SkillEvidenceResume[];
  readonly resumeId: string | null;
  readonly filter: EvidenceFilter;
  readonly counts: Readonly<Record<EvidenceFilter, number>>;
  readonly evidenceAvailable: boolean;
}>();
const emit = defineEmits<{
  resume: [id: string | null];
  filter: [filter: EvidenceFilter];
}>();

const filters = computed(() => availableFilters(props.evidenceAvailable));
const resumeOptions = computed(() => [
  { value: '', label: props.copy.allResumes },
  ...props.resumes.map(({ id, title }) => ({ value: id, label: title })),
]);
const chips = computed(() => {
  const text = {
    all: props.copy.filterAll,
    github: props.copy.filterGithub,
    project: props.copy.filterProject,
    none: props.copy.filterNone,
  };
  return filters.value.map((value) => ({
    value,
    text: text[value](props.counts[value]),
    name: props.copy.filterName(
      props.copy.filterLabels[value], props.counts[value],
    ),
  }));
});

function onKeydown(event: KeyboardEvent): void {
  if (event.altKey || event.ctrlKey || event.metaKey) return;
  const all = filters.value;
  const index = all.indexOf(props.filter);
  const next = {
    ArrowLeft: (index - 1 + all.length) % all.length,
    ArrowRight: (index + 1) % all.length,
    Home: 0,
    End: all.length - 1,
  }[event.key];
  if (next === undefined) return;
  event.preventDefault();
  const value = all[next]!;
  emit('filter', value);
  (event.currentTarget as HTMLElement)
    .querySelector<HTMLElement>(`[data-filter="${value}"]`)
    ?.focus();
}
</script>

<template>
  <div class="grid gap-3">
    <SelectField
      v-if="resumes.length >= 2"
      class="w-full min-[40rem]:w-64
        [&_[data-slot=native-select-wrapper]]:w-full"
      :control-attrs="{ 'data-testid': 'skills-resume' }"
      :label="copy.resumeLabel"
      :model-value="resumeId ?? ''"
      :options="resumeOptions"
      @update:model-value="emit('resume', $event === '' ? null : $event)"
    />
    <div
      :aria-label="copy.filterLabel"
      class="flex flex-wrap gap-2"
      data-testid="skills-filters"
      role="radiogroup"
      @keydown="onKeydown"
    >
      <button
        v-for="chip in chips"
        :key="chip.value"
        :aria-checked="chip.value === filter"
        :aria-label="chip.name"
        class="h-9 rounded-full border border-control px-4 text-sm font-medium
          whitespace-nowrap transition-colors pointer-coarse:h-11
          aria-checked:border-foreground aria-checked:bg-foreground
          aria-checked:font-semibold aria-checked:text-background
          [&:not([aria-checked=true])]:hover:bg-accent
          forced-colors:aria-checked:border-[Highlight]
          forced-colors:aria-checked:bg-[Highlight]
          forced-colors:aria-checked:text-[HighlightText]
          forced-colors:aria-checked:forced-color-adjust-none"
        :data-filter="chip.value"
        role="radio"
        :tabindex="chip.value === filter ? 0 : -1"
        type="button"
        @click="emit('filter', chip.value)"
      >
        {{ chip.text }}
      </button>
    </div>
  </div>
</template>
