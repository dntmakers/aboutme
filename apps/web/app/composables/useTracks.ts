import {
  computed, ref, watch,
  type ComputedRef, type Ref,
} from 'vue';

import {
  contentFromDraft,
  draftFromEntry,
  emptyDraft,
  localTomorrow,
  sameContent,
  validateTrack,
  type TrackDraft,
  type TrackEntry,
  type TrackIssue,
} from '../components/tracks/trackDocument';
import {
  matchesTrackFilters,
  trackRouteQuery,
  type TrackFilterValues,
} from '../components/tracks/trackQuery';
import { isPinnedAccount, pinnedOwner } from './pinnedWrite';
import { sendWithCsrf, type ProjectAuth } from './projectsApi';
import { createTracksApi, type TracksApi } from './tracksApi';
import { useAccountChanged, useAuth } from './useAuth';
import {
  followSession, intentKeys, signInFrom, useDisposed,
} from './useProjects';

export interface TracksDeps {
  readonly api?: TracksApi;
  readonly auth?: ProjectAuth;
  readonly uuid?: () => string;
  readonly now?: () => Date;
  readonly navigate?: (path: string) => unknown;
  readonly returnPath?: () => string;
}

interface ResolvedDeps {
  readonly api: TracksApi;
  readonly auth: ProjectAuth;
  readonly uuid: () => string;
  readonly now: () => Date;
  readonly signIn: () => Promise<boolean>;
}

function resolve(deps: TracksDeps): ResolvedDeps {
  const navigate = deps.navigate ?? ((path: string) => navigateTo(path));
  return {
    api: deps.api ?? createTracksApi(),
    auth: deps.auth ?? useAuth(),
    uuid: deps.uuid ?? (() => crypto.randomUUID()),
    now: deps.now ?? (() => new Date()),
    signIn: signInFrom(navigate, deps.returnPath),
  };
}

export type TrackListView
  = 'waiting-auth' | 'loading' | 'ready' | 'unavailable';

export interface TrackListController {
  readonly view: Ref<TrackListView>;
  readonly entries: Ref<readonly TrackEntry[]>;
  readonly nextCursor: Ref<string | null>;
  readonly total: Ref<number | null>;
  readonly technologies: Ref<readonly string[]>;
  readonly refreshing: Ref<boolean>;
  readonly loadingMore: Ref<boolean>;
  readonly moreFailed: Ref<boolean>;
  retry(): Promise<void>;
  showMore(): Promise<string | null>;
  upsert(entry: TrackEntry, created?: boolean): boolean;
  drop(id: string): void;
}

function newerThan(left: TrackEntry, right: TrackEntry): boolean {
  return left.date === right.date
    ? left.id > right.id
    : left.date > right.date;
}

function placed(
  entries: readonly TrackEntry[],
  entry: TrackEntry,
): TrackEntry[] {
  const rest = entries.filter((item) => item.id !== entry.id);
  const at = rest.findIndex((item) => newerThan(entry, item));
  rest.splice(at === -1 ? rest.length : at, 0, entry);
  return rest;
}

export function useTrackList(
  filters: Readonly<Ref<TrackFilterValues>>,
  deps: TracksDeps & {
    readonly served?: Readonly<Ref<boolean | null>>;
  } = {},
): TrackListController {
  const served = deps.served ?? ref(true);
  const { api, auth, signIn } = resolve(deps);
  const view = ref<TrackListView>('waiting-auth');
  const entries = ref<readonly TrackEntry[]>([]);
  const nextCursor = ref<string | null>(null);
  const total = ref<number | null>(null);
  const technologies = ref<readonly string[]>([]);
  const refreshing = ref(false);
  const loadingMore = ref(false);
  const moreFailed = ref(false);
  const disposed = useDisposed();
  const accountChanged = useAccountChanged();
  let sequence = 0;
  let signedIn = false;
  let shown = false;
  const dropped = new Set<string>();

  async function load(): Promise<void> {
    if (accountChanged.value) {
      await isPinnedAccount(auth);
      return;
    }
    if (served.value !== true) {
      view.value = served.value === null ? 'loading' : 'unavailable';
      return;
    }
    const mine = ++sequence;
    if (view.value !== 'ready') view.value = 'loading';
    refreshing.value = true;
    loadingMore.value = false;
    moreFailed.value = false;
    const result = await api.list(trackRouteQuery(filters.value));
    if (disposed.value || mine !== sequence) return;
    refreshing.value = false;
    if (accountChanged.value) return;
    if (result.kind === 'ok') {
      shown = true;
      dropped.clear();
      entries.value = result.value.entries;
      nextCursor.value = result.value.nextCursor;
      total.value = result.value.total;
      technologies.value = result.value.technologies;
      view.value = 'ready';
    } else if (result.kind === 'failed' && result.failure === 'session-lost') {
      if (!(await signIn())) view.value = shown ? 'ready' : 'unavailable';
    } else {
      view.value = 'unavailable';
    }
  }

  followSession(auth.authState, {
    waiting: () => {
      view.value = 'waiting-auth';
    },
    signedIn: () => {
      signedIn = true;
      void load();
    },
    failed: () => {
      view.value = 'unavailable';
    },
    lost: () => void signIn(),
    kept: () => {
      if (shown) view.value = 'ready';
    },
  });
  watch(served, () => {
    if (signedIn) void load();
  });
  watch(
    () => JSON.stringify(trackRouteQuery(filters.value)),
    () => {
      if (signedIn) void load();
    },
  );

  async function showMore(): Promise<string | null> {
    const cursor = nextCursor.value;
    if (cursor === null || loadingMore.value) return null;
    if (!(await isPinnedAccount(auth))) return null;
    const mine = sequence;
    loadingMore.value = true;
    moreFailed.value = false;
    const result = await api.list({
      ...trackRouteQuery(filters.value), cursor,
    });
    if (disposed.value || mine !== sequence) return null;
    loadingMore.value = false;
    if (accountChanged.value) return null;
    if (result.kind === 'failed' && result.failure === 'session-lost') {
      moreFailed.value = !(await signIn());
      return null;
    }
    if (result.kind !== 'ok') {
      moreFailed.value = true;
      return null;
    }
    const known = new Set(entries.value.map((entry) => entry.id));
    const added = result.value.entries.filter(
      (entry) => !known.has(entry.id) && !dropped.has(entry.id));
    entries.value = added.reduce<readonly TrackEntry[]>(placed, entries.value);
    nextCursor.value = result.value.nextCursor;
    total.value = result.value.total;
    technologies.value = result.value.technologies;
    return added[0]?.id ?? null;
  }

  function addTechnologies(entry: TrackEntry): void {
    const known = new Set(technologies.value.map((item) => item.toLowerCase()));
    const added = entry.technologies.filter(
      (item) => !known.has(item.toLowerCase()));
    if (added.length === 0) return;
    technologies.value = [...technologies.value, ...added].sort(
      (left, right) => left.toLowerCase().localeCompare(right.toLowerCase()));
  }

  function upsert(entry: TrackEntry, created = false): boolean {
    const matches = matchesTrackFilters(entry, filters.value);
    const known = entries.value.some((item) => item.id === entry.id);
    if (known || created || matches) {
      entries.value = placed(entries.value, entry);
    }
    if (created && total.value !== null) total.value += 1;
    addTechnologies(entry);
    return matches;
  }

  return {
    view,
    entries,
    nextCursor,
    total,
    technologies,
    refreshing,
    loadingMore,
    moreFailed,
    retry: load,
    showMore,
    upsert,
    drop(id) {
      dropped.add(id);
      entries.value = entries.value.filter((entry) => entry.id !== id);
      if (total.value !== null) total.value = Math.max(0, total.value - 1);
    },
  };
}

export type TrackStatus = 'saved' | 'saved-outside' | 'deleted' | 'gone';

export type TrackEditorNotice
  = | 'changed-elsewhere'
    | 'invalid'
    | 'project-gone'
    | 'full'
    | 'try-again'
    | 'session-lost'
    | null;

export interface TrackEditorController {
  readonly open: Ref<boolean>;
  readonly base: Ref<TrackEntry | null>;
  readonly draft: Ref<TrackDraft>;
  readonly technologyText: Ref<string>;
  readonly latest: Ref<string>;
  readonly issues: ComputedRef<readonly TrackIssue[]>;
  readonly dirty: ComputedRef<boolean>;
  readonly canSave: ComputedRef<boolean>;
  readonly saving: Ref<boolean>;
  readonly notice: Ref<TrackEditorNotice>;
  show(entry: TrackEntry | null): void;
  close(): void;
  save(): Promise<void>;
  reload(): Promise<void>;
}

export function useTrackEditor(
  list: Pick<TrackListController, 'upsert' | 'drop'>,
  onStatus: (status: TrackStatus) => void,
  deps: TracksDeps = {},
): TrackEditorController {
  const { api, auth, uuid, now } = resolve(deps);
  const open = ref(false);
  const base = ref<TrackEntry | null>(null);
  const draft = ref<TrackDraft>(emptyDraft(now()));
  const initial = ref<TrackDraft>(emptyDraft(now()));
  const technologyText = ref('');
  const latest = ref(localTomorrow(now()));
  const saving = ref(false);
  const notice = ref<TrackEditorNotice>(null);
  const keys = intentKeys(uuid);
  const disposed = useDisposed();
  const accountChanged = useAccountChanged();
  let winner: TrackEntry | null = null;

  const issues = computed(() => validateTrack(draft.value, latest.value));
  const holdsText = computed(() => technologyText.value.trim() !== '');
  const dirty = computed(() => open.value
    && (holdsText.value || !sameContent(draft.value, initial.value)));
  const canSave = computed(() => dirty.value && !saving.value);

  function take(entry: TrackEntry | null): void {
    winner = null;
    base.value = entry;
    initial.value = entry === null ? emptyDraft(now()) : draftFromEntry(entry);
    draft.value = entry === null ? emptyDraft(now()) : draftFromEntry(entry);
    technologyText.value = '';
    const tomorrow = localTomorrow(now());
    latest.value = entry !== null && entry.date > tomorrow
      ? entry.date
      : tomorrow;
    notice.value = null;
    keys.settle();
  }

  function close(): void {
    open.value = false;
    saving.value = false;
  }

  function loseSession(): void {
    if (!accountChanged.value) notice.value = 'session-lost';
  }

  async function save(): Promise<void> {
    if (!canSave.value || holdsText.value || issues.value.length > 0) return;
    saving.value = true;
    notice.value = null;
    const ownerId = await pinnedOwner(auth);
    if (disposed.value) return;
    if (ownerId === null) {
      saving.value = false;
      loseSession();
      return;
    }
    const current = base.value;
    const body = contentFromDraft(draft.value);
    const key = keys.keyFor({
      ownerId, id: current?.id, revision: current?.revision, body,
    });
    const result = await sendWithCsrf(auth, ownerId, (csrfToken) =>
      current === null
        ? api.create(body, key, csrfToken)
        : api.replace(current.id, current.revision, body, key, csrfToken));
    if (disposed.value) return;
    saving.value = false;
    if (result.kind === 'ok') {
      keys.settle();
      const matches = list.upsert(result.value, current === null);
      close();
      onStatus(matches ? 'saved' : 'saved-outside');
      return;
    }
    if (result.kind === 'stale') {
      keys.settle();
      winner = result.entry;
      notice.value = 'changed-elsewhere';
      return;
    }
    const failure = result.failure;
    if (failure === 'not-found' && current !== null) {
      keys.settle();
      list.drop(current.id);
      close();
      onStatus('gone');
    } else if (failure === 'project-not-found') {
      keys.settle();
      draft.value.projectId = null;
      notice.value = 'project-gone';
    } else if (failure === 'limit') {
      keys.settle();
      notice.value = 'full';
    } else if (failure === 'invalid') {
      keys.settle();
      notice.value = 'invalid';
    } else if (failure === 'session-lost') {
      loseSession();
    } else {
      notice.value = 'try-again';
    }
  }

  async function reload(): Promise<void> {
    const current = base.value;
    if (current === null || saving.value) return;
    if (winner !== null) {
      list.upsert(winner);
      take(winner);
      return;
    }
    if (!(await isPinnedAccount(auth))) return;
    const result = await api.read(current.id);
    if (disposed.value || accountChanged.value) return;
    if (result.kind === 'ok') {
      list.upsert(result.value);
      take(result.value);
    } else if (result.kind === 'failed' && result.failure === 'not-found') {
      list.drop(current.id);
      close();
      onStatus('gone');
    } else {
      notice.value = 'try-again';
    }
  }

  return {
    open,
    base,
    draft,
    technologyText,
    latest,
    issues,
    dirty,
    canSave,
    saving,
    notice,
    show(entry) {
      take(entry);
      open.value = true;
    },
    close,
    save,
    reload,
  };
}

export type TrackDeleteError
  = 'changed-elsewhere' | 'try-again' | 'session-lost' | null;

export interface TrackDeleteController {
  readonly target: Ref<TrackEntry | null>;
  readonly busy: Ref<boolean>;
  readonly error: Ref<TrackDeleteError>;
  request(entry: TrackEntry): void;
  cancel(): void;
  confirm(): Promise<string | null>;
}

export function useTrackDelete(
  list: Pick<TrackListController, 'upsert' | 'drop'>,
  onStatus: (status: TrackStatus) => void,
  deps: TracksDeps = {},
): TrackDeleteController {
  const { api, auth, uuid, signIn } = resolve(deps);
  const target = ref<TrackEntry | null>(null);
  const busy = ref(false);
  const error = ref<TrackDeleteError>(null);
  const keys = intentKeys(uuid);
  const disposed = useDisposed();
  const accountChanged = useAccountChanged();

  async function loseSession(): Promise<void> {
    if (accountChanged.value) return;
    if (!(await signIn())) error.value = 'session-lost';
  }

  async function confirm(): Promise<string | null> {
    const entry = target.value;
    if (entry === null || busy.value) return null;
    busy.value = true;
    error.value = null;
    const ownerId = await pinnedOwner(auth);
    if (disposed.value) return null;
    if (ownerId === null) {
      busy.value = false;
      await loseSession();
      return null;
    }
    const key = keys.keyFor({
      ownerId, id: entry.id, revision: entry.revision,
    });
    const result = await sendWithCsrf(auth, ownerId, (csrfToken) =>
      api.remove(entry.id, entry.revision, key, csrfToken));
    if (disposed.value) return null;
    busy.value = false;
    const gone = result.kind === 'failed' && result.failure === 'not-found';
    if (result.kind === 'ok' || gone) {
      keys.settle();
      target.value = null;
      list.drop(entry.id);
      onStatus(gone ? 'gone' : 'deleted');
      return entry.id;
    }
    if (result.kind === 'stale') {
      keys.settle();
      list.upsert(result.entry);
      target.value = result.entry;
      error.value = 'changed-elsewhere';
    } else if (result.kind === 'failed' && result.failure === 'session-lost') {
      await loseSession();
    } else {
      error.value = 'try-again';
    }
    return null;
  }

  return {
    target,
    busy,
    error,
    request(entry) {
      error.value = null;
      target.value = entry;
    },
    cancel() {
      if (busy.value) return;
      target.value = null;
    },
    confirm,
  };
}
