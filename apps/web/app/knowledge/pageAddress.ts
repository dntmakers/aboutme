import { createError, useAsyncData, useRoute } from '#imports';

import type { Locale } from '../i18n/locale';
import { knowledgePath, publishedArticle, trimTrailingSlash } from './paths';
import { articleLoader } from './registry';

function notFound() {
  return createError({
    statusCode: 404,
    statusMessage: 'Not found',
    fatal: true,
  });
}

// Nuxt's router matches static path segments without regard to case.
export function useLowercaseGuideAddress(): void {
  const { path } = useRoute();
  if (path !== path.toLowerCase()) throw notFound();
}

export async function useKnowledgeArticlePage(locale: Locale) {
  const route = useRoute();
  const slug = String(route.params.article);
  const entry = publishedArticle(slug);
  const load = articleLoader(slug, locale);
  if (
    entry === undefined
    || load === undefined
    || trimTrailingSlash(route.path) !== knowledgePath(slug, locale)
  ) {
    throw notFound();
  }
  const { data, error } = await useAsyncData(
    `knowledge-${slug}-${locale}`,
    () => load(),
  );
  if (error.value || !data.value) {
    throw createError({ statusCode: 500, fatal: true });
  }
  return { entry, article: data.value };
}
