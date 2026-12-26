import type {
  Proposal,
  ProposalChange,
  ProposalItem,
  ProposalItemKind,
} from './proposals/types';
import { valueReader, type ReadValue } from './proposalValues';
import type {
  ResumeProposal,
  ResumeProposalChange,
  ResumeProposalItem,
} from './proposalsApi';

interface ReadItem {
  readonly item: ProposalItem;
  readonly fits: boolean;
  readonly readable: boolean;
}

const EMPTY_SIDE: Readonly<Partial<Record<ProposalItemKind, unknown>>> = {
  photo: false,
  structure: { main: [], sidebar: [] },
};

function readItem(item: ResumeProposalItem): ReadItem {
  const { key, status, target } = item;
  const kind = item.kind as ProposalItemKind;
  const read = valueReader(
    kind, target.section?.sectionType ?? null, target.field);
  const current = read(item.current);
  const proposed = kind === 'photo' && item.proposed !== false
    ? null
    : read(item.proposed);
  const nothing = (kind === 'section' || kind === 'entry')
    && status !== 'applied'
    && proposed?.value === null
    && (current === null || current.value === null);
  if (proposed === null || nothing) {
    return {
      item: { key, status, target, kind: 'unreadable', was: kind },
      fits: false,
      readable: false,
    };
  }
  const shown = (side: ReadValue | null) =>
    side === null ? EMPTY_SIDE[kind] ?? null : side.value;
  return {
    item: {
      key,
      status,
      target,
      kind,
      current: shown(current),
      proposed: proposed.value,
    } as ProposalItem,
    fits: proposed.whole && current?.whole === true,
    readable: proposed.whole,
  };
}

function displayChange(change: ResumeProposalChange): ProposalChange | null {
  const read = change.items.map(readItem);
  if (change.status === 'pending' && !read.every((item) => item.fits)) {
    return null;
  }
  return {
    ...change,
    items: read.map(({ item }) => item),
    ...(read.every((item) => item.readable) ? {} : { unreadable: true }),
  };
}

export function displayProposals(
  proposals: readonly ResumeProposal[],
): readonly Proposal[] | null {
  const shown: Proposal[] = [];
  for (const proposal of proposals) {
    const changes: ProposalChange[] = [];
    for (const change of proposal.changes) {
      const next = displayChange(change);
      if (next === null) return null;
      changes.push(next);
    }
    shown.push({ ...proposal, changes });
  }
  return shown;
}
