<script setup lang="ts">
import { useId } from 'vue';

import { Button } from '@/components/ui/button';
import type { SkillsCopy } from '@/i18n/skills';
import type { EvidenceState } from './skillEvidence';
import {
  SHOWN_PROJECTS,
  type MetaPart,
  type ProjectLine,
} from './skillEvidenceState';

const props = defineProps<{
  readonly copy: SkillsCopy;
  readonly skill: string;
  readonly evidence: EvidenceState;
  readonly resumes: readonly { readonly id: string; readonly title: string }[];
  readonly projects: readonly ProjectLine[];
}>();

const linkClass = 'inline-flex w-fit max-w-full items-center font-semibold '
  + 'text-link [overflow-wrap:anywhere] hover:underline '
  + 'focus-visible:underline pointer-coarse:min-h-11';
const listId = useId();
const expanded = ref(false);
const shown = computed(() => expanded.value
  ? props.projects
  : props.projects.slice(0, SHOWN_PROJECTS));
const hidden = computed(() => props.projects.length - SHOWN_PROJECTS);

function partText(part: MetaPart): string {
  switch (part.kind) {
    case 'githubItems':
      return props.copy.githubItems(part.count);
    case 'noGithubItems':
      return props.copy.noGithubItems;
    case 'writtenAs':
      return props.copy.writtenAs(part.technology);
    case 'notShown':
      return props.copy.notShown;
  }
}

function meta(line: ProjectLine): string {
  return line.parts.map(partText).join(' · ');
}
</script>

<template>
  <div
    v-if="evidence === 'none'"
    class="space-y-2 text-sm"
  >
    <p class="text-muted-foreground">
      {{ copy.noneHint }}
    </p>
    <div class="flex flex-wrap gap-x-5 gap-y-1">
      <NuxtLink
        v-for="resume in resumes"
        :key="resume.id"
        :class="linkClass"
        data-action="skills-open-resume"
        :to="`/app/resumes/${encodeURIComponent(resume.id)}`"
      >
        {{ copy.openResume(resume.title) }}
      </NuxtLink>
      <NuxtLink
        :class="linkClass"
        data-action="skills-open-projects"
        to="/app/projects"
      >
        {{ copy.openProjects }}
      </NuxtLink>
    </div>
  </div>
  <div
    v-else
    class="space-y-3"
  >
    <ul
      :id="listId"
      :aria-label="copy.projectsLabel(skill)"
      class="space-y-3"
    >
      <li
        v-for="project in shown"
        :key="project.id"
        class="min-w-0 [overflow-wrap:anywhere]"
        data-skill-project
      >
        <NuxtLink
          class="inline-flex items-center text-base font-semibold text-link
            hover:underline focus-visible:underline pointer-coarse:min-h-11"
          :to="`/app/projects/${encodeURIComponent(project.id)}`"
          translate="no"
        >
          {{ project.name }}
        </NuxtLink>
        <p
          v-if="project.parts.length > 0"
          class="text-sm text-muted-foreground"
          data-skill-meta
        >
          {{ meta(project) }}
        </p>
      </li>
    </ul>
    <Button
      v-if="hidden > 0"
      :aria-controls="listId"
      :aria-expanded="expanded"
      class="-ml-3.5 pointer-coarse:h-11"
      data-action="skills-more-projects"
      size="sm"
      type="button"
      variant="ghost"
      @click="expanded = !expanded"
    >
      {{ expanded ? copy.fewerProjects : copy.moreProjects(hidden) }}
    </Button>
  </div>
</template>
