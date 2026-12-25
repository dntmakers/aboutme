<template>
  <div :class="{ 'aboutme-app': isAppSurface }">
    <AppShell v-if="showAppChrome" />
    <StatusBanner
      v-if="isAppSurface && accountNotice"
      class="mx-auto mt-4 w-[calc(100%-2rem)] max-w-[40rem]"
      :focus-on-mount="true"
      kind="info"
      testid="account-changed-notice"
    >
      {{ accountHeld && accountChanged
        ? shellCopy[locale].accountChangedHeld
        : shellCopy[locale].accountChanged }}
      <Button
        v-if="accountChanged"
        class="mt-3"
        data-testid="account-changed-reload"
        type="button"
        variant="outline"
        @click="reloadForAccount"
      >
        {{ shellCopy[locale].reload }}
      </Button>
    </StatusBanner>
    <NuxtRouteAnnouncer v-if="isAppSurface" />
    <NuxtPage />
    <SiteFooter v-if="showFooter" />
  </div>
</template>

<script setup lang="ts">
import AppShell from './components/app/AppShell.vue';
import SiteFooter from './components/app/SiteFooter.vue';
import StatusBanner from './components/app/StatusBanner.vue';
import { Button } from './components/ui/button';
import { hasSiteFooter } from './components/app/footerRoutes';
import {
  reloadForAccount,
  takeAccountChangedNotice,
  useAccountChanged,
  useAccountHeldWork,
} from './composables/useAuth';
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
const accountNotice = computed(
  () => reloadedForAccount.value || accountChanged.value,
);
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
