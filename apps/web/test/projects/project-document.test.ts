import { describe, expect, it } from 'vitest';

import {
  draftFromProject,
  validateDraft,
} from '../../app/components/projects/projectDocument';
import { project } from './fixtures';

const valid = (repositoryUrl: string) => validateDraft({
  ...draftFromProject(project()), repositoryUrl,
}).length === 0;

describe('project links follow the server rule', () => {
  it.each([
    '', 'https://a.test', 'HTTPS://A.test/a', 'https://a.test/a b',
    `https://a.test/${'a'.repeat(2033)}`,
  ])('accepts %s', (value) => {
    expect(valid(value)).toBe(true);
  });

  it.each([
    'http://a.test', 'a.test', 'https://', 'https:///a', 'https://a b.test',
    'https://a.test/100%', 'https://a.test:x/',
    `https://a.test/${'a'.repeat(2034)}`,
  ])('rejects %s', (value) => {
    expect(valid(value)).toBe(false);
  });
});
