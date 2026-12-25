export const NAME_LIMIT = 80;
export const OVERALL_LIMIT = 2000;
export const COMMENT_LIMIT = 1000;
export const COMMENTS_MAX = 20;
export const TOTAL_BYTES = 8192;
export const COUNTER_FROM = 100;

export type TextIssue
  = 'required' | 'too_long' | 'invalid_characters' | 'link_not_allowed';

const BIDI = /[\u061C\u200E\u200F\u202A-\u202E\u2066-\u2069]/u;
const CONTROL_EXCEPT_LF = /(?!\n)\p{Cc}/u;

export function normalizeText(raw: string): string {
  return raw.replace(/\r\n?/gu, '\n').trim().normalize('NFC');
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
  if (text === '') return 'required';
  if (
    CONTROL_EXCEPT_LF.test(text)
    || BIDI.test(text)
    || (singleLine && text.includes('\n'))
  ) return 'invalid_characters';
  const folded = text.normalize('NFKC').toLowerCase();
  if (folded.includes('://') || folded.includes('www.')) {
    return 'link_not_allowed';
  }
  return characterCount(text) > limit ? 'too_long' : null;
}
