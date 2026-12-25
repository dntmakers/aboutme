import type { Locale } from '../i18n/locale';
import data from './manifest.json';
import type { KnowledgeManifest, KnowledgeManifestArticle } from './types';

export const manifest = data as KnowledgeManifest;

export const publishedArticles: readonly KnowledgeManifestArticle[]
  = manifest.articles.filter((article) => article.published !== false);

export function publishedArticle(
  slug: string,
): KnowledgeManifestArticle | undefined {
  return publishedArticles.find((article) => article.slug === slug);
}

export function knowledgeIndexPath(locale: Locale): string {
  return locale === 'en' ? '/guide/en' : '/guide';
}

export function knowledgePath(slug: string, locale: Locale): string {
  return `${knowledgeIndexPath(locale)}/${slug}`;
}

export interface KnowledgeAddress {
  readonly locale: Locale;
  readonly alternates: Readonly<Record<Locale, string>>;
}

function addressPair(
  alternates: Readonly<Record<Locale, string>>,
): readonly (readonly [string, KnowledgeAddress])[] {
  return (['vi', 'en'] as const).map((locale) =>
    [alternates[locale], { locale, alternates }] as const);
}

const addresses: ReadonlyMap<string, KnowledgeAddress> = new Map([
  ...addressPair({
    vi: knowledgeIndexPath('vi'),
    en: knowledgeIndexPath('en'),
  }),
  ...publishedArticles.flatMap(({ slug }) => addressPair({
    vi: knowledgePath(slug, 'vi'),
    en: knowledgePath(slug, 'en'),
  })),
]);

export const knowledgePaths: readonly string[] = [...addresses.keys()];

export function trimTrailingSlash(path: string): string {
  return path.length > 1 ? path.replace(/\/+$/u, '') : path;
}

export function knowledgeAddress(path: string): KnowledgeAddress | null {
  return addresses.get(trimTrailingSlash(path)) ?? null;
}

export function knowledgeLocale(path: string): Locale | null {
  return knowledgeAddress(path)?.locale ?? null;
}
