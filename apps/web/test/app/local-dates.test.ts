// @vitest-environment node

import { afterEach, describe, expect, it } from 'vitest';

import { formatEvidenceDate }
  from '../../app/components/projects/evidenceText';
import { formatLocalDay } from '../../app/utils/localDay';
import { formatRelativeTime } from '../../app/utils/relativeTime';

const originalZone = process.env.TZ;
const now = new Date('2026-12-25T12:00:00Z');

afterEach(() => {
  if (originalZone === undefined) delete process.env.TZ;
  else process.env.TZ = originalZone;
});

describe.each([
  ['Asia/Ho_Chi_Minh', '2026-11-30T17:30:00Z', '1 Dec 2026',
    'December 1, 2026', '1 tháng 12, 2026'],
  ['Asia/Ho_Chi_Minh', '2026-11-30T16:30:00Z', '30 Nov 2026',
    'November 30, 2026', '30 tháng 11, 2026'],
  ['America/Los_Angeles', '2026-12-01T02:00:00Z', '30 Nov 2026',
    'November 30, 2026', '30 tháng 11, 2026'],
])('dates in %s at %s', (zone, instant, short, english, vietnamese) => {
  it('names the day on the reader\'s clock', () => {
    process.env.TZ = zone;
    expect(formatRelativeTime(instant, now)).toBe(short);
    expect(formatLocalDay(instant, 'en')).toBe(english);
    expect(formatLocalDay(instant, 'vi')).toBe(vietnamese);
    expect(formatEvidenceDate(instant, 'en')).toBe(english);
  });
});

it('shows nothing for a date it cannot read', () => {
  expect(formatLocalDay('not-a-date', 'en')).toBe('');
});
