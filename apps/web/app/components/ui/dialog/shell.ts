import { useResizeObserver } from '@vueuse/core';
import { onMounted, ref, type Ref } from 'vue';

export const shellClass = 'flex max-h-[calc(100dvh-2rem)] flex-col '
  + 'overflow-y-auto';

export const headerClass = 'flex max-h-[40dvh] shrink-0 flex-col '
  + 'overflow-y-auto px-6 pt-6 pb-1.5 text-center sm:text-left '
  + '[@media(height<26rem)]:max-h-none';

export const footerClass = 'flex shrink-0 flex-col-reverse gap-2 px-6 pt-4.5 '
  + 'pb-6 sm:flex-row sm:flex-wrap sm:justify-end *:h-auto *:min-h-10 '
  + '*:max-w-full *:whitespace-normal pointer-coarse:*:min-h-11';

const TABBABLE = 'a[href], button:not(:disabled), input:not(:disabled), '
  + 'select:not(:disabled), textarea:not(:disabled), summary, '
  + '[tabindex]:not([tabindex="-1"])';

export function useScrollRegion(region: Ref<HTMLElement | null>) {
  const above = ref(false);
  const below = ref(false);
  const tabStop = ref(false);
  const content = ref<HTMLElement | null>(null);

  function measure(): void {
    const element = region.value;
    if (element === null) return;
    const { clientHeight, scrollHeight, scrollTop } = element;
    above.value = scrollTop > 0;
    below.value = scrollTop + clientHeight < scrollHeight - 1;
    tabStop.value = scrollHeight > clientHeight + 1
      && element.querySelector(TABBABLE) === null;
  }

  onMounted(() => {
    content.value = region.value?.firstElementChild as HTMLElement | null;
    measure();
  });
  useResizeObserver([region, content], measure);
  return { above, below, measure, tabStop };
}
