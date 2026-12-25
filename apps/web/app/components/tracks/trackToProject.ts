import {
  characterCount,
  DESCRIPTION_BYTES,
  draftFromProject,
  requestFromDraft,
  TECHNOLOGY_LIMIT,
  TEXT_LIMITS,
  type CreateProjectRequest,
  type Project,
  type ProjectRequest,
} from '@/components/projects/projectDocument';
import { utf8Bytes, type TrackEntry } from './trackDocument';

const ENTITIES: Readonly<Record<string, string>> = {
  '&': '&amp;',
  '<': '&lt;',
  '>': '&gt;',
  '"': '&quot;',
  '\'': '&#39;',
};

function escapeText(value: string): string {
  return value.replace(/[&<>"']/gu, (char) => ENTITIES[char] ?? char);
}

export function descriptionFromText(text: string): string {
  return text
    .replace(/\r\n?/gu, '\n')
    .replace(/^(?:[ \t]*\n)+|(?:\n[ \t]*)+$/gu, '')
    .split(/\n(?:[ \t]*\n)+/u)
    .filter((paragraph) => paragraph.trim() !== '')
    .map((paragraph) =>
      `<p>${paragraph.split('\n').map(escapeText).join('<br>')}</p>`)
    .join('');
}

export interface NewProjectChoice {
  readonly name: string;
  readonly technologies: readonly string[];
  readonly useText: boolean;
  readonly repositoryUrl: string;
  readonly demoUrl: string;
}

export function descriptionFits(description: string): boolean {
  return utf8Bytes(description) <= DESCRIPTION_BYTES;
}

export function validProjectName(name: string): boolean {
  const trimmed = name.trim();
  return trimmed !== '' && characterCount(trimmed) <= TEXT_LIMITS.name;
}

export function projectFromTrack(
  entry: TrackEntry,
  choice: NewProjectChoice,
  language: string,
): CreateProjectRequest {
  const description = choice.useText ? descriptionFromText(entry.body) : '';
  return {
    ...(choice.repositoryUrl === ''
      ? {}
      : { repositoryUrl: choice.repositoryUrl }),
    ...(choice.demoUrl === '' ? {} : { demoUrl: choice.demoUrl }),
    ...(choice.technologies.length === 0
      ? {}
      : { technologies: [...choice.technologies] }),
    defaultLanguage: language,
    text: {
      [language]: {
        name: choice.name.trim(),
        ...(description === '' ? {} : { description }),
      },
    },
  };
}

export function missingTechnologies(
  project: Project,
  entry: TrackEntry,
): string[] {
  const known = new Set((project.technologies ?? [])
    .map((item) => item.toLowerCase()));
  return entry.technologies.filter((item) => !known.has(item.toLowerCase()));
}

export function technologiesFit(project: Project, entry: TrackEntry): boolean {
  return (project.technologies?.length ?? 0)
    + missingTechnologies(project, entry).length <= TECHNOLOGY_LIMIT;
}

export function appendedDescription(
  project: Project,
  entry: TrackEntry,
  language: string,
): string {
  return (project.text[language]?.description ?? '')
    + descriptionFromText(entry.body);
}

export interface ProjectAddition {
  readonly technologies: boolean;
  readonly text: boolean;
  readonly language: string;
}

export function mergedProject(
  project: Project,
  entry: TrackEntry,
  addition: ProjectAddition,
): ProjectRequest {
  const draft = draftFromProject(project);
  if (addition.technologies) {
    draft.technologies.push(...missingTechnologies(project, entry));
  }
  const text = draft.text[addition.language];
  if (addition.text && text !== undefined) {
    text.description = appendedDescription(project, entry, addition.language);
  }
  return requestFromDraft(draft);
}
