import { flushPromises } from '@vue/test-utils';
import { describe, expect, it, vi } from 'vitest';
import { computed, effectScope, reactive, ref } from 'vue';

import {
  useEditorProposals,
} from '../../../app/composables/useEditorProposals';
import type {
  ResumeEditorActions,
} from '../../../app/composables/useResumeEditor';
import type {
  ProposalsController,
} from '../../../app/editor/proposalsController';
import { parseRevision } from '../../../app/editor/revision';
import type { SaveState } from '../../../app/editor/types';
import type { ResumeRecord } from '../../../app/stores/resumes';
import type {
  Announcement,
  ProposalListState,
} from '../../../app/editor/proposalState';
import { editorProposalsCopy } from '../../../app/i18n/editor-proposals';
import { setSiteLocale } from '../../support/locale';
import { acceptedFixture } from '../fixture';
import { change, projectLink, proposal } from './support';

function setup(openFirst = false) {
  setSiteLocale('en');
  const accepted = acceptedFixture();
  const record = reactive({
    accepted,
    current: { document: accepted.document, metadata: accepted.metadata },
    photoRead: { kind: 'none' },
    conflicts: [] as unknown[],
    sessionLost: false,
  });
  const list = ref<ProposalListState>({ kind: 'loading' });
  const announcement = ref<Announcement | null>(null);
  const controller = {
    list,
    count: computed(() => list.value.kind === 'ready' ? 1 : null),
    loadFailed: ref(false),
    lastReadAt: ref<number | null>(null),
    online: ref(true),
    busy: ref(false),
    coolingDown: ref(false),
    cards: ref({}),
    groups: ref({}),
    banner: ref(null),
    announcement,
    dialog: ref(null),
    focusRequest: ref(null),
    start: vi.fn(),
    stop: vi.fn(),
    open: vi.fn(),
    close: vi.fn(),
    frame: vi.fn(),
    revisionChanged: vi.fn(),
    reload: vi.fn(async () => {}),
    setOnline: vi.fn(),
  };
  const enabled = ref(false);
  const frames = ref(0);
  const saveState = ref<SaveState>('saved');
  const inspector = ref<{ kind: string; key?: string }>({ kind: 'photo' });
  const library = {
    published: vi.fn(async () => [
      { id: 'resume-1', live: true }, { id: 'resume-2', live: true },
    ]),
    linkedTo: vi.fn(async (id: string) =>
      id === 'shared' ? ['resume-1', 'resume-2'] : ['resume-1']),
  };
  const scope = effectScope();
  const result = scope.run(() => useEditorProposals({
    inspector,
    openFirst,
    library,
    saveState,
    record: () => record as unknown as ResumeRecord,
    sessionCheckFailing: () => false,
    actions: {} as ResumeEditorActions,
    enabled,
    frames,
    controller: controller as unknown as ProposalsController,
  }))!;
  return {
    record, controller, enabled, frames, saveState, scope, result, inspector,
    library,
  };
}

describe('useEditorProposals', () => {
  it('follows the capability, frames, revisions and sign-in', async () => {
    const t = setup();
    expect(t.controller.start).not.toHaveBeenCalled();
    t.enabled.value = true;
    await flushPromises();
    expect(t.controller.start).toHaveBeenCalledOnce();
    t.frames.value = 1;
    await flushPromises();
    expect(t.controller.frame).toHaveBeenCalledOnce();
    t.record.accepted = acceptedFixture({ revision: parseRevision('2') });
    await flushPromises();
    expect(t.controller.revisionChanged).toHaveBeenCalledOnce();
    t.record.sessionLost = true;
    await flushPromises();
    t.record.sessionLost = false;
    await flushPromises();
    expect(t.controller.reload).toHaveBeenCalledOnce();
    t.scope.stop();
    expect(t.controller.stop).toHaveBeenCalled();
  });

  it('blocks accept until saved and names the review state', () => {
    const t = setup();
    expect(t.result.panel.value.acceptBlocked).toBe(false);
    t.saveState.value = 'saving';
    expect(t.result.panel.value.acceptBlocked).toBe(true);
    expect(t.result.panel.value.review).toBe('unpublished');
    t.record.accepted = acceptedFixture({
      metadata: { ...acceptedFixture().metadata, live: true },
    });
    expect(t.result.panel.value.review).toBe('on');
    t.record.accepted = acceptedFixture({
      metadata: {
        ...acceptedFixture().metadata, live: true, reviewEnabled: false,
      },
    });
    expect(t.result.panel.value.review).toBe('off');
    t.scope.stop();
  });

  it('opens from the link and returns to the tool before it', async () => {
    const t = setup(true);
    expect(t.inspector.value.kind).toBe('photo');
    t.enabled.value = true;
    await flushPromises();
    expect(t.inspector.value.kind).toBe('proposals');
    expect(t.controller.open).toHaveBeenCalledOnce();
    t.enabled.value = false;
    await flushPromises();
    expect(t.inspector.value.kind).toBe('photo');
    expect(t.controller.close).toHaveBeenCalledOnce();
    t.result.openProposals();
    expect(t.inspector.value.kind).toBe('photo');
    t.scope.stop();
  });

  it('reads arrivals in the rail only while the panel is closed',
    async () => {
      const t = setup();
      t.enabled.value = true;
      await flushPromises();
      t.controller.announcement.value = {
        kind: 'arrived', count: 2, name: 'Sample agent',
      };
      expect(t.result.railStatus.value)
        .toBe(editorProposalsCopy.en.arrived(2, 'Sample agent'));
      t.result.openProposals();
      expect(t.result.railStatus.value).toBe('');
      t.scope.stop();
    });

  it('shows a failed or offline read as the page states it', () => {
    const t = setup();
    const { list, loadFailed, online, lastReadAt } = t.controller;
    expect(t.result.panel.value.list.kind).toBe('loading');
    online.value = false;
    expect(t.result.panel.value.list.kind).toBe('failed');
    list.value = {
      kind: 'ready', revision: parseRevision('1'), proposals: [proposal()],
    };
    lastReadAt.value = 1_000;
    expect(t.result.panel.value.list.kind).toBe('ready');
    expect(t.result.panel.value.offlineSince)
      .toBe('1970-01-01T00:00:01.000Z');
    online.value = true;
    loadFailed.value = true;
    expect(t.result.panel.value.list.kind).toBe('failed');
    expect(t.result.pending.value).toBe(1);
    t.scope.stop();
  });

  it('notes only projects another public resume shows', async () => {
    const t = setup();
    t.record.accepted = acceptedFixture({
      metadata: { ...acceptedFixture().metadata, live: true, slug: 'mine' },
    });
    const pin = (id: string) => ({ id, entryId: id }) as never;
    t.controller.list.value = {
      kind: 'ready',
      revision: parseRevision('1'),
      proposals: [proposal([
        change('a', [], { projects: [pin('shared'), pin('own')] }),
      ])],
    };
    t.enabled.value = true;
    await flushPromises();
    expect(t.library.published).not.toHaveBeenCalled();
    t.result.openProposals();
    await flushPromises();
    expect([...t.result.panel.value.context.sharedProjectIds])
      .toEqual(['shared']);
    expect(t.result.panel.value.context.publicLink).toBe('aboutme.vn/mine');
    t.scope.stop();
  });

  it('holds a project link until the other resumes are known', async () => {
    const t = setup();
    t.record.accepted = acceptedFixture({
      metadata: { ...acceptedFixture().metadata, live: true, slug: 'mine' },
    });
    let answer = (_: string[]): void => {};
    t.library.linkedTo.mockReturnValue(new Promise((resolve) => {
      answer = resolve;
    }));
    const link = projectLink('a', 'shared');
    t.controller.list.value = {
      kind: 'ready',
      revision: parseRevision('1'),
      proposals: [proposal([link])],
    };
    t.enabled.value = true;
    t.result.openProposals();
    await flushPromises();
    const checking = () =>
      [...t.result.panel.value.context.checkingProjectIds];
    expect(checking()).toEqual(['shared']);
    expect(t.result.changeBlocked(link)).toBe(true);
    expect(t.result.changeBlocked(change('b'))).toBe(false);

    answer(['resume-1', 'resume-2']);
    await flushPromises();
    expect(checking()).toEqual([]);
    expect(t.result.changeBlocked(link)).toBe(false);
    expect([...t.result.panel.value.context.sharedProjectIds])
      .toEqual(['shared']);
    t.scope.stop();
  });
});
