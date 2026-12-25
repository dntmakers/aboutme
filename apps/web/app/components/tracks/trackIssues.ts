import type { Locale } from '@/i18n/locale';
import { projectsCopy } from '@/i18n/projects';
import type { TracksCopy } from '@/i18n/tracks';
import { fullDate } from './trackDates';
import {
  ENTRY_TECHNOLOGY_LENGTH,
  ENTRY_TECHNOLOGY_LIMIT,
  LABEL_LENGTH,
  TITLE_LENGTH,
  URL_LENGTH,
  type TrackIssue,
  type TrackLinkPart,
} from './trackDocument';

const LINK_KEY = /^links\.(\d+)\.(url|label)$/u;

export function linkKey(index: number, part: TrackLinkPart): string {
  return `links.${index}.${part}`;
}

export function issueKey(issue: TrackIssue): string {
  return issue.index === undefined || issue.part === undefined
    ? issue.field
    : linkKey(issue.index, issue.part);
}

export function keyAfterLinkRemoval(
  key: string,
  removed: number,
): string | null {
  const match = LINK_KEY.exec(key);
  if (match === null) return key;
  const index = Number(match[1]);
  if (index === removed) return null;
  return index < removed
    ? key
    : linkKey(index - 1, match[2] as TrackLinkPart);
}

export function issueControl(issue: TrackIssue): string {
  return issue.index === undefined || issue.part === undefined
    ? `track-${issue.field}`
    : `track-link-${issue.part}-${issue.index}`;
}

function linkMessage(issue: TrackIssue, copy: TracksCopy): string {
  if (issue.part === 'label') {
    return issue.code === 'maxLength'
      ? copy.tooLong(LABEL_LENGTH)
      : copy.hiddenCharacters;
  }
  switch (issue.code) {
    case 'required': return copy.linkRequired;
    case 'scheme': return copy.linkInvalid;
    case 'maxLength': return copy.linkTooLong(URL_LENGTH);
    default: return copy.linkIncomplete;
  }
}

export function issueMessage(
  issue: TrackIssue,
  copy: TracksCopy,
  latest: string,
  locale: Locale,
): string {
  if (issue.field === 'date') return copy.dateInvalid(fullDate(latest, locale));
  if (issue.field === 'links') return linkMessage(issue, copy);
  if (issue.code === 'characters') return copy.hiddenCharacters;
  if (issue.field === 'title') {
    return issue.code === 'required'
      ? copy.titleRequired
      : copy.tooLong(TITLE_LENGTH);
  }
  if (issue.field === 'body') return copy.bodyOverLimit;
  if (issue.field === 'technologies') {
    return projectsCopy[locale].errors.technologies(
      ENTRY_TECHNOLOGY_LIMIT, ENTRY_TECHNOLOGY_LENGTH);
  }
  return copy.checkFields;
}
