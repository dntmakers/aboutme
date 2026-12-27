import { ref, watch } from 'vue';

export interface RevealedKeys {
  shows(key: string): boolean;
  reveal(...keys: readonly string[]): void;
  rename(next: (key: string) => string | null): void;
  reset(): void;
}

export function useRevealedKeys(
  invalid: () => readonly string[],
): RevealedKeys {
  const revealed = ref<readonly string[]>([]);
  watch(() => invalid().join('\n'), () => {
    const current = invalid();
    revealed.value = revealed.value.filter((key) => current.includes(key));
  }, { flush: 'sync' });
  return {
    shows: (key) => revealed.value.includes(key),
    reveal(...keys) {
      const current = invalid();
      revealed.value = [...new Set([...revealed.value, ...keys])]
        .filter((key) => current.includes(key));
    },
    rename(next) {
      revealed.value = revealed.value.map(next)
        .filter((key): key is string => key !== null);
    },
    reset() {
      revealed.value = [];
    },
  };
}
