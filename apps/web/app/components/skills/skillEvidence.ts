import type { components } from '../../api/generated/openapi';

type Schemas = components['schemas'];

export type SkillEvidence = Schemas['SkillEvidence'];
export type SkillEvidenceSkill = Schemas['SkillEvidenceSkill'];
export type SkillEvidenceProject = Schemas['SkillEvidenceProject'];
export type SkillEvidenceResume = Schemas['SkillEvidenceResume'];
export type EvidenceState = Schemas['SkillEvidenceState'];

const STATES: ReadonlySet<unknown> = new Set(['github', 'project', 'none']);

function isRecord(value: unknown): value is Record<string, unknown> {
  return typeof value === 'object' && value !== null && !Array.isArray(value);
}

function isText(value: unknown): value is string {
  return typeof value === 'string';
}

function isCount(value: unknown): boolean {
  return Number.isInteger(value) && (value as number) >= 0;
}

function every(
  value: unknown,
  check: (item: Record<string, unknown>) => boolean,
): boolean {
  return Array.isArray(value)
    && value.every((item) => isRecord(item) && check(item));
}

function isProject(item: Record<string, unknown>): boolean {
  return isText(item.id) && isText(item.name)
    && isCount(item.confirmedEvidence)
    && Array.isArray(item.resumeIds) && item.resumeIds.every(isText);
}

function isSkill(item: Record<string, unknown>): boolean {
  return isText(item.key) && isText(item.name) && STATES.has(item.evidence)
    && every(item.listings, (listing) =>
      isText(listing.resumeId) && isText(listing.entryId)
      && isText(listing.name))
    && every(item.matches, (match) =>
      isText(match.projectId) && isText(match.technology));
}

export function isSkillEvidence(value: unknown): value is SkillEvidence {
  return isRecord(value)
    && isCount(value.aliasVersion)
    && typeof value.evidenceAvailable === 'boolean'
    && typeof value.truncated === 'boolean'
    && isCount(value.projectCount)
    && every(value.resumes, (resume) =>
      isText(resume.id) && isText(resume.title) && isText(resume.lng))
    && every(value.projects, isProject)
    && every(value.skills, isSkill);
}
