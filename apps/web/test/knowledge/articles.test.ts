import { readFileSync } from 'node:fs';
import { resolve } from 'node:path';
import { describe, expect, it } from 'vitest';

import { manifest } from '../../app/knowledge/paths';
import {
  articleLoader,
  articleModuleNames,
} from '../../app/knowledge/registry';
import {
  articleViolations,
  missingModules,
  unlistedModules,
} from './contentRules';
import sample from './fixtures/sampleArticle';

const slugs = manifest.articles.map(({ slug }) => slug);
const locales = ['vi', 'en'] as const;

describe('knowledge content rules', () => {
  it('accepts an article that uses every block', () => {
    expect(articleViolations(sample, 'vi')).toEqual([]);
  });

  it('rejects bad links, sources, tables and counts', () => {
    const [first] = sample.sections;
    const broken = {
      ...sample,
      sections: [first!],
      actions: [{ label: 'Out', to: 'https://example.com/' }],
      sources: [{ label: 'Plain', href: 'http://example.com/' }],
      lead: [{
        kind: 'link' as const,
        text: 'x',
        href: '/guide/not-an-article',
        external: false,
      }],
    };
    expect(articleViolations(broken, 'vi')).toEqual([
      'sections outside 2 to 8',
      'inline link /guide/not-an-article',
      'action https://example.com/',
      'source http://example.com/',
    ]);
  });

  it('rejects the bare new-resume page as a target', () => {
    const linked = {
      ...sample,
      actions: [{ label: 'Create', to: '/app/new' }],
    };
    expect(articleViolations(linked, 'vi')).toEqual(['action /app/new']);
  });

  it('links an article only in the page language', () => {
    const linked = {
      ...sample,
      actions: [{ label: 'Read', to: '/guide/en/ats-basics' }],
    };
    expect(articleViolations(linked, 'en')).toEqual([]);
    expect(articleViolations(linked, 'vi'))
      .toEqual(['action /guide/en/ats-basics']);
  });

  it('reports a missing module and an unlisted one', () => {
    expect(missingModules(['one'], ['one.vi'])).toEqual(['one.en']);
    expect(unlistedModules(['one'], ['one.vi', 'two.en', 'one']))
      .toEqual(['two.en', 'one']);
  });
});

describe('knowledge articles', () => {
  it('has a module in both languages for every manifest article', () => {
    expect(missingModules(slugs, articleModuleNames)).toEqual([]);
    expect(unlistedModules(slugs, articleModuleNames)).toEqual([]);
  });

  it.each(articleModuleNames)('%s follows the content rules', async (name) => {
    const [slug, language] = name.split('.');
    const locale = locales.find((value) => value === language);
    const load = articleLoader(slug!, locale!);
    expect(articleViolations(await load!(), locale!)).toEqual([]);
  });

  it.each(slugs)('%s offers a resume only where one can start', async (
    slug,
  ) => {
    for (const locale of locales) {
      const article = await articleLoader(slug, locale)?.();
      const create = article?.actions.filter(({ label }) =>
        /^(?:Tạo CV|Create)/u.test(label)) ?? [];
      expect(create.map(({ to }) => to))
        .toEqual(create.map(() => '/app/resumes'));
    }
  });

  it('denies assistants the tracks exactly while consent offers no tracks',
    async () => {
      const api = readFileSync(
        resolve(process.cwd(), '../../docs/api/openapi.yaml'), 'utf8');
      const offered = /^ {4}OAuthConsentScope:$[^[]*\[([^\]]*)\]/mu
        .exec(api)?.[1];
      expect(offered).toContain('resumes:read');
      const denials = await Promise.all(locales.map(async (locale) =>
        JSON.stringify(await articleLoader('keep-a-record', locale)?.())));
      const denied = [
        /không đọc và không ghi được nhật ký/u.test(denials[0]!),
        /cannot read or write your tracks/u.test(denials[1]!),
      ];
      const served = offered!.includes('tracks:');
      expect(denied).toEqual([!served, !served]);
    });

  it.each(slugs)('%s says the same number of sections', async (slug) => {
    const [vi, en] = await Promise.all(
      locales.map((locale) => articleLoader(slug, locale)?.()),
    );
    expect(vi?.sections.length).toBe(en?.sections.length);
  });

  it.each(articleModuleNames)('%s holds data only', (name) => {
    const text = readFileSync(
      resolve(process.cwd(), `app/knowledge/articles/${name}.ts`),
      'utf8',
    );
    const imports = [...text.matchAll(/from\s+'([^']+)'/gu)]
      .map((match) => match[1]);
    expect(imports).toEqual(imports.map(() => '../types'));
    expect(text).not.toMatch(/\bimport\s*\(|\brequire\s*\(/u);
  });
});
