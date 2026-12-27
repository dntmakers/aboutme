import { describe, expect, it } from 'vitest';

import { webSource } from '../support/sfcStyles';
import {
  columnGutters,
  shellGutters,
} from '../../app/components/app/shellGutters';

describe('the shared page column', () => {
  it.each([
    'components/app/AppShell.vue',
    'components/editor/list/ResumeList.vue',
    'pages/app/projects/index.vue',
    'pages/app/tracks/index.vue',
    'pages/app/views/index.vue',
    'pages/app/reviews.vue',
    'pages/app/review/[slug].vue',
  ])('%s starts where the header logo does', (path) => {
    const source = webSource(`app/${path}`);
    expect(source).toMatch(/\bshellGutters\b/u);
    expect(source).not.toMatch(/max-w-(?:7xl|\[78rem\])/u);
  });

  it('gives the header and the pages 16, 24 and 32 px gutters', () => {
    expect(shellGutters.split(' ')).toEqual([
      'px-[max(1rem,calc((100vw-75rem)/2))]',
      'md:px-[max(1.5rem,calc((100vw-75rem)/2))]',
      'lg:px-[max(2rem,calc((100vw-75rem)/2))]',
    ]);
  });

  it('centers the skills in 60 rem inside the same gutters', () => {
    expect(webSource('app/pages/app/skills.vue'))
      .toMatch(/\bcolumnGutters\b/u);
    expect(columnGutters.split(' ')).toEqual([
      'px-[max(1rem,calc((100vw-60rem)/2))]',
      'md:px-[max(1.5rem,calc((100vw-60rem)/2))]',
      'lg:px-[max(2rem,calc((100vw-60rem)/2))]',
    ]);
  });
});
