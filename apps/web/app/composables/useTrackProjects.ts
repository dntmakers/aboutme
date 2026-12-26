import { computed, ref, type ComputedRef, type Ref } from 'vue';

import {
  PROJECT_LIMIT,
  projectName,
  type CreateProjectRequest,
  type Project,
} from '../components/projects/projectDocument';
import {
  createProjectLinker,
  rememberStarted,
  type ProjectLinker,
} from '../components/projects/projectLinks';
import {
  contentOf,
  type TrackEntry,
} from '../components/tracks/trackDocument';
import {
  mergedProject,
  type ProjectAddition,
} from '../components/tracks/trackToProject';
import type { ResumeSummary } from '../editor/resumeApi';
import { pinnedOwner } from './pinnedWrite';
import {
  createProjectsApi,
  sendWithCsrf,
  type ProjectAuth,
  type ProjectsApi,
} from './projectsApi';
import { createTracksApi, type TracksApi } from './tracksApi';
import { useAccountChanged, useAuth } from './useAuth';
import { intentKeys, useDisposed } from './useProjects';
import type { TrackListController } from './useTracks';

export interface TrackProjectsDeps {
  readonly api?: TracksApi;
  readonly projects?: ProjectsApi;
  readonly linker?: ProjectLinker;
  readonly auth?: ProjectAuth;
  readonly uuid?: () => string;
  readonly navigate?: (path: string) => unknown;
}

export type StartNotice
  = 'limit' | 'invalid' | 'try-again' | 'session-lost' | null;

export type AddNotice
  = 'changed' | 'try-again' | 'session-lost' | null;

export type LinkNotice = 'try-again' | 'session-lost' | null;

export type LinkAgainOutcome
  = | {
    readonly kind: 'linked';
    readonly name: string;
    readonly entryId: string;
  }
  | { readonly kind: 'entry-gone'; readonly entryId: string }
  | { readonly kind: 'project-gone'; readonly entryId: string }
  | { readonly kind: 'open' };

type LinkResult = 'linked' | 'entry-gone' | 'project-gone'
  | 'session-lost' | 'failed';

export interface UnlinkedAlert {
  readonly kind: 'created' | 'updated';
  readonly name: string;
  readonly entryId: string;
  readonly projectId: string;
}

export type AddOutcome
  = { readonly kind: 'linked'; readonly name: string }
    | { readonly kind: 'unlinked' }
    | { readonly kind: 'open' };

const STAYS_OPEN = { kind: 'open' } as const;

export interface TrackProjectsController {
  readonly library: Ref<readonly Project[]>;
  readonly loaded: Ref<boolean>;
  readonly loadFailed: Ref<boolean>;
  readonly resumes: Ref<readonly ResumeSummary[] | null>;
  readonly resumesLoading: Ref<boolean>;
  readonly atLimit: ComputedRef<boolean>;
  readonly busy: Ref<boolean>;
  readonly startNotice: Ref<StartNotice>;
  readonly addNotice: Ref<AddNotice>;
  readonly unlinked: Ref<UnlinkedAlert | null>;
  readonly linkNotice: Ref<LinkNotice>;
  load(): Promise<void>;
  loadResumes(): Promise<void>;
  reset(): void;
  start(entry: TrackEntry, body: CreateProjectRequest): Promise<boolean>;
  add(
    entry: TrackEntry,
    projectId: string,
    addition: ProjectAddition,
  ): Promise<AddOutcome>;
  linkAgain(): Promise<LinkAgainOutcome>;
}

export function publicResumeCount(
  project: Project,
  resumes: readonly ResumeSummary[],
): number {
  return resumes.filter((resume) =>
    resume.live && project.linkedResumeIds.includes(resume.id)).length;
}

export function useTrackProjects(
  list: Pick<TrackListController, 'upsert' | 'drop'>,
  deps: TrackProjectsDeps = {},
): TrackProjectsController {
  const api = deps.api ?? createTracksApi();
  const projects = deps.projects ?? createProjectsApi();
  const auth = deps.auth ?? useAuth();
  const linker = deps.linker ?? createProjectLinker({ auth });
  const uuid = deps.uuid ?? (() => crypto.randomUUID());
  const navigate = deps.navigate ?? ((path: string) => navigateTo(path));
  const library = ref<readonly Project[]>([]);
  const loaded = ref(false);
  const loadFailed = ref(false);
  const resumes = ref<readonly ResumeSummary[] | null>(null);
  const resumesLoading = ref(false);
  const busy = ref(false);
  const startNotice = ref<StartNotice>(null);
  const addNotice = ref<AddNotice>(null);
  const unlinked = ref<UnlinkedAlert | null>(null);
  const linkNotice = ref<LinkNotice>(null);
  const createKeys = intentKeys(uuid);
  const projectKeys = intentKeys(uuid);
  const linkKeys = intentKeys(uuid);
  const disposed = useDisposed();
  const accountChanged = useAccountChanged();
  let resumeReads = 0;
  const atLimit = computed(() => library.value.length >= PROJECT_LIMIT);

  const lostNotice = (): 'session-lost' | null =>
    accountChanged.value ? null : 'session-lost';

  async function load(): Promise<void> {
    if (accountChanged.value) return;
    loadFailed.value = false;
    const result = await projects.list();
    if (disposed.value || accountChanged.value) return;
    if (result.kind !== 'ok') {
      loadFailed.value = true;
      return;
    }
    library.value = result.value;
    loaded.value = true;
  }

  async function loadResumes(): Promise<void> {
    if (accountChanged.value) return;
    const mine = ++resumeReads;
    resumes.value = null;
    resumesLoading.value = true;
    const result = await linker.resumes();
    if (disposed.value || mine !== resumeReads) return;
    resumesLoading.value = false;
    if (accountChanged.value) return;
    resumes.value = result.kind === 'ready' ? result.items : null;
    if (result.kind === 'session-lost') addNotice.value = 'session-lost';
    else if (addNotice.value === 'session-lost') addNotice.value = null;
  }

  function adopt(project: Project): void {
    library.value = library.value.some((item) => item.id === project.id)
      ? library.value.map((item) => item.id === project.id ? project : item)
      : [...library.value, project];
  }

  async function link(
    ownerId: string,
    projectId: string,
    entry: TrackEntry,
    retried = false,
  ): Promise<LinkResult> {
    const body = contentOf(entry, projectId);
    const key = linkKeys.keyFor({
      ownerId, id: entry.id, revision: entry.revision, body,
    });
    const result = await sendWithCsrf(auth, ownerId, (csrfToken) =>
      api.replace(entry.id, entry.revision, body, key, csrfToken));
    if (result.kind === 'ok') {
      linkKeys.settle();
      list.upsert(result.value);
      return 'linked';
    }
    if (result.kind === 'stale' && !retried) {
      linkKeys.settle();
      return link(ownerId, projectId, result.entry, true);
    }
    if (result.kind === 'stale') return 'failed';
    switch (result.failure) {
      case 'not-found': return 'entry-gone';
      case 'project-not-found': return 'project-gone';
      case 'session-lost': return 'session-lost';
      default: return 'failed';
    }
  }

  async function start(
    entry: TrackEntry,
    body: CreateProjectRequest,
  ): Promise<boolean> {
    if (busy.value) return false;
    busy.value = true;
    startNotice.value = null;
    const ownerId = await pinnedOwner(auth);
    if (disposed.value) return false;
    if (ownerId === null) {
      busy.value = false;
      startNotice.value = lostNotice();
      return false;
    }
    const key = createKeys.keyFor({ ownerId, body });
    const result = await sendWithCsrf(auth, ownerId, (csrfToken) =>
      projects.create(body, key, csrfToken));
    if (disposed.value) return false;
    if (result.kind !== 'ok') {
      busy.value = false;
      const failure = result.kind === 'failed' ? result.failure : 'unavailable';
      startNotice.value = failure === 'session-lost'
        ? lostNotice()
        : failure === 'limit' || failure === 'invalid'
          ? failure
          : 'try-again';
      return false;
    }
    createKeys.settle();
    adopt(result.value);
    const linked = await link(ownerId, result.value.id, entry);
    busy.value = false;
    if (disposed.value) return true;
    if (linked === 'linked') {
      rememberStarted(result.value.id);
      await navigate(`/app/projects/${encodeURIComponent(result.value.id)}`);
    } else {
      linkNotice.value = null;
      unlinked.value = {
        kind: 'created',
        name: projectName(result.value),
        entryId: entry.id,
        projectId: result.value.id,
      };
    }
    return true;
  }

  async function add(
    entry: TrackEntry,
    projectId: string,
    addition: ProjectAddition,
  ): Promise<AddOutcome> {
    const project = library.value.find((item) => item.id === projectId);
    if (busy.value || project === undefined) return STAYS_OPEN;
    busy.value = true;
    addNotice.value = null;
    const ownerId = await pinnedOwner(auth);
    if (disposed.value) return STAYS_OPEN;
    if (ownerId === null) {
      busy.value = false;
      addNotice.value = lostNotice();
      return STAYS_OPEN;
    }
    const name = projectName(project);
    const writes = addition.technologies || addition.text;
    if (writes) {
      const body = mergedProject(project, entry, addition);
      const key = projectKeys.keyFor({
        ownerId, projectId, revision: project.revision, body,
      });
      const result = await sendWithCsrf(auth, ownerId, (csrfToken) =>
        projects.replace(
          projectId, project.revision, body, key, csrfToken));
      if (disposed.value) return STAYS_OPEN;
      if (result.kind === 'stale') {
        projectKeys.settle();
        adopt(result.project);
        busy.value = false;
        addNotice.value = 'changed';
        return STAYS_OPEN;
      }
      if (result.kind !== 'ok') {
        busy.value = false;
        addNotice.value = result.failure === 'session-lost'
          ? lostNotice()
          : 'try-again';
        return STAYS_OPEN;
      }
      projectKeys.settle();
      adopt(result.value);
    }
    const linked = await link(ownerId, projectId, entry);
    busy.value = false;
    if (disposed.value) return STAYS_OPEN;
    if (linked === 'linked') return { kind: 'linked', name };
    if (writes) {
      linkNotice.value = null;
      unlinked.value = {
        kind: 'updated', name, entryId: entry.id, projectId,
      };
      return { kind: 'unlinked' };
    }
    if (accountChanged.value) return STAYS_OPEN;
    addNotice.value = linked === 'session-lost' ? linked : 'try-again';
    return STAYS_OPEN;
  }

  async function linkOnce(alert: UnlinkedAlert): Promise<LinkResult> {
    const ownerId = await pinnedOwner(auth);
    if (ownerId === null) return 'session-lost';
    const read = await api.read(alert.entryId);
    if (read.kind === 'ok') return link(ownerId, alert.projectId, read.value);
    if (read.kind === 'stale') return 'failed';
    if (read.failure === 'not-found') return 'entry-gone';
    return read.failure === 'session-lost' ? 'session-lost' : 'failed';
  }

  async function linkAgain(): Promise<LinkAgainOutcome> {
    const alert = unlinked.value;
    if (alert === null || busy.value) return STAYS_OPEN;
    busy.value = true;
    linkNotice.value = null;
    const result = await linkOnce(alert);
    busy.value = false;
    if (disposed.value || accountChanged.value) return STAYS_OPEN;
    if (result === 'session-lost' || result === 'failed') {
      linkNotice.value = result === 'failed' ? 'try-again' : result;
      return STAYS_OPEN;
    }
    unlinked.value = null;
    const { entryId } = alert;
    if (result === 'linked') return { kind: result, name: alert.name, entryId };
    if (result === 'entry-gone') list.drop(entryId);
    return { kind: result, entryId };
  }

  return {
    library,
    loaded,
    loadFailed,
    resumes,
    resumesLoading,
    atLimit,
    busy,
    startNotice,
    addNotice,
    unlinked,
    linkNotice,
    load,
    loadResumes,
    reset() {
      startNotice.value = null;
      addNotice.value = null;
    },
    start,
    add,
    linkAgain,
  };
}
