import { describe, expect, it } from 'vitest';

import { knowledgeCopy, updatedLine } from '../../app/i18n/knowledge';
import { literalGuard, parityViolations } from '../support/localizationSource';

const { sourceViolations } = literalGuard({
  'components/knowledge/KnowledgeArticle.vue': ['/'],
});

const sources = [
  'Actions',
  'Article',
  'Block',
  'Card',
  'Example',
  'Index',
  'More',
  'Sources',
  'Table',
  'Toc',
].map((name) => `components/knowledge/Knowledge${name}.vue`);

describe('knowledge copy', () => {
  it('has identical keys in both languages', () => {
    expect(Object.keys(knowledgeCopy).sort()).toEqual(['en', 'vi']);
    const { dateOptions: viDate, ...vi } = knowledgeCopy.vi.updated;
    const { dateOptions: enDate, ...en } = knowledgeCopy.en.updated;
    expect([viDate, enDate]).toHaveLength(2);
    expect(parityViolations(
      { ...knowledgeCopy.vi, updated: vi },
      { ...knowledgeCopy.en, updated: en },
      'knowledgeCopy',
    )).toEqual([]);
  });

  it('formats the updated date in UTC', () => {
    expect(updatedLine('vi', '2027-01-15')).toBe('Cập nhật 15/01/2027');
    expect(updatedLine('en', '2027-01-15')).toBe('Updated Jan 15, 2027');
  });

  it('keeps display literals out of the components', () => {
    expect(sources.flatMap((path) => sourceViolations(path))).toEqual([]);
  });
});
