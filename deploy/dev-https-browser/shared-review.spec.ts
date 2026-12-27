import { writeFile } from 'node:fs/promises';
import {
  expect,
  type Browser,
  type BrowserContext,
  type ConsoleMessage,
  type Page,
} from '@playwright/test';
import { test } from './proof-runtime';

import { deleteRecordedResume, freshCSRF } from './editor-fixtures';
import {
  installExternalRequestFirewall,
  installExternalWebSocketFirewall,
  newDiagnosticCounters,
  pageDiagnosticsAttacher,
  pinEnglish,
  signInWithGoogle,
  waitForHydration,
  type DiagnosticCounters,
} from './harness-lib';
import { ALLOWED_ORIGIN, isExpectedAnonymousMeConsole } from './network-policy';
import { evidencePath } from './proof-paths';

const ORIGIN = ALLOWED_ORIGIN;
const SCHEMA_VERSION = '6';
const SEED_EMAIL = 'dev@aboutme.invalid';
const SEED_PASSWORD = 'aboutme-dev-password-1';
const REVIEWER_NAME = 'Proof Reviewer';
const OVERALL_NOTE = 'Proof overall note';
const SECTION_NOTE = 'Proof section note';
const ACTION_WAIT_MS = 20_000;
const LOAD_WAIT_MS = 30_000;

test.use({ actionTimeout: ACTION_WAIT_MS });

const steps = {
  published: false,
  followedLink: false,
  saved: false,
  counted: false,
  resolved: false,
  blocked: false,
  turnedOff: false,
  cleanup: false,
};
let createdID: string | undefined;
let blocksBefore: readonly string[] | undefined;
let currentStage = 'setup';
let counters: DiagnosticCounters = newDiagnosticCounters();

function stage(name: string): void {
  currentStage = name;
  console.log(`shared-review-stage:${name}`);
}

async function guard(context: BrowserContext): Promise<void> {
  await pinEnglish(context);
  await installExternalRequestFirewall(context, counters);
  await installExternalWebSocketFirewall(context, counters);
}

async function signInAsOwner(page: Page): Promise<void> {
  await page.goto('/login');
  await waitForHydration(page);
  await page.getByRole('textbox', { name: 'Email' }).fill(SEED_EMAIL);
  await page.getByRole('textbox', { name: 'Password', exact: true })
    .fill(SEED_PASSWORD);
  await page.getByRole('button', { name: 'Sign in' }).click();
  await page.waitForURL((url) =>
    url.origin === ORIGIN && url.pathname === '/app/resumes');
}

async function createResume(page: Page): Promise<string> {
  const token = await freshCSRF(page);
  const created = await page.evaluate(
    async ({ schemaVersion, token }) => {
      const response = await fetch('/api/v1/resumes', {
        body: JSON.stringify({
          title: `Shared review proof ${crypto.randomUUID()}`,
          document: {
            schemaVersion: Number(schemaVersion),
            personalDetails: { fullName: 'Proof Owner', details: [] },
            content: {
              work: {
                sectionType: 'work',
                iconKey: 'briefcase',
                entries: [{
                  id: crypto.randomUUID(),
                  jobTitle: 'Engineer',
                  employer: 'Example Corp',
                }],
              },
            },
            customization: {
              font: { family: 'inter', baseSizePx: 14 },
              colors: {
                primary: '#1a1a1a',
                text: '#1a1a1a',
                background: '#ffffff',
              },
              spacing: { sectionGap: 16, entryGap: 8, lineHeight: 1.4 },
              heading: { style: 'normal', showRule: false },
              layout: {
                columns: 1,
                sections: { main: ['work'], sidebar: [] },
              },
              sectionDisplay: {
                skill: { style: 'text' },
                language: { style: 'text' },
              },
              pageFormat: 'a4',
              dateFormat: 'MM/YYYY',
            },
          },
        }),
        cache: 'no-store',
        credentials: 'include',
        headers: {
          'Content-Type': 'application/json',
          'Idempotency-Key': crypto.randomUUID(),
          'X-CSRF-Token': token,
          'X-Resume-Schema-Version': schemaVersion,
        },
        method: 'POST',
      });
      const body = await response.json() as {
        data?: { id?: string };
      };
      return { status: response.status, id: body.data?.id };
    },
    { schemaVersion: SCHEMA_VERSION, token },
  );
  createdID = created.id;
  expect(created.status).toBe(201);
  if (created.id === undefined) throw new Error('create returned no id');
  return created.id;
}

async function blockIDs(page: Page): Promise<string[]> {
  return page.evaluate(async () => {
    const response = await fetch('/api/v1/review-blocks', {
      cache: 'no-store',
      credentials: 'include',
    });
    if (response.status !== 200) throw new Error('block list read failed');
    const body = await response.json() as { data: { id: string }[] };
    return body.data.map((block) => block.id);
  });
}

async function removeNewBlocks(
  page: Page,
  before: readonly string[],
): Promise<void> {
  const added = (await blockIDs(page)).filter((id) => !before.includes(id));
  const token = await freshCSRF(page);
  for (const id of added) {
    const status = await page.evaluate(async ({ id, token }) => (
      await fetch(`/api/v1/review-blocks/${encodeURIComponent(id)}`, {
        cache: 'no-store',
        credentials: 'include',
        headers: { 'X-CSRF-Token': token },
        method: 'DELETE',
      })
    ).status, { id, token });
    expect([204, 404]).toContain(status);
  }
}

async function publish(
  page: Page,
  resumeID: string,
  step: 'publish' | 'turn-off',
  change: (dialog: ReturnType<Page['getByRole']>) => Promise<void>,
): Promise<void> {
  stage(`${step}-editor`);
  const open = page.locator('[data-action="publish"]');
  await expect(open).toBeVisible({ timeout: LOAD_WAIT_MS });
  stage(`${step}-dialog`);
  await open.press('Enter');
  const dialog = page.getByRole('dialog');
  await expect(dialog).toBeVisible();
  stage(`${step}-options`);
  await change(dialog);
  stage(`${step}-submit`);
  const submit = dialog.locator('[data-action="publish-submit"]');
  await expect(submit).toBeEnabled();
  const [accepted] = await Promise.all([
    page.waitForResponse((response) =>
      response.request().method() === 'POST'
      && new URL(response.url()).pathname
      === `/api/v1/resumes/${resumeID}/publish`,
    { timeout: LOAD_WAIT_MS }),
    submit.press('Enter'),
  ]);
  stage(`${step}-status`);
  expect(accepted.status()).toBe(200);
  stage(`${step}-close`);
  await dialog.locator('[data-action="publish-close"]').first()
    .press('Enter');
  await expect(dialog).toBeHidden();
}

async function cleanUp(browser: Browser): Promise<void> {
  const cleanupCounters = newDiagnosticCounters();
  const context = await browser.newContext();
  try {
    await pinEnglish(context);
    await installExternalRequestFirewall(context, cleanupCounters);
    await installExternalWebSocketFirewall(context, cleanupCounters);
    const page = await context.newPage();
    await signInAsOwner(page);
    if (blocksBefore !== undefined) await removeNewBlocks(page, blocksBefore);
    if (createdID !== undefined) await deleteRecordedResume(page, createdID);
    expect(cleanupCounters.externalRequests).toBe(0);
  } finally {
    await context.close();
  }
}

test.afterEach(async ({ browser }, info) => {
  const passed = info.status === info.expectedStatus;
  const failedStage = currentStage;
  if (!passed) stage(`fail-${failedStage}`);
  info.setTimeout(info.timeout + 30_000);
  try {
    for (const context of browser.contexts()) await context.close();
    if (createdID !== undefined || blocksBefore !== undefined) {
      stage('cleanup');
      await cleanUp(browser);
      steps.cleanup = true;
    }
  } finally {
    if (!passed || !steps.cleanup) {
      await writeFile(
        evidencePath('shared-review-diagnostic.json'),
        `${JSON.stringify({ marker: `fail-${failedStage}` })}\n`,
        { flag: 'wx', mode: 0o600 },
      );
    }
  }
  if (!passed) return;
  await writeFile(
    evidencePath('shared-review-proof.json'),
    `${JSON.stringify({
      errors: {
        certificate: counters.certificateErrors,
        console: counters.consoleErrors,
        externalRequest: counters.externalRequests,
        page: counters.pageErrors,
      },
      origin: ORIGIN,
      scenario: 'shared-review',
      schemaVersion: 1,
      steps,
    })}\n`,
    { flag: 'wx', mode: 0o600 },
  );
});

test('proves feedback on a published resume', async ({
  browser,
  context,
  page,
}) => {
  test.setTimeout(240_000);
  counters = newDiagnosticCounters();
  const slug = `review-${crypto.randomUUID().slice(0, 8)}`;
  const reviewPath = `/app/review/${slug}`;
  let blocked = false;
  const hooks = {
    countConsoleError: (message: ConsoleMessage): boolean => {
      const { url } = message.location();
      if (isExpectedAnonymousMeConsole(message.text(), url)) return false;
      return !(blocked
        && message.text().includes('status of 404')
        && url === `${ORIGIN}/api/v1/review-targets/${slug}`);
    },
  };
  await guard(context);
  pageDiagnosticsAttacher(counters, hooks)(page);

  stage('owner-sign-in');
  await signInAsOwner(page);
  stage('block-list');
  blocksBefore = await blockIDs(page);
  stage('create-resume');
  const resumeID = await createResume(page);
  stage('open-editor');
  await page.goto(`/app/resumes/${resumeID}`);
  await waitForHydration(page);
  await publish(page, resumeID, 'publish', async (dialog) => {
    await dialog.locator('[data-action="publish-slug"]').fill(slug);
    await dialog.locator('[data-action="publish-live"]').press('Space');
    await expect(dialog.locator('[data-action="publish-feedback"]'))
      .toBeChecked();
  });
  steps.published = true;

  stage('public-page');
  const reviewerContext = await browser.newContext();
  await guard(reviewerContext);
  const reviewer = await reviewerContext.newPage();
  pageDiagnosticsAttacher(counters, hooks)(reviewer);
  await reviewer.goto(`/${slug}`);
  stage('public-link');
  const link = reviewer.locator(`a.public-review[href="${reviewPath}"]`);
  await expect(link).toBeVisible({ timeout: LOAD_WAIT_MS });
  await link.click();
  stage('login-redirect');
  await reviewer.waitForURL((url) =>
    url.origin === ORIGIN && url.pathname === '/login',
  { timeout: LOAD_WAIT_MS });
  await waitForHydration(reviewer);
  stage('reviewer-sign-in');
  await signInWithGoogle(reviewer, { returnPath: reviewPath });
  stage('review-form');
  await expect(reviewer.getByTestId('review-form'))
    .toBeVisible({ timeout: LOAD_WAIT_MS });
  steps.followedLink = true;

  stage('save-fields');
  await reviewer.locator('[data-review-name]').fill(REVIEWER_NAME);
  await reviewer.locator('[data-review-overall]').fill(OVERALL_NOTE);
  await reviewer.locator('[data-action="review-add-comment"]').click();
  await reviewer.locator('[data-review-part]').selectOption('work');
  await reviewer.locator('[data-review-body]').fill(SECTION_NOTE);
  stage('save-send');
  await reviewer.locator('[data-action="review-send"]').click();
  await expect(reviewer.locator('[data-banner="saved"]')).toBeVisible();
  steps.saved = true;

  stage('count-reload');
  await page.reload();
  await waitForHydration(page);
  stage('count-dot');
  const tool = page.locator('[data-action="open-feedback"]');
  await expect(tool.locator('[data-unseen-dot]'))
    .toBeVisible({ timeout: LOAD_WAIT_MS });
  stage('count-card');
  await tool.press('Enter');
  const card = page.locator('[data-feedback-card]');
  await expect(card).toHaveCount(1);
  await expect(card.getByRole('heading', { name: REVIEWER_NAME }))
    .toBeVisible();
  steps.counted = true;

  stage('resolve-owner');
  const comment = card.locator('[data-feedback-comment]')
    .filter({ hasText: SECTION_NOTE });
  await comment.locator('[data-action="feedback-resolve"]').click();
  await expect(comment.locator('[data-resolved]')).toBeVisible();
  stage('resolve-reviewer');
  await reviewer.reload();
  await expect(reviewer.locator('[data-comment] [data-resolved]'))
    .toBeVisible({ timeout: LOAD_WAIT_MS });
  steps.resolved = true;

  stage('block-menu');
  await card.locator('[data-action="feedback-menu"]').press('Enter');
  stage('block-choose');
  await page.locator('[data-action="feedback-block"]').press('Enter');
  stage('block-confirm');
  await page.locator('[data-action="feedback-remove-confirm"]').press('Enter');
  await expect(card).toHaveCount(0);
  blocked = true;
  stage('block-reviewer');
  await reviewer.reload();
  await expect(reviewer.getByTestId('review-unavailable'))
    .toBeVisible({ timeout: LOAD_WAIT_MS });
  steps.blocked = true;

  await publish(page, resumeID, 'turn-off', async (dialog) => {
    const feedback = dialog.locator('[data-action="publish-feedback"]');
    await expect(feedback).toBeChecked();
    await feedback.press('Space');
    await expect(feedback).not.toBeChecked();
  });
  stage('turn-off-public');
  await expect.poll(async () => {
    await reviewer.goto(`/${slug}`);
    return reviewer.locator('a.public-review').count();
  }, { timeout: LOAD_WAIT_MS }).toBe(0);
  steps.turnedOff = true;

  stage('final-diagnostics');
  expect(counters).toEqual(newDiagnosticCounters());
});
