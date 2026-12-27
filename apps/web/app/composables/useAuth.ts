import { nextTick, type ComputedRef, type Ref } from 'vue';
import type { Router } from 'vue-router';
import {
  isLocale,
  localeCookie,
  type Locale,
  writeLocaleCookie,
} from '@/i18n/locale';
import { holdsUnsavedWork } from './useUnsavedNavigationGuard';

export type AuthProvider = 'google' | 'github' | 'linkedin';

export interface AuthIdentity {
  id: string;
  provider: AuthProvider;
  createdAt: string;
}

export interface AuthUser {
  id: string;
  email: string;
  name: string | null;
  avatarKey: string | null;
  hasPassword: boolean;
}

interface MeEnvelope {
  data: {
    user: AuthUser;
    csrfToken: string;
    identities: AuthIdentity[];
  };
}

interface MutateOptions {
  method: 'POST' | 'PUT' | 'DELETE';
  body?: Record<string, unknown>;
  query?: Record<string, string>;
  onStatus?: (status: number) => void;
}

export interface UseAuthReturn {
  user: ComputedRef<AuthUser | null>;
  csrfToken: ComputedRef<string | null>;
  identities: ComputedRef<AuthIdentity[]>;
  authState: ComputedRef<AuthState>;
  retryAfterMs: ComputedRef<number | null>;
  refresh: () => Promise<void>;
  recheckAccount: () => Promise<boolean> | null;
  logout: () => Promise<void>;
  mutate: <T = void>(url: string, options: MutateOptions) => Promise<T>;
}

export type AuthState = 'loading' | 'authenticated' | 'anonymous' | 'error';

export type SessionChange
  = 'account_changed' | 'account_unknown' | 'session_ended';

export class SessionChangedError extends Error {
  readonly kind: SessionChange;

  constructor(kind: SessionChange) {
    super(`write not sent: ${kind}`);
    this.name = 'SessionChangedError';
    this.kind = kind;
  }
}

const ME_KEY = 'aboutme-me';
const ACCOUNT_CHANGED_KEY = 'aboutme.accountChanged';

function markAccountChanged(changed: boolean): void {
  try {
    if (changed) sessionStorage.setItem(ACCOUNT_CHANGED_KEY, '1');
    else sessionStorage.removeItem(ACCOUNT_CHANGED_KEY);
  } catch {
    return;
  }
}

export function takeAccountChangedNotice(): boolean {
  try {
    const found = sessionStorage.getItem(ACCOUNT_CHANGED_KEY) !== null;
    sessionStorage.removeItem(ACCOUNT_CHANGED_KEY);
    return found;
  } catch {
    return false;
  }
}

let accountRead: Promise<void> | null = null;

export function reloadForAccount(): void {
  reloadNuxtApp({ force: true });
}

function useAccountState() {
  const pinned = useState<string | null>('aboutme-account-pin', () => null);
  const seen = useState<string | null>('aboutme-account-seen', () => null);
  const changed = computed(
    () => Boolean(pinned.value) && seen.value !== pinned.value,
  );
  const held = useState('aboutme-account-held', () => false);
  const pinnedEmail = useState<string | null>(
    'aboutme-account-pin-email', () => null);
  const seenEmail = useState<string | null>(
    'aboutme-account-seen-email', () => null);

  function observe(user: Pick<AuthUser, 'id' | 'email'> | null): void {
    seenEmail.value = user?.email ?? null;
    if (user === null) return;
    const { id: userId } = user;
    pinned.value ||= userId;
    if (userId === pinned.value) pinnedEmail.value = seenEmail.value;
    if (seen.value === userId) return;
    const first = !seen.value;
    seen.value = userId;
    if (userId !== pinned.value) {
      markAccountChanged(true);
      queueMicrotask(() => {
        if (!changed.value) return;
        held.value = holdsUnsavedWork();
        if (!held.value) reloadForAccount();
      });
    } else if (!first) {
      markAccountChanged(false);
    }
  }

  function forget(): void {
    pinned.value = null;
    seen.value = null;
    pinnedEmail.value = null;
    seenEmail.value = null;
    markAccountChanged(false);
  }

  return {
    pinned, changed, held, pinnedEmail, seenEmail, observe, forget,
  };
}

export function useAccountChanged(): ComputedRef<boolean> {
  return useAccountState().changed;
}

export function useAccountHeldWork(): Ref<boolean> {
  return useAccountState().held;
}

export interface AccountNames {
  readonly own: string | null;
  readonly other: string | null;
  readonly current: string | null;
}

export function useAccountNames(): ComputedRef<AccountNames> {
  const { changed, pinnedEmail, seenEmail } = useAccountState();
  return computed(() => ({
    own: pinnedEmail.value,
    other: changed.value ? seenEmail.value : null,
    current: seenEmail.value,
  }));
}

export function useAccountRefusals(): Ref<number> {
  return useState('aboutme-account-refusals', () => 0);
}

export function adoptOnAppEntry(): Promise<void> | null {
  return useAccountState().pinned.value ? adoptSignIn() : null;
}

export async function adoptSignIn(): Promise<void> {
  const account = useAccountState();
  clearNuxtData(ME_KEY);
  account.forget();
  await refreshNuxtData(ME_KEY);
}

function csrfHeaders(
  csrfToken: string | null,
  hasJSONBody = false,
): HeadersInit {
  const headers: Record<string, string> = {
    'X-CSRF-Token': csrfToken ?? '',
  };
  if (hasJSONBody) headers['Content-Type'] = 'application/json';
  return headers;
}

function hasErrorCode(error: unknown, code: string): boolean {
  const actual = (error as { data?: { error?: { code?: string } } })?.data
    ?.error?.code;
  return actual === code;
}

function isRecoveredMeEnvelope(
  value: unknown,
  userId: string,
): value is MeEnvelope {
  if (typeof value !== 'object' || value === null) return false;
  const data = (value as { data?: unknown }).data;
  if (typeof data !== 'object' || data === null) return false;
  const recovered = data as { csrfToken?: unknown; user?: unknown };
  if (typeof recovered.user !== 'object' || recovered.user === null) {
    return false;
  }
  return (recovered.user as { id?: unknown }).id === userId
    && typeof recovered.csrfToken === 'string'
    && recovered.csrfToken !== '';
}

function retryAfterMsOf(error: unknown): number | null {
  const value = (error as { response?: { headers?: Headers } } | null)
    ?.response?.headers?.get?.('Retry-After') ?? null;
  if (value === null || !/^[0-9]+$/.test(value)) return null;
  const seconds = Number(value);
  return Number.isSafeInteger(seconds) ? seconds * 1_000 : null;
}

function readLocaleCookie(): Locale | undefined {
  const prefix = `${localeCookie}=`;
  const value = document.cookie
    .split('; ')
    .find((entry) => entry.startsWith(prefix))
    ?.slice(prefix.length);
  return isLocale(value) ? value : undefined;
}

// Chromium hides Clear-Site-Data from page scripts, so restore the cookie.
function restoreLocaleCookie(chosen: Locale): void {
  if (readLocaleCookie() !== undefined) return;
  const state = useState<Locale | undefined>(localeCookie);
  const value = isLocale(state.value) ? state.value : chosen;
  writeLocaleCookie(value);
}

export async function leaveEndedSession(router: Router): Promise<void> {
  if (import.meta.client) {
    router.options.history.destroy();
    try {
      sessionStorage.removeItem('vue-router:scroll');
    } catch {
      await navigateTo('/login', { external: true });
      return;
    }
  }
  await navigateTo('/login', { external: true });
}

export function useAuth(): UseAuthReturn {
  const router = useRouter();
  const account = useAccountState();
  const refusals = useAccountRefusals();
  const {
    data,
    error,
    status,
    refresh: refreshMe,
  } = useFetch<MeEnvelope>('/api/v1/me', {
    key: ME_KEY,
    credentials: 'include',
    server: false,
    // ofetch retries a failed GET by default; the caller owns the schedule.
    retry: 0,
  });

  const user = computed(() => data.value?.data?.user ?? null);
  const readToken = computed(() => data.value?.data?.csrfToken ?? null);
  watch(user, account.observe, { immediate: true, flush: 'sync' });
  const csrfToken = computed(() => (
    account.pinned.value
    && !account.changed.value
    && user.value?.id === account.pinned.value
      ? readToken.value
      : null
  ));
  const identities = computed(() => data.value?.data?.identities ?? []);
  const authState = computed<AuthState>(() => {
    if (status.value === 'idle' || status.value === 'pending') return 'loading';
    if ((error.value as { statusCode?: number } | null)?.statusCode === 401) {
      return 'anonymous';
    }
    if (error.value) return 'error';
    if (data.value === null || data.value === undefined) return 'anonymous';
    return data.value?.data?.user === undefined ? 'error' : 'authenticated';
  });
  const retryAfterMs = computed(() => retryAfterMsOf(error.value));

  let refreshing: Promise<void> | null = null;

  async function refresh(): Promise<void> {
    if (refreshing === null) {
      refreshing = refreshMe().then(async () => {
        await nextTick();
        account.observe(user.value);
        const currentUserId = user.value?.id;
        if (
          authState.value !== 'authenticated'
          || currentUserId === undefined
          || readToken.value !== null
        ) return;
        const recovered = await $fetch<unknown>('/api/v1/me', {
          cache: 'no-store',
          credentials: 'include',
          retry: 0,
        });
        if (isRecoveredMeEnvelope(recovered, currentUserId)) {
          data.value = recovered;
        }
      }).finally(() => {
        refreshing = null;
      });
    }
    await refreshing;
  }

  function recheckAccount(): Promise<boolean> | null {
    account.observe(user.value);
    const owner = account.pinned.value;
    const missingToken = Boolean(owner) && readToken.value === null;
    if (!account.changed.value && !missingToken) return null;
    accountRead ??= refresh()
      .catch(() => {})
      .finally(() => {
        accountRead = null;
      });
    return accountRead.then(() => {
      if (account.changed.value) refusals.value += 1;
      return account.pinned.value === owner && !account.changed.value;
    });
  }

  async function mutate<T = void>(
    url: string,
    options: MutateOptions,
  ): Promise<T> {
    const { onStatus, ...request } = options;
    const recheck = recheckAccount();
    if (recheck !== null && !(await recheck)) {
      throw new SessionChangedError('account_changed');
    }
    const owner = account.pinned.value;
    if (!owner) throw new SessionChangedError('account_unknown');
    const attempt = (): Promise<T> => {
      const chosen = readLocaleCookie();
      return $fetch<T, string>(url, {
        ...request,
        credentials: 'include',
        headers: csrfHeaders(csrfToken.value, request.body !== undefined),
        onResponse: ({ response }) => {
          if (!response.ok) return;
          if (chosen !== undefined) restoreLocaleCookie(chosen);
          onStatus?.(response.status);
        },
      });
    };

    if (account.changed.value) {
      throw new SessionChangedError('account_changed');
    }
    try {
      return await attempt();
    } catch (error) {
      if (!hasErrorCode(error, 'csrf_rejected')) throw error;
      await refresh();
      if (account.changed.value) {
        throw new SessionChangedError('account_changed');
      }
      if (authState.value === 'anonymous') {
        await leaveEndedSession(router);
        throw new SessionChangedError('session_ended');
      }
      if (user.value?.id !== owner) throw error;
      return await attempt();
    }
  }

  async function logout(): Promise<void> {
    try {
      await mutate('/api/v1/auth/logout', { method: 'POST' });
    } catch (error) {
      if (
        !(error instanceof SessionChangedError)
        || error.kind === 'account_unknown'
      ) throw error;
      if (error.kind === 'account_changed' && holdsUnsavedWork()) {
        reloadForAccount();
      }
      return;
    }
    data.value = undefined;
    await leaveEndedSession(router);
  }

  return {
    user,
    csrfToken,
    identities,
    authState,
    retryAfterMs,
    refresh,
    recheckAccount,
    logout,
    mutate,
  };
}
