import {
  computed,
  onBeforeUnmount,
  onMounted,
  type ComputedRef,
  watch,
} from 'vue';

function useCovers() {
  return useState('aboutme-account-notice-covers', () => 0);
}

export function useAccountNoticeCovered(): ComputedRef<boolean> {
  const covers = useCovers();
  return computed(() => covers.value > 0);
}

export function useAccountNoticeCover(shown: () => boolean): void {
  const covers = useCovers();
  let counted = false;
  function count(next: boolean): void {
    if (next === counted) return;
    counted = next;
    covers.value += next ? 1 : -1;
  }
  const show = computed(shown);
  let mounted = false;
  watch(show, (next) => {
    if (mounted) count(next);
  });
  onMounted(() => {
    mounted = true;
    count(show.value);
  });
  onBeforeUnmount(() => count(false));
}
