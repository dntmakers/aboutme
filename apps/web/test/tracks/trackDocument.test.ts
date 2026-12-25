import { describe, expect, it } from 'vitest';

import {
  contentFromDraft,
  emptyDraft,
  latestDate,
  linkText,
  validateTrack,
} from '../../app/components/tracks/trackDocument';
import { fullDate, monthHeading, shortDate, weekday }
  from '../../app/components/tracks/trackDates';
import { NOW } from './fixtures';

const draft = (overrides = {}) =>
  ({ ...emptyDraft(NOW), title: 'Title', ...overrides });
const fields = (overrides: object) =>
  validateTrack(draft(overrides), NOW).map((issue) => issue.field);

describe('entry validation', () => {
  it('accepts every field at its bound', () => {
    expect(validateTrack(draft({
      date: latestDate(NOW),
      title: 'ư'.repeat(120),
      body: 'a'.repeat(8192),
      technologies: Array.from({ length: 10 }, (_, index) =>
        `${index}`.padEnd(40, 'x')),
      links: Array.from({ length: 5 }, () => ({
        url: 'https://example.invalid/', label: 'l'.repeat(80),
      })),
    }), NOW)).toEqual([]);
    expect(fields({ date: '1970-01-01' })).toEqual([]);
  });

  it('rejects every field past its bound', () => {
    expect(fields({ date: '1969-12-31' })).toEqual(['date']);
    expect(fields({ date: '2026-12-27' })).toEqual(['date']);
    expect(fields({ date: '' })).toEqual(['date']);
    expect(fields({ title: '   ' })).toEqual(['title']);
    expect(fields({ title: 'a'.repeat(121) })).toEqual(['title']);
    expect(fields({ body: 'ư'.repeat(4097) })).toEqual(['body']);
    expect(fields({ technologies: Array.from({ length: 11 }, String) }))
      .toEqual(['technologies']);
    expect(fields({ links: [{ url: 'http://example.invalid', label: '' }] }))
      .toEqual(['links']);
    expect(fields({ links: [{ url: '', label: 'No address' }] }))
      .toEqual(['links']);
  });

  it('drops blank link rows and empty labels from the request', () => {
    expect(contentFromDraft(draft({
      title: '  Title  ',
      body: 'a\r\nb',
      links: [
        { url: '', label: ' ' },
        { url: 'https://example.invalid/', label: '' },
      ],
    }))).toMatchObject({
      title: 'Title',
      body: 'a\nb',
      links: [{ url: 'https://example.invalid/' }],
    });
  });

  it('shows a link by its label, else its host', () => {
    expect(linkText({ url: 'https://example.invalid/a', label: 'Notes' }))
      .toBe('Notes');
    expect(linkText({ url: 'https://example.invalid/a' }))
      .toBe('example.invalid');
  });

  it('formats a calendar date in both languages', () => {
    expect(monthHeading('2026-12-26', 'vi')).toBe('Tháng 12, 2026');
    expect(monthHeading('2026-12-26', 'en')).toBe('December 2026');
    expect(shortDate('2026-12-26', 'vi')).toBe('26/12');
    expect(shortDate('2026-12-26', 'en')).toBe('Dec 26');
    expect(weekday('2026-12-26', 'vi')).toBe('T7');
    expect(weekday('2026-12-27', 'vi')).toBe('CN');
    expect(weekday('2026-12-25', 'en')).toBe('Fri');
    expect(fullDate('2026-12-26', 'vi')).toBe('26/12/2026');
  });
});
