export const PROOF_IDENTITY_FIELD = 'ABOUTME_TEST_IDENTITY';
export const PROOF_IDENTITY_VALUE = 'disposable-proof-account';
export const PHASE_BUDGET_MS = 45 * 60_000;
export const CLEANUP_BUDGET_MS = 30 * 60_000;
export const TEST_TIMEOUT_MS = PHASE_BUDGET_MS + CLEANUP_BUDGET_MS + 5 * 60_000;
export const FACTOR_REMAINS =
  'the temporary factor remains on the proof account; follow the recovery steps in docs/runbooks/key-rotation-proofs.md';

export function matchesProofIdentity(identity: {
  readonly signedInEmail: string | undefined;
  readonly expectedEmail: string | undefined;
  readonly ownedSlugs: readonly (string | null)[];
  readonly slug: string;
}): boolean {
  return (
    typeof identity.signedInEmail === 'string' &&
    identity.signedInEmail === identity.expectedEmail &&
    identity.ownedSlugs.includes(identity.slug)
  );
}

export async function withDeadline<T>(
  work: Promise<T>,
  deadline: number,
): Promise<T> {
  let timer: ReturnType<typeof setTimeout> | undefined;
  const expired = new Promise<never>((_, reject) => {
    timer = setTimeout(
      () => reject(new Error('deadline reached')),
      Math.max(0, deadline - Date.now()),
    );
  });
  try {
    return await Promise.race([work, expired]);
  } finally {
    clearTimeout(timer);
  }
}

export async function settlesBy(
  work: Promise<unknown>,
  deadline: number,
): Promise<boolean> {
  const settled = work.then(
    () => true,
    () => true,
  );
  return withDeadline(settled, deadline).catch(() => false);
}

export interface Clock {
  readonly now: () => number;
  readonly sleep: (ms: number) => Promise<void>;
}

const systemClock: Clock = {
  now: () => Date.now(),
  sleep: (ms) => new Promise((resolve) => setTimeout(resolve, ms)),
};

export async function retryUntil(
  attempt: () => Promise<void>,
  end: number,
  pauseMs: number,
  clock: Clock = systemClock,
): Promise<boolean> {
  do {
    try {
      await attempt();
      return true;
    } catch {
      await clock.sleep(pauseMs);
    }
  } while (clock.now() < end);
  return false;
}
