import { describe, expect, it } from 'vitest';

import { feedbackSwitch } from '../../app/editor/publishFeedbackSwitch';
import {
  cutLabel,
  goneLabel,
  parsePart,
  partOptions,
  partValue,
  shownPart,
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

  it.each([
    [' \t\r\n\u00a0\u3000\ufeff ', 'required'],
    ['\u0085', 'required'],
    ['one\rtwo', 'invalid_characters'],
    ['one\ttwo', 'invalid_characters'],
    ['one\u0000two', 'invalid_characters'],
    ['one\u001b[2Jtwo', 'invalid_characters'],
    ['one\u007ftwo', 'invalid_characters'],
    ['one\u0085two', 'invalid_characters'],
    ['one\u202etwo', 'invalid_characters'],
    ['one\u2067two', 'invalid_characters'],
    ['one\u200ftwo', 'invalid_characters'],
    ['one\u061ctwo', 'invalid_characters'],
    ['one\u00adtwo', 'invalid_characters'],
    ['one\u200btwo', 'invalid_characters'],
    ['one\u2060two', 'invalid_characters'],
    ['one\ufefftwo', 'invalid_characters'],
    ['one\u2028two', 'invalid_characters'],
    ['one\u2029two', 'invalid_characters'],
    ['one\u{e0000}two', 'invalid_characters'],
    ['one\u{e0041}two', 'invalid_characters'],
    ['one\u{e007f}two', 'invalid_characters'],
    ['see ftp://example.test', 'link_not_allowed'],
    ['see https\uff1a\uff0f\uff0fexample.test', 'link_not_allowed'],
    ['see wWw.example.test', 'link_not_allowed'],
    ['Mention node.js and vue.js', null],
    ['<script>alert(1)</script>', null],
    ['one\r\ntwo', null],
    ['\u200d\ufe0f\u2800', 'required'],
    ['one\u200dtwo \u2764\ufe0f \u2764\ufe0e', null],
    ['one\ufe00two', 'invalid_characters'],
    ['one\u{e0100}two', 'invalid_characters'],
    ['one\u034ftwo', 'invalid_characters'],
    ['one\u3164two', 'invalid_characters'],
    ['one\u200ctwo', 'invalid_characters'],
    ['see www\u200d.example.test', 'link_not_allowed'],
    ['see https:\ufe0f//example.test', 'link_not_allowed'],
    ['https:\u200b//evil.example/login', 'invalid_characters'],
    ['one\u{e0041}\u{e007f}two', 'invalid_characters'],
    ['https:\ufe00//evil.example', 'invalid_characters'],
    ['Great \u{1f469}\u200d\u{1f4bb} and \u2764\ufe0f', null],
    ['Vie\u0302\u0323t', null],
    ['https:\u200d//evil.example', 'link_not_allowed'],
    ['ww\u200dw.evil.example', 'link_not_allowed'],
    ['\u200d\ufe0f \u200d', 'required'],
    ['\u2800', 'required'],
  ])('reads %j as the server does', (text, issue) => {
    expect(textIssue(text, 100)).toBe(issue);
  });

  it.each([
    ['\u2060', 'invalid_characters'],
    ['\u200d', 'required'],
    ['Ada\u{e0061}\u{e0064}', 'invalid_characters'],
    ['Ada\nOwner', 'invalid_characters'],
  ])('reads the name %j as the server does', (name, issue) => {
    expect(textIssue(name, 80, true)).toBe(issue);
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

  it.each([
    ['work', { jobTitle: 'Engineer', employer: 'Example Co' },
      'Part: Engineer · Example Co'],
    ['education', { school: 'Example University' },
      'Part: Example University'],
    ['project', { title: 'Queue runner', subtitle: 'Author' },
      'Part: Queue runner · Author'],
    ['certificate', { title: 'Admin', issuer: 'Example Center' },
      'Part: Admin · Example Center'],
    ['skill', { name: 'Go' }, 'Part: Go'],
    ['profile', { text: '<p>Six years of</p><p>payments &amp; Go</p>' },
      'Part: Six years of payments & Go'],
    ['work', { description: '<ul><li>Built it</li></ul>' }, 'Part: Built it'],
    ['work', { city: 'Hue' }, 'Part: Entry 1'],
  ])('names a %s entry by what the resume shows', (
    sectionType, entry, label,
  ) => {
    const document = {
      content: {
        part: {
          sectionType, displayName: 'Part', entries: [{ id: 'e1', ...entry }],
        },
      },
      customization: { layout: { sections: { main: ['part'], sidebar: [] } } },
    };
    expect(partOptions(document, 'en')[1]!.label).toBe(label);
    expect(shownPart(document, {
      sectionKey: 'part', sectionType, entryId: 'e1',
    } as never, 'en')).toEqual({ label, present: true });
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
    expect(feedbackSwitch({ ...base, ...change })).toEqual({ value, reason });
  });
});
