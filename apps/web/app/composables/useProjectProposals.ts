import {
  computed, getCurrentScope, onScopeDispose, ref, shallowRef, watch,
  type Ref,
} from 'vue';

import type { Project } from '../components/projects/projectDocument';
import type {
  ProjectCardAlert,
  ProjectCardState,
  ProjectConfirmation,
  ProjectFocusRequest,
  ProjectProposalListState,
  ProjectResultBanner,
  ProposalActionKind,
} from '../editor/proposalState';
import {
  createProjectProposalsApi,
  type ProjectChangedResumes,
  type ProjectProposalItem,
  type ProjectProposalsApi,
  type ProjectProposalWrite,
  type ProjectProposalWriteResult,
} from './projectProposalsApi';
import { pinnedOwner, sendOwnerWrite } from './pinnedWrite';
import {
  createProjectsApi,
  createReleaseAction,
  type ProjectAuth,
  type ProjectResult,
  type ProjectsApi,
  type ReleaseAction,
  type ReleaseKind,
  type ReleaseState,
} from './projectsApi';
import { useAccountChanged, useAuth } from './useAuth';

export interface ProjectProposalsInputs {
  readonly projectId: string;
  readonly project: () => Project | null;
  readonly blocked: () => boolean;
  readonly enabled: Readonly<Ref<boolean>>;
  readonly providerLogin: Readonly<Ref<boolean>>;
  readonly onAccepted: (
    project: Project,
    changedResumes: ProjectChangedResumes,
  ) => void;
  readonly onDeleted: (project: Project) => unknown;
  readonly onProjectStale: () => unknown;
  readonly onProjectMissing: () => unknown;
  readonly onSessionLost: () => unknown;
  readonly api?: ProjectProposalsApi;
  readonly projects?: ProjectsApi;
  readonly auth?: ProjectAuth;
  readonly uuid?: () => string;
  readonly delay?: (ms: number) => Promise<void>;
}

interface Release {
  readonly kind: ReleaseKind;
  readonly item: ProjectProposalItem;
  readonly project: Project;
  readonly slug: string;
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

const CARD_FAILURES: ReadonlySet<ProjectProposalWriteResult['kind']> = new Set([
  'invalid', 'slug-taken', 'slug-held', 'network', 'rate-limited',
  'public-state-busy', 'failed',
] as const);

export function useProjectProposals(inputs: ProjectProposalsInputs) {
  const api = inputs.api ?? createProjectProposalsApi();
  const auth = inputs.auth ?? useAuth();
  const accountChanged = useAccountChanged();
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
  const confirmation = ref<ProjectConfirmation | null>(null);
  const outcome = shallowRef<ProjectProposalWriteResult | null>(null);

  const writes = new Map<string, ProjectProposalWrite>();
  let target: Release | null = null;
  let loop: Promise<void> | null = null;
  let queued = false;
  let sending = false;
  let answered = false;
  let sent = 0;
  let epoch = 0;
  let bannerId = 0;

  const active = computed(
    () => inputs.enabled.value && inputs.project() !== null);
  const proposals = (): readonly ProjectProposalItem[] =>
    list.value.kind === 'ready' ? list.value.proposals : [];
  const find = (id: string) => proposals().find((item) => item.id === id);
  const held = (): boolean => sending || confirmation.value !== null;

  function setCard(id: string, next: ProjectCardState): void {
    const { updated } = cards.value[id] ?? {};
    cards.value = {
      ...cards.value,
      [id]: { ...(updated === true ? { updated } : {}), ...next },
    };
  }

  async function readOnce(): Promise<void> {
    if (accountChanged.value) return;
    const mine = epoch;
    const before = sent;
    const shown = list.value;
    if (!answered || list.value.kind === 'failed') {
      list.value = { kind: 'loading' };
    }
    const result = await api.list(inputs.projectId);
    if (mine !== epoch) return;
    if (accountChanged.value) {
      list.value = shown;
      return;
    }
    if (before !== sent || held()) {
      queued = true;
      return;
    }
    if (result.kind === 'ok') {
      answered = true;
      for (const item of result.value.proposals) {
        const current = find(item.id);
        if (current !== undefined && current.sequence !== item.sequence) {
          setCard(item.id, { updated: true });
        }
      }
      list.value = result.value.proposals.length === 0
        ? { kind: 'none' }
        : { kind: 'ready', ...result.value };
      return;
    }
    list.value = result.kind === 'not-found' || result.kind === 'session-lost'
      ? { kind: 'none' }
      : { kind: 'failed' };
    if (result.kind === 'session-lost') await loseSession();
    if (result.kind === 'not-found') await inputs.onProjectMissing();
  }

  function reload(): Promise<void> {
    if (!active.value) return Promise.resolve();
    if (loop !== null || held()) {
      queued = true;
      return loop ?? Promise.resolve();
    }
    loop = (async () => {
      try {
        do {
          queued = false;
          await readOnce();
        } while (queued && active.value && !held());
      } finally {
        loop = null;
      }
    })();
    return loop;
  }

  async function freshRead(): Promise<void> {
    if (loop !== null) await loop;
    await reload();
  }

  function flushQueued(): void {
    if (queued && !held()) void reload();
  }

  function reset(): void {
    epoch += 1;
    writes.clear();
    queued = false;
    sending = false;
    answered = false;
    target = null;
    list.value = { kind: 'none' };
    cards.value = {};
    banner.value = null;
    status.value = null;
    busy.value = false;
    coolingDown.value = false;
    focusRequest.value = null;
    confirmation.value = null;
    outcome.value = null;
  }

  function freeze(
    operation: 'accept' | 'reject',
    item: ProjectProposalItem,
    revision?: string,
  ): ProjectProposalWrite {
    const fingerprint = [
      operation, item.id, item.sequence, revision, auth.user.value?.id,
    ].join('|');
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

  async function send(
    ...write: Parameters<typeof freeze>
  ): Promise<ProjectProposalWriteResult> {
    const ownerId = await pinnedOwner(auth);
    if (ownerId === null) return { kind: 'session-lost' };
    const frozen = freeze(...write);
    return sendOwnerWrite(auth, ownerId, (token) => api.write(frozen, token));
  }

  async function loseSession(): Promise<void> {
    if (!accountChanged.value) await inputs.onSessionLost();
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
    action: ProposalActionKind,
    item: ProjectProposalItem,
    result: ProjectProposalWriteResult,
  ): Promise<void> {
    const drop = () => {
      for (const [key, write] of writes) {
        if (write.proposalId === item.id) writes.delete(key);
      }
    };
    const alert = (value: ProjectCardAlert, extra: ProjectCardState = {}) =>
      setCard(item.id, { alert: value, ...extra });
    switch (result.kind) {
      case 'accepted': {
        drop();
        const publicCount = list.value.kind === 'ready'
          ? list.value.publishedResumeIds.length
          : 0;
        if (result.project === null) {
          const deleted = inputs.project();
          if (deleted !== null) await inputs.onDeleted(deleted);
          return;
        }
        inputs.onAccepted(result.project, result.changedResumes);
        showBanner({ kind: 'accepted', publicCount });
        leave(item.id);
        await freshRead();
        return;
      }
      case 'done':
        drop();
        status.value = action === 'dismiss' ? 'dismissed' : 'rejected';
        leave(item.id);
        await freshRead();
        return;
      case 'changed':
      case 'stale':
      case 'revision':
        drop();
        if (result.kind === 'revision') await inputs.onProjectStale();
        await freshRead();
        if (list.value.kind === 'failed') return;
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
        await freshRead();
        return;
      case 'invalid':
        drop();
        alert('invalid');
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
        await loseSession();
        return;
      case 'reauth-required':
        return;
      default:
        drop();
        alert('failed');
    }
  }

  const releaseApi = {
    remove: (_id, _revision, _key, token) => throughRelease(token),
    replace: (_id, _revision, _body, _key, token) => throughRelease(token),
  } as Pick<ProjectsApi, 'remove' | 'replace'>;
  const release = createReleaseAction({
    api: {
      ...(inputs.projects ?? createProjectsApi()),
      ...releaseApi,
    },
    auth,
    uuid: () => freeze(
      'accept', target!.item, target!.project.revision).idempotencyKey,
    providerLogin: inputs.providerLogin,
    onDone: () => undefined,
    onStale: () => undefined,
  });

  async function throughRelease(token: string): Promise<ProjectResult<never>> {
    const { item, project } = target!;
    const result = await api.write(
      freeze('accept', item, project.revision), token);
    if (
      result.kind === 'reauth-required' || result.kind === 'csrf-rejected'
    ) {
      return { kind: 'failed', failure: result.kind };
    }
    outcome.value = result;
    return { kind: 'failed', failure: 'not-found' };
  }

  async function attempt(
    action: ProposalActionKind,
    item: ProjectProposalItem,
    run: () => Promise<ProjectProposalWriteResult | null>,
  ): Promise<void> {
    if (busy.value || coolingDown.value) return;
    const mine = epoch;
    busy.value = true;
    sending = true;
    sent += 1;
    banner.value = null;
    status.value = null;
    setCard(item.id, { busy: action });
    try {
      const result = await run();
      if (mine !== epoch) return;
      sending = false;
      if (result !== null) await settle(action, item, result);
    } finally {
      if (mine === epoch) {
        sending = false;
        busy.value = false;
        if (cards.value[item.id]?.busy !== undefined) setCard(item.id, {});
        flushQueued();
      }
    }
  }

  const settled = (): ProjectProposalWriteResult | null => outcome.value;

  async function releaseStep(step: () => Promise<void>): Promise<void> {
    const current = target;
    if (current === null) return;
    const asked = confirmation.value !== null;
    let refused = false;
    await attempt('accept', current.item, async () => {
      outcome.value = null;
      await step();
      const answer = settled();
      const { kind } = release.state.value;
      if (answer === null && REAUTH_KINDS.has(kind)) {
        confirmation.value = {
          kind: current.kind,
          proposalId: current.item.id,
          slug: current.slug,
        };
        return null;
      }
      closeConfirmation();
      const result: ProjectProposalWriteResult = answer
        ?? { kind: kind === 'session-lost' ? kind : 'failed' };
      refused = CARD_FAILURES.has(result.kind);
      return result;
    });
    if (asked && refused) {
      focusRequest.value = {
        kind: coolingDown.value ? 'card' : 'accept',
        proposalId: current.item.id,
      };
    }
  }

  function closeConfirmation(): void {
    confirmation.value = null;
    outcome.value = null;
    release.reset();
  }

  const start = (): Promise<void> => releaseStep(() =>
    release.start(target!.kind, target!.project, target!.slug));

  const dialogAction: ReleaseAction = {
    state: computed<ReleaseState>(() => outcome.value === null
      ? release.state.value
      : { kind: 'busy' }),
    start,
    reauthPassword: (password) =>
      releaseStep(() => release.reauthPassword(password)),
    startProviderReauth: () => release.startProviderReauth(),
    retryAfterProviderReauth: () =>
      releaseStep(() => release.retryAfterProviderReauth()),
    continueAfterSecondFactor: () =>
      releaseStep(() => release.continueAfterSecondFactor()),
    reset: () => undefined,
  };

  async function accept(id: string): Promise<void> {
    const item = find(id);
    const project = inputs.project();
    if (item === undefined || project === null || item.status === 'stale') {
      return;
    }
    if (busy.value || coolingDown.value || held() || inputs.blocked()) return;
    const slug = item.proposed?.slug ?? project.slug;
    if (item.kind === 'update' && slug === project.slug) {
      await attempt('accept', item, () =>
        send('accept', item, project.revision));
      return;
    }
    const kind = item.kind === 'delete' ? 'delete' : 'address';
    target = { kind, item, project, slug };
    release.reset();
    if (kind === 'delete' && cards.value[id]?.retry !== 'accept') {
      confirmation.value = { kind, proposalId: id, slug };
      return;
    }
    await start();
  }

  async function reject(id: string): Promise<void> {
    const item = find(id);
    if (item === undefined || held()) return;
    await attempt(item.status === 'stale' ? 'dismiss' : 'reject', item,
      () => send('reject', item));
  }

  function cancelConfirmation(): void {
    const current = confirmation.value;
    if (current === null || busy.value) return;
    closeConfirmation();
    focusRequest.value = { kind: 'accept', proposalId: current.proposalId };
    flushQueued();
  }

  watch(active, (on) => {
    if (on) void reload();
    else reset();
  }, { immediate: true });
  watch(accountChanged, (changed) => {
    if (!changed) void reload();
  });
  watch(() => inputs.project()?.revision, (revision, before) => {
    if (revision !== undefined && before !== undefined && !busy.value) {
      void reload();
    }
  }, { flush: 'sync' });
  if (getCurrentScope() !== undefined) onScopeDispose(reset);

  return {
    list,
    cards,
    banner,
    status,
    busy,
    coolingDown,
    focusRequest,
    confirmation,
    dialogAction,
    reload,
    accept,
    reject,
    cancelConfirmation,
    ackFocus: () => {
      focusRequest.value = null;
    },
  };
}
