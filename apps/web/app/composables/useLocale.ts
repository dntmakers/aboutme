import { computed } from 'vue';

import {
  defaultLocale,
  isLocale,
  isLocalizedPath,
  type Locale,
  localeCookie,
  writeLocaleCookie,
} from '@/i18n/locale';
import { knowledgeLocale } from '../knowledge/paths';

export function useLocale() {
  const preference = useCookie<string | undefined>(localeCookie, {
    default: () => undefined,
    readonly: true,
  });
  const state = useState<Locale>(localeCookie, () =>
    isLocale(preference.value) ? preference.value : defaultLocale);
  const locale = computed<Locale>(() =>
    isLocale(state.value) ? state.value : defaultLocale);

  function setLocale(next: Locale): void {
    state.value = next;
    writeLocaleCookie(next);
  }

  return { locale, setLocale };
}

export function useRouteLocale() {
  const route = useRoute();
  const { locale } = useLocale();
  return computed<Locale>(() => knowledgeLocale(route.path)
    ?? (isLocalizedPath(route.path) ? locale.value : 'en'));
}

export function useChromeLocale() {
  const route = useRoute();
  const { locale } = useLocale();
  return computed<Locale>(() =>
    knowledgeLocale(route.path) ?? locale.value);
}
