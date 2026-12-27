import { describe, expect, it } from 'vitest';

import { skillsCopy } from '../../app/i18n/skills';

describe('skills catalog', () => {
  it('has the same keys in both languages', () => {
    expect(Object.keys(skillsCopy.en)).toEqual(Object.keys(skillsCopy.vi));
    expect(Object.keys(skillsCopy.en.filterLabels))
      .toEqual(Object.keys(skillsCopy.vi.filterLabels));
  });

  it('says how names are matched', () => {
    for (const { matchNote } of [skillsCopy.vi, skillsCopy.en]) {
      expect(matchNote).toContain('“Backend:”');
      expect(matchNote).toContain('“Python (Django)”');
      expect(matchNote).toContain('CI/CD');
      expect(matchNote).toContain('HTML/CSS');
    }
    expect(skillsCopy.vi.noneHint).toMatch(/^Chưa có dự án nào/u);
    expect(skillsCopy.vi.emptyLibrary).toContain('chưa có kỹ năng nào');
  });

  it('uses the singular in English only', () => {
    const { en, vi } = skillsCopy;
    expect(en.filterName('All', 1)).toBe('All, 1 skill');
    expect(en.showing(1)).toBe('Showing 1 skill');
    expect(en.githubItems(1)).toBe('1 confirmed GitHub item');
    expect(en.moreProjects(1)).toBe('Show 1 more project');
    expect(en.moreProjects(2)).toBe('Show 2 more projects');
    expect(vi.filterName('Tất cả', 1)).toBe('Tất cả, 1 kỹ năng');
  });
});
