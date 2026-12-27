import type {
  DateRange,
  Section,
  YearMonth,
} from '@aboutme/schema';

import { defaultSectionNames } from '../components/editor/sectionTypes';
import type { CustomizationSetPath } from './commands';
import { projectPageLanguage } from './projectLinks';
import type {
  Columns,
  EntrySnapshot,
  FieldPart,
  PartPlace,
  Position,
  ProjectPin,
  ProposalChange,
  ProposalContext,
  ProposalItem,
  ProposalPart,
  ProposalPartBody,
  ProposalProject,
  ProposalValue,
  SectionRef,
  SectionSnapshot,
} from './proposals/types';

const RICH_FIELDS = new Set(['text', 'description', 'infoHtml']);
const LINK_FIELDS = new Set(
  ['link', 'employerLink', 'schoolLink', 'titleLink'],
);

export function sectionName(section: SectionRef): string {
  return section.displayName === ''
    ? defaultSectionNames[section.sectionType]
    : section.displayName;
}

export function itemPlace(item: ProposalItem): PartPlace {
  const { section, entry } = item.target;
  switch (item.kind === 'unreadable' ? item.was : item.kind) {
    case 'title':
    case 'language':
      return { area: 'metadata' };
    case 'fullName':
    case 'headline':
    case 'details':
      return { area: 'personal' };
    case 'customization':
      return { area: 'design' };
    case 'photo':
    case 'photoCrop':
      return { area: 'photo' };
    case 'structure':
    case 'section':
      return { area: 'structure' };
    default:
      if (section === null) return { area: 'structure' };
      if (entry === null) {
        return {
          area: 'section',
          sectionKey: section.key,
          sectionName: sectionName(section),
        };
      }
      return {
        area: 'entry',
        sectionKey: section.key,
        sectionName: sectionName(section),
        entryId: entry.id,
        entryTitle: entry.label,
        entryExists: !(item.kind === 'entry' && item.current === null),
      };
  }
}

function isYearMonth(value: unknown): value is YearMonth {
  return typeof value === 'object' && value !== null && 'y' in value
    && typeof value.y === 'number'
    && (!('m' in value) || typeof value.m === 'number');
}

export function readDate(value: unknown): DateRange | YearMonth | null {
  if (isYearMonth(value)) return value;
  if (typeof value !== 'object' || value === null || !('start' in value)) {
    return null;
  }
  const { start } = value;
  const end = 'end' in value ? value.end : null;
  if (!isYearMonth(start) || (end !== null && !isYearMonth(end))) return null;
  return {
    start, end, present: 'present' in value && value.present === true,
  };
}

function fieldValue(field: string, value: unknown): ProposalValue | null {
  if (field === 'isHidden') {
    return { type: 'hidden', hidden: value === true };
  }
  if (field === 'projectId') return { type: 'linked', linked: value !== null };
  if (value === null || value === undefined || value === '') return null;
  if (field === 'dates' || field === 'date') {
    const date = readDate(value);
    return date === null ? null : { type: 'date', date };
  }
  if (field === 'level') {
    return typeof value === 'number' ? { type: 'level', level: value } : null;
  }
  return typeof value === 'string' ? { type: 'text', text: value } : null;
}

function entryFieldPart(item: ProposalItem): FieldPart | null {
  if (item.kind !== 'entryField') return null;
  const field = item.target.field;
  const section = item.target.section;
  if (field === null || section === null) return null;
  const ref = {
    area: 'entry',
    sectionType: section.sectionType,
    field,
  } as const;
  const string = (value: unknown) =>
    typeof value === 'string' ? value : null;
  if (RICH_FIELDS.has(field)) {
    return {
      kind: 'richText',
      field: ref,
      current: string(item.current),
      proposed: string(item.proposed),
    };
  }
  if (
    field === 'dates' || field === 'date' || field === 'level'
    || field === 'isHidden' || field === 'projectId'
    || LINK_FIELDS.has(field)
  ) {
    return {
      kind: 'short',
      field: ref,
      current: fieldValue(field, item.current),
      proposed: fieldValue(field, item.proposed),
    };
  }
  return {
    kind: 'plain',
    field: ref,
    current: string(item.current),
    proposed: string(item.proposed),
  };
}

function setting(value: unknown): ProposalValue | null {
  return typeof value === 'string' || typeof value === 'number'
    || typeof value === 'boolean'
    ? { type: 'setting', value }
    : null;
}

function customizationParts(item: ProposalItem): readonly FieldPart[] {
  if (item.kind !== 'customization' || item.target.field === null) return [];
  const path = item.target.field;
  const part = (
    leaf: string,
    current: unknown,
    proposed: unknown,
  ): FieldPart => ({
    kind: 'short',
    field: { area: 'customization', path: leaf as CustomizationSetPath },
    current: setting(current),
    proposed: setting(proposed),
  });
  if (path !== 'header' && path !== 'spacing.pageMargin') {
    return [part(path, item.current, item.proposed)];
  }
  const current = (item.current ?? {}) as Readonly<Record<string, unknown>>;
  const proposed = (item.proposed ?? {}) as Readonly<Record<string, unknown>>;
  const keys = [...new Set([
    ...Object.keys(current), ...Object.keys(proposed),
  ])];
  return keys
    .filter((key) => current[key] !== proposed[key])
    .map((key) => part(`${path}.${key}`, current[key], proposed[key]));
}

function sectionSnapshot(
  item: ProposalItem,
  section: Section,
): SectionSnapshot {
  const name = section.displayName
    ?? item.target.section?.displayName
    ?? '';
  return {
    sectionType: section.sectionType,
    name: name === '' ? defaultSectionNames[section.sectionType] : name,
    entries: section.entries.map((entry) => ({
      sectionType: section.sectionType,
      entry,
    })),
  };
}

function columns(structure: {
  readonly main: readonly SectionRef[];
  readonly sidebar: readonly SectionRef[];
}): Columns {
  const items = (refs: readonly SectionRef[]) =>
    refs.map((ref) => ({ id: ref.key, name: sectionName(ref) }));
  return { main: items(structure.main), sidebar: items(structure.sidebar) };
}

function entryPosition(
  change: ProposalChange,
  sectionKey: string,
  entryId: string,
): Position | undefined {
  for (const item of change.items) {
    if (
      item.kind !== 'entryOrder'
      || item.target.section?.key !== sectionKey
      || item.proposed === null
    ) continue;
    const at = item.proposed.findIndex((entry) => entry.id === entryId);
    if (at >= 0) return { n: at + 1, total: item.proposed.length };
  }
  return undefined;
}

function columnOf(
  change: ProposalChange,
  sectionKey: string,
): { column: 'main' | 'sidebar'; position: Position } | undefined {
  for (const item of change.items) {
    if (item.kind !== 'structure') continue;
    for (const column of ['main', 'sidebar'] as const) {
      const at = item.proposed[column]
        .findIndex((ref) => ref.key === sectionKey);
      if (at >= 0) {
        return {
          column,
          position: { n: at + 1, total: item.proposed[column].length },
        };
      }
    }
  }
  return undefined;
}

function projectPin(
  project: ProposalProject,
  context: ProposalContext,
): ProjectPin {
  const { key } = projectPageLanguage(context.lng, project);
  const dates = readDate(project.dates);
  const link = (value: unknown) =>
    typeof value === 'string' ? value : undefined;
  const text = project.text[key] ?? project.text[project.defaultLanguage] ?? {};
  const fallback = project.text[project.defaultLanguage]?.name ?? '';
  const name = text.name ?? fallback;
  return {
    projectId: project.id,
    name,
    savedAt: project.updatedAt,
    sharedPublic: context.sharedProjectIds.has(project.id),
    content: {
      name,
      role: text.role,
      summary: text.summary,
      outcome: text.outcome,
      description: text.description,
      dates: dates !== null && 'start' in dates ? dates : undefined,
      technologies: project.technologies ?? [],
      repositoryUrl: link(project.repositoryUrl),
      demoUrl: link(project.demoUrl),
    },
  };
}

function itemParts(
  item: ProposalItem,
  change: ProposalChange,
  context: ProposalContext,
): readonly ProposalPartBody[] {
  switch (item.kind) {
    case 'title':
    case 'fullName':
    case 'headline':
      return [{
        kind: 'plain',
        field: item.kind === 'title'
          ? { area: 'metadata', field: 'title' }
          : { area: 'personal', field: item.kind },
        current: item.current,
        proposed: item.proposed,
      }];
    case 'language': {
      const value = (lng: string | null): ProposalValue | null =>
        lng === null ? null : { type: 'language', lng };
      return [{
        kind: 'short',
        field: { area: 'metadata', field: 'lng' },
        current: value(item.current),
        proposed: value(item.proposed),
      }];
    }
    case 'sectionName':
    case 'sectionIcon': {
      const value = (text: string | null): ProposalValue | null => {
        if (text === null) return null;
        return item.kind === 'sectionIcon'
          ? { type: 'icon', iconKey: text }
          : { type: 'text', text };
      };
      return [{
        kind: 'short',
        field: {
          area: 'section',
          field: item.kind === 'sectionIcon' ? 'iconKey' : 'displayName',
        },
        current: value(item.current),
        proposed: value(item.proposed),
      }];
    }
    case 'details':
      return [{
        kind: 'contacts',
        current: item.current ?? [],
        proposed: item.proposed ?? [],
      }];
    case 'photo':
      return [{
        kind: 'photoDelete',
        currentCrop: context.photo.kind === 'ready'
          ? context.photo.crop
          : null,
      }];
    case 'photoCrop':
      return [{
        kind: 'photoCrop',
        current: item.current,
        proposed: item.proposed,
      }];
    case 'structure':
      return [{
        kind: 'placement',
        current: columns(item.current),
        proposed: columns(item.proposed),
      }];
    case 'entryOrder': {
      const named = (list: typeof item.current) =>
        (list ?? []).map((entry) => ({ id: entry.id, name: entry.label }));
      return [{
        kind: 'entryOrder',
        current: named(item.current),
        proposed: named(item.proposed),
      }];
    }
    case 'section': {
      if (item.proposed === null) {
        return item.current === null
          ? []
          : [{
              kind: 'sectionDelete',
              section: sectionSnapshot(item, item.current),
            }];
      }
      const at = columnOf(change, item.target.section?.key ?? '');
      return [{
        kind: 'sectionInsert',
        section: sectionSnapshot(item, item.proposed),
        column: at?.column,
        position: at?.position,
      }];
    }
    case 'entry': {
      const section = item.target.section;
      const value = item.proposed ?? item.current;
      if (section === null || value === null) return [];
      const snapshot: EntrySnapshot = {
        sectionType: section.sectionType,
        entry: value,
      };
      return item.proposed === null
        ? [{ kind: 'entryDelete', entry: snapshot }]
        : [{
            kind: 'entryInsert',
            entry: snapshot,
            position: entryPosition(change, section.key, value.id),
          }];
    }
    case 'entryField': {
      const part = entryFieldPart(item);
      return part === null ? [] : [part];
    }
    default:
      return customizationParts(item);
  }
}

export function displayParts(
  change: ProposalChange,
  context: ProposalContext,
): readonly ProposalPart[] {
  const linked = new Map<string, ProposalProject>();
  for (const project of change.projects) linked.set(project.entryId, project);
  const result: ProposalPart[] = [];
  const done = new Set<string>();

  const projectPart = (project: ProposalProject, first: ProposalItem) => {
    const own = change.items.filter(
      (item) => item.target.entry?.id === project.entryId,
    );
    const inserted = own.find(
      (item) => item.kind === 'entry' && item.current === null,
    );
    const links = inserted !== undefined
      || own.some((item) => item.target.field === 'projectId');
    const fields = own.filter((item) => item.target.field !== 'projectId')
      .map(entryFieldPart)
      .filter((part): part is FieldPart => part !== null);
    const pin = projectPin(project, context);
    const at = itemPlace(first);
    if (!links) {
      result.push({
        kind: 'projectRefresh', id: first.key, place: at, pin, fields,
      });
      return;
    }
    let entry: EntrySnapshot | undefined;
    if (inserted?.kind === 'entry' && inserted.proposed !== null) {
      entry = {
        sectionType: inserted.target.section?.sectionType ?? 'project',
        entry: inserted.proposed,
        projectName: pin.name,
      };
    }
    result.push({
      kind: 'projectLink',
      id: first.key,
      place: at,
      pin,
      entry,
      fields,
      position: entry === undefined
        ? undefined
        : entryPosition(
            change, first.target.section?.key ?? '', project.entryId),
    });
  };

  for (const item of change.items) {
    const entryId = item.target.entry?.id;
    const project = entryId === undefined ? undefined : linked.get(entryId);
    if (project !== undefined) {
      if (!done.has(project.entryId)) {
        done.add(project.entryId);
        projectPart(project, item);
      }
      continue;
    }
    itemParts(item, change, context).forEach((body, index) => {
      result.push({
        ...body,
        id: index === 0 ? item.key : `${item.key}#${index}`,
        place: itemPlace(item),
      });
    });
  }
  return result;
}
