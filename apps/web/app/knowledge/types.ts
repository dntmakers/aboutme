import type { GuideInline } from '../i18n/guide';
import type { Locale } from '../i18n/locale';

export type KnowledgeRuns = readonly GuideInline[];

export type KnowledgeGroup = 'write' | 'start' | 'grow';

export interface KnowledgeManifestArticle {
  readonly slug: string;
  readonly group: KnowledgeGroup;
  readonly published: string | false;
  readonly updated: string;
  readonly title: Readonly<Record<Locale, string>>;
  readonly summary: Readonly<Record<Locale, string>>;
}

export interface KnowledgeManifest {
  readonly version: 1;
  readonly groups: readonly KnowledgeGroup[];
  readonly articles: readonly KnowledgeManifestArticle[];
}

export type KnowledgeBlock
  = { readonly kind: 'paragraph'; readonly runs: KnowledgeRuns }
    | {
      readonly kind: 'list';
      readonly ordered: boolean;
      readonly items: readonly KnowledgeRuns[];
    }
    | {
      readonly kind: 'example';
      readonly verdict: 'good' | 'avoid';
      readonly text: string;
      readonly note?: KnowledgeRuns;
    }
    | {
      readonly kind: 'table';
      readonly caption: string;
      readonly head: readonly string[];
      readonly rows: readonly (readonly string[])[];
    }
    | { readonly kind: 'note'; readonly runs: KnowledgeRuns };

export interface KnowledgeSection {
  readonly id: string;
  readonly heading: string;
  readonly blocks: readonly KnowledgeBlock[];
}

export interface KnowledgeAction {
  readonly label: string;
  readonly to: string;
}

export interface KnowledgeSource {
  readonly label: string;
  readonly href: string;
}

export interface KnowledgeArticle {
  readonly lead: KnowledgeRuns;
  readonly sections: readonly KnowledgeSection[];
  readonly actions: readonly KnowledgeAction[];
  readonly sources: readonly KnowledgeSource[];
}

export function t(text: string): GuideInline {
  return { kind: 'text', text };
}

export function b(text: string): GuideInline {
  return { kind: 'strong', text };
}

export function c(text: string): GuideInline {
  return { kind: 'code', text };
}

export function a(
  text: string,
  href: string,
  external = href.startsWith('https://'),
): GuideInline {
  return { kind: 'link', text, href, external };
}
