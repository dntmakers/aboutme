import { cleanText } from '../../shared-review/textRules';

type TextField = HTMLInputElement | HTMLTextAreaElement;

function textField(target: EventTarget | null): TextField | null {
  if (target instanceof HTMLTextAreaElement) return target;
  return target instanceof HTMLInputElement && target.type === 'text'
    ? target
    : null;
}

function clean(field: TextField): boolean {
  const { selectionStart, value } = field;
  const singleLine = field instanceof HTMLInputElement;
  const text = cleanText(value, singleLine);
  if (text === value) return false;
  const before = value.slice(0, selectionStart ?? value.length);
  const caret = cleanText(before, singleLine).length;
  field.value = text;
  if (document.activeElement === field) field.setSelectionRange(caret, caret);
  return true;
}

export function cleanOnPaste(event: Event): void {
  const field = textField(event.target);
  const kind = (event as InputEvent).inputType ?? '';
  if (field !== null && kind.startsWith('insertFrom')) clean(field);
}

export function cleanOnChange(event: Event): void {
  const field = textField(event.target);
  if (field === null || !clean(field)) return;
  field.dispatchEvent(new Event('input', { bubbles: true }));
}
