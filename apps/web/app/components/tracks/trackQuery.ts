import { characterCount } from '@/components/projects/projectDocument';
import {
  ENTRY_TECHNOLOGY_LENGTH,
  isTrackKind,
  type TrackEntry,
  type TrackKind,
} from './trackDocument';

export interface TrackFilterValues {
  readonly kind?: TrackKind;
  readonly technology?: string;
  readonly projectId?: string;
  readonly q?: string;
}

export type TrackFilterKey = keyof TrackFilterValues;

export const SEARCH_LENGTH = 80;
const UUID = /^[0-9a-f]{8}(?:-[0-9a-f]{4}){3}-[0-9a-f]{12}$/iu;
const KEYS: readonly TrackFilterKey[] = [
  'kind', 'technology', 'projectId', 'q',
];

function within(value: string, limit: number): boolean {
  return value !== '' && characterCount(value) <= limit;
}

export function parseTrackQuery(
  query: Readonly<Record<string, unknown>>,
): TrackFilterValues {
  const one = (key: TrackFilterKey): string => {
    const value = query[key];
    return typeof value === 'string' ? value : '';
  };
  const kind = one('kind');
  const technology = one('technology');
  const projectId = one('projectId');
  const q = one('q').trim();
  return {
    ...(isTrackKind(kind) ? { kind } : {}),
    ...(within(technology, ENTRY_TECHNOLOGY_LENGTH) ? { technology } : {}),
    ...(UUID.test(projectId) ? { projectId } : {}),
    ...(within(q, SEARCH_LENGTH) ? { q } : {}),
  };
}

export function trackRouteQuery(
  filters: TrackFilterValues,
): Record<string, string> {
  const query: Record<string, string> = {};
  for (const key of KEYS) {
    const value = filters[key];
    if (value !== undefined && value !== '') query[key] = value;
  }
  return query;
}

export function isCanonicalTrackQuery(
  query: Readonly<Record<string, unknown>>,
): boolean {
  const canonical = trackRouteQuery(parseTrackQuery(query));
  const names = Object.keys(query);
  return names.length === Object.keys(canonical).length
    && names.every((name) => query[name] === canonical[name]);
}

export function hasTrackFilters(filters: TrackFilterValues): boolean {
  return Object.keys(trackRouteQuery(filters)).length > 0;
}

export function matchesTrackFilters(
  entry: TrackEntry,
  filters: TrackFilterValues,
): boolean {
  const lower = (value: string) => value.toLowerCase();
  const { kind, technology, projectId, q } = filters;
  return (kind === undefined || entry.kind === kind)
    && (technology === undefined || entry.technologies.some(
      (item) => lower(item) === lower(technology)))
    && (projectId === undefined || entry.projectId === projectId)
    && (q === undefined
      || lower(entry.title).includes(lower(q))
      || lower(entry.body).includes(lower(q)));
}
