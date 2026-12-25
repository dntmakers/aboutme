<script setup lang="ts">
import type { SkillsCopy } from '@/i18n/skills';
import type { SkillEvidence, SkillEvidenceSkill } from './skillEvidence';
import SkillEvidenceRow from './SkillEvidenceRow.vue';
import { projectLines, resumeTags } from './skillEvidenceState';

const props = defineProps<{
  readonly copy: SkillsCopy;
  readonly data: SkillEvidence;
  readonly skills: readonly SkillEvidenceSkill[];
  readonly showTags: boolean;
  readonly busy: boolean;
}>();

const rows = computed(() => props.skills.map((skill) => ({
  skill,
  tags: props.showTags ? resumeTags(props.data, skill) : [],
  projects: projectLines(props.data, skill),
})));
</script>

<template>
  <ul
    :aria-busy="busy"
    :aria-label="copy.listLabel"
    class="divide-y divide-hairline rounded-[var(--radius-card)] border
      border-border bg-card"
    data-testid="skills-list"
  >
    <SkillEvidenceRow
      v-for="row in rows"
      :key="row.skill.key"
      :copy="copy"
      :projects="row.projects"
      :skill="row.skill"
      :tags="row.tags"
    />
    <li
      v-if="rows.length === 0"
      class="p-4 text-sm text-muted-foreground md:px-6 md:py-5"
      data-testid="skills-empty-filter"
    >
      {{ copy.emptyFilter }}
    </li>
  </ul>
</template>
