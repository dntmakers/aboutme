import { describe, expect, it } from 'vitest';

import { manifest, publishedArticle } from '../../app/knowledge/paths';

const DATE = /^\d{4}-\d{2}-\d{2}$/u;

function isDate(value: string): boolean {
  return DATE.test(value)
    && new Date(`${value}T00:00:00Z`).toISOString().startsWith(value);
}

describe('knowledge manifest', () => {
  it('lists the nine first-set articles in three groups', () => {
    expect(manifest.version).toBe(1);
    expect(manifest.groups).toEqual(['write', 'start', 'grow']);
    expect(manifest.articles.map(({ slug, group }) => [slug, group]))
      .toEqual([
        ['resume-language', 'write'],
        ['resume-sections', 'write'],
        ['english-terms', 'write'],
        ['achievement-bullets', 'write'],
        ['entry-details', 'write'],
        ['ats-basics', 'write'],
        ['first-resume', 'start'],
        ['projects-as-proof', 'start'],
        ['keep-a-record', 'grow'],
      ]);
    expect(manifest.articles.map(({ slug }) => publishedArticle(slug)?.slug))
      .toEqual(manifest.articles.map(({ slug }) => slug));
  });

  it('uses unique slugs that follow the grammar and avoid routes', () => {
    const slugs = manifest.articles.map(({ slug }) => slug);
    expect(new Set(slugs).size).toBe(slugs.length);
    for (const slug of slugs) {
      expect(slug).toMatch(/^[a-z0-9]+(-[a-z0-9]+)*$/u);
      expect(slug.length).toBeGreaterThanOrEqual(3);
      expect(slug.length).toBeLessThanOrEqual(60);
      expect(['mcp', 'en']).not.toContain(slug);
    }
  });

  it('holds both languages within the title and summary bounds', () => {
    for (const article of manifest.articles) {
      for (const locale of ['vi', 'en'] as const) {
        const title = article.title[locale];
        const summary = article.summary[locale];
        expect(title.length, article.slug).toBeGreaterThan(0);
        expect(title.length, article.slug).toBeLessThanOrEqual(70);
        expect(summary.length, article.slug).toBeGreaterThanOrEqual(50);
        expect(summary.length, article.slug).toBeLessThanOrEqual(160);
      }
    }
  });

  it('dates every article', () => {
    for (const article of manifest.articles) {
      expect(isDate(article.updated), article.slug).toBe(true);
      if (article.published !== false) {
        expect(isDate(article.published), article.slug).toBe(true);
        expect(article.published <= article.updated).toBe(true);
      }
    }
  });
});
