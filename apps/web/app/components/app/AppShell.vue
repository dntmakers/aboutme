<script setup lang="ts">
import { computed } from 'vue';
import { buttonVariants } from '@/components/ui/button';
import {
  isLocalizedPath,
} from '@/i18n/locale';
import { shellCopy } from '@/i18n/shell';
import {
  knowledgeAddress,
  knowledgeIndexPath,
} from '../../knowledge/paths';
import { cn } from '@/lib/utils';
import { requiresSession, validateReturnPath } from '@/utils/returnPath';
import { authPath, isIosAppFlow } from '@/utils/nativeApp';
import AccountMenu from './AccountMenu.vue';
import AppLogo from './AppLogo.vue';
import HeaderMenu from './HeaderMenu.vue';
import LocaleToggle from './LocaleToggle.vue';
import { shellGutters } from './shellGutters';
import ThemeToggle from './ThemeToggle.vue';
import TracksNavLink from './TracksNavLink.vue';

const { authState } = useAuth();
const route = useRoute();
const signedIn = computed(() => authState.value === 'authenticated');
const authRequiredPath = computed(() => requiresSession(route.path));
const showSignedOutLinks = computed(() => (
  authState.value !== 'authenticated' && !authRequiredPath.value
));
const knowledge = computed(() => knowledgeAddress(route.path));
const localized = computed(
  () => isLocalizedPath(route.path) || knowledge.value !== null,
);
const explicitNext = computed(() => (
  route.path === '/login' || route.path === '/register'
    ? validateReturnPath(route.query.next)
    : null
));
const iosApp = computed(() => (
  (route.path === '/login' || route.path === '/register')
  && isIosAppFlow(route.query)
));
const signInLink = computed(
  () => authPath('/login', explicitNext.value, iosApp.value),
);
const createAccountLink = computed(
  () => authPath('/register', explicitNext.value, iosApp.value),
);
const shellLocale = useRouteLocale();
const copy = computed(() => shellCopy[shellLocale.value]);
const onTemplatesPath = computed(() =>
  route.path === '/templates' || route.path.startsWith('/templates/'));
const onGuidePath = computed(
  () => route.path === '/guide' || route.path.startsWith('/guide/'),
);
const onShowcasePath = computed(() => route.path === '/showcase');
const onResumesPath = computed(() => route.path.startsWith('/app/resumes'));
const onProjectsPath = computed(
  () => route.path.startsWith('/app/projects'),
);
const onTracksPath = computed(() => route.path.startsWith('/app/tracks'));
const onViewsPath = computed(() => route.path.startsWith('/app/views'));
const onSettingsPath = computed(
  () => route.path.startsWith('/app/settings/sessions'),
);
const TEMPLATE_PAGE_PATH = /^\/templates\/[a-z0-9]+(?:-[a-z0-9]+)*$/u;
const onMarketingPath = computed(() => (
  route.path === '/'
  || route.path === '/templates'
  || route.path === '/terms'
  || route.path === '/privacy'
  || route.path === '/verify'
  || route.path === '/showcase'
  || route.path === '/guide/mcp'
  || knowledge.value !== null
  || TEMPLATE_PAGE_PATH.test(route.path)
));
const ctaLabel = computed(() => (onMarketingPath.value
  ? copy.value.createResume
  : copy.value.createAccount));
const linkClass = cn(
  'whitespace-nowrap rounded-full px-2 py-2 text-base font-semibold',
  'leading-5 text-foreground transition-colors max-lg:px-1.5 xl:px-3',
  'hover:bg-accent hover:text-accent-foreground',
  'aria-[current=page]:bg-accent aria-[current=page]:text-accent-foreground',
);
const templatesLinkClass = computed(() => cn(
  linkClass,
  signedIn.value && 'max-sm:hidden',
));
const showcaseLinkClass = computed(() => cn(
  linkClass,
  signedIn.value ? 'max-sm:hidden' : 'max-[22.5rem]:hidden',
));
const compactLogo = computed(() => !signedIn.value);
const headerClass = computed(() => cn(
  'flex min-h-14 items-center gap-3 border-b border-border bg-background',
  'md:min-h-16',
  shellGutters,
  compactLogo.value && 'max-lg:gap-2',
));
const accountButtonClass = 'h-10 px-3';
const guideLinkClass = computed(() => cn(
  linkClass,
  signedIn.value ? 'max-[64rem]:hidden' : 'max-[44rem]:hidden',
));
const settingsLinkClass = cn(linkClass, 'max-md:hidden');
const viewsLinkClass = cn(linkClass, 'max-sm:hidden');
const projectsLinkClass = cn(linkClass, 'max-md:hidden');
const tracksLinkClass = cn(linkClass, 'max-[80rem]:hidden');
</script>

<template>
  <header
    :class="headerClass"
    data-testid="app-shell"
  >
    <NuxtLink
      class="flex shrink-0 items-center"
      to="/"
    >
      <AppLogo
        class="max-[64rem]:hidden"
        size="sm"
      />
      <AppLogo
        class="min-[64rem]:hidden"
        mark-only
        size="sm"
      />
    </NuxtLink>
    <nav
      :aria-label="copy.primaryNavigation"
      class="flex flex-1 items-center gap-0.5"
    >
      <NuxtLink
        :aria-current="onTemplatesPath ? 'page' : undefined"
        :class="templatesLinkClass"
        to="/templates"
      >{{ copy.templates }}</NuxtLink>
      <NuxtLink
        :aria-current="onShowcasePath ? 'page' : undefined"
        :class="showcaseLinkClass"
        to="/showcase"
      >{{ copy.community }}</NuxtLink>
      <NuxtLink
        :aria-current="onGuidePath ? 'page' : undefined"
        :class="guideLinkClass"
        :to="knowledgeIndexPath(shellLocale)"
      >{{ copy.guide }}</NuxtLink>
      <template v-if="signedIn">
        <NuxtLink
          :aria-current="onResumesPath ? 'page' : undefined"
          :class="linkClass"
          to="/app/resumes"
        >{{ copy.resumes }}</NuxtLink>
        <NuxtLink
          :aria-current="onProjectsPath ? 'page' : undefined"
          :class="projectsLinkClass"
          to="/app/projects"
        >{{ copy.projects }}</NuxtLink>
        <TracksNavLink
          :aria-current="onTracksPath ? 'page' : undefined"
          :class="tracksLinkClass"
        >
          {{ copy.tracks }}
        </TracksNavLink>
        <NuxtLink
          :aria-current="onViewsPath ? 'page' : undefined"
          :class="viewsLinkClass"
          to="/app/views"
        >{{ copy.views }}</NuxtLink>
        <NuxtLink
          :aria-current="onSettingsPath ? 'page' : undefined"
          :class="settingsLinkClass"
          to="/app/settings/sessions"
        >{{ copy.settings }}</NuxtLink>
      </template>
      <a
        v-else
        :class="cn(linkClass, 'max-[72rem]:hidden')"
        data-testid="app-shell-open-source"
        href="https://github.com/dntmakers/aboutme"
        rel="noopener noreferrer"
      >{{ copy.openSource }}</a>
    </nav>
    <div class="ml-auto flex items-center gap-1">
      <LocaleToggle
        v-if="localized"
        :compact="!signedIn"
        :label="copy.localeLabel"
        :current="knowledge?.locale"
        :links="knowledge?.alternates"
        test-id="landing-locale"
        @pointerdown.prevent
      />
      <AccountMenu v-if="signedIn" />
      <template v-else>
        <ThemeToggle
          class="max-[44rem]:hidden"
          :locale="shellLocale"
        />
        <HeaderMenu
          :account-links="showSignedOutLinks
            ? {
              create: createAccountLink,
              createLabel: ctaLabel,
              signIn: signInLink,
            }
            : undefined"
          class="min-[44rem]:hidden"
          signed-out
        />
      </template>
      <template v-if="showSignedOutLinks">
        <NuxtLink
          :class="cn(
            buttonVariants({ variant: 'ghost' }),
            accountButtonClass,
            'max-[44rem]:hidden',
          )"
          :to="signInLink"
        >{{ copy.signIn }}</NuxtLink>
        <NuxtLink
          :class="cn(
            buttonVariants({ variant: 'default' }),
            accountButtonClass,
            'max-[44rem]:hidden',
          )"
          :to="createAccountLink"
        >{{ ctaLabel }}</NuxtLink>
      </template>
    </div>
  </header>
</template>
