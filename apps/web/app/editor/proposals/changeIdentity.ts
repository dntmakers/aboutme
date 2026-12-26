import type { ProposalChange } from './types';

const slotOf = ({ key }: { readonly key: string }): string =>
  key.startsWith('photo:') ? 'photo' : key;

export function successors(
  before: readonly ProposalChange[],
  now: readonly ProposalChange[],
): readonly ProposalChange[] {
  const ids = new Set(before.map((change) => change.id));
  const slots = new Set(before.flatMap((change) => change.items.map(slotOf)));
  return now.filter((change) => ids.has(change.id)
    || change.items.some((item) => slots.has(slotOf(item))));
}

export function differs(before: ProposalChange, now: ProposalChange): boolean {
  const keys = (change: ProposalChange) =>
    change.items.map((item) => item.key).join('|');
  return before.sequence !== now.sequence || keys(before) !== keys(now);
}
