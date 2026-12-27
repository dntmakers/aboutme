import { describe, expect, it } from 'vitest';

import { tracksCopy } from '../../app/i18n/tracks';

function keys(value: object): string[] {
  return Object.entries(value).flatMap(([key, item]) =>
    typeof item === 'object' && item !== null
      ? keys(item).map((nested) => `${key}.${nested}`)
      : [key]);
}

describe('tracks catalog', () => {
  it('has identical keys in both languages', () => {
    expect(keys(tracksCopy.vi)).toEqual(keys(tracksCopy.en));
  });

  it('formats the count in the interface language', () => {
    expect(tracksCopy.vi.count(128, 1000)).toBe('128 / 1.000');
    expect(tracksCopy.en.count(128, 1000)).toBe('128 / 1,000');
  });
});
