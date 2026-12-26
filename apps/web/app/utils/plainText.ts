const SPACE = '[\\t-\\r \\u0085\\u00a0\\u1680\\u2000-\\u200a\\u2028\\u2029'
  + '\\u202f\\u205f\\u3000]';
const EDGES = new RegExp(`^${SPACE}+|${SPACE}+$`, 'gu');
const SPACE_OR_CONTROL = new RegExp(`${SPACE}|\\p{Cc}`, 'u');
const CONTROL = /(?!\t)\p{Cc}/u;
const LINE_SEPARATOR = /[\u2028\u2029]/u;

export function trimText(value: string): string {
  return value.replace(EDGES, '');
}

export function foldCase(value: string): string {
  return Array.from(value, (char) => [...char.toLowerCase()][0]).join('');
}

export function normalizeLines(value: string): string {
  return value.replace(/\r\n?/gu, '\n');
}

export function isPlainLine(value: string): boolean {
  return !CONTROL.test(value) && !LINE_SEPARATOR.test(value);
}

export function isPlainText(value: string): boolean {
  return !CONTROL.test(value.replaceAll('\n', ''));
}

export function hasSpaceOrControl(value: string): boolean {
  return SPACE_OR_CONTROL.test(value);
}
