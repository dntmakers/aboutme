import type { Locale } from '../i18n/locale';
import type { KnowledgeArticle } from './types';

const modules = import.meta.glob<KnowledgeArticle>('./articles/*.ts', {
  import: 'default',
});

export const articleModuleNames: readonly string[] = Object.keys(modules)
  .map((path) => path.slice('./articles/'.length, -'.ts'.length));

export function articleLoader(
  slug: string,
  locale: Locale,
): (() => Promise<KnowledgeArticle>) | undefined {
  return modules[`./articles/${slug}.${locale}.ts`];
}
