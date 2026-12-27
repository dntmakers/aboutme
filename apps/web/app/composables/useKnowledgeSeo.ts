import { computed, type MaybeRefOrGetter, toValue } from 'vue';

import type { Locale } from '../i18n/locale';
import { ogImageUrl, ogLocales, siteName, siteOrigin } from '../i18n/meta';

export interface KnowledgeSeo {
  readonly locale: Locale;
  readonly title: string;
  readonly description: string;
  readonly alternates: Readonly<Record<Locale, string>>;
  readonly article?: {
    readonly headline: string;
    readonly published: string;
    readonly updated: string;
  };
}

function articleData(seo: KnowledgeSeo, url: string): string | null {
  if (seo.article === undefined) return null;
  const organization = {
    '@type': 'Organization',
    'name': siteName,
    'url': `${siteOrigin}/`,
  };
  return JSON.stringify({
    '@context': 'https://schema.org',
    '@type': 'Article',
    'headline': seo.article.headline,
    'description': seo.description,
    'inLanguage': seo.locale,
    'datePublished': seo.article.published,
    'dateModified': seo.article.updated,
    'mainEntityOfPage': url,
    'image': ogImageUrl[seo.locale],
    'author': organization,
    'publisher': organization,
  }).replace(/</gu, '\\u003c');
}

export function knowledgeHead(seo: KnowledgeSeo) {
  const { locale, title, description, alternates } = seo;
  const url = `${siteOrigin}${alternates[locale]}`;
  const data = articleData(seo, url);
  return {
    title,
    link: [
      { rel: 'canonical' as const, href: url },
      ...([['vi', 'vi'], ['en', 'en'], ['x-default', 'vi']] as const)
        .map(([hreflang, target]) => ({
          rel: 'alternate' as const,
          hreflang,
          href: `${siteOrigin}${alternates[target]}`,
        })),
    ],
    meta: [
      { name: 'description', content: description },
      {
        property: 'og:type',
        content: seo.article === undefined ? 'website' : 'article',
      },
      { property: 'og:site_name', content: siteName },
      { property: 'og:title', content: title },
      { property: 'og:description', content: description },
      { property: 'og:url', content: url },
      { property: 'og:locale', content: ogLocales[locale] },
      {
        property: 'og:locale:alternate',
        content: ogLocales[locale === 'vi' ? 'en' : 'vi'],
      },
      { property: 'og:image', content: ogImageUrl[locale] },
      { property: 'og:image:width', content: '1200' },
      { property: 'og:image:height', content: '630' },
      { property: 'og:image:alt', content: siteName },
      { name: 'twitter:card', content: 'summary_large_image' },
    ],
    script: data === null
      ? []
      : [{ type: 'application/ld+json' as const, innerHTML: data }],
  };
}

export function useKnowledgeSeo(input: MaybeRefOrGetter<KnowledgeSeo>): void {
  useHead(computed(() => knowledgeHead(toValue(input))));
}
