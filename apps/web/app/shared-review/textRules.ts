import { normalizeLines } from '../utils/plainText';

export const NAME_LIMIT = 80;
export const OVERALL_LIMIT = 2000;
export const COMMENT_LIMIT = 1000;
export const COMMENTS_MAX = 20;
export const TOTAL_BYTES = 8192;
export const COUNTER_FROM = 100;

export type TextIssue
  = 'required' | 'too_long' | 'invalid_characters' | 'link_not_allowed';

const JOINERS = /\u200D|\uFE0E|\uFE0F/gu;
const HIDDEN_CLASS
  = '(?!\\n|\\u200D|\\uFE0E|\\uFE0F)[\\p{Cc}\\p{Cf}\\p{Zl}\\p{Zp}\\p{DI}]';
const HIDDEN = new RegExp(HIDDEN_CLASS, 'u');
const ALL_HIDDEN = new RegExp(HIDDEN_CLASS, 'gu');
const LINE_ENDS = /[\v\f\u0085\u2028\u2029]/gu;
const BLANKS = /[\t\u3164\uFFA0]/gu;
const BLANK = /^(?:\s|\u0085|\u2800|\u200D|\uFE0E|\uFE0F)*$/u;
const EDGES = /^[\s\u0085]+|[\s\u0085]+$/gu;

export function normalizeText(raw: string): string {
  return raw.replace(/\r\n/gu, '\n').replace(EDGES, '').normalize('NFC');
}

export function cleanText(raw: string, singleLine = false): string {
  const text = normalizeLines(raw).replace(LINE_ENDS, '\n').replace(BLANKS, ' ')
    .replace(ALL_HIDDEN, '');
  return singleLine ? text.replace(/\n+/gu, ' ') : text;
}

export function characterCount(value: string): number {
  return [...value].length;
}

export function byteLength(value: string): number {
  return new TextEncoder().encode(value).byteLength;
}

export function textIssue(
  raw: string,
  limit: number,
  singleLine = false,
): TextIssue | null {
  const text = normalizeText(raw);
  if (BLANK.test(text)) return 'required';
  if (HIDDEN.test(text) || (singleLine && text.includes('\n'))) {
    return 'invalid_characters';
  }
  const folded = text.replace(JOINERS, '').normalize('NFKC').toLowerCase();
  if (folded.includes('://') || folded.includes('www.')) {
    return 'link_not_allowed';
  }
  return characterCount(text) > limit ? 'too_long' : null;
}
