import { nextTick, watch, type ComputedRef } from 'vue';

import { useAccountChanged } from '@/composables/useAuth';

export interface AccountChange {
  readonly changed: ComputedRef<boolean>;
  showNotice(): void;
}

export function useDialogAccountChange(isOpen: () => boolean): AccountChange {
  const changed = useAccountChanged();

  function showNotice(): void {
    if (!changed.value) return;
    document.querySelector(
      '[role="dialog"] [data-testid="held-work-notice"]',
    )?.scrollIntoView({ block: 'center' });
  }

  watch(() => changed.value && isOpen(), async (shown) => {
    if (!shown) return;
    await nextTick();
    showNotice();
  });
  return { changed, showNotice };
}
