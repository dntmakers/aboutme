import type { PersonalDetail, PhotoCrop, Section } from '@aboutme/schema';

import { defaultSectionNames } from '../components/editor/sectionTypes';
import { isRecord } from './proposalGuards';
import type {
  Proposal,
  ProposalChange,
  ProposalEntry,
  ProposalItem,
} from './proposals/types';
import type {
  ResumeProposal,
  ResumeProposalChange,
  ResumeProposalItem,
} from './proposalsApi';

function isEntry(value: unknown): value is ProposalEntry {
  return isRecord(value) && typeof value.id === 'string';
}

function isSection(value: unknown): value is Section {
  return isRecord(value)
    && typeof value.sectionType === 'string'
    && Object.hasOwn(defaultSectionNames, value.sectionType)
    && Array.isArray(value.entries)
    && value.entries.every(isEntry);
}

function isDetails(value: unknown): value is PersonalDetail[] {
  return Array.isArray(value) && value.every((detail) => isRecord(detail)
    && typeof detail.id === 'string'
    && typeof detail.type === 'string'
    && typeof detail.value === 'string');
}

function isCrop(value: unknown): value is PhotoCrop {
  return isRecord(value) && [value.x, value.y, value.width, value.height]
    .every((side) => typeof side === 'number');
}

function sides<T>(
  item: { readonly current: unknown; readonly proposed: unknown },
  fits: (value: unknown) => value is T,
): { current: T | null; proposed: T | null } | null {
  const { current, proposed } = item;
  return (current === null || fits(current))
    && (proposed === null || fits(proposed))
    ? { current, proposed }
    : null;
}

function displayItem(item: ResumeProposalItem): ProposalItem | null {
  const { key, status, target } = item;
  switch (item.kind) {
    case 'details': {
      const values = sides(item, isDetails);
      return values && { key, status, target, kind: 'details', ...values };
    }
    case 'photoCrop': {
      const values = sides(item, isCrop);
      return values && { key, status, target, kind: 'photoCrop', ...values };
    }
    case 'section': {
      const values = sides(item, isSection);
      return values && { key, status, target, kind: 'section', ...values };
    }
    case 'entry': {
      const values = sides(item, isEntry);
      return values && { key, status, target, kind: 'entry', ...values };
    }
    default:
      return item;
  }
}

function displayChange(change: ResumeProposalChange): ProposalChange | null {
  const items = change.items.map(displayItem)
    .filter((item): item is ProposalItem => item !== null);
  return change.status === 'pending' && items.length < change.items.length
    ? null
    : { ...change, items };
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
