import { vi } from 'vitest';

import type { TrackEntry }
  from '../../app/components/tracks/trackDocument';
import type {
  TrackFailure,
  TrackPage,
  TrackResult,
  TracksApi,
} from '../../app/composables/tracksApi';

export const NOW = new Date('2026-12-25T12:00:00Z');

export function entry(overrides: Partial<TrackEntry> = {}): TrackEntry {
  return {
    id: '0190f000-0000-7000-8000-000000000001',
    revision: '1',
    date: '2026-12-25',
    kind: 'learning',
    title: 'Indexing',
    body: '',
    technologies: ['Go'],
    links: [],
    projectId: null,
    createdBy: 'owner',
    updatedBy: 'owner',
    createdAt: '2026-12-25T08:00:00Z',
    updatedAt: '2026-12-25T08:00:00Z',
    ...overrides,
  };
}

export function ok<T>(value: T): TrackResult<T> {
  return { kind: 'ok', value };
}

export function failed(failure: TrackFailure): TrackResult<never> {
  return { kind: 'failed', failure };
}

export function stale(winner: TrackEntry): TrackResult<never> {
  return { kind: 'stale', entry: winner };
}

export function page(
  entries: TrackEntry[] = [],
  overrides: Partial<TrackPage> = {},
): TrackResult<TrackPage> {
  return ok({
    entries,
    nextCursor: null,
    total: entries.length,
    technologies: [],
    ...overrides,
  });
}

export function fakeTracksApi() {
  const unavailable = failed('unavailable');
  return {
    list: vi.fn<TracksApi['list']>().mockResolvedValue(page()),
    read: vi.fn<TracksApi['read']>().mockResolvedValue(unavailable),
    create: vi.fn<TracksApi['create']>().mockResolvedValue(unavailable),
    replace: vi.fn<TracksApi['replace']>().mockResolvedValue(unavailable),
    remove: vi.fn<TracksApi['remove']>().mockResolvedValue(unavailable),
  };
}
