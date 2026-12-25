import type { UseAuthReturn } from './useAuth';

export type WriterAuth = Pick<
  UseAuthReturn,
  'user' | 'csrfToken' | 'authState' | 'refresh' | 'recheckAccount'
>;

export type UnsentReason = 'account-changed' | 'session-lost' | 'unsettled';

export async function isPinnedAccount(
  auth: Pick<UseAuthReturn, 'recheckAccount'>,
): Promise<boolean> {
  const recheck = auth.recheckAccount();
  return recheck === null || await recheck;
}

export async function pinnedOwner(
  auth: Pick<UseAuthReturn, 'recheckAccount' | 'user'>,
): Promise<string | null> {
  return await isPinnedAccount(auth) ? auth.user.value?.id ?? null : null;
}

function lostReason(auth: WriterAuth, ownerId: string): UnsentReason | null {
  const userId = auth.user.value?.id;
  if (userId !== undefined && userId !== ownerId) return 'account-changed';
  return auth.authState.value === 'anonymous' ? 'session-lost' : null;
}

function tokenFor(
  auth: WriterAuth,
  ownerId: string,
): { readonly token: string } | { readonly reason: UnsentReason } {
  const reason = lostReason(auth, ownerId);
  if (reason !== null) return { reason };
  const token = auth.csrfToken.value;
  return token === null || auth.authState.value !== 'authenticated'
    ? { reason: 'unsettled' }
    : { token };
}

export async function sendPinned<R, L>(
  auth: WriterAuth,
  ownerId: string,
  send: (csrfToken: string) => Promise<R>,
  outcome: {
    readonly rejected: (result: R) => boolean;
    readonly unsent: (reason: UnsentReason) => L;
  },
): Promise<R | L> {
  const recheck = auth.recheckAccount();
  if (recheck !== null && !(await recheck)) {
    return outcome.unsent('account-changed');
  }
  for (let retried = false; ; retried = true) {
    const ready = tokenFor(auth, ownerId);
    if ('reason' in ready) return outcome.unsent(ready.reason);
    const result = await send(ready.token);
    const lost = lostReason(auth, ownerId);
    if (lost !== null) return outcome.unsent(lost);
    if (retried || !outcome.rejected(result)) return result;
    try {
      await auth.refresh();
    } catch {
      return result;
    }
  }
}

export function sendOwnerWrite<R extends { readonly kind: string }>(
  auth: WriterAuth,
  ownerId: string,
  send: (csrfToken: string) => Promise<R>,
): Promise<R | { readonly kind: 'failed' | 'session-lost' }> {
  return sendPinned(auth, ownerId, send, {
    rejected: (result) => result.kind === 'csrf-rejected',
    unsent: (reason) => ({
      kind: reason === 'unsettled' ? 'failed' : 'session-lost',
    }),
  });
}
