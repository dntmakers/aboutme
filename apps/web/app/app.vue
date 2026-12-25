<template>
  <div :class="{ 'aboutme-app': isAppSurface }">
    <AppShell v-if="showAppChrome" />
    <StatusBanner
      v-if="isAppSurface && accountNotice !== null"
      :key="accountNotice"
      class="mx-auto mt-4 w-[calc(100%-2rem)] max-w-[40rem]"
      :focus-on-mount="accountNotice === 'reloaded'"
      kind="info"
      testid="account-changed-notice"
    >
      <HeldWorkChoice v-if="accountNotice === 'held'" />
      <template v-else>
        {{ shellCopy[locale].accountChanged(accountNames.current) }}
      </template>
    </StatusBanner>
    <NuxtRouteAnnouncer v-if="isAppSurface" />
    <NuxtPage />
    <SiteFooter v-if="showFooter" />
  </div>
</template>

<script setup lang="ts">
import AppShell from './components/app/AppShell.vue';
import HeldWorkChoice from './components/app/HeldWorkChoice.vue';
import SiteFooter from './components/app/SiteFooter.vue';
import StatusBanner from './components/app/StatusBanner.vue';
import { hasSiteFooter } from './components/app/footerRoutes';
import {
  takeAccountChangedNotice,
  useAccountChanged,
  useAccountHeldWork,
  useAccountNames,
} from './composables/useAuth';
import { useAccountNoticeCovered } from './composables/useAccountNotice';
import { themeColorMeta, useStoredTheme } from './composables/useTheme';
import { isIndexablePath } from './i18n/meta';
import { shellCopy } from './i18n/shell';
import plusJakartaSansUrl
  from './assets/fonts/plus-jakarta-sans-var.woff2?url';

const route = useRoute();
const isAppSurface = computed(() => !route.path.startsWith('/_harness'));
const showAppChrome = computed(
  () => isAppSurface.value && !/^\/app\/resumes\/[^/]+$/.test(route.path),
);
const showFooter = computed(
  () => isAppSurface.value && hasSiteFooter(route.path),
);
const theme = useStoredTheme();

const locale = useRouteLocale();

const accountChanged = useAccountChanged();
const accountHeld = useAccountHeldWork();
const reloadedForAccount = ref(false);
const accountNames = useAccountNames();
const accountCovered = useAccountNoticeCovered();
const accountNotice = computed(() => {
  if (accountChanged.value) {
    return accountHeld.value && !accountCovered.value ? 'held' : null;
  }
  return reloadedForAccount.value ? 'reloaded' : null;
});
onMounted(() => {
  reloadedForAccount.value = takeAccountChangedNotice();
});
watch(() => route.path, () => {
  reloadedForAccount.value = false;
});

const indexable = computed(() => isIndexablePath(route.path));

useHead(
  computed(() => ({
    title: 'aboutme.vn',
    meta: [
      ...(indexable.value ? [] : [{ name: 'robots', content: 'noindex' }]),
      ...(isAppSurface.value ? themeColorMeta(theme.value) : []),
    ],
    link: isAppSurface.value
      ? [{
          rel: 'preload',
          as: 'font',
          type: 'font/woff2',
          href: plusJakartaSansUrl,
          crossorigin: 'anonymous',
        }]
      : [],
    htmlAttrs: isAppSurface.value
      ? {
          'lang': locale.value,
          'data-ui': 'app',
          ...(theme.value ? { 'data-theme': theme.value } : {}),
        }
      : {},
  })),
);
</script>
