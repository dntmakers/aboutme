import type {
  EvidenceState,
  SkillEvidence,
  SkillEvidenceSkill,
} from './skillEvidence';

export type EvidenceFilter = 'all' | EvidenceState;

export const SHOWN_PROJECTS = 3;

export interface SkillChoice {
  readonly resumeId: string | null;
  readonly filter: EvidenceFilter;
}

type RouteQuery = Readonly<Record<string, unknown>>;

export function parseSkillQuery(query: RouteQuery): SkillChoice {
  const { resumeId, evidence } = query;
  return {
    resumeId: typeof resumeId === 'string' && resumeId !== ''
      ? resumeId
      : null,
    filter: evidence === 'github' || evidence === 'project'
      || evidence === 'none'
      ? evidence
      : 'all',
  };
}

export function skillRouteQuery(choice: SkillChoice): Record<string, string> {
  return {
    ...(choice.resumeId === null ? {} : { resumeId: choice.resumeId }),
    ...(choice.filter === 'all' ? {} : { evidence: choice.filter }),
  };
}

export function sameSkillQuery(
  query: RouteQuery,
  wanted: Readonly<Record<string, string>>,
): boolean {
  const names = Object.keys(query);
  return names.length === Object.keys(wanted).length
    && names.every((name) => query[name] === wanted[name]);
}

export type MetaPart
  = | { readonly kind: 'githubItems'; readonly count: number }
    | { readonly kind: 'noGithubItems' }
    | { readonly kind: 'writtenAs'; readonly technology: string }
    | { readonly kind: 'notShown' };

export interface ProjectLine {
  readonly id: string;
  readonly name: string;
  readonly parts: readonly MetaPart[];
}

export function skillsForResume(
  data: SkillEvidence,
  resumeId: string | null,
): readonly SkillEvidenceSkill[] {
  return resumeId === null
    ? data.skills
    : data.skills.filter((skill) =>
        skill.listings.some((listing) => listing.resumeId === resumeId));
}

export function filterCounts(
  skills: readonly SkillEvidenceSkill[],
): Record<EvidenceFilter, number> {
  const counts = { all: skills.length, github: 0, project: 0, none: 0 };
  for (const skill of skills) counts[skill.evidence] += 1;
  return counts;
}

export function filterSkills(
  skills: readonly SkillEvidenceSkill[],
  filter: EvidenceFilter,
): readonly SkillEvidenceSkill[] {
  return filter === 'all'
    ? skills
    : skills.filter((skill) => skill.evidence === filter);
}

export function availableFilters(
  evidenceAvailable: boolean,
): readonly EvidenceFilter[] {
  return evidenceAvailable
    ? ['all', 'github', 'project', 'none']
    : ['all', 'project', 'none'];
}

export function keptResumeId(
  data: SkillEvidence,
  resumeId: string | null,
): string | null {
  return data.resumes.length >= 2
    && data.resumes.some((resume) => resume.id === resumeId)
    ? resumeId
    : null;
}

export function keptFilter(
  data: SkillEvidence,
  filter: EvidenceFilter,
): EvidenceFilter {
  return availableFilters(data.evidenceAvailable).includes(filter)
    ? filter
    : 'all';
}

function fold(value: string): string {
  return value.trim().toLowerCase();
}

export function projectLines(
  data: SkillEvidence,
  skill: SkillEvidenceSkill,
): readonly ProjectLine[] {
  const listed = new Set(skill.listings.map((listing) => listing.resumeId));
  return skill.matches.flatMap((match) => {
    const project = data.projects.find((item) => item.id === match.projectId);
    if (project === undefined) return [];
    const parts: MetaPart[] = [];
    if (data.evidenceAvailable) {
      parts.push(project.confirmedEvidence > 0
        ? { kind: 'githubItems', count: project.confirmedEvidence }
        : { kind: 'noGithubItems' });
    }
    if (fold(match.technology) !== fold(skill.name)) {
      parts.push({ kind: 'writtenAs', technology: match.technology });
    }
    if (!project.resumeIds.some((id) => listed.has(id))) {
      parts.push({ kind: 'notShown' });
    }
    return [{ id: project.id, name: project.name, parts }];
  });
}

export function resumeTags(
  data: SkillEvidence,
  skill: SkillEvidenceSkill,
): readonly { readonly id: string; readonly title: string }[] {
  const listed = new Set(skill.listings.map((listing) => listing.resumeId));
  return data.resumes
    .filter((resume) => listed.has(resume.id))
    .map(({ id, title }) => ({ id, title }));
}
