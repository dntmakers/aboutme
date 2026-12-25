import { createApiClient, type ApiClientOptions } from '../api/client';
import { isRecord } from '../components/projects/projectDocument';
import {
  isTrackEntry,
  type TrackEntry,
  type TrackEntryContent,
  type TrackKind,
} from '../components/tracks/trackDocument';

export type TrackFailure
  = | 'session-lost'
    | 'csrf-rejected'
    | 'not-found'
    | 'project-not-found'
    | 'limit'
    | 'invalid'
    | 'rate-limited'
    | 'unavailable';

export type TrackResult<T>
  = | { readonly kind: 'ok'; readonly value: T }
    | { readonly kind: 'stale'; readonly entry: TrackEntry }
    | { readonly kind: 'failed'; readonly failure: TrackFailure };

export interface TrackListQuery {
  readonly kind?: TrackKind;
  readonly technology?: string;
  readonly projectId?: string;
  readonly q?: string;
  readonly cursor?: string;
  readonly limit?: number;
}

export interface TrackPage {
  readonly entries: TrackEntry[];
  readonly nextCursor: string | null;
  readonly total: number;
  readonly technologies: string[];
}

export interface TracksApi {
  list(query: TrackListQuery): Promise<TrackResult<TrackPage>>;
  read(id: string): Promise<TrackResult<TrackEntry>>;
  create(
    body: TrackEntryContent,
    key: string,
    csrfToken: string,
  ): Promise<TrackResult<TrackEntry>>;
  replace(
    id: string,
    revision: string,
    body: TrackEntryContent,
    key: string,
    csrfToken: string,
  ): Promise<TrackResult<TrackEntry>>;
  remove(
    id: string,
    revision: string,
    key: string,
    csrfToken: string,
  ): Promise<TrackResult<null>>;
}

interface RawResult {
  readonly data?: unknown;
  readonly error?: unknown;
  readonly response: Response;
}

function failureOf(status: number, error: unknown): TrackResult<never> {
  const body = isRecord(error) && isRecord(error.error) ? error.error : {};
  const { code, details } = body;
  const failed = (failure: TrackFailure) =>
    ({ kind: 'failed', failure }) as const;
  if (status === 412 && code === 'revision_mismatch') {
    const entry = isRecord(details) ? details.entry : undefined;
    return isTrackEntry(entry)
      ? { kind: 'stale', entry }
      : failed('unavailable');
  }
  if (status === 401) return failed('session-lost');
  if (status === 403 && code === 'csrf_rejected') {
    return failed('csrf-rejected');
  }
  if (status === 404 && code === 'track_entry_not_found') {
    return failed('not-found');
  }
  if (status === 404 && code === 'project_not_found') {
    return failed('project-not-found');
  }
  if (status === 409 && code === 'track_limit') return failed('limit');
  if (status === 422) return failed('invalid');
  if (status === 429) return failed('rate-limited');
  return failed('unavailable');
}

async function settle<T>(
  run: () => Promise<RawResult>,
  parse: (data: unknown) => T | undefined,
): Promise<TrackResult<T>> {
  let result: RawResult;
  try {
    result = await run();
  } catch {
    return { kind: 'failed', failure: 'unavailable' };
  }
  if (!result.response.ok) {
    return failureOf(result.response.status, result.error);
  }
  const value = parse(result.data);
  return value === undefined
    ? { kind: 'failed', failure: 'unavailable' }
    : { kind: 'ok', value };
}

function entryData(data: unknown): TrackEntry | undefined {
  return isRecord(data) && isTrackEntry(data.data) ? data.data : undefined;
}

function pageData(data: unknown): TrackPage | undefined {
  const page = isRecord(data) && isRecord(data.data) ? data.data : undefined;
  if (page === undefined) return undefined;
  const { entries, nextCursor, total, technologies } = page;
  return Array.isArray(entries)
    && entries.every(isTrackEntry)
    && (nextCursor === null || typeof nextCursor === 'string')
    && typeof total === 'number'
    && Array.isArray(technologies)
    && technologies.every((item) => typeof item === 'string')
    ? { entries, nextCursor, total, technologies }
    : undefined;
}

function etag(revision: string): string {
  return `"r${revision}"`;
}

export function createTracksApi(options: ApiClientOptions = {}): TracksApi {
  const client = createApiClient(options);
  return {
    list: (query) => settle(
      () => client.GET('/tracks', {
        params: { query },
        cache: 'no-store',
      }) as Promise<RawResult>,
      pageData,
    ),
    read: (id) => settle(
      () => client.GET('/tracks/{id}', {
        params: { path: { id } },
        cache: 'no-store',
      }) as Promise<RawResult>,
      entryData,
    ),
    create: (body, key, csrfToken) => settle(
      () => client.POST('/tracks', {
        params: { header: { 'Idempotency-Key': key } },
        headers: { 'X-CSRF-Token': csrfToken },
        body,
        cache: 'no-store',
      }) as Promise<RawResult>,
      entryData,
    ),
    replace: (id, revision, body, key, csrfToken) => settle(
      () => client.PUT('/tracks/{id}', {
        params: {
          path: { id },
          header: { 'If-Match': etag(revision), 'Idempotency-Key': key },
        },
        headers: { 'X-CSRF-Token': csrfToken },
        body,
        cache: 'no-store',
      }) as Promise<RawResult>,
      entryData,
    ),
    remove: (id, revision, key, csrfToken) => settle(
      () => client.DELETE('/tracks/{id}', {
        params: {
          path: { id },
          header: { 'If-Match': etag(revision), 'Idempotency-Key': key },
        },
        headers: { 'X-CSRF-Token': csrfToken },
        cache: 'no-store',
      }) as Promise<RawResult>,
      () => null,
    ),
  };
}
