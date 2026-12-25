import type {
  Proposal,
  ProposalChange,
  ProposalContext,
  ProposalItem,
} from '../../../app/editor/proposals/types';

export const NOW = new Date('2026-12-20T10:00:00Z');

export const context: ProposalContext = {
  lng: 'en',
  dateFormat: 'Mon YYYY',
  pageFormat: 'a4',
  publicLink: 'aboutme.vn/sample',
  photo: { kind: 'unavailable' },
  sharedProjectIds: new Set(),
};

const workSection = {
  key: 'work',
  sectionType: 'work',
  displayName: 'Experience',
} as const;

export function headline(
  current: string | null = 'Engineer',
  proposed: string | null = 'Senior Engineer',
): ProposalItem {
  return {
    key: 'personal:headline',
    kind: 'headline',
    status: 'pending',
    target: { section: null, entry: null, field: null },
    current,
    proposed,
  };
}

export function description(
  current: string,
  proposed: string,
): ProposalItem {
  return {
    key: 'entry:work:one:description',
    kind: 'entryField',
    status: 'pending',
    target: {
      section: workSection,
      entry: { id: 'one', label: 'Engineer' },
      field: 'description',
    },
    current,
    proposed,
  };
}

export function deletedEntry(): ProposalItem {
  return {
    key: 'entry:work:one',
    kind: 'entry',
    status: 'pending',
    target: {
      section: workSection,
      entry: { id: 'one', label: 'Engineer' },
      field: null,
    },
    current: {
      id: 'one',
      isHidden: false,
      jobTitle: 'Engineer',
    } as never,
    proposed: null,
  };
}

export function change(
  id: string,
  items: readonly ProposalItem[] = [headline()],
  patch: Partial<ProposalChange> = {},
): ProposalChange {
  return {
    id,
    sequence: 1,
    status: 'pending',
    createdAt: '2026-12-19T08:00:00Z',
    updatedAt: '2026-12-19T08:00:00Z',
    items,
    projects: [],
    ...patch,
  };
}

export function proposal(
  changes: readonly ProposalChange[] = [change('c1')],
  patch: Partial<Proposal> = {},
): Proposal {
  return {
    id: 'p1',
    assistant: { name: 'Sample agent', connected: true },
    createdAt: '2026-12-19T08:00:00Z',
    expiresAt: '2027-01-02T08:00:00Z',
    changes,
    ...patch,
  };
}
