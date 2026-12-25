import type { components } from '@/api/generated/openapi';
import {
  canonicalJSON,
  characterCount,
  isIsoDate,
  isRecord,
  isRevision,
} from '@/components/projects/projectDocument';

export type TrackEntry = components['schemas']['TrackEntry'];
export type TrackEntryContent = components['schemas']['TrackEntryContent'];
export type TrackKind = components['schemas']['TrackKind'];
export type TrackLink = components['schemas']['TrackLink'];

export const TRACK_KINDS: readonly TrackKind[] = [
  'learning', 'work', 'project', 'achievement', 'note',
];
export const ENTRY_LIMIT = 1000;
export const TITLE_LENGTH = 120;
export const BODY_BYTES = 8192;
export const BODY_WARNING_BYTES = Math.ceil(BODY_BYTES * 0.9);
export const ENTRY_TECHNOLOGY_LIMIT = 10;
export const ENTRY_TECHNOLOGY_LENGTH = 40;
export const LINK_LIMIT = 5;
export const URL_LENGTH = 1024;
export const LABEL_LENGTH = 80;
export const FIRST_DATE = '1970-01-01';
const DAY_MS = 86_400_000;

export interface TrackLinkDraft {
  url: string;
  label: string;
}

export interface TrackDraft {
  date: string;
  kind: TrackKind;
  title: string;
  body: string;
  technologies: string[];
  links: TrackLinkDraft[];
  projectId: string | null;
}

export type TrackIssueField
  = 'date' | 'title' | 'body' | 'technologies' | 'links';

export interface TrackIssue {
  readonly field: TrackIssueField;
  readonly code: 'required' | 'maxLength' | 'format' | 'maxItems' | 'range';
  readonly index?: number;
}

function twoDigits(value: number): string {
  return String(value).padStart(2, '0');
}

export function localToday(now: Date): string {
  return [
    now.getFullYear(),
    twoDigits(now.getMonth() + 1),
    twoDigits(now.getDate()),
  ].join('-');
}

export function latestDate(now: Date): string {
  return new Date(now.getTime() + DAY_MS).toISOString().slice(0, 10);
}

export function utf8Bytes(value: string): number {
  return new TextEncoder().encode(value).byteLength;
}

export function emptyDraft(now: Date): TrackDraft {
  return {
    date: localToday(now),
    kind: 'learning',
    title: '',
    body: '',
    technologies: [],
    links: [],
    projectId: null,
  };
}

export function draftFromEntry(entry: TrackEntry): TrackDraft {
  return {
    date: entry.date,
    kind: entry.kind,
    title: entry.title,
    body: entry.body,
    technologies: [...entry.technologies],
    links: entry.links.map((link) =>
      ({ url: link.url, label: link.label ?? '' })),
    projectId: entry.projectId,
  };
}

function blankLink(link: TrackLinkDraft): boolean {
  return link.url.trim() === '' && link.label.trim() === '';
}

export function contentFromDraft(draft: TrackDraft): TrackEntryContent {
  return {
    date: draft.date,
    kind: draft.kind,
    title: draft.title.trim(),
    body: draft.body.replace(/\r\n?/gu, '\n'),
    technologies: [...draft.technologies],
    links: draft.links.filter((link) => !blankLink(link)).map((link) => ({
      url: link.url.trim(),
      ...(link.label.trim() === '' ? {} : { label: link.label.trim() }),
    })),
    projectId: draft.projectId,
  };
}

export function sameContent(left: TrackDraft, right: TrackDraft): boolean {
  return canonicalJSON(contentFromDraft(left))
    === canonicalJSON(contentFromDraft(right));
}

export function contentOf(
  entry: TrackEntry,
  projectId: string | null = entry.projectId,
): TrackEntryContent {
  return contentFromDraft({ ...draftFromEntry(entry), projectId });
}

export function validLink(value: string): boolean {
  if (!value.startsWith('https://') || value.length > URL_LENGTH) return false;
  try {
    return new URL(value).hostname !== '';
  } catch {
    return false;
  }
}

function validDate(value: string, now: Date): boolean {
  if (!/^\d{4}-\d{2}-\d{2}$/u.test(value)) return false;
  return value >= FIRST_DATE && value <= latestDate(now);
}

export function validateTrack(draft: TrackDraft, now: Date): TrackIssue[] {
  const issues: TrackIssue[] = [];
  if (!validDate(draft.date, now)) {
    issues.push({ field: 'date', code: 'range' });
  }
  const title = draft.title.trim();
  if (title === '') {
    issues.push({ field: 'title', code: 'required' });
  } else if (characterCount(title) > TITLE_LENGTH) {
    issues.push({ field: 'title', code: 'maxLength' });
  }
  if (utf8Bytes(draft.body) > BODY_BYTES) {
    issues.push({ field: 'body', code: 'maxLength' });
  }
  if (draft.technologies.length > ENTRY_TECHNOLOGY_LIMIT) {
    issues.push({ field: 'technologies', code: 'maxItems' });
  } else if (draft.technologies.some((item) =>
    characterCount(item) > ENTRY_TECHNOLOGY_LENGTH)) {
    issues.push({ field: 'technologies', code: 'maxLength' });
  }
  if (draft.links.length > LINK_LIMIT) {
    issues.push({ field: 'links', code: 'maxItems' });
  }
  draft.links.forEach((link, index) => {
    if (blankLink(link)) return;
    if (!validLink(link.url.trim())) {
      issues.push({ field: 'links', code: 'format', index });
    } else if (characterCount(link.label.trim()) > LABEL_LENGTH) {
      issues.push({ field: 'links', code: 'maxLength', index });
    }
  });
  return issues;
}

export function linkText(link: TrackLink): string {
  if (link.label !== undefined && link.label !== '') return link.label;
  try {
    return new URL(link.url).host;
  } catch {
    return link.url;
  }
}

function isLink(value: unknown): value is TrackLink {
  return isRecord(value)
    && typeof value.url === 'string'
    && (value.label === undefined || typeof value.label === 'string');
}

export function isTrackKind(value: unknown): value is TrackKind {
  return TRACK_KINDS.includes(value as TrackKind);
}

export function isTrackEntry(value: unknown): value is TrackEntry {
  if (!isRecord(value)) return false;
  const writer = (item: unknown) => item === 'owner' || item === 'agent';
  return typeof value.id === 'string'
    && value.id !== ''
    && isRevision(value.revision)
    && typeof value.date === 'string'
    && /^\d{4}-\d{2}-\d{2}$/u.test(value.date)
    && isTrackKind(value.kind)
    && typeof value.title === 'string'
    && typeof value.body === 'string'
    && Array.isArray(value.technologies)
    && value.technologies.every((item) => typeof item === 'string')
    && Array.isArray(value.links)
    && value.links.every(isLink)
    && (value.projectId === null || typeof value.projectId === 'string')
    && writer(value.createdBy)
    && writer(value.updatedBy)
    && isIsoDate(value.createdAt)
    && isIsoDate(value.updatedAt);
}
