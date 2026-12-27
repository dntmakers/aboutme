import type { SharedReviewCopy } from '../../i18n/shared-review';
import type { FieldError } from '../../shared-review/draft';
import { characterCount, COUNTER_FROM } from '../../shared-review/textRules';

export function errorText(
  copy: SharedReviewCopy,
  error: FieldError | undefined,
): string | undefined {
  if (error === undefined) return undefined;
  return error.code === 'tooLong'
    ? copy.tooLong(error.max ?? 0)
    : copy[error.code];
}

export function counterText(value: string, max: number): string | undefined {
  const length = characterCount(value);
  return length >= max - COUNTER_FROM ? `${length} / ${max}` : undefined;
}

export function fieldId(path: string): string {
  return `review-field-${path.replaceAll(':', '-')}`;
}
