import type {
  ReviewIssue,
  SaveReviewBody,
  WrittenReview, ReviewSectionType,
} from '../composables/sharedReviewApi';
import { parsePart, partValue } from './anchors';
import {
  byteLength,
  cleanText,
  COMMENT_LIMIT,
  NAME_LIMIT,
  normalizeText,
  OVERALL_LIMIT,
  textIssue,
  TOTAL_BYTES,
  type TextIssue,
} from './textRules';

interface Original {
  readonly part: string;
  readonly body: string;
  readonly resolved: boolean;
}

export interface DraftComment {
  readonly key: string;
  id?: string;
  part: string;
  body: string;
  sectionType?: ReviewSectionType;
  original?: Original;
}

export interface ReviewDraft {
  name: string;
  overall: { id?: string; body: string };
  comments: DraftComment[];
}

export type FieldErrorCode
  = | 'required'
    | 'choosePart'
    | 'partMissing'
    | 'noLinks'
    | 'badCharacters'
    | 'tooLong'
    | 'emptyReview'
    | 'tooLarge'
    | 'commentsFull'
    | 'failed';

export interface FieldError {
  readonly code: FieldErrorCode;
  readonly max?: number;
}

export type FieldErrors = Readonly<Record<string, FieldError>>;

export const NAME_FIELD = 'name';
export const OVERALL_FIELD = 'overall';

export function bodyField(key: string): string {
  return `comment:${key}:body`;
}

export function partField(key: string): string {
  return `comment:${key}:part`;
}

export function resolvedChanged(comment: DraftComment): boolean {
  const original = comment.original;
  return original?.resolved === true
    && (normalizeText(comment.body) !== original.body
      || comment.part !== original.part);
}

export function emptyDraft(name: string): ReviewDraft {
  return {
    name: [...cleanText(name, true)].slice(0, NAME_LIMIT).join(''),
    overall: { body: '' },
    comments: [],
  };
}

export function draftFrom(
  review: WrittenReview,
  nextKey: () => string,
): ReviewDraft {
  const overall = review.comments.find((item) => item.anchor === null);
  return {
    name: review.reviewerName,
    overall: overall === undefined
      ? { body: '' }
      : { id: overall.id, body: overall.body },
    comments: review.comments.flatMap((item) => {
      if (item.anchor === null) return [];
      const part = partValue(item.anchor);
      return [{
        key: nextKey(),
        id: item.id,
        part,
        body: item.body,
        sectionType: item.anchor.sectionType,
        original: { part, body: item.body, resolved: item.resolved },
      }];
    }),
  };
}

export function cleanDraft(draft: ReviewDraft): void {
  draft.name = cleanText(draft.name, true);
  draft.overall.body = cleanText(draft.overall.body);
  for (const comment of draft.comments) comment.body = cleanText(comment.body);
}

export function hasContent(comment: DraftComment): boolean {
  return comment.part !== '' || cleanText(comment.body).trim() !== '';
}

export function draftFingerprint(draft: ReviewDraft): string {
  return JSON.stringify([
    draft.name,
    draft.overall.body,
    draft.comments.map((item) => [item.part, item.body]),
  ]);
}

export function rebaseDraft(
  draft: ReviewDraft,
  stored: WrittenReview | null,
): void {
  const byId = new Map(stored?.comments.map((item) => [item.id, item]));
  draft.overall.id = stored?.comments.find((item) => item.anchor === null)?.id;
  for (const comment of draft.comments) {
    const saved = comment.id === undefined ? undefined : byId.get(comment.id);
    if (saved === undefined || saved.anchor === null) {
      delete comment.id;
      delete comment.original;
      continue;
    }
    comment.original = {
      part: partValue(saved.anchor),
      body: saved.body,
      resolved: saved.resolved,
    };
  }
}

export function requestBody(draft: ReviewDraft): SaveReviewBody {
  const overall = normalizeText(draft.overall.body);
  const comments: SaveReviewBody['comments'] = draft.comments.map((item) => ({
    ...(item.id === undefined ? {} : { id: item.id }),
    anchor: parsePart(item.part),
    body: normalizeText(item.body),
  }));
  if (overall !== '') {
    comments.unshift({
      ...(draft.overall.id === undefined ? {} : { id: draft.overall.id }),
      anchor: null,
      body: overall,
    });
  }
  return { reviewerName: normalizeText(draft.name), comments };
}

function errorFor(issue: TextIssue, max: number): FieldError {
  switch (issue) {
    case 'required':
      return { code: 'required' };
    case 'too_long':
      return { code: 'tooLong', max };
    case 'link_not_allowed':
      return { code: 'noLinks' };
    case 'invalid_characters':
      return { code: 'badCharacters' };
  }
}

export function validateDraft(draft: ReviewDraft): FieldErrors {
  const errors: Record<string, FieldError> = {};
  const name = textIssue(draft.name, NAME_LIMIT, true);
  if (name !== null) errors[NAME_FIELD] = errorFor(name, NAME_LIMIT);
  const overall = textIssue(draft.overall.body, OVERALL_LIMIT);
  if (overall !== null && overall !== 'required') {
    errors[OVERALL_FIELD] = errorFor(overall, OVERALL_LIMIT);
  }
  for (const comment of draft.comments) {
    if (comment.part === '') {
      errors[partField(comment.key)] = { code: 'choosePart' };
    }
    const issue = textIssue(comment.body, COMMENT_LIMIT);
    if (issue !== null) {
      errors[bodyField(comment.key)] = errorFor(issue, COMMENT_LIMIT);
    }
  }
  const body = requestBody(draft);
  if (body.comments.length === 0) {
    errors[OVERALL_FIELD] = { code: 'emptyReview' };
  } else if (
    body.comments.reduce((sum, item) => sum + byteLength(item.body), 0)
    > TOTAL_BYTES
  ) {
    errors[OVERALL_FIELD] ??= { code: 'tooLarge' };
  }
  return errors;
}

function serverError(code: string, max: number): FieldError {
  switch (code) {
    case 'required':
      return { code: 'required' };
    case 'too_long':
      return { code: 'tooLong', max };
    case 'too_many':
      return { code: 'commentsFull' };
    case 'too_large':
      return { code: 'tooLarge' };
    case 'invalid_characters':
      return { code: 'badCharacters' };
    case 'link_not_allowed':
      return { code: 'noLinks' };
    case 'anchor_unknown':
      return { code: 'partMissing' };
    default:
      return { code: 'failed' };
  }
}

export function serverErrors(
  draft: ReviewDraft,
  sent: SaveReviewBody,
  issues: readonly ReviewIssue[],
): FieldErrors {
  const errors: Record<string, FieldError> = {};
  const offset = sent.comments[0]?.anchor === null ? 1 : 0;
  for (const issue of issues) {
    if (issue.path === 'reviewerName') {
      errors[NAME_FIELD] = serverError(issue.code, NAME_LIMIT);
      continue;
    }
    const match = /^comments\[(\d+)\]\.(body|anchor|id)$/u.exec(issue.path);
    const comment = match === null
      ? undefined
      : draft.comments[Number(match[1]) - offset];
    if (comment === undefined) {
      errors[OVERALL_FIELD] = serverError(issue.code, OVERALL_LIMIT);
    } else {
      const field = match![2] === 'anchor'
        ? partField(comment.key)
        : bodyField(comment.key);
      errors[field] = serverError(issue.code, COMMENT_LIMIT);
    }
  }
  return errors;
}
