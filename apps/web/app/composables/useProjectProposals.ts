import {
  getCurrentScope, onScopeDispose, ref, watch,
  type Ref,
} from 'vue';

import type { Project } from '../components/projects/projectDocument';
import type { ServerValidationIssue } from '../editor/attempt';
import {
  createProjectProposalsApi,
  type ProjectChangedResumes,
  type ProjectProposalData,
  type ProjectProposalItem,
  type ProjectProposalsApi,
  type ProjectProposalWrite,
  type ProjectProposalWriteResult,
} from './projectProposalsApi';
import {
  createProjectsApi,
  createReleaseAction,
  sendWithCsrf,
  type ProjectAuth,
  type ProjectResult,
  type ProjectsApi,
} from './projectsApi';
import { useAuth } from './useAuth';

export type ProjectProposalListState
  = | { readonly kind: 'none' }
    | { readonly kind: 'loading' }
    | { readonly kind: 'failed' }
    | ({ readonly kind: 'ready' } & ProjectProposalData);

export type ProjectCardAlert
  = | 'changed'
    | 'staleNow'
    | 'invalid'
    | 'network'
    | 'busy'
    | 'slugTaken'
    | 'slugHeld'
    | 'failed';

export interface ProjectCardState {
  readonly updated?: boolean;
  readonly alert?: ProjectCardAlert;
  readonly busy?: 'accept' | 'reject' | 'dismiss';
  readonly retry?: 'accept' | 'reject' | 'dismiss';
  readonly issues?: readonly ServerValidationIssue[];
}

export type ProjectResultBanner = { readonly id: number } & (
  | { readonly kind: 'accepted'; readonly publicCount: number }
  | { readonly kind: 'gone' }
);

export type ProjectFocusRequest
  = | { readonly kind: 'card'; readonly proposalId: string }
    | { readonly kind: 'banner' }
    | { readonly kind: 'heading' };

export interface ProjectProposalsInputs {
  readonly projectId: string;
  readonly project: () => Project | null;
  readonly dirty: () => boolean;
  readonly enabled: Readonly<Ref<boolean>>;
  readonly providerLogin: Readonly<Ref<boolean>>;
  readonly onAccepted: (
    project: Project,
    changedResumes: ProjectChangedResumes,
  ) => void;
  readonly onDeleted: () => unknown;
  readonly onProjectStale: () => unknown;
  readonly onSessionLost: () => unknown;
  readonly api?: ProjectProposalsApi;
  readonly projects?: ProjectsApi;
  readonly auth?: ProjectAuth;
  readonly uuid?: () => string;
  readonly delay?: (ms: number) => Promise<void>;
}

const REAUTH_KINDS = new Set([
  'reauth-required',
  'reauth-rate-limited',
  'reauth-unavailable',
  'reauth-wrong-password',
  'reauth-second-factor-incomplete',
  'reauth-second-factor',
  'provider-start-invalid',
  'provider-started-rate-limited',
  'provider-started',
  'no-reauth-method',
]);

export function useProjectProposals(inputs: ProjectProposalsInputs) {
  const api = inputs.api ?? createProjectProposalsApi();
  const auth = inputs.auth ?? useAuth();
  const uuid = inputs.uuid ?? (() => crypto.randomUUID());
  const delay = inputs.delay
    ?? ((ms) => new Promise<void>((done) => setTimeout(done, ms)));
  const list = ref<ProjectProposalListState>({ kind: 'none' });
  const cards = ref<Readonly<Record<string, ProjectCardState>>>({});
  const banner = ref<ProjectResultBanner | null>(null);
  const status = ref<'rejected' | 'dismissed' | null>(null);
  const busy = ref(false);
  const coolingDown = ref(false);
  const focusRequest = ref<ProjectFocusRequest | null>(null);

  const writes = new Map<string, ProjectProposalWrite>();
  let target: ProjectProposalItem | null = null;
  let releaseKey = '';
  let loop: Promise<void> | null = null;
  let queued = false;
  let epoch = 0;
  let bannerId = 0;

  const proposals = (): readonly ProjectProposalItem[] =>
    list.value.kind === 'ready' ? list.value.proposals : [];
  const find = (id: string) => proposals().find((item) => item.id === id);

  function patchCard(id: string, patch: ProjectCardState): void {
    cards.value = { ...cards.value, [id]: patch };
  }

  async function readOnce(): Promise<void> {
    const mine = epoch;
    if (list.value.kind === 'none' || list.value.kind === 'failed') {
      list.value = { kind: 'loading' };
    }
    const result = await api.list(inputs.projectId);
    if (mine !== epoch) return;
    if (result.kind === 'ok') {
      for (const item of result.value.proposals) {
        const before = find(item.id);
        if (before !== undefined && before.sequence !== item.sequence) {
          patchCard(item.id, { updated: true });
        }
      }
      list.value = result.value.proposals.length === 0
        ? { kind: 'none' }
        : { kind: 'ready', ...result.value };
      return;
    }
    if (result.kind === 'session-lost') {
      await inputs.onSessionLost();
      return;
    }
    list.value = result.kind === 'not-found'
      ? { kind: 'none' }
      : { kind: 'failed' };
  }

  function reload(): Promise<void> {
    if (!inputs.enabled.value) return Promise.resolve();
    if (loop !== null) {
      queued = true;
      return loop;
    }
    loop = (async () => {
      try {
        do {
          queued = false;
          await readOnce();
        } while (queued);
      } finally {
        loop = null;
      }
    })();
    return loop;
  }

  function reset(): void {
    epoch += 1;
    writes.clear();
    list.value = { kind: 'none' };
    cards.value = {};
    banner.value = null;
    status.value = null;
    busy.value = false;
    coolingDown.value = false;
    focusRequest.value = null;
  }

  function freeze(
    operation: 'accept' | 'reject',
    item: ProjectProposalItem,
    revision?: string,
  ): ProjectProposalWrite {
    const fingerprint = [operation, item.id, item.sequence, revision].join('|');
    let write = writes.get(fingerprint);
    if (write === undefined) {
      write = Object.freeze({
        operation,
        projectId: inputs.projectId,
        proposalId: item.id,
        sequence: item.sequence,
        revision,
        idempotencyKey: uuid(),
      });
      writes.set(fingerprint, write);
    }
    return write;
  }

  function send(
    write: ProjectProposalWrite,
  ): Promise<ProjectProposalWriteResult> {
    const ownerId = auth.user.value?.id;
    if (ownerId === undefined) {
      return Promise.resolve({ kind: 'session-lost' });
    }
    return sendWithCsrf(auth, ownerId, async (token) => {
      const result = await api.write(write, token);
      return result.kind === 'csrf-rejected'
        ? { kind: 'failed' as const, failure: 'csrf-rejected' }
        : result;
    }).then((result) =>
      result.kind === 'failed' && 'failure' in result
        ? result.failure === 'session-lost'
          ? { kind: 'session-lost' }
          : { kind: 'failed' }
        : result as ProjectProposalWriteResult);
  }

  function leave(id: string): void {
    const rest = proposals().filter((item) => item.id !== id);
    const index = proposals().findIndex((item) => item.id === id);
    const next = rest[Math.min(index, rest.length - 1)];
    if (list.value.kind === 'ready') {
      list.value = rest.length === 0
        ? { kind: 'none' }
        : { ...list.value, proposals: rest };
    }
    focusRequest.value = next !== undefined
      ? { kind: 'card', proposalId: next.id }
      : banner.value !== null ? { kind: 'banner' } : { kind: 'heading' };
  }

  function showBanner(
    next: { kind: 'accepted'; publicCount: number } | { kind: 'gone' },
  ): void {
    bannerId += 1;
    banner.value = { ...next, id: bannerId };
  }

  async function settle(
    action: 'accept' | 'reject' | 'dismiss',
    item: ProjectProposalItem,
    result: ProjectProposalWriteResult,
  ): Promise<void> {
    const drop = () => {
      for (const [key, write] of writes) {
        if (write.proposalId === item.id) writes.delete(key);
      }
    };
    const alert = (value: ProjectCardAlert, extra: ProjectCardState = {}) =>
      patchCard(item.id, { alert: value, ...extra });
    switch (result.kind) {
      case 'accepted': {
        drop();
        const publicCount = list.value.kind === 'ready'
          ? list.value.publishedResumeIds.length
          : 0;
        if (result.project === null) {
          await inputs.onDeleted();
          return;
        }
        inputs.onAccepted(result.project, result.changedResumes);
        showBanner({ kind: 'accepted', publicCount });
        leave(item.id);
        await reload();
        return;
      }
      case 'done':
        drop();
        status.value = action === 'dismiss' ? 'dismissed' : 'rejected';
        leave(item.id);
        await reload();
        return;
      case 'changed':
      case 'stale':
      case 'revision':
        drop();
        if (result.kind === 'revision') await inputs.onProjectStale();
        await reload();
        if (find(item.id) === undefined) {
          showBanner({ kind: 'gone' });
          focusRequest.value = { kind: 'banner' };
          return;
        }
        if (result.kind === 'changed') alert('changed', { updated: true });
        else if (
          result.kind === 'stale' || find(item.id)?.status === 'stale'
        ) alert('staleNow');
        focusRequest.value = { kind: 'card', proposalId: item.id };
        return;
      case 'gone':
        drop();
        showBanner({ kind: 'gone' });
        focusRequest.value = { kind: 'banner' };
        await reload();
        return;
      case 'invalid':
        drop();
        alert('invalid', { issues: result.issues });
        return;
      case 'slug-taken':
      case 'slug-held':
        drop();
        alert(result.kind === 'slug-taken' ? 'slugTaken' : 'slugHeld');
        return;
      case 'network':
        alert('network', { retry: action });
        return;
      case 'rate-limited':
      case 'public-state-busy': {
        alert('busy', { retry: action });
        if (result.retryAfterMs !== null) {
          const mine = epoch;
          coolingDown.value = true;
          void delay(result.retryAfterMs).then(() => {
            if (mine === epoch) coolingDown.value = false;
          });
        }
        return;
      }
      case 'session-lost':
        writes.clear();
        await inputs.onSessionLost();
        return;
      case 'reauth-required':
        return;
      default:
        drop();
        alert('failed');
    }
  }

  async function acceptThroughRelease(
    revision: string,
    token: string,
  ): Promise<ProjectResult<never>> {
    const item = target!;
    const write = freeze('accept', item, revision);
    const result = await api.write(write, token);
    const failed = (failure: 'not-found' | 'unavailable'
      | 'reauth-required' | 'csrf-rejected') =>
      ({ kind: 'failed', failure }) as const;
    if (result.kind === 'reauth-required') return failed('reauth-required');
    if (result.kind === 'csrf-rejected') return failed('csrf-rejected');
    await settle('accept', item, result);
    return failed(
      result.kind === 'network'
      || result.kind === 'rate-limited'
      || result.kind === 'public-state-busy'
        ? 'unavailable'
        : 'not-found',
    );
  }

  const releaseApi: ProjectsApi = {
    ...(inputs.projects ?? createProjectsApi()),
    remove: (_id, revision, _key, token) =>
      acceptThroughRelease(revision, token),
    replace: (_id, revision, _body, _key, token) =>
      acceptThroughRelease(revision, token),
  };
  const release = createReleaseAction({
    api: releaseApi,
    auth,
    uuid: () => releaseKey,
    providerLogin: inputs.providerLogin,
    onDone: () => undefined,
    onStale: () => undefined,
  });

  function finishRelease(): void {
    if (!REAUTH_KINDS.has(release.state.value.kind)) release.reset();
  }

  const throughRelease = (run: () => Promise<void>) => async () => {
    await run();
    finishRelease();
  };

  async function accept(id: string): Promise<void> {
    const item = find(id);
    const project = inputs.project();
    if (item === undefined || project === null || item.status === 'stale') {
      return;
    }
    if (busy.value || coolingDown.value || inputs.dirty()) return;
    const slug = item.proposed?.slug ?? project.slug;
    busy.value = true;
    banner.value = null;
    status.value = null;
    patchCard(id, { busy: 'accept' });
    try {
      if (item.kind === 'delete' || slug !== project.slug) {
        target = item;
        releaseKey = freeze('accept', item, project.revision).idempotencyKey;
        release.reset();
        await release.start(
          item.kind === 'delete' ? 'delete' : 'address',
          project,
          slug,
        );
        finishRelease();
      } else {
        const write = freeze('accept', item, project.revision);
        await settle('accept', item, await send(write));
      }
    } finally {
      busy.value = false;
      if (cards.value[id]?.busy !== undefined) patchCard(id, {});
    }
  }

  async function reject(id: string): Promise<void> {
    const item = find(id);
    if (item === undefined || busy.value || coolingDown.value) return;
    const action = item.status === 'stale' ? 'dismiss' : 'reject';
    busy.value = true;
    banner.value = null;
    status.value = null;
    patchCard(id, { busy: action });
    try {
      await settle(action, item, await send(freeze('reject', item)));
    } finally {
      busy.value = false;
      if (cards.value[id]?.busy !== undefined) patchCard(id, {});
    }
  }

  watch(inputs.enabled, (on) => {
    if (on) void reload();
    else reset();
  }, { immediate: true });
  if (getCurrentScope() !== undefined) onScopeDispose(reset);

  return {
    list,
    cards,
    banner,
    status,
    busy,
    coolingDown,
    focusRequest,
    reload,
    accept,
    reject,
    reauth: {
      state: release.state,
      reauthPassword: (password: string) =>
        throughRelease(() => release.reauthPassword(password))(),
      startProviderReauth: () => release.startProviderReauth(),
      retryAfterProviderReauth:
        throughRelease(() => release.retryAfterProviderReauth()),
      continueAfterSecondFactor:
        throughRelease(() => release.continueAfterSecondFactor()),
      cancel: () => release.reset(),
    },
    ackFocus: () => {
      focusRequest.value = null;
    },
  };
}
