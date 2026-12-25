import { describe, expect, it, vi } from 'vitest';

import {
  contentFromDraft,
  emptyDraft,
  linkText,
  localTomorrow,
  validateTrack,
} from '../../app/components/tracks/trackDocument';
import { fullDate, monthHeading, shortDate, weekday }
  from '../../app/components/tracks/trackDates';
import { NOW } from './fixtures';

const draft = (overrides = {}) =>
  ({ ...emptyDraft(NOW), title: 'Title', ...overrides });
const LATEST = '2026-12-26';
const issues = (overrides: object) => validateTrack(draft(overrides), LATEST);
const link = (url: string, label = '') =>
  issues({ links: [{ url, label }] });

describe('entry validation', () => {
  it('names the later of today and tomorrow in local time', () => {
    expect(localTomorrow(new Date(2026, 11, 25, 0, 30))).toBe('2026-12-26');
    expect(localTomorrow(new Date(2026, 11, 31, 23, 59))).toBe('2027-01-01');
  });

  it.each([
    ['UTC', '2026-12-26'],
    ['Asia/Ho_Chi_Minh', '2026-12-27'],
    ['America/Los_Angeles', '2026-12-26'],
  ])('takes tomorrow from the person\'s own day in %s', (zone, latest) => {
    vi.stubEnv('TZ', zone);
    const now = new Date('2026-12-25T18:30:00Z');

    expect(localTomorrow(now)).toBe(latest);
    expect(validateTrack(draft({ date: latest }), latest)).toEqual([]);
    vi.unstubAllEnvs();
  });

  it('caps the date at the given day', () => {
    expect(issues({ date: LATEST })).toEqual([]);
    expect(issues({ date: '2026-12-27' }))
      .toEqual([{ field: 'date', code: 'range' }]);
  });

  it('separates the address from its label', () => {
    expect(link('http://example.invalid')).toEqual([
      { field: 'links', code: 'scheme', index: 0, part: 'url' }]);
    expect(link('https://a b.invalid')).toEqual([
      { field: 'links', code: 'format', index: 0, part: 'url' }]);
    expect(link(`https://example.invalid/${'ư'.repeat(600)}`)).toEqual([
      { field: 'links', code: 'maxLength', index: 0, part: 'url' }]);
    expect(link('', 'Notes')).toEqual([
      { field: 'links', code: 'required', index: 0, part: 'url' }]);
    expect(link('https://example.invalid', 'l'.repeat(81))).toEqual([
      { field: 'links', code: 'maxLength', index: 0, part: 'label' }]);
  });

  it('ignores padding the request drops', () => {
    expect(link(' https://example.invalid ', ` ${'l'.repeat(80)} `))
      .toEqual([]);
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
