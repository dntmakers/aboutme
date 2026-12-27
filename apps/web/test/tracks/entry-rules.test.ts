import { readFileSync } from 'node:fs';
import { resolve } from 'node:path';
import { describe, expect, it } from 'vitest';

import {
  contentFromDraft,
  draftFromEntry,
  validateTrack,
  type TrackDraft,
  type TrackEntryContent,
} from '../../app/components/tracks/trackDocument';
import { entry } from './fixtures';

interface EntryRules {
  readonly latestDate: string;
  readonly entry: Partial<TrackEntryContent>;
  readonly cases: readonly {
    readonly name: string;
    readonly valid: boolean;
    readonly set: Partial<TrackEntryContent>;
  }[];
}

const rules = JSON.parse(readFileSync(resolve(
  import.meta.dirname,
  '../../../server/internal/track/testdata/entry_rules.json',
), 'utf8').replace(/\{([^{}*])\*(\d+)\}/gu, (_, char: string, count: string) =>
  char.repeat(Number(count)))) as EntryRules;

function draftOf(set: Partial<TrackEntryContent>): TrackDraft {
  return draftFromEntry(entry({ technologies: [], ...rules.entry, ...set }));
}

describe('entry rules shared with the server', () => {
  it.each(rules.cases.map((item) => [item.name, item] as const))(
    '%s', (_, { set, valid }) => {
      expect(validateTrack(draftOf(set), rules.latestDate).length === 0)
        .toBe(valid);
    });

  it.each(rules.cases.filter((item) => item.valid)
    .map((item) => [item.name, item] as const))(
    '%s stays valid as sent', (_, { set }) => {
      const sent = contentFromDraft(draftOf(set));
      expect(validateTrack(draftOf(sent), rules.latestDate)).toEqual([]);
    });
});
