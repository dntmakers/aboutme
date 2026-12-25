// @vitest-environment happy-dom
import { describe, expect, it } from 'vitest';

import { displayParts } from '../../../app/editor/proposalParts';
import {
  change,
  context,
  deletedEntry,
  description,
  headline,
} from './support';

describe('displayParts', () => {
  it('turns plain, rich and deleted items into their forms', () => {
    const parts = displayParts(change('c', [
      headline(), description('<p>a</p>', '<p>b</p>'), deletedEntry(),
    ]), context);
    expect(parts.map((part) => part.kind))
      .toEqual(['plain', 'richText', 'entryDelete']);
    expect(parts.map((part) => part.place.area))
      .toEqual(['personal', 'entry', 'entry']);
  });

  it('survives values no current form fits', () => {
    const section = {
      key: 'work', sectionType: 'work', displayName: '',
    } as const;
    const target = { section, entry: { id: 'one', label: '' } };
    const odd = [
      { key: 'entry:work:one:dates', kind: 'entryField',
        target: { ...target, field: 'dates' }, proposed: '2020' },
      { key: 'entry:work:one:level', kind: 'entryField',
        target: { ...target, field: 'level' }, proposed: { of: 3 } },
      { key: 'entry:work:one:description', kind: 'entryField',
        target: { ...target, field: 'description' }, proposed: 4 },
      { key: 'entry:work:one', kind: 'entry',
        target: { ...target, field: null },
        proposed: { id: 'one', dates: 'soon', jobTitle: 7 } },
      { key: 'customization:colors.gone', kind: 'customization',
        target: { section: null, entry: null, field: 'colors.gone' },
        proposed: { a: 1 } },
    ].map((item) => ({ ...item, status: 'stale', current: null }));
    const parts = displayParts(change('c', odd as never, {
      status: 'stale',
      projects: [{
        id: 'p', entryId: '', slug: 'shop', revision: '1',
        updatedAt: '2026-12-01T00:00:00Z', status: 'missing',
        defaultLanguage: 'vi', text: {},
      }],
    }), context);
    expect(parts).toHaveLength(5);
    expect(parts[0]).toMatchObject({ kind: 'short', proposed: null });
    expect(parts[1]).toMatchObject({ kind: 'short', proposed: null });
  });

  it('splits an optional container into its changed paths', () => {
    const parts = displayParts(change('c', [{
      key: 'customization:header',
      kind: 'customization',
      status: 'pending',
      target: { section: null, entry: null, field: 'header' },
      current: { alignment: 'left', photoShape: 'circle' },
      proposed: { alignment: 'center', photoShape: 'circle' },
    }]), context);
    expect(parts).toMatchObject([
      { kind: 'short', field: { path: 'header.alignment' } },
    ]);
  });

  it('shows a linked library project as one part with its pin', () => {
    const entry = { id: 'e', isHidden: false, projectId: 'p' };
    const parts = displayParts(change('c', [{
      key: 'entry:projects:e',
      kind: 'entry',
      status: 'pending',
      target: {
        section: {
          key: 'projects', sectionType: 'project', displayName: '',
        },
        entry: { id: 'e', label: 'Shop' },
        field: null,
      },
      current: null,
      proposed: entry as never,
    }], {
      projects: [{
        id: 'p',
        entryId: 'e',
        slug: 'shop',
        revision: '1',
        updatedAt: '2026-12-01T00:00:00Z',
        status: 'current',
        defaultLanguage: 'vi',
        text: { vi: { name: 'Cửa hàng' }, en: { name: 'Shop' } },
      }],
    }), context);
    expect(parts).toHaveLength(1);
    expect(parts[0]).toMatchObject(
      { kind: 'projectLink', pin: { name: 'Shop', sharedPublic: false } });
  });
});
