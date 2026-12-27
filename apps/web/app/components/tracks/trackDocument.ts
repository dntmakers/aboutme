import type { components } from '@/api/generated/openapi';
import {
  canonicalJSON,
  characterCount,
  isIsoDate,
  isRecord,
  isRevision,
} from '@/components/projects/projectDocument';
import {
  httpsAddressProblem,
  normalizeHttpsScheme,
} from '@/utils/httpsAddress';
import {
  foldCase,
  hasSpaceOrControl,
  isPlainLine,
  isPlainText,
  normalizeLines,
  trimText,
} from '@/utils/plainText';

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
  = 'date' | 'kind' | 'title' | 'body' | 'technologies' | 'links';
export type TrackLinkPart = 'url' | 'label';

export interface TrackIssue {
  readonly field: TrackIssueField;
  readonly code: 'required' | 'maxLength' | 'format' | 'scheme'
    | 'characters' | 'duplicate' | 'maxItems' | 'range';
  readonly index?: number;
  readonly part?: TrackLinkPart;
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

export function localTomorrow(now: Date): string {
  return localToday(
    new Date(now.getFullYear(), now.getMonth(), now.getDate() + 1));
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
  return trimText(link.url) === '' && trimText(link.label) === '';
}

export function contentFromDraft(draft: TrackDraft): TrackEntryContent {
  return {
    date: draft.date,
    kind: draft.kind,
    title: trimText(draft.title),
    body: normalizeLines(draft.body),
    technologies: draft.technologies.map(trimText),
    links: draft.links.filter((link) => !blankLink(link)).map((link) => {
      const label = trimText(link.label);
      return { url: trimText(link.url), ...(label === '' ? {} : { label }) };
    }),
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

function validDate(value: string, latest: string): boolean {
  if (!/^\d{4}-\d{2}-\d{2}$/u.test(value)) return false;
  const time = Date.parse(`${value}T00:00:00Z`);
  return Number.isFinite(time)
    && new Date(time).toISOString().startsWith(value)
    && value >= FIRST_DATE
    && value <= latest;
}

function titleIssue(value: string): TrackIssue['code'] | null {
  const title = trimText(value);
  if (title === '') return 'required';
  if (!isPlainLine(title)) return 'characters';
  return characterCount(title) > TITLE_LENGTH ? 'maxLength' : null;
}

function bodyIssue(value: string): TrackIssue['code'] | null {
  const body = normalizeLines(value);
  if (utf8Bytes(body) > BODY_BYTES) return 'maxLength';
  return isPlainText(body) ? null : 'characters';
}

function technologiesIssue(
  values: readonly string[],
): TrackIssue['code'] | null {
  if (values.length > ENTRY_TECHNOLOGY_LIMIT) return 'maxItems';
  const names = values.map(trimText);
  if (names.includes('')) return 'required';
  if (!names.every(isPlainLine)) return 'characters';
  if (names.some((name) => characterCount(name) > ENTRY_TECHNOLOGY_LENGTH)) {
    return 'maxLength';
  }
  return new Set(names.map(foldCase)).size < names.length ? 'duplicate' : null;
}

function addressIssue(value: string): TrackIssue['code'] | null {
  const address = trimText(value);
  if (address === '') return 'required';
  const problem = httpsAddressProblem(address);
  if (problem === 'scheme') return 'scheme';
  if (problem !== null || hasSpaceOrControl(address)) return 'format';
  return utf8Bytes(normalizeHttpsScheme(address)) > URL_LENGTH
    ? 'maxLength'
    : null;
}

function labelIssue(value: string): TrackIssue['code'] | null {
  const label = trimText(value);
  if (!isPlainLine(label)) return 'characters';
  return characterCount(label) > LABEL_LENGTH ? 'maxLength' : null;
}

export function validateTrack(
  draft: TrackDraft,
  latest: string,
): TrackIssue[] {
  const issues: TrackIssue[] = [];
  const check = (
    issue: Omit<TrackIssue, 'code'>,
    code: TrackIssue['code'] | null,
  ): void => {
    if (code !== null) issues.push({ ...issue, code });
  };
  check({ field: 'date' }, validDate(draft.date, latest) ? null : 'range');
  check({ field: 'kind' }, isTrackKind(draft.kind) ? null : 'format');
  check({ field: 'title' }, titleIssue(draft.title));
  check({ field: 'body' }, bodyIssue(draft.body));
  check({ field: 'technologies' }, technologiesIssue(draft.technologies));
  check(
    { field: 'links' }, draft.links.length > LINK_LIMIT ? 'maxItems' : null);
  draft.links.forEach((link, index) => {
    if (blankLink(link)) return;
    check({ field: 'links', index, part: 'url' }, addressIssue(link.url));
    check({ field: 'links', index, part: 'label' }, labelIssue(link.label));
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
