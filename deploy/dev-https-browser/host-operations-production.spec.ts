import {
  expect,
  test,
  type Browser,
  type BrowserContext,
  type Page,
} from '@playwright/test';
import {
  MODE,
  ORIGIN,
  WAIT_RESPONSE_MS,
  WAIT_NAVIGATION_MS,
  type Phase,
  type Challenge,
  type ProofRequest,
  stage,
  readRequest,
  nextChallenge,
  reply,
  accountFields,
  newContext,
  hydrated,
  visit,
  probe,
  expectStatus,
} from './host-operations-channel';
import {
  CLEANUP_BUDGET_MS,
  FACTOR_REMAINS,
  matchesProofIdentity,
  PHASE_BUDGET_MS,
  PROOF_IDENTITY_FIELD,
  PROOF_IDENTITY_VALUE,
  retryUntil,
  settlesBy,
  withDeadline,
} from './host-operations-guards';
import {
  codeForStep,
  stepAt,
  systemClock,
  TOTP_PERIOD_SECONDS,
} from './totp-fixture';

const PASS_COOKIE = '__Host-view-pass';
const GATE_MARKER = 'id="public-gate"';
const MAINTENANCE_MARKER = 'aboutme:maintenance';
const CLEANUP_PAUSE_MS = 30_000;

async function anonymousPage(context: BrowserContext): Promise<Page> {
  const page = await context.newPage();
  await visit(page, '/privacy');
  return page;
}

async function proveMaintenance(browser: Browser): Promise<void> {
  const context = await newContext(browser);
  try {
    const response = await context.request.get(`${ORIGIN}/`, {
      maxRedirects: 0,
    });
    if (
      response.status() !== 503 ||
      !(await response.text()).includes(MAINTENANCE_MARKER)
    ) {
      throw new Error(
        'public origin does not serve the marked maintenance page',
      );
    }
  } finally {
    await context.close();
  }
}

async function proveReadiness(
  browser: Browser,
  extra: readonly string[],
): Promise<void> {
  const context = await newContext(browser);
  try {
    const page = await anonymousPage(context);
    for (const path of ['/readyz', '/', ...extra])
      await expectStatus(page, path, 200);
  } finally {
    await context.close();
  }
}

interface TotpWitness {
  secret: string;
  enrolledBeforeSwitch: boolean;
  lastStep: number;
}

async function freshCode(page: Page, witness: TotpWitness): Promise<string> {
  const waitMs =
    ((witness.lastStep + 1) * TOTP_PERIOD_SECONDS - Date.now() / 1000) * 1000;
  if (waitMs > 0) await page.waitForTimeout(Math.ceil(waitMs) + 500);
  witness.lastStep = stepAt(systemClock().nowSeconds());
  return codeForStep(witness.secret, witness.lastStep);
}

async function passwordSignIn(page: Page): Promise<number> {
  const [email, password] = await accountFields([
    'ABOUTME_TEST_EMAIL',
    'ABOUTME_TEST_PASSWORD',
  ]);
  await visit(page, '/login');
  await page.locator('#login-email').fill(email as string);
  await page.locator('#login-password').fill(password as string);
  const response = page.waitForResponse(
    (candidate) => candidate.url() === `${ORIGIN}/api/v1/auth/password/login`,
    { timeout: WAIT_RESPONSE_MS },
  );
  await page.getByTestId('login-form').locator('button[type="submit"]').click();
  const status = (await response).status();
  await page.waitForURL(
    (url) => url.origin === ORIGIN && url.pathname !== '/login',
    { timeout: WAIT_NAVIGATION_MS },
  );
  return status;
}

async function totpSignIn(page: Page, witness: TotpWitness): Promise<void> {
  if ((await passwordSignIn(page)) !== 202)
    throw new Error('sign-in did not ask for a second factor');
  await hydrated(page);
  const response = page.waitForResponse(
    (candidate) =>
      candidate.url() === `${ORIGIN}/api/v1/auth/second-factor/totp/verify`,
    { timeout: WAIT_RESPONSE_MS },
  );
  await page
    .locator('#second-factor-totp-code')
    .fill(await freshCode(page, witness));
  await page
    .getByTestId('second-factor-totp-form')
    .locator('button[type="submit"]')
    .click();
  if ((await response).status() !== 204)
    throw new Error('authenticator code was rejected');
  await page.waitForURL(
    (url) => url.origin === ORIGIN && url.pathname !== '/login/second-factor',
    { timeout: WAIT_NAVIGATION_MS },
  );
  await expectStatus(page, '/api/v1/me', 200);
}

async function signOut(page: Page): Promise<void> {
  await visit(page, '/app/settings/sessions');
  await page.getByRole('button', { name: 'Log out', exact: true }).click();
  await page.waitForURL(`${ORIGIN}/login`, { timeout: WAIT_NAVIGATION_MS });
}

interface FactorState {
  readonly data?: {
    readonly enrolled?: boolean;
    readonly totpEnabled?: boolean;
  };
}

async function factorState(
  page: Page,
): Promise<NonNullable<FactorState['data']>> {
  const response = await probe(page, '/api/v1/me/second-factor');
  const data = (JSON.parse(response.body) as FactorState).data;
  if (response.status !== 200 || data === undefined)
    throw new Error('factor state read failed');
  return data;
}

async function requireProofAccount(page: Page, slug: string): Promise<void> {
  const [expectedEmail] = await accountFields(['ABOUTME_TEST_EMAIL']);
  const me = JSON.parse((await probe(page, '/api/v1/me')).body) as {
    data?: { user?: { email?: string } };
  };
  const resumes = JSON.parse((await probe(page, '/api/v1/resumes')).body) as {
    data?: ReadonlyArray<{ slug: string | null }>;
  };
  const matches = matchesProofIdentity({
    signedInEmail: me.data?.user?.email,
    expectedEmail,
    ownedSlugs: (resumes.data ?? []).map((resume) => resume.slug),
    slug,
  });
  if (!matches) {
    await signOut(page);
    throw new Error('the signed-in account is not the proof identity');
  }
}

async function enrollTotp(
  browser: Browser,
  witness: TotpWitness,
  slug: string,
): Promise<void> {
  const context = await newContext(browser);
  try {
    const page = await context.newPage();
    if ((await passwordSignIn(page)) !== 204) {
      throw new Error('account already has a second factor');
    }
    await visit(page, '/app/settings/sessions');
    await requireProofAccount(page, slug);
    if ((await factorState(page)).enrolled !== false) {
      throw new Error('account already has a second factor');
    }
    await page.getByTestId('totp-setup-start').click();
    await expect(page.getByTestId('totp-setup-dialog')).toBeVisible();
    const grouped = (await page.getByTestId('totp-secret').textContent()) ?? '';
    const secret = grouped.replace(/\s+/gu, '');
    if (!/^[A-Z2-7]{32}$/u.test(secret))
      throw new Error('setup secret is malformed');
    witness.secret = secret;
    const completed = page.waitForResponse(
      (candidate) =>
        candidate.url() ===
          `${ORIGIN}/api/v1/me/second-factor/totp/enrollment` &&
        candidate.request().method() === 'PUT',
      { timeout: WAIT_RESPONSE_MS },
    );
    await page.locator('#totp-code').fill(await freshCode(page, witness));
    await page.getByTestId('totp-code-submit').click();
    if ((await completed).status() !== 200)
      throw new Error('enrollment was rejected');
    await page.getByTestId('recovery-reveal-close').click();
    await signOut(page);
  } finally {
    await context.close();
  }
}

async function proveTotpSignIn(
  browser: Browser,
  witness: TotpWitness,
): Promise<void> {
  const context = await newContext(browser);
  try {
    const page = await context.newPage();
    await totpSignIn(page, witness);
    await signOut(page);
  } finally {
    await context.close();
  }
}

async function proveTotp(
  browser: Browser,
  request: ProofRequest,
  witness: TotpWitness,
  phase: Exclude<Phase, 'maintenance' | 'finish'>,
): Promise<void> {
  if (phase === 'prepared') {
    if (witness.secret === '') await enrollTotp(browser, witness, request.slug);
    await proveTotpSignIn(browser, witness);
    witness.enrolledBeforeSwitch = true;
    return;
  }
  await proveReadiness(browser, [`/api/v1/public/resumes/${request.slug}`]);
  if (!witness.enrolledBeforeSwitch) {
    if (!request.replacementWitness)
      throw new Error('no factor from before the switch');
    if (witness.secret === '') await enrollTotp(browser, witness, request.slug);
  }
  await proveTotpSignIn(browser, witness);
}

async function removeTotp(
  browser: Browser,
  witness: TotpWitness,
): Promise<void> {
  if (witness.secret === '') return;
  const context = await newContext(browser);
  try {
    if ((await context.request.get(`${ORIGIN}/readyz`)).status() !== 200)
      throw new Error('the site is not serving');
    const page = await context.newPage();
    const status = await passwordSignIn(page);
    if (status === 204) return;
    await context.clearCookies();
    await totpSignIn(page, witness);
    await visit(page, '/app/settings/sessions');
    const removed = await page.evaluate(async () => {
      const me = await fetch('/api/v1/me', {
        cache: 'no-store',
        credentials: 'include',
      });
      const body = (await me.json()) as { data?: { csrfToken?: string } };
      const response = await fetch('/api/v1/me/second-factor/totp', {
        credentials: 'include',
        headers: { 'X-CSRF-Token': body.data?.csrfToken ?? '' },
        method: 'DELETE',
      });
      return response.status;
    });
    if (removed !== 204 || (await factorState(page)).totpEnabled !== false) {
      throw new Error('the proof factor was not removed');
    }
    await signOut(page);
  } finally {
    await context.close();
  }
}

interface Pass {
  readonly value: string;
  readonly resumeId: string;
  readonly epoch: number;
  readonly expiresAt: number;
}

function decodePass(value: string): Pass {
  const bytes = Buffer.from(value, 'base64url');
  if (value.includes('.') || bytes.length !== 60)
    throw new Error('pass cookie is malformed');
  return {
    value,
    resumeId: bytes.subarray(0, 16).toString('hex'),
    epoch: bytes.readInt32BE(16),
    expiresAt: Number(bytes.readBigInt64BE(20)) * 1000,
  };
}

type ProviderState = Awaited<ReturnType<BrowserContext['cookies']>>;

interface PassWitness {
  pass?: Pass;
  providerCookies: ProviderState;
}

async function submitProvider(page: Page, slug: string): Promise<void> {
  const [provider, username, password] = await accountFields([
    'PROVIDER',
    'PROVIDER_USERNAME',
    'PROVIDER_PASSWORD',
  ]);
  if (provider !== 'google' && provider !== 'linkedin')
    throw new Error('unknown provider');
  const returned = async (): Promise<boolean> => {
    const url = new URL(page.url());
    return (
      url.origin === ORIGIN &&
      url.pathname === `/${slug}` &&
      (await page.context().cookies(ORIGIN)).some(
        (cookie) => cookie.name === PASS_COOKIE,
      )
    );
  };
  const google = provider === 'google';
  const userField = page.locator(google ? 'input[type="email"]' : '#username');
  const secretField = page.locator(
    google ? 'input[type="password"]:visible' : '#password',
  );
  await expect
    .poll(async () => (await returned()) || (await userField.isVisible()), {
      timeout: WAIT_NAVIGATION_MS,
    })
    .toBe(true);
  if (await returned()) return;
  await userField.fill(username as string);
  if (google) await userField.press('Enter');
  await secretField.fill(password as string, { timeout: WAIT_RESPONSE_MS });
  await secretField.press('Enter');
  await expect.poll(returned, { timeout: WAIT_NAVIGATION_MS }).toBe(true);
}

async function mintPass(context: BrowserContext, slug: string): Promise<Pass> {
  const [provider] = await accountFields(['PROVIDER']);
  const page = await context.newPage();
  await page.goto(`/${slug}`, { timeout: WAIT_NAVIGATION_MS });
  await page.locator(`a[href^="/api/v1/auth/${provider}/start"]`).click();
  await submitProvider(page, slug);
  if (new URL(page.url()).search !== '')
    throw new Error('provider sign-in did not finish');
  const cookie = (await context.cookies(ORIGIN)).find(
    (item) => item.name === PASS_COOKIE,
  );
  await page.close();
  if (cookie === undefined) throw new Error('no pass was issued');
  return decodePass(cookie.value);
}

const protectedReads = (
  slug: string,
): ReadonlyArray<readonly [string, string]> => [
  [`/api/v1/public/resumes/${slug}`, 'GET'],
  [`/api/v1/public/resumes/${slug}/photo`, 'GET'],
  [`/api/v1/public/resumes/${slug}/pdf`, 'GET'],
  [`/api/v1/live/${slug}`, 'GET'],
  [`/api/v1/public/resumes/${slug}/views/start`, 'POST'],
];

async function proveGated(page: Page, slug: string): Promise<void> {
  for (const path of [`/${slug}`, `/${slug}/projects`]) {
    const response = await probe(page, path);
    if (response.status !== 200 || !response.body.includes(GATE_MARKER)) {
      throw new Error('a page was not gated');
    }
  }
  for (const [path, method] of protectedReads(slug)) {
    if ((await probe(page, path, method)).status !== 404) {
      throw new Error('a protected read answered without a pass');
    }
  }
}

async function proveAdmitted(page: Page, slug: string): Promise<void> {
  const html = await probe(page, `/${slug}`);
  const projects = await probe(page, `/${slug}/projects`);
  if (
    html.status !== 200 ||
    html.body.includes(GATE_MARKER) ||
    (projects.status !== 200 && projects.status !== 404) ||
    projects.body.includes(GATE_MARKER)
  ) {
    throw new Error('the pass did not open a page');
  }
  for (const [path, method] of protectedReads(slug)) {
    if ((await probe(page, path, method)).status !== 200) {
      throw new Error('the pass did not open a protected read');
    }
  }
}

async function proveExceptions(
  anonymous: Page,
  admitted: Page,
  slug: string,
): Promise<void> {
  const card = `/api/v1/public/resumes/${slug}/og.png`;
  const without = (await probe(anonymous, card)).status;
  if (
    (without !== 200 && without !== 404) ||
    (await probe(admitted, card)).status !== without
  ) {
    throw new Error('the preview card changed with the pass');
  }
  await expectStatus(anonymous, `/${slug}.md`, 404);
  const sitemap = await probe(anonymous, '/sitemap.xml');
  const llms = await probe(anonymous, '/llms.txt');
  if (
    sitemap.status !== 200 ||
    llms.status !== 200 ||
    sitemap.body.includes(`<loc>${ORIGIN}/${slug}</loc>`) ||
    llms.body.includes(`(${ORIGIN}/${slug}.md)`)
  ) {
    throw new Error('a gated resume is listed for discovery');
  }
}

async function requireUnexpired(page: Page, pass: Pass): Promise<void> {
  const now = Date.parse((await probe(page, '/readyz')).date);
  if (!Number.isFinite(now) || pass.expiresAt - now < 60_000) {
    throw new Error('the old pass is too close to expiry');
  }
}

async function proveViewPass(
  browser: Browser,
  slug: string,
  witness: PassWitness,
  phase: Exclude<Phase, 'maintenance' | 'finish'>,
): Promise<void> {
  if (phase === 'retired')
    throw new Error('view-pass rotation has no retired phase');
  const contexts: BrowserContext[] = [];
  const context = async (): Promise<BrowserContext> => {
    const created = await newContext(browser);
    contexts.push(created);
    return created;
  };
  try {
    const anonymous = await anonymousPage(await context());
    const signing = await context();
    if (phase === 'prepared') {
      await proveGated(anonymous, slug);
      const pass = await mintPass(signing, slug);
      const admitted = await anonymousPage(signing);
      await proveAdmitted(admitted, slug);
      await proveExceptions(anonymous, admitted, slug);
      witness.pass = pass;
      witness.providerCookies = (await signing.cookies()).filter(
        (cookie) => !cookie.domain.endsWith('aboutme.vn'),
      );
      return;
    }
    const old = witness.pass;
    if (old === undefined) throw new Error('no pass from before the switch');
    for (const path of ['/readyz', '/'])
      await expectStatus(anonymous, path, 200);
    await requireUnexpired(anonymous, old);
    await signing.addCookies(witness.providerCookies);
    const fresh = await mintPass(signing, slug);
    if (
      fresh.resumeId !== old.resumeId ||
      fresh.epoch !== old.epoch ||
      fresh.value === old.value
    ) {
      throw new Error('the fresh pass is not comparable with the old pass');
    }
    const replay = await context();
    await replay.addCookies([
      {
        httpOnly: true,
        name: PASS_COOKIE,
        sameSite: 'Lax',
        secure: true,
        url: ORIGIN,
        value: old.value,
      },
    ]);
    await proveGated(await anonymousPage(replay), slug);
    await proveGated(anonymous, slug);
    const admitted = await anonymousPage(signing);
    await proveAdmitted(admitted, slug);
    await proveExceptions(anonymous, admitted, slug);
    await requireUnexpired(anonymous, old);
  } finally {
    for (const created of contexts) await created.close();
  }
}

test('proves a key rotation from outside the host', async ({ browser }) => {
  test.skip(!MODE.startsWith('hostops-prod-'), 'rotation proof modes only');

  stage('start');
  const request = await readRequest();
  const totp = MODE === 'hostops-prod-totp';
  const totpWitness: TotpWitness = {
    secret: '',
    enrolledBeforeSwitch: false,
    lastStep: -1,
  };
  const passWitness: PassWitness = { providerCookies: [] };
  const seen = new Set<string>();
  const deadline = Date.now() + PHASE_BUDGET_MS;
  const [marker] = await accountFields([PROOF_IDENTITY_FIELD]);
  if (marker !== PROOF_IDENTITY_VALUE)
    throw new Error(
      'the account file does not mark a disposable proof identity',
    );
  const failures: string[] = [];
  let finish: Challenge | null = null;
  let cleaned = true;
  let phaseWork: Promise<void> = Promise.resolve();

  try {
    for (;;) {
      const challenge = await nextChallenge(request, seen, deadline);
      if (challenge === null) {
        failures.push('deadline');
        break;
      }
      const { phase } = challenge;
      if (phase === 'finish') {
        finish = challenge;
        break;
      }
      stage(`phase-${phase}`);
      try {
        phaseWork =
          phase === 'maintenance'
            ? proveMaintenance(browser)
            : totp
              ? proveTotp(browser, request, totpWitness, phase)
              : proveViewPass(browser, request.slug, passWitness, phase);
        await withDeadline(phaseWork, deadline);
        await reply(challenge, 'pass');
      } catch {
        stage(`fail-at-${phase}`);
        failures.push(phase);
        await reply(challenge, 'fail');
      }
    }
  } catch {
    stage('fail-at-channel');
    failures.push('channel');
  } finally {
    stage('cleanup');
    if (totp) {
      const end = Date.now() + CLEANUP_BUDGET_MS;
      const settled = await settlesBy(phaseWork, end);
      const removed = await retryUntil(
        () => withDeadline(removeTotp(browser, totpWitness), end),
        end,
        CLEANUP_PAUSE_MS,
      );
      cleaned = settled && removed;
    }
    if (!cleaned) stage('fail-factor-remains');
  }
  if (finish !== null) await reply(finish, cleaned ? 'pass' : 'fail');
  if (!cleaned) throw new Error(FACTOR_REMAINS);
  if (failures.length > 0) throw new Error('rotation proof did not pass');
});
