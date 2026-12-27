<script setup lang="ts">
import { CircleDashed, Folder, FolderGit2 } from '@lucide/vue';

import type { SkillsCopy } from '@/i18n/skills';
import type { SkillEvidenceSkill } from './skillEvidence';
import SkillEvidenceProjects from './SkillEvidenceProjects.vue';
import type { ProjectLine } from './skillEvidenceState';

const props = defineProps<{
  readonly copy: SkillsCopy;
  readonly skill: SkillEvidenceSkill;
  readonly tags: readonly { readonly id: string; readonly title: string }[];
  readonly resumes: readonly { readonly id: string; readonly title: string }[];
  readonly projects: readonly ProjectLine[];
  readonly libraryEmpty: boolean;
}>();

const MARKS = { github: FolderGit2, project: Folder, none: CircleDashed };
const stateLabel = computed(() => ({
  github: props.copy.stateGithub,
  project: props.copy.stateProject,
  none: props.copy.stateNone,
})[props.skill.evidence]);
</script>

<template>
  <li
    class="grid min-w-0 gap-3 p-4 md:grid-cols-[18rem_minmax(0,1fr)]
      md:gap-x-8 md:px-6 md:py-5"
    :data-evidence="skill.evidence"
    :data-skill="skill.key"
  >
    <div class="flex min-w-0 gap-3">
      <component
        :is="MARKS[skill.evidence]"
        aria-hidden="true"
        class="mt-px size-5 shrink-0 text-muted-foreground"
      />
      <div class="min-w-0">
        <h2
          class="text-base font-semibold [overflow-wrap:anywhere]"
          translate="no"
        >
          {{ skill.name }}
        </h2>
        <p
          class="text-sm text-muted-foreground"
          data-skill-state
        >
          {{ stateLabel }}
        </p>
        <div
          v-if="tags.length > 0"
          class="mt-2"
          data-skill-resumes
        >
          <span class="sr-only">{{ copy.listedOn }}</span>
          <ul class="flex min-w-0 flex-wrap gap-1.5">
            <li
              v-for="tag in tags"
              :key="tag.id"
              class="max-w-64 min-w-0 rounded-full bg-surface-mist px-2.5 py-1
                text-xs font-semibold"
              :title="tag.title"
              translate="no"
            >
              <span class="-mt-[0.3em] block truncate pt-[0.3em]">
                {{ tag.title }}
              </span>
            </li>
          </ul>
        </div>
      </div>
    </div>
    <div
      v-if="skill.evidence !== 'none' || !libraryEmpty"
      class="min-w-0 pl-8 md:pl-0"
    >
      <SkillEvidenceProjects
        :copy="copy"
        :evidence="skill.evidence"
        :projects="projects"
        :resumes="resumes"
        :skill="skill.name"
      />
    </div>
  </li>
</template>
