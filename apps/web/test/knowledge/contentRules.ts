import type { GuideInline } from '../../app/i18n/guide';
import type { Locale } from '../../app/i18n/locale';
import { knowledgePath, publishedArticles } from '../../app/knowledge/paths';
import type {
  KnowledgeArticle,
  KnowledgeBlock,
} from '../../app/knowledge/types';
import { galleryTemplate, parseRole } from '../../app/templates/catalog';

const SLUG = /^[a-z0-9]+(?:-[a-z0-9]+)*$/u;

const FIXED_TARGETS: ReadonlySet<string> = new Set([
  '/app/projects',
  '/app/resumes',
  '/app/tracks',
  '/templates',
  '/showcase',
  '/guide/mcp',
  '/verify',
]);

export function isProductPath(to: string, locale: Locale): boolean {
  if (FIXED_TARGETS.has(to)) return true;
  const role = /^\/templates\?role=([a-z0-9-]+)$/u.exec(to)?.[1];
  if (role !== undefined) return parseRole(role) !== undefined;
  const id = /^\/templates\/([a-z0-9-]+)$/u.exec(to)?.[1];
  if (id !== undefined) return galleryTemplate(id) !== undefined;
  return publishedArticles.some(
    ({ slug }) => knowledgePath(slug, locale) === to,
  );
}

export function missingModules(
  slugs: readonly string[],
  names: readonly string[],
): readonly string[] {
  return slugs.flatMap((slug) => [`${slug}.vi`, `${slug}.en`])
    .filter((name) => !names.includes(name));
}

export function unlistedModules(
  slugs: readonly string[],
  names: readonly string[],
): readonly string[] {
  return names.filter((name) => {
    const match = /^(.+)\.(?:vi|en)$/u.exec(name);
    return match === null || !slugs.includes(match[1] ?? '');
  });
}

function blockRuns(block: KnowledgeBlock): readonly (readonly GuideInline[])[] {
  switch (block.kind) {
    case 'paragraph':
    case 'note':
      return [block.runs];
    case 'list':
      return block.items;
    case 'example':
      return block.note === undefined ? [] : [block.note];
    case 'table':
      return [];
  }
}

function blank(value: string): boolean {
  return value.trim() === '';
}

export function articleViolations(
  article: KnowledgeArticle,
  locale: Locale,
): readonly string[] {
  const found: string[] = [];
  const check = (ok: boolean, message: string): void => {
    if (!ok) found.push(message);
  };
  const ids = article.sections.map((section) => section.id);
  check(article.lead.length > 0, 'empty lead');
  check(
    article.sections.length >= 2 && article.sections.length <= 8,
    'sections outside 2 to 8',
  );
  check(new Set(ids).size === ids.length, 'repeated section id');
  check(
    article.actions.length >= 1 && article.actions.length <= 2,
    'actions outside 1 or 2',
  );
  check(article.sources.length <= 8, 'more than 8 sources');

  const runs = [article.lead];
  for (const section of article.sections) {
    check(SLUG.test(section.id), `section id ${section.id}`);
    check(!blank(section.heading), `empty heading in ${section.id}`);
    check(section.blocks.length > 0, `no blocks in ${section.id}`);
    for (const block of section.blocks) {
      runs.push(...blockRuns(block));
      if (block.kind === 'list') {
        check(block.items.length > 0, `empty list in ${section.id}`);
      } else if (block.kind === 'example') {
        check(!blank(block.text), `empty example in ${section.id}`);
      } else if (block.kind === 'table') {
        const width = block.head.length;
        check(!blank(block.caption), `empty caption in ${section.id}`);
        check(width >= 2 && width <= 4, `table head in ${section.id}`);
        check(
          block.rows.length >= 1 && block.rows.length <= 12,
          `table rows in ${section.id}`,
        );
        check(
          block.rows.every((row) => row.length === width),
          `uneven table in ${section.id}`,
        );
      }
    }
  }
  for (const line of runs) {
    check(line.length > 0, 'empty runs');
    for (const run of line) {
      if (run.kind !== 'link') continue;
      const ok = run.href.startsWith('https://')
        ? run.external
        : !run.external && isProductPath(run.href, locale);
      check(ok, `inline link ${run.href}`);
    }
  }
  for (const action of article.actions) {
    check(!blank(action.label), 'empty action label');
    check(isProductPath(action.to, locale), `action ${action.to}`);
  }
  for (const source of article.sources) {
    check(!blank(source.label), 'empty source label');
    check(source.href.startsWith('https://'), `source ${source.href}`);
  }
  return found;
}
