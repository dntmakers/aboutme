import { describe, expect, it } from 'vitest';

import {
  isCanonicalTrackQuery,
  matchesTrackFilters,
  parseTrackQuery,
  trackRouteQuery,
} from '../../app/components/tracks/trackQuery';
import { entry } from './fixtures';

const PROJECT = '0190f000-0000-7000-8000-0000000000aa';

describe('address state', () => {
  it('keeps the values the page can use', () => {
    const query = {
      kind: 'work', technology: 'Go', projectId: PROJECT, q: 'index',
    };
    expect(parseTrackQuery(query)).toEqual(query);
    expect(isCanonicalTrackQuery(query)).toBe(true);
    expect(trackRouteQuery(parseTrackQuery(query))).toEqual(query);
  });

  it('drops the values it cannot use', () => {
    const query = {
      kind: 'other',
      technology: 'x'.repeat(41),
      projectId: 'nope',
      q: '  ',
      page: '2',
    };
    expect(parseTrackQuery(query)).toEqual({});
    expect(parseTrackQuery({ kind: ['work', 'note'] })).toEqual({});
    expect(isCanonicalTrackQuery(query)).toBe(false);
  });

  it('matches an entry as the list does', () => {
    const row = entry({ title: 'PostgreSQL', technologies: ['Go'] });
    expect(matchesTrackFilters(row, { q: 'postgres', technology: 'go' }))
      .toBe(true);
    expect(matchesTrackFilters(row, { kind: 'work' })).toBe(false);
    expect(matchesTrackFilters(row, { projectId: PROJECT })).toBe(false);
  });
});
