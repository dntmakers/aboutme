import { editorFieldsCopy } from '../../i18n/editor-fields';
import type { Locale } from '../../i18n/locale';
import { projectProposalsCopy } from '../../i18n/project-proposals';
import { projectsCopy } from '../../i18n/projects';
import type { ProjectProposalContent } from '../../editor/proposals/types';
import {
  dateFormatForLanguage,
  formatDateRange,
} from '../resume/formatDate';

interface LanguageField {
  readonly key: string;
  readonly label: string;
  readonly value: string;
  readonly rich: boolean;
}

type TextField = 'name' | 'role' | 'summary' | 'outcome' | 'description';

const TEXT_FIELDS: readonly TextField[] = [
  'name', 'role', 'summary', 'outcome', 'description',
];

export type ProjectPartRow = { readonly id: string; readonly heading: string }
  & (
    | {
      readonly form: 'plain' | 'richText';
      readonly lang: string;
      readonly current: string | null;
      readonly proposed: string | null;
    }
    | {
      readonly form: 'short';
      readonly current: string | null;
      readonly proposed: string | null;
    }
    | {
      readonly form: 'technologies';
      readonly current: readonly { name: string; marked: boolean }[];
      readonly proposed: readonly { name: string; marked: boolean }[];
    }
    | {
      readonly form: 'languageAdded' | 'languageRemoved';
      readonly lang: string;
      readonly fields: readonly LanguageField[];
    }
  );

function textValue(value: unknown): string | null {
  return typeof value === 'string' && value !== '' ? value : null;
}

export function projectProposalParts(
  current: ProjectProposalContent,
  proposed: ProjectProposalContent,
  locale: Locale,
): readonly ProjectPartRow[] {
  const copy = projectProposalsCopy[locale];
  const project = projectsCopy[locale];
  const languages = [
    ...new Set([
      ...Object.keys(current.text), ...Object.keys(proposed.text),
    ]),
  ];
  const several = languages.length > 1;
  const headed = (language: string, label: string) => (several
    ? `${project.languageName(language)} · ${label}`
    : label);
  const rows: ProjectPartRow[] = [];
  const languageFields = (
    text: ProjectProposalContent['text'][string] | undefined,
  ): readonly LanguageField[] => TEXT_FIELDS.flatMap((key) => {
    const value = textValue(text?.[key]);
    return value === null
      ? []
      : [{
          key,
          label: project.fields[key],
          value,
          rich: key === 'description',
        }];
  });

  for (const language of languages) {
    const before = current.text[language];
    const after = proposed.text[language];
    if (before === undefined && after !== undefined) {
      rows.push({
        id: `language:${language}`,
        heading: copy.languageAdded(project.languageName(language)),
        form: 'languageAdded',
        lang: language,
        fields: languageFields(after),
      });
      continue;
    }
    if (after === undefined) {
      rows.push({
        id: `language:${language}`,
        heading: copy.languageRemoved(project.languageName(language)),
        form: 'languageRemoved',
        lang: language,
        fields: languageFields(before),
      });
      continue;
    }
    for (const key of TEXT_FIELDS) {
      const old = textValue(before?.[key]);
      const value = textValue(after[key]);
      if (old === value) continue;
      rows.push({
        id: `text:${language}:${key}`,
        heading: headed(language, project.fields[key]),
        form: key === 'description' ? 'richText' : 'plain',
        lang: language,
        current: old,
        proposed: value,
      });
    }
  }

  const short = (
    id: string,
    heading: string,
    old: string | null,
    value: string | null,
  ) => {
    if (old !== value) {
      rows.push({ id, heading, form: 'short', current: old, proposed: value });
    }
  };
  const dates = (value: ProjectProposalContent['dates']) =>
    value === null || value === undefined
      ? null
      : formatDateRange(value, dateFormatForLanguage(locale), locale);
  short(
    'dates',
    editorFieldsCopy[locale].dates.dateRange,
    dates(current.dates),
    dates(proposed.dates),
  );
  short(
    'repositoryUrl',
    project.repositoryUrl,
    textValue(current.repositoryUrl),
    textValue(proposed.repositoryUrl),
  );
  short(
    'demoUrl',
    project.demoUrl,
    textValue(current.demoUrl),
    textValue(proposed.demoUrl),
  );

  const before = current.technologies ?? [];
  const after = proposed.technologies ?? [];
  if (JSON.stringify(before) !== JSON.stringify(after)) {
    rows.push({
      id: 'technologies',
      heading: project.technologies,
      form: 'technologies',
      current: before.map((name) => (
        { name, marked: !after.includes(name) })),
      proposed: after.map((name) => (
        { name, marked: !before.includes(name) })),
    });
  }

  short(
    'defaultLanguage',
    copy.defaultLanguage,
    project.languageName(current.defaultLanguage),
    project.languageName(proposed.defaultLanguage),
  );
  short('address', project.addressLabel, current.slug, proposed.slug);
  return rows;
}
