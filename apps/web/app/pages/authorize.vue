<script setup lang="ts">
import { computed } from 'vue';
import {
  type OAuthConsentDecision,
  type OAuthConsentRequest,
  type OAuthConsentView,
  OAuthConsentFailure,
  canonicalScopeSet,
  useOAuthConsent,
} from '../composables/useOAuthConsent';
import { SessionChangedError } from '../composables/useAuth';
import StatusBanner from '@/components/app/StatusBanner.vue';
import { Button } from '@/components/ui/button';
import { useCapabilities } from '@/composables/useCapabilities';
import { consentCopy } from '@/i18n/consent';
import { workspaceTitles } from '@/i18n/meta';
import { validateReturnPath } from '@/utils/returnPath';

const { locale } = useLocale();
const copy = computed(() => consentCopy[locale.value]);

useHead({ title: computed(() => workspaceTitles[locale.value].authorize) });

const { changeReview, resolved: reviewResolved } = useCapabilities();
const route = useRoute();
const consent = useOAuthConsent();

type PageState
  = 'loading' | 'ready' | 'invalid' | 'unavailable' | 'agent-limit'
    | 'reauth' | 'restart';

const state = ref<PageState>('loading');
const view = ref<OAuthConsentView | null>(null);
const errorSummary = ref<HTMLElement | null>(null);
const pending = ref(false);
const signOutFailed = ref(false);
const auth = useAuth();
const shown = ref<{
  readonly userId: string;
  readonly email: string;
} | null>(null);
const accountChanged = useAccountChanged();

function queryString(value: unknown): string | null {
  return typeof value === 'string' && value !== '' ? value : null;
}

const LOOPBACK_HOSTS = new Set(['127.0.0.1', 'localhost', '[::1]']);

const access = computed(() => copy.value.access(view.value?.scopes ?? []));
const requestsResumeWrites = computed(
  () => view.value?.scopes.includes('resumes:write') ?? false,
);
const waitingForReview = computed(
  () => state.value === 'ready' && !reviewResolved.value,
);
const requestsProjectWrites = computed(
  () => view.value?.scopes.includes('projects:write') ?? false,
);

const requestsTrackReads = computed(
  () => view.value?.scopes.includes('tracks:read') ?? false,
);

const loopbackHost = computed(() => {
  if (view.value === null || authorizeQuery === null) return null;
  try {
    const url = new URL(authorizeQuery.redirect_uri);
    return url.protocol === 'http:' && LOOPBACK_HOSTS.has(url.hostname)
      ? url.hostname
      : null;
  } catch {
    return null;
  }
});

const returnToLine = computed(() => {
  if (view.value === null || authorizeQuery === null) return null;
  const redirectURI = authorizeQuery.redirect_uri;
  let url: URL;
  try {
    url = new URL(redirectURI);
  } catch {
    return null;
  }
  if (url.protocol === 'https:') return copy.value.returnToHost(url.host);
  return loopbackHost.value === null ? null : copy.value.returnToLoopback;
});

function parseQuery(): OAuthConsentRequest | null {
  const values = route.query;
  const clientId = queryString(values.client_id);
  const redirectURI = queryString(values.redirect_uri);
  const responseType = queryString(values.response_type);
  const rawScope = queryString(values.scope);
  const scope = rawScope === null ? null : canonicalScopeSet(rawScope);
  const codeChallenge = queryString(values.code_challenge);
  const codeChallengeMethod = queryString(values.code_challenge_method);
  const stateValue = values.state;
  if (
    clientId === null
    || redirectURI === null
    || responseType !== 'code'
    || scope === null
    || codeChallenge === null
    || codeChallengeMethod !== 'S256'
    || (stateValue !== undefined && typeof stateValue !== 'string')
  ) {
    return null;
  }

  return {
    client_id: clientId,
    redirect_uri: redirectURI,
    response_type: 'code',
    scope,
    ...(stateValue === undefined ? {} : { state: stateValue }),
    code_challenge: codeChallenge,
    code_challenge_method: 'S256',
  };
}

const authorizeQuery = parseQuery();
const loginReturnPath = validateReturnPath(route.fullPath);

function loginPath(): string {
  return loginReturnPath === null
    ? '/login'
    : `/login?next=${encodeURIComponent(loginReturnPath)}`;
}

function loginForSession(): void {
  if (loginReturnPath === null) {
    state.value = 'restart';
    void focusError();
    return;
  }
  void navigateTo(loginPath());
}

async function focusError(): Promise<void> {
  await nextTick();
  errorSummary.value?.focus();
}

async function load(): Promise<void> {
  if (authorizeQuery === null) {
    state.value = 'invalid';
    await focusError();
    return;
  }
  state.value = 'loading';
  shown.value = null;
  view.value = null;
  try {
    const consentView = await consent.get(authorizeQuery);
    await auth.refresh();
    const user = auth.user.value;
    if (user === null || auth.csrfToken.value === null) {
      state.value = 'unavailable';
      await focusError();
      return;
    }
    shown.value = { userId: user.id, email: user.email };
    view.value = consentView;
    state.value = 'ready';
  } catch (failure) {
    if (
      failure instanceof OAuthConsentFailure
      && failure.kind === 'session-required'
    ) {
      loginForSession();
      return;
    }
    state.value = failure instanceof OAuthConsentFailure
      ? failureState(failure.kind)
      : 'unavailable';
    await focusError();
  }
}

function failureState(kind: OAuthConsentFailure['kind']): PageState {
  if (kind === 'invalid-request') return 'invalid';
  if (kind === 'agent-limit') return 'agent-limit';
  if (kind === 'reauth-required') {
    return loginReturnPath === null ? 'restart' : 'reauth';
  }
  return 'unavailable';
}

async function submit(decision: OAuthConsentDecision): Promise<void> {
  const account = shown.value;
  if (pending.value || authorizeQuery === null || account === null) return;
  pending.value = true;
  signOutFailed.value = false;
  state.value = 'ready';
  try {
    await auth.refresh();
    if (accountChanged.value) return;
    const csrfToken = auth.csrfToken.value;
    if (auth.user.value?.id !== account.userId || csrfToken === null) {
      if (auth.authState.value === 'anonymous') {
        loginForSession();
        return;
      }
      state.value = 'unavailable';
      await focusError();
      return;
    }
    const result = await consent.decide(
      authorizeQuery,
      decision,
      csrfToken,
    );
    await navigateTo(result.redirectTo, { external: true });
  } catch (failure) {
    if (
      failure instanceof OAuthConsentFailure
      && failure.kind === 'session-required'
    ) {
      loginForSession();
      return;
    }
    if (
      failure instanceof OAuthConsentFailure
      && failure.kind === 'csrf-rejected'
    ) {
      await load();
      return;
    }
    state.value = failure instanceof OAuthConsentFailure
      ? failureState(failure.kind)
      : 'unavailable';
    await focusError();
  } finally {
    pending.value = false;
  }
}

async function useAnotherAccount(): Promise<void> {
  if (pending.value) return;
  pending.value = true;
  signOutFailed.value = false;
  try {
    await auth.mutate('/api/v1/auth/logout', { method: 'POST' });
  } catch (error) {
    const ended = error instanceof SessionChangedError
      ? error.kind === 'session_ended'
      : (error as { statusCode?: number }).statusCode === 401;
    if (!ended) {
      signOutFailed.value = !accountChanged.value;
      pending.value = false;
      return;
    }
  }
  await navigateTo(loginPath(), { external: true });
}

onMounted(() => {
  void load();
});
</script>

<template>
  <main
    class="mx-auto my-6 w-[calc(100%-2rem)] max-w-[32rem]
      rounded-[var(--radius-card)] border border-border bg-card p-6
      sm:my-16 sm:p-8"
    data-testid="authorize-page"
  >
    <h1
      class="text-xl font-extrabold tracking-[-0.02em] sm:text-2xl"
      data-page-title
    >
      <template v-if="view?.clientKind === 'cimd'">
        <bdi
          class="[overflow-wrap:anywhere]"
          dir="ltr"
          data-testid="consent-client-host"
        >{{ view.clientHost }}</bdi>{{
          copy.hostRequestAfter(access)
        }}
      </template>
      <template v-else-if="view">
        {{ copy.allowClient(view.clientName, access) }}
      </template>
      <template v-else>
        {{ copy.title }}
      </template>
    </h1>
    <p
      v-if="view"
      class="mt-4 text-base text-muted-foreground [overflow-wrap:anywhere]"
    >
      <template v-if="view.clientKind === 'cimd'">
        {{ copy.selfNamedBefore
        }}<bdi data-testid="consent-client-name">{{
          view.clientName
        }}</bdi>{{ copy.selfNamedAfter }}
      </template>
      <template v-else>
        {{ copy.clientRequestBefore }}
        <strong data-testid="consent-client-name">{{
          view.clientName
        }}</strong>
        {{ copy.clientRequest(access) }}
      </template>
    </p>
    <p
      v-if="returnToLine"
      class="mt-1 text-base text-muted-foreground"
      data-testid="consent-return-to"
    >
      {{ returnToLine }}
    </p>
    <p
      v-if="loopbackHost !== null"
      class="mt-1 text-sm text-muted-foreground"
      data-testid="consent-return-address"
    >
      {{ copy.loopbackAddress }} <bdi dir="ltr">{{ loopbackHost }}</bdi>
    </p>
    <p
      v-if="view?.clientKind === 'cimd' && loopbackHost !== null"
      class="mt-2 text-base text-muted-foreground"
      data-testid="consent-loopback-warning"
    >
      {{ copy.loopbackWarning }}
    </p>
    <p
      v-if="state === 'loading' || waitingForReview"
      class="mt-8 text-base text-muted-foreground"
      role="status"
    >
      {{ copy.loading }}
    </p>
    <StatusBanner
      v-else-if="
        state === 'invalid' || state === 'unavailable'
          || state === 'agent-limit' || state === 'reauth'
          || state === 'restart'
      "
      ref="errorSummary"
      :focus-on-mount="true"
      class="mt-6"
      kind="error"
      testid="consent-error"
    >
      <template v-if="state === 'invalid'">
        {{ copy.invalid }}
      </template>
      <template v-else-if="state === 'reauth'">
        {{ copy.reauthRequired }}
      </template>
      <template v-else-if="state === 'restart'">
        {{ copy.restartRequired }}
      </template>
      <template v-else-if="state === 'agent-limit'">
        {{ copy.agentLimit.before
        }}<NuxtLink
          data-testid="consent-settings-link"
          to="/app/settings/sessions"
        >{{ copy.agentLimit.settingsLabel
        }}</NuxtLink>{{ copy.agentLimit.after }}
      </template>
      <template v-else>
        {{ copy.unavailable }}
      </template>
    </StatusBanner>
    <form
      v-else-if="view"
      class="mt-8 grid gap-6"
      data-testid="consent-form"
      novalidate
      @submit.prevent="submit('approve')"
    >
      <dl
        :aria-label="copy.requestedPermissions"
        class="divide-y divide-hairline border-y border-hairline"
        data-testid="consent-scopes"
      >
        <div
          v-for="scope in view.scopes"
          :key="scope"
          class="py-3"
        >
          <dt class="font-medium">
            {{ copy.scopes[scope].name }}
          </dt>
          <dd class="text-sm text-muted-foreground">
            {{ copy.scopes[scope].description }}
          </dd>
        </div>
      </dl>
      <p
        v-if="changeReview && requestsResumeWrites"
        class="text-sm text-muted-foreground"
        data-testid="consent-review"
      >
        {{ copy.reviewNote }}
      </p>
      <p
        v-if="requestsProjectWrites"
        class="text-sm text-muted-foreground"
        data-testid="consent-projects-public"
      >
        {{ changeReview ? copy.projectsReview : copy.projectsPublicAtOnce }}
      </p>
      <p
        v-if="requestsTrackReads"
        class="text-sm text-muted-foreground"
        data-testid="consent-tracks-provider"
      >
        {{ copy.tracksToProvider }}
      </p>
      <p
        class="text-sm text-muted-foreground"
        data-testid="consent-revoke-note"
      >
        {{ copy.revokeNote }}
      </p>
      <p
        v-if="shown"
        class="text-sm text-muted-foreground [overflow-wrap:anywhere]"
        data-testid="consent-account"
      >
        {{ copy.signedInAs }}
        <bdi class="font-medium text-foreground">{{ shown.email }}</bdi>
      </p>
      <StatusBanner
        v-if="signOutFailed"
        focus-on-mount
        kind="error"
        testid="consent-sign-out-error"
      >
        {{ copy.signOutFailed }}
      </StatusBanner>
      <div class="flex flex-wrap gap-3">
        <Button
          class="pointer-coarse:min-h-11"
          data-decision="approve"
          :disabled="pending || accountChanged"
          type="submit"
        >
          {{ pending ? copy.working : copy.approve }}
        </Button>
        <Button
          class="pointer-coarse:min-h-11"
          data-decision="deny"
          :disabled="pending || accountChanged"
          type="button"
          variant="outline"
          @click="submit('deny')"
        >
          {{ copy.deny }}
        </Button>
        <Button
          class="pointer-coarse:min-h-11"
          data-testid="consent-other-account"
          :disabled="pending || accountChanged"
          type="button"
          variant="ghost"
          @click="useAnotherAccount"
        >
          {{ copy.otherAccount }}
        </Button>
      </div>
    </form>
    <Button
      v-if="state === 'unavailable'"
      class="mt-6 pointer-coarse:min-h-11"
      data-testid="consent-retry"
      type="button"
      @click="load"
    >
      {{ copy.retry }}
    </Button>
    <Button
      v-if="state === 'reauth' || state === 'restart'"
      class="mt-6 pointer-coarse:min-h-11"
      data-testid="consent-sign-in-again"
      type="button"
      @click="state === 'restart' ? navigateTo('/login') : loginForSession()"
    >
      {{ copy.signInAgain }}
    </Button>
  </main>
</template>
