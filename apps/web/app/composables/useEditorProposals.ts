import {
  computed, getCurrentScope, inject, nextTick, onScopeDispose, watch,
  type Ref,
} from 'vue';

import type {
  ProjectLibrary,
} from '../components/editor/forms/projectLibrary';
import type {
  PhotoSource,
  ProposalChange,
  ProposalContext,
} from '../editor/proposals/types';
import { itemPlace } from '../editor/proposalParts';
import type { ProposalListState, ReviewState } from '../editor/proposalState';
import {
  createProposalsController,
  type ProposalsController,
} from '../editor/proposalsController';
import type { WaitingPlaces } from '../editor/proposals/waiting';
import { canonicalPublicPath } from '../editor/publishApi';
import type { SaveState } from '../editor/types';
import { editorProposalsCopy } from '../i18n/editor-proposals';
import { ProposalSignalKey } from '../realtime/proposalSignal';
import { useResumeStore, type ResumeRecord } from '../stores/resumes';
import { useAccountChanged, useAuth } from './useAuth';
import {
  browserEditorRuntime,
  type ResumeEditorActions,
} from './useResumeEditor';
import { useSharedProjects } from './useSharedProjects';

interface Kinded {
  readonly kind: string;
}

export interface EditorProposalsInputs<T extends Kinded> {
  readonly inspector: Ref<T>;
  readonly saveState: Readonly<Ref<SaveState>>;
  readonly record: () => ResumeRecord;
  readonly sessionCheckFailing: () => boolean;
  readonly actions: ResumeEditorActions;
  readonly openFirst?: boolean;
  readonly enabled?: Readonly<Ref<boolean>>;
  readonly frames?: Readonly<Ref<number>>;
  readonly controller?: ProposalsController;
  readonly library?: Pick<ProjectLibrary, 'published' | 'linkedTo'>;
}

export function useEditorProposals<T extends Kinded>(
  inputs: EditorProposalsInputs<T>,
) {
  const { inspector } = inputs;
  const { locale } = useLocale();
  const enabled = inputs.enabled ?? useCapabilities().changeReview;
  const frames = inputs.frames ?? inject(ProposalSignalKey, undefined)?.frames;
  const accountChanged = useAccountChanged();
  const accepted = () => inputs.record().accepted;

  const acceptBlocked = computed(
    () =>
      (inputs.saveState.value !== 'saved' && inputs.saveState.value !== 'idle')
      || inputs.record().conflicts.length > 0
      || inputs.sessionCheckFailing(),
  );
  const changeBlocked = (change: ProposalChange): boolean =>
    change.projects.some(({ id }) => projects.checking.value.has(id));
  const proposals: ProposalsController = inputs.controller
    ?? createProposalsController({
      resumeId: accepted().metadata.id,
      store: useResumeStore(),
      auth: useAuth(),
      runtime: browserEditorRuntime,
      refresh: () => inputs.actions.refresh(),
      acceptBlocked: () => acceptBlocked.value,
      changeBlocked,
      accountChanged: () => accountChanged.value,
    });
  const panelOpen = computed(
    () => enabled.value && inspector.value.kind === 'proposals',
  );
  const pending = computed(() => proposals.count.value ?? 0);
  const railStatus = computed(() => {
    const news = proposals.announcement.value;
    return panelOpen.value || news?.kind !== 'arrived'
      ? ''
      : editorProposalsCopy[locale.value].arrived(
          news.count,
          news.name || editorProposalsCopy[locale.value].assistantUnnamed,
        );
  });

  const reviewState = computed<ReviewState>(() => {
    const { live, reviewEnabled } = accepted().metadata;
    if (!live) return 'unpublished';
    return reviewEnabled === false ? 'off' : 'on';
  });
  const publicLink = computed(() => {
    const { live, slug } = accepted().metadata;
    const path = live ? canonicalPublicPath(slug) : null;
    return path === null ? null : `aboutme.vn${path}`;
  });
  const photo = computed<PhotoSource>(() => {
    const stored = accepted().document.personalDetails.photo;
    const read = inputs.record().photoRead;
    if (read.kind === 'loading') return { kind: 'loading' };
    return read.kind === 'ready' && read.binding === stored?.key
      ? { kind: 'ready', url: read.dataUrl, crop: stored.crop ?? null }
      : { kind: 'unavailable' };
  });
  const projects = useSharedProjects({
    resumeId: accepted().metadata.id,
    live: () => accepted().metadata.live,
    active: () => panelOpen.value,
    projectIds: () => {
      const list = proposals.list.value;
      return list.kind !== 'ready'
        ? []
        : list.proposals.flatMap((proposal) => proposal.changes)
            .flatMap((change) => change.projects)
            .map((project) => project.id);
    },
    library: inputs.library,
  });
  const places = computed<ProposalContext['places']>(() => new Map(
    Object.entries(inputs.record().current.document.content)
      .map(([key, section]) =>
        [key, new Set(section.entries.map((entry) => entry.id))]),
  ));
  const waiting = computed<WaitingPlaces>(() => {
    const entries = new Map<string, string>();
    let personal: string | null = null;
    const shown = proposals.list.value;
    const changes = !enabled.value || shown.kind !== 'ready'
      ? []
      : shown.proposals.flatMap((proposal) => proposal.changes);
    for (const change of changes) {
      if (change.status !== 'pending') continue;
      for (const place of change.items.map(itemPlace)) {
        if (place.area === 'personal') personal ??= change.id;
        else if (
          place.area === 'entry' && place.entryExists
          && !entries.has(place.entryId)
        ) entries.set(place.entryId, change.id);
      }
    }
    return { entries, personal };
  });
  const context = computed<ProposalContext>(() => {
    const { document, metadata } = accepted();
    return {
      lng: metadata.lng,
      dateFormat: document.customization.dateFormat,
      pageFormat: document.customization.pageFormat,
      publicLink: publicLink.value,
      photo: photo.value,
      sharedProjectIds: projects.shared.value,
      checkingProjectIds: projects.checking.value,
      places: places.value,
    };
  });

  const list = computed<ProposalListState>(() => {
    const value = proposals.list.value;
    const failed = proposals.online.value
      ? proposals.loadFailed.value
      : value.kind !== 'ready';
    return failed ? { kind: 'failed' } : value;
  });
  const offlineSince = computed(() => {
    const at = proposals.lastReadAt.value;
    return proposals.online.value || at === null
      ? null
      : new Date(at).toISOString();
  });
  const panel = computed(() => ({
    list: list.value,
    context: context.value,
    review: reviewState.value,
    acceptBlocked: acceptBlocked.value,
    offlineSince: offlineSince.value,
    locked: proposals.busy.value || proposals.coolingDown.value,
    cards: proposals.cards.value,
    groups: proposals.groups.value,
    banner: proposals.banner.value,
    announcement: proposals.announcement.value,
    dialog: proposals.dialog.value,
    focusRequest: proposals.focusRequest.value,
  }));

  const scroller = (): HTMLElement | null =>
    document.querySelector<HTMLElement>('[data-region="inspector"]');
  let scrollTop = 0;
  let visitedFrom: string | null = null;

  function visitPlace(changeId: string): void {
    visitedFrom = changeId;
  }

  async function comeBack(changeId: string | null): Promise<void> {
    await nextTick();
    const element = scroller();
    if (element === null) return;
    element.scrollTop = scrollTop;
    if (changeId === null) return;
    element.querySelector<HTMLElement>(
      `[data-change-title="${CSS.escape(changeId)}"]`,
    )?.focus({ preventScroll: true });
  }

  async function showChange(changeId: string): Promise<void> {
    visitedFrom = null;
    openProposals();
    await nextTick();
    if (panelOpen.value) {
      proposals.focusRequest.value = { kind: 'card', changeId };
    }
  }

  let before: T = inspector.value;
  function openProposals(): void {
    if (!enabled.value) return;
    if (inspector.value.kind !== 'proposals') before = inspector.value;
    inspector.value = { kind: 'proposals' } as T;
  }
  function toolBefore(): T {
    const key = (before as { key?: unknown }).key;
    const content = inputs.record().current.document.content;
    const usable = before.kind === 'section'
      ? typeof key === 'string' && content[key] !== undefined
      : before.kind !== 'proposals';
    return usable ? before : { kind: 'personal' } as T;
  }

  let openFirst = inputs.openFirst === true;
  watch(enabled, (on) => {
    if (!on) {
      proposals.stop();
      return;
    }
    proposals.start();
    if (openFirst) {
      openFirst = false;
      openProposals();
    }
  }, { immediate: true });
  watch(() => !enabled.value && inspector.value.kind === 'proposals',
    (orphan) => {
      if (orphan) inspector.value = toolBefore();
    });
  watch(panelOpen, (open) => {
    if (open) {
      proposals.open();
      void comeBack(visitedFrom);
      visitedFrom = null;
      return;
    }
    scrollTop = scroller()?.scrollTop ?? 0;
    proposals.close({ keepMarks: visitedFrom !== null });
  });
  if (panelOpen.value) proposals.open();
  if (frames !== undefined) watch(frames, () => proposals.frame());
  watch(
    () => accepted().revision,
    () => proposals.revisionChanged(),
  );
  watch(() => inputs.record().sessionLost || accountChanged.value, (lost) => {
    if (!lost) void proposals.reload();
  });

  if (import.meta.client) {
    const sync = (): void => proposals.setOnline(window.navigator.onLine);
    sync();
    window.addEventListener('online', sync);
    window.addEventListener('offline', sync);
    if (getCurrentScope() !== undefined) {
      onScopeDispose(() => {
        window.removeEventListener('online', sync);
        window.removeEventListener('offline', sync);
        proposals.stop();
      });
    }
  }

  return {
    proposals,
    enabled,
    changeBlocked,
    pending,
    railStatus,
    panel,
    waiting,
    openProposals,
    visitPlace,
    showChange,
  };
}
