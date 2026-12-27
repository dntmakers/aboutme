import { describe, expect, it } from 'vitest';

import { knowledgeHead } from '../../app/composables/useKnowledgeSeo';

const alternates = {
  vi: '/guide/ats-basics',
  en: '/guide/en/ats-basics',
};

function head(locale: 'vi' | 'en', article = true) {
  return knowledgeHead({
    locale,
    title: 'Title · aboutme.vn',
    description: 'Summary <of> the page',
    alternates,
    ...(article
      ? {
          article: {
            headline: 'Title',
            published: '2026-12-25',
            updated: '2027-01-15',
          },
        }
      : {}),
  });
}

function property(result: ReturnType<typeof head>, name: string) {
  return result.meta.find(
    (entry) => 'property' in entry && entry.property === name,
  )?.content;
}

describe('knowledge head', () => {
  it.each(['vi', 'en'] as const)('describes the %s page', (locale) => {
    const result = head(locale);
    const url = `https://aboutme.vn${alternates[locale]}`;
    expect(result.link).toEqual([
      { rel: 'canonical', href: url },
      {
        rel: 'alternate',
        hreflang: 'vi',
        href: 'https://aboutme.vn/guide/ats-basics',
      },
      {
        rel: 'alternate',
        hreflang: 'en',
        href: 'https://aboutme.vn/guide/en/ats-basics',
      },
      {
        rel: 'alternate',
        hreflang: 'x-default',
        href: 'https://aboutme.vn/guide/ats-basics',
      },
    ]);
    expect(property(result, 'og:type')).toBe('article');
    expect(property(result, 'og:url')).toBe(url);
    expect(property(result, 'og:locale'))
      .toBe(locale === 'vi' ? 'vi_VN' : 'en_US');
    expect(result.meta.some(
      (entry) => 'name' in entry && entry.name === 'robots',
    )).toBe(false);
  });

  it('carries one Article block with no rating or count', () => {
    const result = head('en');
    expect(result.script).toHaveLength(1);
    const raw = result.script[0]!.innerHTML;
    expect(raw).not.toContain('<');
    expect(raw).not.toMatch(/rating|review|Count/u);
    const organization = {
      '@type': 'Organization',
      'name': 'aboutme.vn',
      'url': 'https://aboutme.vn/',
    };
    expect(JSON.parse(raw)).toEqual({
      '@context': 'https://schema.org',
      '@type': 'Article',
      'headline': 'Title',
      'description': 'Summary <of> the page',
      'inLanguage': 'en',
      'datePublished': '2026-12-25',
      'dateModified': '2027-01-15',
      'mainEntityOfPage': 'https://aboutme.vn/guide/en/ats-basics',
      'image': 'https://aboutme.vn/og-image-v7-en.jpg',
      'author': organization,
      'publisher': organization,
    });
  });

  it('gives the index no structured data', () => {
    const result = head('vi', false);
    expect(result.script).toEqual([]);
    expect(property(result, 'og:type')).toBe('website');
  });
});
