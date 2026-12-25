import type { PersonalDetail, PhotoCrop, Section } from '@aboutme/schema';

import { defaultSectionNames } from '../components/editor/sectionTypes';
import { isRecord } from './proposalGuards';
import { readDate } from './proposalParts';
import type {
  EntryRef,
  ProposalEntry,
  ProposalItemKind,
  ProposalStructure,
  SectionRef,
  SectionType,
} from './proposals/types';

export interface ReadValue<T = unknown> {
  readonly value: T;
  readonly whole: boolean;
}

type Reader = (value: unknown) => ReadValue | null;

export const ENTRY_FIELDS: Readonly<Record<SectionType, readonly string[]>> = {
  profile: ['text'],
  work: [
    'jobTitle', 'employer', 'employerLink', 'city', 'country', 'dates',
    'description',
  ],
  education: [
    'degree', 'school', 'schoolLink', 'city', 'country', 'dates',
    'description',
  ],
  skill: ['name', 'level', 'infoHtml'],
  language: ['name', 'level'],
  certificate: ['title', 'titleLink', 'issuer', 'date', 'description'],
  project: ['title', 'subtitle', 'link', 'dates', 'description'],
  custom: [
    'title', 'titleLink', 'subtitle', 'city', 'dates', 'description',
  ],
};

const DETAIL_TYPES: Readonly<Record<PersonalDetail['type'], true>> = {
  email: true,
  phone: true,
  location: true,
  website: true,
  linkedin: true,
  github: true,
  twitter: true,
  custom: true,
};

const whole = <T>(value: T): ReadValue<T> => ({ value, whole: true });
const isText = (value: unknown): value is string => typeof value === 'string';
const absentOr = (test: (value: unknown) => boolean) => (value: unknown) =>
  value === undefined || test(value);
const optionalText = absentOr(isText);

function isSectionType(value: unknown): value is SectionType {
  return isText(value) && Object.hasOwn(defaultSectionNames, value);
}

function fieldFits(
  sectionType: SectionType,
  field: string,
  value: unknown,
): boolean {
  if (field === 'isHidden') return typeof value === 'boolean';
  if (field === 'projectId') return sectionType === 'project' && isText(value);
  if (!ENTRY_FIELDS[sectionType].includes(field)) return false;
  if (field === 'dates' || field === 'date') return readDate(value) !== null;
  return field === 'level' ? Number.isInteger(value) : isText(value);
}

function readEntry(
  value: unknown,
  sectionType: SectionType,
): ReadValue<ProposalEntry> | null {
  if (!isRecord(value) || !isText(value.id)) return null;
  const { id, ...rest } = value;
  const fields = Object.entries(rest);
  const kept = fields.filter(([key, field]) =>
    fieldFits(sectionType, key, field));
  return {
    value: { id, ...Object.fromEntries(kept) } as unknown as ProposalEntry,
    whole: kept.length === fields.length,
  };
}

function readList<T>(
  value: unknown,
  read: (item: unknown) => ReadValue<T> | null,
): ReadValue<readonly T[]> | null {
  if (!Array.isArray(value)) return null;
  const items = value.map(read)
    .filter((item): item is ReadValue<T> => item !== null);
  return {
    value: items.map((item) => item.value),
    whole: items.length === value.length && items.every((item) => item.whole),
  };
}

function readDetail(value: unknown): ReadValue<PersonalDetail> | null {
  return isRecord(value)
    && isText(value.id)
    && isText(value.type) && Object.hasOwn(DETAIL_TYPES, value.type)
    && isText(value.value)
    && optionalText(value.label)
    && optionalText(value.display)
    && absentOr((hidden) => typeof hidden === 'boolean')(value.isHidden)
    ? whole(value as unknown as PersonalDetail)
    : null;
}

function readCrop(value: unknown): ReadValue<PhotoCrop> | null {
  return isRecord(value) && [value.x, value.y, value.width, value.height]
    .every((side) => typeof side === 'number' && Number.isFinite(side))
    ? whole(value as unknown as PhotoCrop)
    : null;
}

function readSection(value: unknown): ReadValue<Section> | null {
  if (!isRecord(value) || !isSectionType(value.sectionType)) return null;
  const { sectionType } = value;
  const entries = readList(
    value.entries, (entry) => readEntry(entry, sectionType));
  if (entries === null) return null;
  const { displayName, ...rest } = value;
  const named = optionalText(displayName);
  return {
    value: {
      ...rest,
      ...(named && displayName !== undefined ? { displayName } : {}),
      entries: entries.value,
    } as unknown as Section,
    whole: named && entries.whole,
  };
}

function readSectionRef(value: unknown): ReadValue<SectionRef> | null {
  return isRecord(value) && isText(value.key)
    && isSectionType(value.sectionType) && isText(value.displayName)
    ? whole(value as unknown as SectionRef)
    : null;
}

function readEntryRef(value: unknown): ReadValue<EntryRef> | null {
  return isRecord(value) && isText(value.id) && isText(value.label)
    ? whole(value as unknown as EntryRef)
    : null;
}

function readStructure(value: unknown): ReadValue<ProposalStructure> | null {
  if (!isRecord(value)) return null;
  const main = readList(value.main, readSectionRef);
  const sidebar = readList(value.sidebar, readSectionRef);
  return main === null || sidebar === null
    ? null
    : {
        value: { main: main.value, sidebar: sidebar.value } as
          ProposalStructure,
        whole: main.whole && sidebar.whole,
      };
}

const isSetting = (value: unknown): boolean =>
  isText(value) || typeof value === 'boolean'
  || (typeof value === 'number' && Number.isFinite(value));

const orAbsent = (read: Reader): Reader => (value) =>
  value === null ? whole(null) : read(value);
const when = (test: (value: unknown) => boolean): Reader => (value) =>
  test(value) ? whole(value) : null;

export function valueReader(
  kind: ProposalItemKind,
  sectionType: SectionType | null,
  field: string | null,
): Reader {
  switch (kind) {
    case 'title':
      return when(isText);
    case 'language':
    case 'fullName':
    case 'headline':
    case 'sectionName':
    case 'sectionIcon':
      return orAbsent(when(isText));
    case 'details':
      return orAbsent((value) => readList(value, readDetail));
    case 'photo':
      return when((value) => typeof value === 'boolean');
    case 'photoCrop':
      return orAbsent(readCrop);
    case 'structure':
      return readStructure;
    case 'entryOrder':
      return (value) => readList(value, readEntryRef);
    case 'section':
      return orAbsent(readSection);
    case 'entry':
      return orAbsent((value) => sectionType === null
        ? null
        : readEntry(value, sectionType));
    case 'entryField':
      return orAbsent(when((value) => sectionType !== null && field !== null
        && fieldFits(sectionType, field, value)));
    case 'customization':
      return orAbsent(field === 'header' || field === 'spacing.pageMargin'
        ? when((value) => isRecord(value)
          && Object.values(value).every(isSetting))
        : when((value) => field !== null && isSetting(value)));
    default:
      return () => null;
  }
}
