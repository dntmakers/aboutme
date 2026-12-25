import { describe, expect, it } from 'vitest';

import { reviewsSwitch } from '../../app/editor/publishReviews';
import {
  cutLabel,
  goneLabel,
  parsePart,
  partValue,
} from '../../app/shared-review/anchors';
import { textIssue } from '../../app/shared-review/textRules';

describe('review text rules', () => {
  it.each([
    ['', 'required'],
    ['   ', 'required'],
    ['see https://example.com', 'link_not_allowed'],
    ['www.example.com', 'link_not_allowed'],
    ['ｗｗｗ．example', 'link_not_allowed'],
    ['abc\u202Edef', 'invalid_characters'],
    ['abc\u0007', 'invalid_characters'],
  ])('rejects %j as %s', (text, issue) => {
    expect(textIssue(text, 100)).toBe(issue);
  });

  it('allows line breaks except in a single line', () => {
    expect(textIssue('a\r\nb', 100)).toBeNull();
    expect(textIssue('a\nb', 100, true)).toBe('invalid_characters');
  });

  it('counts code points, not UTF-16 units', () => {
    expect(textIssue('🙂'.repeat(3), 3)).toBeNull();
    expect(textIssue('🙂'.repeat(4), 3)).toBe('too_long');
  });
});

describe('review anchors', () => {
  it('round-trips section and entry parts', () => {
    expect(parsePart('work')).toMatchObject({
      sectionKey: 'work',
      entryId: null,
    });
    const anchor = parsePart('work/entry-1');
    expect(partValue({ ...anchor, sectionType: 'work' } as never))
      .toBe('work/entry-1');
  });

  it('cuts a long entry label', () => {
    expect([...cutLabel('a'.repeat(80))]).toHaveLength(60);
  });

  it('names a removed part in both languages', () => {
    expect(goneLabel('work', 'en')).not.toBe(goneLabel('work', 'vi'));
  });
});

describe('the accept feedback switch', () => {
  const base = {
    stored: null,
    wasLive: false,
    live: true,
    signInToView: false,
    choice: null,
  };

  it.each([
    [{}, true, null],
    [{ wasLive: true }, false, null],
    [{ stored: false }, false, null],
    [{ stored: true, live: false }, true, 'public'],
    [{ stored: true, signInToView: true }, false, 'open-view'],
    [{ stored: true, choice: false }, false, null],
  ])('reads %j', (change, value, reason) => {
    expect(reviewsSwitch({ ...base, ...change })).toEqual({ value, reason });
  });
});
