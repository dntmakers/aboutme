import { watch, type Ref } from 'vue';

import type { ProposalActionKind } from '../editor/proposalState';

export function useActionFocus(
  root: Readonly<Ref<HTMLElement | null>>,
  busy: () => ProposalActionKind | undefined,
  prefix: string,
): void {
  watch(busy, (now, before) => {
    if (now !== undefined || before === undefined) return;
    const active = document.activeElement;
    if (active !== null && active !== document.body) return;
    const button = root.value?.querySelector<HTMLElement>(
      `[data-action="${prefix}-${before}"]:not(:disabled)`);
    (button ?? root.value?.querySelector<HTMLElement>('[data-change-title]'))
      ?.focus();
  }, { flush: 'post' });
}
