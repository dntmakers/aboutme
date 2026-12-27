<script setup lang="ts">
import StatusBanner from '@/components/app/StatusBanner.vue';
import { Button } from '@/components/ui/button';
import { isLocale, localeCookie } from '@/i18n/locale';
import { workspaceTitles } from '@/i18n/meta';
import { nativeAuthorizeCopy } from '@/i18n/native-authorize';
import {
  authPath,
  isAndroidTooOld,
  type NativeAuthorizeRequest,
  parseNativeAuthorizeQuery,
} from '@/utils/nativeApp';
import { validateReturnPath } from '@/utils/returnPath';
import { SessionChangedError } from '../composables/useAuth';
import {
  NativeAuthorizationFailure,
  type NativeAuthorizationView,
  type NativeDecision,
  useNativeAuthorization,
} from '../composables/useNativeAuthorization';

definePageMeta({ path: '/authorize/app' });

const route = useRoute();
const { locale, setLocale } = useLocale();
const storedLocale = useCookie<string | undefined>(localeCookie, {
  readonly: true,
});
if (!isLocale(storedLocale.value) && isLocale(route.query.lang)) {
  setLocale(route.query.lang);
}
const copy = computed(() => nativeAuthorizeCopy[locale.value]);
useHead({
  title: computed(() => workspaceTitles[locale.value].authorizeApp),
});

const auth = useAuth();
const authorization = useNativeAuthorization();

type PageState
  = 'loading' | 'ready' | 'returning' | 'invalid' | 'off'
    | 'rate-limited' | 'unavailable' | 'old-android';

const state = ref<PageState>('loading');
const request = ref<NativeAuthorizeRequest | null>(null);
const view = ref<NativeAuthorizationView | null>(null);
const pending = ref(false);
const signOutFailed = ref(false);
const accountChanged = useAccountChanged();
const shown = ref<{
  readonly userId: string;
  readonly name: string | null;
  readonly email: string;
} | null>(null);
const errorSummary = ref<InstanceType<typeof StatusBanner> | null>(null);

const errorText = computed(() => {
  if (state.value === 'invalid') return copy.value.invalid;
  if (state.value === 'off') return copy.value.off;
  if (state.value === 'rate-limited') return copy.value.rateLimited;
  if (state.value === 'unavailable') return copy.value.unavailable;
  if (state.value === 'old-android') return copy.value.oldAndroid;
  return null;
});

async function showError(next: PageState): Promise<void> {
  state.value = next;
  await nextTick();
  errorSummary.value?.focus();
}

function loginPath(): string {
  return authPath(
    '/login',
    validateReturnPath(route.fullPath),
    request.value?.platform === 'ios',
  );
}

async function fail(failure: unknown): Promise<void> {
  const kind = failure instanceof NativeAuthorizationFailure
    ? failure.kind
    : 'unavailable';
  if (kind === 'session-required' || kind === 'reauth-required') {
    await navigateTo(loginPath());
    return;
  }
  if (kind === 'invalid-request') await showError('invalid');
  else if (kind === 'csrf-rejected') await showError('unavailable');
  else await showError(kind);
}

async function load(): Promise<void> {
  state.value = 'loading';
  shown.value = null;
  request.value = parseNativeAuthorizeQuery(
    route.query,
    window.location.origin,
  );
  if (request.value === null) {
    await showError('invalid');
    return;
  }
  if (await isAndroidTooOld()) {
    await showError('old-android');
    return;
  }
  try {
    const result = await authorization.get(request.value);
    if (result.reauthRequired) {
      await navigateTo(loginPath());
      return;
    }
    await auth.refresh();
    if (accountChanged.value) return;
    const user = auth.user.value;
    if (user === null || auth.csrfToken.value === null) {
      await showError('unavailable');
      return;
    }
    shown.value = {
      userId: user.id,
      name: user.name,
      email: user.email,
    };
    view.value = result;
    state.value = 'ready';
  } catch (failure) {
    await fail(failure);
  }
}

async function decide(decision: NativeDecision): Promise<void> {
  const account = shown.value;
  if (pending.value || request.value === null || account === null) return;
  pending.value = true;
  signOutFailed.value = false;
  try {
    await auth.refresh();
    if (accountChanged.value) {
      pending.value = false;
      return;
    }
    const csrfToken = auth.csrfToken.value;
    if (auth.user.value?.id !== account.userId || csrfToken === null) {
      throw new NativeAuthorizationFailure(
        auth.authState.value === 'anonymous'
          ? 'session-required'
          : 'unavailable',
      );
    }
    const result = await authorization.decide(
      request.value,
      decision,
      csrfToken,
    );
    state.value = 'returning';
    await navigateTo(result.redirectTo, { external: true });
  } catch (failure) {
    pending.value = false;
    if (
      failure instanceof NativeAuthorizationFailure
      && failure.kind === 'csrf-rejected'
    ) {
      await load();
      return;
    }
    await fail(failure);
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
    class="mx-auto my-16 w-[calc(100%-2rem)] max-w-[32rem]
      rounded-[var(--radius-card)] border border-border bg-card p-6
      sm:p-8"
    data-testid="authorize-app-page"
  >
    <h1
      class="text-2xl font-extrabold tracking-[-0.02em]"
      data-page-title
    >
      {{ copy.title }}
    </h1>
    <p
      v-if="state === 'loading'"
      class="mt-8 text-base text-muted-foreground"
      role="status"
    >
      {{ copy.loading }}
    </p>
    <p
      v-else-if="state === 'returning'"
      class="mt-8 text-base text-muted-foreground"
      data-testid="authorize-app-returning"
      role="status"
    >
      {{ copy.returning }}
    </p>
    <StatusBanner
      v-else-if="errorText"
      ref="errorSummary"
      class="mt-6"
      kind="error"
      testid="authorize-app-error"
    >
      {{ errorText }}
    </StatusBanner>
    <Button
      v-if="state === 'rate-limited' || state === 'unavailable'"
      class="mt-6 pointer-coarse:min-h-11"
      data-testid="authorize-app-retry"
      type="button"
      @click="load"
    >
      {{ copy.retry }}
    </Button>
    <form
      v-if="state === 'ready' && view && shown"
      class="mt-4 grid gap-6"
      data-testid="authorize-app-form"
      novalidate
      @submit.prevent="decide('approve')"
    >
      <p class="text-base text-muted-foreground">
        {{ copy.lead[view.purpose] }}
      </p>
      <dl
        class="border-y border-hairline py-4 [overflow-wrap:anywhere]"
        data-testid="authorize-app-account"
      >
        <dt class="text-xs text-muted-foreground">
          {{ copy.account }}
        </dt>
        <dd
          v-if="shown.name"
          class="mt-1 font-medium"
        >
          <bdi>{{ shown.name }}</bdi>
        </dd>
        <dd
          :class="shown.name
            ? 'text-sm text-muted-foreground'
            : 'mt-1 font-medium'"
        >
          <bdi>{{ shown.email }}</bdi>
        </dd>
      </dl>
      <StatusBanner
        v-if="signOutFailed"
        kind="error"
        testid="authorize-app-sign-out-error"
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
          data-testid="authorize-app-other-account"
          :disabled="pending || accountChanged"
          type="button"
          variant="outline"
          @click="useAnotherAccount"
        >
          {{ copy.otherAccount }}
        </Button>
        <Button
          class="pointer-coarse:min-h-11"
          data-decision="deny"
          :disabled="pending || accountChanged"
          type="button"
          variant="ghost"
          @click="decide('deny')"
        >
          {{ copy.cancel }}
        </Button>
      </div>
    </form>
  </main>
</template>
