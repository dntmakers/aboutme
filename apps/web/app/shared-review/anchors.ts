import type { Section } from '@aboutme/schema';

import type {
  ReviewAnchor,
  ReviewSectionType,
} from '../composables/sharedReviewApi';
import { sectionTypeLabelsForLocale }
  from '../components/editor/sectionTypes';
import { editorSectionsCopy } from '../i18n/editor-sections';
import type { Locale } from '../i18n/locale';
import { sharedReviewCopy } from '../i18n/shared-review';
import { plainText } from '../utils/plainText';

export const PART_LABEL_LIMIT = 60;

export interface AnchorDocument {
  readonly content: Readonly<Record<string, unknown>>;
  readonly customization: {
    readonly layout: {
      readonly sections: {
        readonly main: readonly string[];
        readonly sidebar: readonly string[];
      };
    };
  };
}

export interface PartOption {
  readonly value: string;
  readonly label: string;
  readonly sectionType: ReviewSectionType;
}

export function partValue(
  anchor: { sectionKey: string; entryId: string | null },
): string {
  return anchor.entryId === null
    ? anchor.sectionKey
    : `${anchor.sectionKey}/${anchor.entryId}`;
}

export function parsePart(
  value: string,
): { sectionKey: string; entryId: string | null } {
  const [sectionKey = '', entryId] = value.split('/');
  return { sectionKey, entryId: entryId ?? null };
}

export function cutLabel(label: string): string {
  const characters = [...label];
  return characters.length > PART_LABEL_LIMIT
    ? `${characters.slice(0, PART_LABEL_LIMIT - 1).join('')}…`
    : label;
}

function sectionName(section: Section, locale: Locale): string {
  return section.displayName
    ?? sectionTypeLabelsForLocale(locale)[section.sectionType];
}

function sectionAt(
  document: AnchorDocument,
  key: string,
): Section | undefined {
  return Object.hasOwn(document.content, key)
    ? document.content[key] as Section
    : undefined;
}

const HEADING_FIELDS = [
  ['jobTitle', 'employer'],
  ['degree', 'school'],
  ['name'],
  ['title', 'subtitle', 'issuer'],
] as const;
const TEXT_FIELDS = ['text', 'description', 'infoHtml'] as const;

function shownText(entry: object): string {
  const fields = entry as Readonly<Record<string, unknown>>;
  const text = (field: string): string => {
    const value = fields[field];
    return typeof value === 'string' ? value.trim() : '';
  };
  for (const group of HEADING_FIELDS) {
    const heading = group.map(text).filter((value) => value !== '');
    if (heading.length > 0) return heading.join(' · ');
  }
  for (const field of TEXT_FIELDS) {
    const body = plainText(text(field));
    if (body !== '') return body;
  }
  return '';
}

function entryName(
  section: Section,
  index: number,
  locale: Locale,
): string {
  const shown = shownText(section.entries[index]!)
    || editorSectionsCopy[locale].entry(index);
  return `${sectionName(section, locale)}: ${shown}`;
}

export function partOptions(
  document: AnchorDocument,
  locale: Locale,
): PartOption[] {
  const { main, sidebar } = document.customization.layout.sections;
  return [...main, ...sidebar].flatMap((key) => {
    const section = sectionAt(document, key);
    if (section === undefined) return [];
    const { sectionType } = section;
    return [
      {
        value: key,
        label: cutLabel(sectionName(section, locale)),
        sectionType,
      },
      ...section.entries.map((entry, index) => ({
        value: partValue({ sectionKey: key, entryId: entry.id }),
        label: cutLabel(entryName(section, index, locale)),
        sectionType,
      })),
    ];
  });
}

export function goneLabel(
  sectionType: ReviewSectionType,
  locale: Locale,
): string {
  return sharedReviewCopy[locale].partGone(
    sectionTypeLabelsForLocale(locale)[sectionType],
  );
}

export function typeLabel(anchor: ReviewAnchor, locale: Locale): string {
  const name = sectionTypeLabelsForLocale(locale)[anchor.sectionType];
  return anchor.entryId === null
    ? name
    : `${name} ${sharedReviewCopy[locale].oneEntry}`;
}

export function shownPart(
  document: AnchorDocument,
  anchor: ReviewAnchor,
  locale: Locale,
): { label: string; present: boolean } {
  const section = sectionAt(document, anchor.sectionKey);
  if (section !== undefined) {
    if (anchor.entryId === null) {
      return { label: cutLabel(sectionName(section, locale)), present: true };
    }
    const index = section.entries.findIndex((e) => e.id === anchor.entryId);
    if (index >= 0) {
      return {
        label: cutLabel(entryName(section, index, locale)),
        present: true,
      };
    }
  }
  return { label: goneLabel(anchor.sectionType, locale), present: false };
}
