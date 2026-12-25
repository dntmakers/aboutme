// @vitest-environment happy-dom
import { readFileSync } from 'node:fs';
import { resolve } from 'node:path';
import { describe, expect, it } from 'vitest';

import { displayProposals } from '../../../app/editor/proposalDisplay';
import { displayParts } from '../../../app/editor/proposalParts';
import { ENTRY_FIELDS } from '../../../app/editor/proposalValues';
import type { ResumeProposalItem } from '../../../app/editor/proposalsApi';
import { apiChange, apiProposal, context } from './support';

const section = { key: 'work', sectionType: 'work', displayName: 'Jobs' };
const entry = { id: 'one', label: 'Engineer' };
const ref = { key: 'work', sectionType: 'work', displayName: '' };
const none = { section: null, entry: null, field: null };
const inEntry = (field: string | null) => ({ section, entry, field });

interface Case {
  readonly kind: string;
  readonly target: unknown;
  readonly good: readonly [unknown, unknown];
  readonly bad: unknown;
}

const cases: readonly Case[] = [
  { kind: 'title', target: none, good: ['A', 'B'], bad: null },
  { kind: 'language', target: none, good: [null, 'vi'], bad: { a: 1 } },
  { kind: 'fullName', target: none, good: ['A', null], bad: 4 },
  { kind: 'headline', target: none, good: [null, 'B'], bad: ['B'] },
  { kind: 'details', target: none,
    good: [null, [{ id: 'd', type: 'email', value: 'a@b.example' }]],
    bad: 'a@b.example' },
  { kind: 'photo', target: none, good: [true, false], bad: null },
  { kind: 'photoCrop', target: none,
    good: [null, { x: 0, y: 0, width: 1, height: 1 }], bad: { x: 0 } },
  { kind: 'structure', target: none,
    good: [{ main: [ref], sidebar: [] }, { main: [], sidebar: [ref] }],
    bad: null },
  { kind: 'sectionName', target: { ...none, section },
    good: ['Jobs', 'Work'], bad: { a: 1 } },
  { kind: 'sectionIcon', target: { ...none, section },
    good: [null, 'user'], bad: 7 },
  { kind: 'entryOrder', target: { ...none, section },
    good: [[], [entry]], bad: null },
  { kind: 'section', target: { ...none, section },
    good: [null, { sectionType: 'work', entries: [{ id: 'one' }] }],
    bad: { sectionType: 'gone', entries: [] } },
  { kind: 'entry', target: inEntry(null),
    good: [null, { id: 'one', jobTitle: 'Engineer', isHidden: false }],
    bad: null },
  { kind: 'entryField', target: inEntry('jobTitle'), good: ['A', 'B'],
    bad: { a: 1 } },
  { kind: 'entryField', target: inEntry('dates'),
    good: [null, { start: { y: 2020 }, end: null, present: true }],
    bad: 'soon' },
  { kind: 'entryField', target: inEntry('isHidden'), good: [null, true],
    bad: 'yes' },
  { kind: 'customization', target: { ...none, field: 'colors.primary' },
    good: ['#000000', '#ffffff'], bad: { a: 1 } },
  { kind: 'customization', target: { ...none, field: 'header' },
    good: [null, { align: 'center' }], bad: 'center' },
  { kind: 'customization', target: { ...none, field: 'spacing.pageMargin' },
    good: [{ x: 1, y: 1 }, { x: 2, y: 2 }], bad: 'wide' },
];

const item = (
  { kind, target }: Case, current: unknown, proposed: unknown, status: string,
) => ({
  key: `part:${kind}`, kind, status, target, current, proposed,
}) as unknown as ResumeProposalItem;

function show(value: ResumeProposalItem, status: 'pending' | 'stale') {
  const shown = displayProposals([
    apiProposal('p', [apiChange('c', { status, items: [value] })]),
  ]);
  return shown?.[0]?.changes[0];
}

describe('displayProposals', () => {
  it.each(cases)('shows a pending $kind that fits', (value) => {
    const [current, proposed] = value.good;
    const change = show(item(value, current, proposed, 'pending'), 'pending');
    expect(change?.unreadable).toBeUndefined();
    expect(displayParts(change!, context).length).toBeGreaterThan(0);
  });

  it.each(cases)('fails the list on a pending $kind it cannot read',
    (value) => {
      const [current] = value.good;
      expect(show(item(value, current, value.bad, 'pending'), 'pending'))
        .toBeUndefined();
    });

  it.each(cases)('shows nothing of a stale $kind it cannot read',
    (value) => {
      const change = show(item(value, null, value.bad, 'stale'), 'stale');
      expect(change?.unreadable).toBe(true);
      expect(displayParts(change!, context)).toEqual([]);
    });

  it('keeps what is proposed when only the current value is odd', () => {
    const [value] = cases;
    const change = show(item(value!, { a: 1 }, 'New', 'stale'), 'stale');
    expect(change?.unreadable).toBeUndefined();
    expect(displayParts(change!, context))
      .toMatchObject([{ kind: 'plain', proposed: 'New' }]);
  });

  it('leaves an odd field out of a stale entry and says so', () => {
    const value = cases.find(({ kind }) => kind === 'entry')!;
    const change = show(item(
      value, null, { id: 'one', jobTitle: { a: 1 }, employer: 'Co' }, 'stale',
    ), 'stale');
    expect(change?.unreadable).toBe(true);
    expect(displayParts(change!, context)).toMatchObject([
      { kind: 'entryInsert', entry: { entry: { id: 'one', employer: 'Co' } } },
    ]);
  });

  it('shows an unlinked project as a change', () => {
    const project = {
      key: 'projects', sectionType: 'project', displayName: '',
    };
    const change = show({
      key: 'entry:projects:one:projectId',
      kind: 'entryField',
      status: 'pending',
      target: { section: project, entry, field: 'projectId' },
      current: 'project-1',
      proposed: null,
    } as unknown as ResumeProposalItem, 'pending');
    expect(displayParts(change!, context)).toMatchObject([{
      kind: 'short',
      current: { type: 'linked', linked: true },
      proposed: { type: 'linked', linked: false },
    }]);
  });

  it('knows every entry field of the schema', () => {
    const schema = JSON.parse(readFileSync(resolve(
      import.meta.dirname,
      '../../../../../packages/schema/resume.schema.json'), 'utf8')) as {
      $defs: Record<string, {
        allOf: { properties?: Record<string, unknown> }[];
      }>;
    };
    for (const [type, fields] of Object.entries(ENTRY_FIELDS)) {
      const own = Object.keys(
        schema.$defs[`${type}Entry`]!.allOf[1]!.properties!)
        .filter((field) => field !== 'projectId');
      expect([...fields].sort(), type).toEqual(own.sort());
    }
  });
});
