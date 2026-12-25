import { computed, ref, type ComputedRef, type Ref } from 'vue';

import type { useAuth } from '../composables/useAuth';
import type { useResumeStore } from '../stores/resumes';
import type { ServerValidationIssue } from './attempt';
import { displayProposals } from './proposalDisplay';
import type { Proposal, ProposalChange } from './proposals/types';
import type {
  AllDialog,
  Announcement,
  CardAlert,
  CardState,
  FocusRequest,
  GroupAlert,
  GroupState,
  ProposalActionKind,
  ProposalListState,
  ResultBanner,
  ResultContent,
} from './proposalState';
import {
  createProposalsApi,
  freezeProposalWrite,
  type ProposalsApi,
  type ProposalWrite,
  type ProposalWriteResult,
} from './proposalsApi';
import { parseRevision } from './revision';
import type { EditorRuntime } from './types';

export interface ProposalsControllerDeps {
  readonly resumeId: string;
  readonly store: Pick<
    ReturnType<typeof useResumeStore>,
    | 'recordFor'
    | 'adoptComplete'
    | 'adoptStaleWinner'
    | 'setTemplateState'
    | 'markSessionLost'
  >;
  readonly auth: Pick<
    ReturnType<typeof useAuth>,
    'user' | 'csrfToken' | 'authState' | 'refresh'
  >;
  readonly runtime: Pick<EditorRuntime, 'uuid' | 'nowEpochMs' | 'delay'>;
  readonly api?: ProposalsApi;
  readonly refresh: () => Promise<unknown>;
  readonly acceptBlocked?: () => boolean;
}

export interface ProposalsController {
  readonly list: Ref<ProposalListState>;
  readonly count: ComputedRef<number | null>;
  readonly loadFailed: Ref<boolean>;
  readonly lastReadAt: Ref<number | null>;
  readonly online: Ref<boolean>;
  readonly busy: Ref<boolean>;
  readonly coolingDown: Ref<boolean>;
  readonly cards: Ref<Readonly<Record<string, CardState>>>;
  readonly groups: Ref<Readonly<Record<string, GroupState>>>;
  readonly issues: Ref<
    Readonly<Record<string, readonly ServerValidationIssue[]>>
  >;
  readonly banner: Ref<ResultBanner | null>;
  readonly announcement: Ref<Announcement | null>;
  readonly dialog: Ref<AllDialog | null>;
  readonly focusRequest: Ref<FocusRequest | null>;
  start(): void;
  stop(): void;
  open(): void;
  close(): void;
  reload(): Promise<void>;
  frame(): void;
  revisionChanged(): void;
  setOnline(value: boolean): void;
  accept(proposalId: string, changeId: string): Promise<void>;
  reject(proposalId: string, changeId: string): Promise<void>;
  openAcceptAll(proposalId: string): void;
  openRejectAll(proposalId: string): void;
  confirmAll(): Promise<void>;
  closeDialog(): void;
  ackFocus(): void;
}

interface Action {
  readonly operation: 'accept' | 'reject';
  readonly kind: ProposalActionKind;
  readonly proposalId: string;
  readonly changes: readonly ProposalChange[];
  readonly all: boolean;
}

const slotOf = ({ key }: { readonly key: string }): string =>
  key.startsWith('photo:') ? 'photo' : key;

function successors(
  before: readonly ProposalChange[],
  now: readonly ProposalChange[],
): readonly ProposalChange[] {
  const ids = new Set(before.map((change) => change.id));
  const slots = new Set(before.flatMap((change) => change.items.map(slotOf)));
  return now.filter((change) => ids.has(change.id)
    || change.items.some((item) => slots.has(slotOf(item))));
}

function differs(before: ProposalChange, now: ProposalChange): boolean {
  const keys = (change: ProposalChange) =>
    change.items.map((item) => item.key).join('|');
  return before.sequence !== now.sequence || keys(before) !== keys(now);
}

export function createProposalsController(
  deps: ProposalsControllerDeps,
): ProposalsController {
  const api = deps.api ?? createProposalsApi();
  const list = ref<ProposalListState>({ kind: 'loading' });
  const loadFailed = ref(false);
  const lastReadAt = ref<number | null>(null);
  const online = ref(true);
  const busy = ref(false);
  const coolingDown = ref(false);
  const cards = ref<Readonly<Record<string, CardState>>>({});
  const groups = ref<Readonly<Record<string, GroupState>>>({});
  const issues = ref<
    Readonly<Record<string, readonly ServerValidationIssue[]>>
  >({});
  const banner = ref<ResultBanner | null>(null);
  const announcement = ref<Announcement | null>(null);
  const dialog = ref<AllDialog | null>(null);
  const focusRequest = ref<FocusRequest | null>(null);

  const writes = new Map<string, ProposalWrite>();
  let enabled = false;
  let panelOpen = false;
  let loop: Promise<void> | null = null;
  let queued = false;
  let epoch = 0;
  let bannerId = 0;
  let sent = 0;

  const proposals = (): readonly Proposal[] =>
    list.value.kind === 'ready' ? list.value.proposals : [];
  const held = (): boolean => busy.value || dialog.value !== null;
  const count = computed(() =>
    list.value.kind === 'ready'
      ? list.value.proposals.reduce(
          (total, proposal) => total + proposal.changes.length, 0)
      : null);

  const changesOf = (proposalId: string): readonly ProposalChange[] =>
    proposals().find((proposal) => proposal.id === proposalId)?.changes ?? [];
  const changeOf = (
    proposalId: string,
    changeId: string,
  ): ProposalChange | undefined =>
    changesOf(proposalId).find((change) => change.id === changeId);

  function patchCard(id: string, patch: CardState): void {
    cards.value = { ...cards.value, [id]: { ...cards.value[id], ...patch } };
  }

  function clearCard(id: string): void {
    const { updated } = cards.value[id] ?? {};
    cards.value = { ...cards.value, [id]: updated ? { updated } : {} };
  }

  function setGroup(id: string, alert: GroupAlert): void {
    groups.value = { ...groups.value, [id]: { alert } };
  }

  function setBanner(next: ResultContent): void {
    bannerId += 1;
    banner.value = { ...next, id: bannerId };
  }

  function reset(): void {
    epoch += 1;
    queued = false;
    writes.clear();
    list.value = { kind: 'loading' };
    loadFailed.value = false;
    lastReadAt.value = null;
    busy.value = false;
    coolingDown.value = false;
    cards.value = {};
    groups.value = {};
    issues.value = {};
    banner.value = null;
    announcement.value = null;
    dialog.value = null;
    focusRequest.value = null;
  }

  function announce(next: readonly Proposal[]): void {
    if (list.value.kind !== 'ready') return;
    const added: Proposal[] = [];
    let withdrawn = false;
    for (const proposal of next) {
      const before = changesOf(proposal.id);
      const last = Math.max(0, ...before.map((change) => change.sequence));
      for (const change of proposal.changes) {
        const old = before.find((item) => item.id === change.id);
        if (old === undefined) {
          if (change.sequence > last) added.push(proposal);
        } else if (differs(old, change)) {
          cards.value = { ...cards.value, [change.id]: { updated: true } };
        }
      }
    }
    for (const proposal of proposals()) {
      const now = next.find((item) => item.id === proposal.id)?.changes ?? [];
      withdrawn ||= proposal.changes
        .some((change) => successors([change], now).length === 0);
    }
    if (added.length > 0) {
      announcement.value = {
        kind: 'arrived',
        count: added.length,
        name: added[0]!.assistant.name,
      };
    } else if (withdrawn) {
      announcement.value = { kind: 'withdrawn' };
    }
  }

  async function readOnce(): Promise<void> {
    const mine = epoch;
    const before = sent;
    const result = await api.list(deps.resumeId);
    if (mine !== epoch) return;
    if (before !== sent || held()) {
      queued = true;
      return;
    }
    const next = result.kind === 'ok'
      ? displayProposals(result.value.proposals)
      : null;
    if (result.kind === 'ok' && next !== null) {
      announce(next);
      const ids = new Set(next.flatMap((proposal) =>
        proposal.changes.map((change) => change.id)));
      cards.value = Object.fromEntries(Object.entries(cards.value)
        .filter(([id]) => ids.has(id)));
      loadFailed.value = false;
      lastReadAt.value = deps.runtime.nowEpochMs();
      list.value = {
        kind: 'ready',
        revision: parseRevision(result.value.revision),
        proposals: next,
      };
      return;
    }
    if (result.kind === 'session-lost') {
      deps.store.markSessionLost(deps.resumeId);
      return;
    }
    if (list.value.kind === 'ready') loadFailed.value = true;
    else list.value = { kind: 'failed' };
  }

  function reload(): Promise<void> {
    if (!enabled) return Promise.resolve();
    if (loop !== null || held()) {
      queued = true;
      return loop ?? Promise.resolve();
    }
    loop = (async () => {
      try {
        do {
          queued = false;
          await readOnce();
        } while (queued && enabled && !held());
      } finally {
        loop = null;
      }
    })();
    return loop;
  }

  function flushQueued(): void {
    if (queued && !held()) void reload();
  }

  async function freshRead(): Promise<void> {
    if (loop !== null) await loop;
    await reload();
  }

  async function dispatch(
    write: ProposalWrite,
  ): Promise<ProposalWriteResult> {
    let refreshed = false;
    for (;;) {
      const csrf = deps.auth.csrfToken.value;
      const state = deps.auth.authState.value;
      const sameOwner = deps.auth.user.value?.id === write.ownerId;
      if (state === 'anonymous' || (state === 'authenticated' && !sameOwner)) {
        return { kind: 'session-lost' };
      }
      if (csrf === null || state !== 'authenticated') {
        return { kind: 'failed' };
      }
      const result = await api.write(write, csrf);
      if (result.kind !== 'csrf-rejected') return result;
      if (refreshed) return { kind: 'failed' };
      refreshed = true;
      try {
        await deps.auth.refresh();
      } catch {
        return { kind: 'failed' };
      }
    }
  }

  function frozen(action: Action, ownerId: string): ProposalWrite | null {
    const key = [
      action.operation,
      action.proposalId,
      ...action.changes.map((change) => `${change.id}:${change.sequence}`),
    ].join('|');
    const previous = writes.get(key);
    if (previous !== undefined && previous.ownerId === ownerId) {
      return previous;
    }
    let revision;
    if (action.operation === 'accept') {
      if (list.value.kind !== 'ready') return null;
      revision = list.value.revision;
    }
    const write = freezeProposalWrite(
      {
        operation: action.operation,
        resumeId: deps.resumeId,
        proposalId: action.proposalId,
        changes: action.changes,
        revision,
        ownerId,
      },
      deps.runtime,
    );
    writes.set(key, write);
    return write;
  }

  function forget(write: ProposalWrite): void {
    for (const [key, value] of writes) {
      if (value === write) writes.delete(key);
    }
  }

  function removeLocal(action: Action): void {
    if (list.value.kind !== 'ready') return;
    const gone = new Set(action.changes.map((change) => change.id));
    const shown = proposals();
    const group = shown.find((item) => item.id === action.proposalId);
    const index = group?.changes.findIndex((c) => gone.has(c.id)) ?? -1;
    const rest = group?.changes.filter((c) => !gone.has(c.id)) ?? [];
    const next = rest[Math.min(index, rest.length - 1)];
    list.value = {
      ...list.value,
      proposals: shown.flatMap((proposal) => {
        if (proposal.id !== action.proposalId) return [proposal];
        return rest.length === 0 ? [] : [{ ...proposal, changes: rest }];
      }),
    };
    focusRequest.value = next === undefined
      ? { kind: 'banner' }
      : { kind: 'card', changeId: next.id };
  }

  function report(
    action: Action,
    alert: CardAlert,
    group: GroupAlert,
    changeId = action.changes[0]!.id,
  ): void {
    if (action.all) setGroup(action.proposalId, group);
    else patchCard(changeId, { alert, busy: undefined, retry: undefined });
  }

  function reportReloaded(
    action: Action,
    alert: CardAlert,
    group: (staleCount: number) => GroupAlert,
  ): void {
    const now = successors(action.changes, changesOf(action.proposalId));
    const stale = now.filter((change) => change.status === 'stale');
    const shown = (alert === 'staleNow' ? stale[0] : undefined) ?? now[0];
    if (action.all
      ? changesOf(action.proposalId).length === 0
      : shown === undefined) {
      setBanner({ kind: 'gone' });
      focusRequest.value = { kind: 'banner' };
      return;
    }
    report(action, alert, group(stale.length), shown?.id);
    focusRequest.value = action.all || shown === undefined
      ? { kind: 'group', proposalId: action.proposalId }
      : { kind: 'card', changeId: shown.id };
  }

  function focusGroup({ all, proposalId }: Action): void {
    if (all) focusRequest.value = { kind: 'group', proposalId };
  }

  async function settle(
    action: Action,
    write: ProposalWrite,
    result: ProposalWriteResult,
  ): Promise<void> {
    const mine = epoch;
    const single = action.changes[0]!.id;
    switch (result.kind) {
      case 'accepted':
        forget(write);
        deps.store.adoptComplete(deps.resumeId, result.resume);
        deps.store.setTemplateState(deps.resumeId, null);
        dialog.value = null;
        removeLocal(action);
        setBanner({ kind: 'accepted', count: action.changes.length });
        await freshRead();
        return;
      case 'done':
        forget(write);
        dialog.value = null;
        removeLocal(action);
        setBanner(action.kind === 'dismiss'
          ? { kind: 'dismissed' }
          : { kind: 'rejected', count: action.changes.length });
        await freshRead();
        return;
      case 'changed':
        forget(write);
        dialog.value = null;
        await freshRead();
        if (mine !== epoch) return;
        reportReloaded(action, 'changed', () => ({ kind: 'changedAll' }));
        return;
      case 'stale':
        forget(write);
        dialog.value = null;
        await freshRead();
        if (mine !== epoch) return;
        reportReloaded(action, 'staleNow',
          (count) => (count > 0
            ? { kind: 'staleAll', count }
            : { kind: 'changedAll' }));
        return;
      case 'revision': {
        forget(write);
        dialog.value = null;
        const record = deps.store.recordFor(deps.resumeId);
        if (record !== undefined) {
          deps.store.adoptStaleWinner(deps.resumeId, {
            ...result.winner,
            metadata: record.accepted.metadata,
            metadataFreshness: 'stale',
          });
        }
        await deps.refresh().catch(() => undefined);
        await freshRead();
        if (mine !== epoch) return;
        reportReloaded(action, 'revisionChanged',
          () => ({ kind: 'revisionChanged' }));
        return;
      }
      case 'invalid':
        forget(write);
        dialog.value = null;
        issues.value = {
          ...issues.value,
          [action.all ? action.proposalId : single]: result.issues,
        };
        report(action, 'invalid', { kind: 'invalidAll' });
        focusGroup(action);
        return;
      case 'gone':
        forget(write);
        dialog.value = null;
        setBanner({ kind: 'gone' });
        focusRequest.value = { kind: 'banner' };
        await freshRead();
        return;
      case 'network':
      case 'rate-limited':
      case 'public-state-busy': {
        const network = result.kind === 'network';
        if (dialog.value !== null) {
          dialog.value = {
            ...dialog.value,
            phase: network ? 'network' : 'later',
          };
        } else {
          for (const change of action.changes) {
            patchCard(change.id, {
              alert: network ? 'network' : 'busy',
              busy: undefined,
              retry: action.kind,
            });
          }
        }
        if (result.kind !== 'network' && result.retryAfterMs !== null) {
          coolingDown.value = true;
          void deps.runtime.delay(result.retryAfterMs).then(() => {
            if (mine === epoch) coolingDown.value = false;
          });
        }
        return;
      }
      case 'session-lost':
        writes.clear();
        dialog.value = null;
        deps.store.markSessionLost(deps.resumeId);
        return;
      default:
        forget(write);
        dialog.value = null;
        report(action, 'failed', { kind: 'failed' });
        focusGroup(action);
    }
  }

  async function run(action: Action): Promise<void> {
    const ownerId = deps.auth.user.value?.id;
    if (busy.value || coolingDown.value || !online.value) return;
    if (ownerId === undefined || action.changes.length === 0) return;
    if (action.operation === 'accept' && deps.acceptBlocked?.() === true) {
      return;
    }
    const write = frozen(action, ownerId);
    if (write === null) return;
    const mine = epoch;
    sent += 1;
    busy.value = true;
    banner.value = null;
    groups.value = {};
    issues.value = {};
    for (const id of Object.keys(cards.value)) clearCard(id);
    if (action.all) {
      if (dialog.value !== null) {
        dialog.value = { ...dialog.value, phase: 'busy' };
      }
    } else {
      patchCard(action.changes[0]!.id, { busy: action.kind });
    }
    const result = await dispatch(write);
    if (mine !== epoch) return;
    busy.value = false;
    for (const change of action.changes) {
      if (cards.value[change.id]?.busy !== undefined) clearCard(change.id);
    }
    await settle(action, write, result);
    if (mine === epoch) flushQueued();
  }

  function decide(
    operation: 'accept' | 'reject',
    proposalId: string,
    changeId: string,
  ): Promise<void> {
    const change = changeOf(proposalId, changeId);
    if (dialog.value !== null || change === undefined) {
      return Promise.resolve();
    }
    if (operation === 'accept' && change.status === 'stale') {
      return Promise.resolve();
    }
    const kind: ProposalActionKind = operation === 'accept'
      ? 'accept'
      : change.status === 'stale' ? 'dismiss' : 'reject';
    return run({
      operation, kind, proposalId, changes: [change], all: false,
    });
  }

  function selection(
    kind: 'accept' | 'reject',
    proposalId: string,
  ): readonly ProposalChange[] {
    const changes = changesOf(proposalId);
    return kind === 'accept'
      ? changes.filter((change) => change.status === 'pending')
      : changes;
  }

  function openAll(kind: 'accept' | 'reject', proposalId: string): void {
    if (busy.value || selection(kind, proposalId).length === 0) return;
    if (kind === 'accept' && deps.acceptBlocked?.() === true) return;
    banner.value = null;
    dialog.value = { kind, proposalId, phase: 'confirm' };
  }

  return {
    list,
    count,
    loadFailed,
    lastReadAt,
    online,
    busy,
    coolingDown,
    cards,
    groups,
    issues,
    banner,
    announcement,
    dialog,
    focusRequest,
    start() {
      if (enabled) return;
      enabled = true;
      void reload();
    },
    stop() {
      enabled = false;
      reset();
    },
    open() {
      panelOpen = true;
      announcement.value = null;
      void reload();
    },
    close() {
      panelOpen = false;
      banner.value = null;
      announcement.value = null;
      dialog.value = null;
      focusRequest.value = null;
      groups.value = {};
      issues.value = {};
      cards.value = {};
      flushQueued();
    },
    reload,
    frame: () => void reload(),
    revisionChanged() {
      if (panelOpen) void reload();
    },
    setOnline(value) {
      const returned = value && !online.value;
      online.value = value;
      if (returned) void reload();
    },
    accept: (proposalId, changeId) =>
      decide('accept', proposalId, changeId),
    reject: (proposalId, changeId) =>
      decide('reject', proposalId, changeId),
    openAcceptAll: (proposalId) => openAll('accept', proposalId),
    openRejectAll: (proposalId) => openAll('reject', proposalId),
    confirmAll() {
      const current = dialog.value;
      if (current === null) return Promise.resolve();
      return run({
        operation: current.kind,
        kind: current.kind,
        proposalId: current.proposalId,
        changes: selection(current.kind, current.proposalId),
        all: true,
      });
    },
    closeDialog() {
      if (busy.value) return;
      dialog.value = null;
      flushQueued();
    },
    ackFocus() {
      focusRequest.value = null;
    },
  };
}
