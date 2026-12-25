import { describe, expect, it } from 'vitest';

import {
  descriptionFits,
  descriptionFromText,
  mergedProject,
  missingTechnologies,
  projectFromTrack,
  technologiesFit,
} from '../../app/components/tracks/trackToProject';
import { project } from '../projects/fixtures';
import { entry } from './fixtures';

describe('entry text to description', () => {
  it('escapes the text and keeps paragraphs and line breaks', () => {
    expect(descriptionFromText('\n<b>a</b> & "c"\nd\n \n\ne\'\n'))
      .toBe('<p>&lt;b&gt;a&lt;/b&gt; &amp; &quot;c&quot;<br>d</p>'
        + '<p>e&#39;</p>');
    expect(descriptionFromText('')).toBe('');
  });

  it('refuses a description past the project limit', () => {
    expect(descriptionFits('a'.repeat(16384))).toBe(true);
    expect(descriptionFits('a'.repeat(16385))).toBe(false);
  });
});

describe('merge rules', () => {
  const source = entry({ technologies: ['go', 'Postgres'], body: 'More' });

  it('adds only the missing technologies, ignoring case', () => {
    expect(missingTechnologies(project(), source)).toEqual(['Postgres']);
    const full = project({
      technologies: Array.from({ length: 20 }, (_, index) => `t${index}`),
    });
    expect(technologiesFit(full, source)).toBe(false);
  });

  it('appends to the chosen language and leaves the rest', () => {
    const base = project({
      text: {
        en: { name: 'Shop', description: '<p>Old</p>' },
        vi: { name: 'Tiệm' },
      },
    });
    const merged = mergedProject(base, source, {
      technologies: false, text: true, language: 'en',
    });
    expect(merged.text.en?.description).toBe('<p>Old</p><p>More</p>');
    expect(merged.text.vi).toEqual({ name: 'Tiệm' });
    expect(merged.technologies).toEqual(['Go', 'Vue']);
  });

  it('builds a new project from the dialog choices', () => {
    expect(projectFromTrack(source, {
      name: ' Shop ',
      technologies: ['Go'],
      useText: true,
      repositoryUrl: '',
      demoUrl: 'https://example.invalid/demo',
    }, 'vi')).toEqual({
      demoUrl: 'https://example.invalid/demo',
      technologies: ['Go'],
      defaultLanguage: 'vi',
      text: { vi: { name: 'Shop', description: '<p>More</p>' } },
    });
  });
});
