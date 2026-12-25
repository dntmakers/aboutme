import { commonPairs } from '../../../editor/proposalMarks';
import { readDate } from '../../../editor/proposalParts';
import { ENTRY_FIELDS } from '../../../editor/proposalValues';
import type {
  EntrySnapshot,
  FieldRef,
  PartPlace,
  ProposalContext,
  ProposalEntry,
  ProposalPart,
  ProposalValue,
} from '../../../editor/proposals/types';
import type { ResultBanner } from '../../../editor/proposalState';
import { formatLength } from '../../../editor/pageSettings';
import { editorControlsCopy } from '../../../i18n/editor-controls';
import { editorFieldsCopy } from '../../../i18n/editor-fields';
import { editorProposalsCopy } from '../../../i18n/editor-proposals';
import { editorSectionsCopy } from '../../../i18n/editor-sections';
import { editorShellCopy } from '../../../i18n/editor-shell';
import type { Locale } from '../../../i18n/locale';
import { resumeListCopy } from '../../../i18n/resume-list';
import {
  formatDateRange,
  formatYearMonth,
} from '../../resume/formatDate';
import { enumLabel, fieldLabel } from '../customization/labels';
import { languageName } from '../history/historyFormat';

export interface ShortText {
  readonly text: string;
  readonly swatch?: string;
  readonly iconKey?: string;
}

export interface EntryField {
  readonly key: string;
  readonly label: string;
  readonly value: string;
  readonly rich: boolean;
}

export function entryTitle(entry: ProposalEntry): string {
  const record = entry as unknown as Record<string, unknown>;
  for (const field of ['jobTitle', 'degree', 'name', 'title']) {
    const text = record[field];
    if (typeof text === 'string' && text !== '') return text;
  }
  return '';
}

export function namedEntry(name: string, locale: Locale): string {
  return name === '' ? editorProposalsCopy[locale].entryUntitled : name;
}

export function changeTitle(
  places: readonly PartPlace[],
  locale: Locale,
): string {
  const copy = editorProposalsCopy[locale];
  const shell = editorShellCopy[locale];
  const first = places[0];
  if (first === undefined) return copy.titleSeveral;
  const every = (test: (place: PartPlace) => boolean) => places.every(test);
  if (
    first.area === 'entry'
    && first.entryExists
    && every((place) => place.area === 'entry'
      && place.entryExists
      && place.entryId === first.entryId)
  ) {
    return copy.titleEntry(
      first.sectionName,
      namedEntry(first.entryTitle, locale),
    );
  }
  if (
    (first.area === 'entry' || first.area === 'section')
    && every((place) => (place.area === 'entry' || place.area === 'section')
      && place.sectionKey === first.sectionKey)
  ) {
    return first.sectionName;
  }
  if (!every((place) => place.area === first.area)) return copy.titleSeveral;
  switch (first.area) {
    case 'structure': return shell.structure;
    case 'metadata': return copy.titleMetadata;
    case 'personal': return shell.personalDetails;
    case 'design': return shell.design;
    case 'photo': return shell.photo;
    default: return copy.titleSeveral;
  }
}

export function refLabel(field: FieldRef, locale: Locale): string {
  const fields = editorFieldsCopy[locale];
  const controls = editorControlsCopy[locale].controls;
  switch (field.area) {
    case 'metadata':
      return field.field === 'title'
        ? resumeListCopy[locale].renameFieldLabel
        : fields.language.resumeLanguage;
    case 'personal':
      return fields.personal[field.field];
    case 'section':
      return field.field === 'displayName'
        ? controls.sectionName
        : controls.headingIcon;
    case 'customization':
      return fieldLabel(locale, field.path);
    default: {
      if (field.field === 'isHidden') return fields.entryCard.hidden;
      if (field.field === 'projectId') return fields.entryCard.libraryMark;
      const labels = fields.entry[field.sectionType] as
        Readonly<Record<string, string>>;
      return labels[field.field]
        ?? (field.field === 'dates' ? fields.dates.dateRange : field.field);
    }
  }
}

function levelLabel(
  level: number,
  sectionType: string,
  locale: Locale,
): string {
  const levels = editorFieldsCopy[locale].levels;
  const labels = sectionType === 'language' ? levels.language : levels.skill;
  const label = labels[level];
  return label === undefined ? String(level) : `${level} · ${label}`;
}

const DAY_MS = 24 * 60 * 60 * 1000;

export function expiryText(
  expiresAt: string,
  now: Date,
  locale: Locale,
): string {
  const copy = editorProposalsCopy[locale];
  const end = new Date(expiresAt);
  if (end.toDateString() === now.toDateString()) return copy.expiresToday;
  const days = Math.ceil((end.getTime() - now.getTime()) / DAY_MS);
  return days <= 0 ? copy.expiresToday : copy.expires(days);
}

export function resultText(
  banner: ResultBanner,
  publicLink: string | null,
  locale: Locale,
): string {
  const copy = editorProposalsCopy[locale];
  switch (banner.kind) {
    case 'accepted':
      return publicLink === null
        ? copy.acceptedPrivate(banner.count)
        : copy.acceptedPublic(banner.count, publicLink);
    case 'rejected':
      return copy.rejected(banner.count);
    case 'dismissed':
      return copy.dismissed;
    default:
      return copy.gone;
  }
}

export interface OpenablePlace {
  readonly sectionKey: string;
  readonly entryId: string | null;
}

export function openablePlace(
  places: readonly PartPlace[],
  held: ProposalContext['places'],
): OpenablePlace | null {
  const first = places[0];
  if (first?.area !== 'entry' && first?.area !== 'section') return null;
  const { sectionKey } = first;
  const entries = held.get(sectionKey);
  if (
    entries === undefined
    || !places.every((place) => (place.area === 'entry'
      || place.area === 'section') && place.sectionKey === sectionKey)
  ) return null;
  const entryId = first.area === 'entry'
    && entries.has(first.entryId)
    && places.every((place) => place.area === 'entry'
      && place.entryId === first.entryId)
    ? first.entryId
    : null;
  return { sectionKey, entryId };
}

const HEX = /^#[0-9a-f]{6}$/iu;

export function formatValue(
  value: ProposalValue,
  field: FieldRef,
  context: ProposalContext,
  locale: Locale,
): ShortText {
  const copy = editorProposalsCopy[locale];
  switch (value.type) {
    case 'text':
      return { text: value.text };
    case 'date':
      return {
        text: 'start' in value.date
          ? formatDateRange(value.date, context.dateFormat, context.lng)
          : formatYearMonth(value.date, context.dateFormat, context.lng),
      };
    case 'level':
      return {
        text: levelLabel(
          value.level,
          field.area === 'entry' ? field.sectionType : 'skill',
          locale,
        ),
      };
    case 'language':
      return { text: languageName(value.lng, locale) };
    case 'hidden':
      return { text: value.hidden ? copy.hidden : copy.shown };
    case 'linked':
      return {
        text: value.linked ? copy.projectIsLinked : copy.projectNotLinked,
      };
    case 'icon': {
      const labels = editorSectionsCopy[locale].iconLabels as
        Readonly<Record<string, string>>;
      return Object.hasOwn(labels, value.iconKey)
        ? { text: labels[value.iconKey]!, iconKey: value.iconKey }
        : { text: value.iconKey };
    }
    default: {
      const raw = value.value;
      if (typeof raw === 'boolean') {
        return { text: raw ? copy.shown : copy.hidden };
      }
      if (field.area !== 'customization') return { text: String(raw) };
      if (field.path.startsWith('colors.')) {
        const text = String(raw);
        return HEX.test(text) ? { text, swatch: text } : { text };
      }
      if (
        field.path.startsWith('spacing.pageMargin')
        && typeof raw === 'number'
      ) {
        return { text: formatLength(raw, context.pageFormat) };
      }
      return { text: enumLabel(locale, field.path, raw) };
    }
  }
}

const RICH_FIELDS = new Set(['text', 'description', 'infoHtml']);

export function entryFields(
  snapshot: EntrySnapshot,
  context: ProposalContext,
  locale: Locale,
): readonly EntryField[] {
  const record = snapshot.entry as unknown as Record<string, unknown>;
  const result: EntryField[] = [];
  for (const key of ENTRY_FIELDS[snapshot.sectionType]) {
    const raw = record[key];
    if (raw === undefined || raw === null || raw === '') continue;
    const field: FieldRef = {
      area: 'entry',
      sectionType: snapshot.sectionType,
      field: key,
    };
    let value: ProposalValue;
    if (key === 'dates' || key === 'date') {
      const date = readDate(raw);
      if (date === null) continue;
      value = { type: 'date', date };
    } else if (key === 'level') {
      if (typeof raw !== 'number') continue;
      value = { type: 'level', level: raw };
    } else {
      if (typeof raw !== 'string') continue;
      value = { type: 'text', text: raw };
    }
    result.push({
      key,
      label: refLabel(field, locale),
      value: formatValue(value, field, context, locale).text,
      rich: RICH_FIELDS.has(key),
    });
  }
  return result;
}

export function partHeading(part: ProposalPart, locale: Locale): string {
  const copy = editorProposalsCopy[locale];
  const entryName = (snapshot: EntrySnapshot) =>
    namedEntry(entryTitle(snapshot.entry), locale);
  switch (part.kind) {
    case 'plain':
    case 'short':
    case 'richText':
      return refLabel(part.field, locale);
    case 'contacts':
      return editorFieldsCopy[locale].personal.contactDetails;
    case 'entryInsert':
      return `${copy.newEntry} · ${entryName(part.entry)}`;
    case 'entryDelete':
      return `${copy.deletedEntry} · ${entryName(part.entry)}`;
    case 'entryOrder':
      return editorControlsCopy[locale].controls.entryOrder;
    case 'sectionInsert':
      return `${copy.newSection} · ${part.section.name}`;
    case 'sectionDelete':
      return `${copy.deletedSection} · ${part.section.name}`;
    case 'placement':
      return copy.placement;
    case 'photoCrop':
      return copy.photoCrop;
    case 'photoDelete':
      return copy.photoDelete;
    case 'projectLink':
      return copy.projectLink(part.pin.name);
    default:
      return copy.projectRefresh(part.pin.name);
  }
}

export function movedIds(
  current: readonly string[],
  proposed: readonly string[],
): ReadonlySet<string> {
  const before = current.filter((id) => proposed.includes(id));
  const after = proposed.filter((id) => current.includes(id));
  const kept = new Set(commonPairs(before, after).map(([i]) => before[i]!));
  return new Set(after.filter((id) => !kept.has(id)));
}

export function visibleParts(
  parts: readonly ProposalPart[],
): readonly ProposalPart[] {
  const touchesEntries = parts.some((part) =>
    part.kind === 'entryInsert' || part.kind === 'entryDelete'
    || (part.kind === 'projectLink' && part.entry !== undefined));
  if (!touchesEntries) return parts;
  return parts.filter((part) => part.kind !== 'entryOrder'
    || movedIds(
      part.current.map((item) => item.id),
      part.proposed.map((item) => item.id),
    ).size > 0);
}
