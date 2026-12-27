import { describe, expect, it } from 'vitest';

import { isSkillEvidence } from '../../app/components/skills/skillEvidence';
import {
  availableFilters,
  filterCounts,
  filterSkills,
  keptFilter,
  keptResumeId,
  projectLines,
  resumeTags,
  skillsForResume,
} from '../../app/components/skills/skillEvidenceState';
import { evidence, skill } from './fixtures';

describe('skill evidence state', () => {
  it('filters by listing resume and by state, in source order', () => {
    const data = evidence();
    expect(skillsForResume(data, null)).toBe(data.skills);
    expect(skillsForResume(data, 'r1').map((item) => item.key))
      .toEqual(['postgresql']);
    expect(filterCounts(data.skills))
      .toEqual({ all: 2, github: 1, project: 0, none: 1 });
    expect(filterSkills(data.skills, 'none').map((item) => item.key))
      .toEqual(['kafka']);
  });

  it('has no GitHub filter while evidence is off', () => {
    expect(availableFilters(false)).toEqual(['all', 'project', 'none']);
    expect(keptFilter(evidence({ evidenceAvailable: false }), 'github'))
      .toBe('all');
  });

  it('keeps a chosen resume only among two or more', () => {
    expect(keptResumeId(evidence(), 'r2')).toBe('r2');
    expect(keptResumeId(evidence(), 'gone')).toBeNull();
    expect(keptResumeId(evidence({ resumes: [] }), 'r2')).toBeNull();
  });

  it('builds the meta parts of each matching project', () => {
    expect(projectLines(evidence(), skill())).toEqual([{
      id: 'p1',
      name: 'Payments API',
      parts: [
        { kind: 'githubItems', count: 2 },
        { kind: 'writtenAs', technology: 'Postgres 16' },
      ],
    }]);
  });

  it('notes a project no listing resume shows, without GitHub parts', () => {
    const data = evidence({
      evidenceAvailable: false,
      projects: [{
        id: 'p1', name: 'P', confirmedEvidence: 0, resumeIds: ['r2'],
      }],
    });
    const lines = projectLines(data, skill({
      matches: [{ projectId: 'p1', technology: ' postgresql ' }],
    }));
    expect(lines[0]?.parts).toEqual([{ kind: 'notShown' }]);
  });

  it('says when a project has no GitHub items', () => {
    const data = evidence({
      projects: [{
        id: 'p1', name: 'P', confirmedEvidence: 0, resumeIds: ['r1'],
      }],
    });
    expect(projectLines(data, skill())[0]?.parts[0])
      .toEqual({ kind: 'noGithubItems' });
  });

  it('tags the resumes that list a skill, in resume order', () => {
    expect(resumeTags(evidence(), skill())).toEqual([
      { id: 'r1', title: 'Backend 2026' },
    ]);
  });

  it('refuses a response with a missing or wrong field', () => {
    expect(isSkillEvidence(evidence())).toBe(true);
    expect(isSkillEvidence({ ...evidence(), truncated: 'no' })).toBe(false);
    expect(isSkillEvidence({ ...evidence(), projects: [{ id: 'p1' }] }))
      .toBe(false);
  });
});
