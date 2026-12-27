import { CURRENT_VERSION } from '@aboutme/schema/released';
import { expect, test, type Page } from '@playwright/test';
import { readFileSync } from 'node:fs';
import { resolve as resolvePath } from 'node:path';

import { expectDialogWhole, expectNoSidewaysScroll } from './page-fit';
import {
  applyStyleMutation,
  mutationTest,
  proveMutation,
} from './style-mutation';
import { denyExternalRequests, mockSignedInSession } from './support';

type Locale = 'vi' | 'en';

const COPY = {
  vi: {
    tool: 'Thay đổi được đề xuất',
    accepted: 'Đã chấp nhận 1 thay đổi',
    rejected: 'Đã từ chối 1 thay đổi',
  },
  en: {
    tool: 'Proposed changes',
    accepted: 'Accepted 1 change',
    rejected: 'Rejected 1 change',
  },
} as const;

const ASSISTANT = 'Northwind Quarterly Planning Assistant for Distributed '
  + 'Teams with an Unusually Long Display Name';
const PROPOSED = 'Senior Staff Backend and Platform Reliability Engineer, '
  + 'Payments Infrastructure and Risk, Southeast Asia Region';
const NO_STORE = { 'Cache-Control': 'no-store, no-transform' };

const DOCUMENT = JSON.parse(readFileSync(resolvePath(
  import.meta.dirname, '../../../packages/schema/fixtures/full.json',
), 'utf8')) as { personalDetails: Record<string, unknown> };
delete DOCUMENT.personalDetails.photo;

interface Write {
  readonly operation: string;
  readonly ifMatch: string | null;
  readonly key: string | null;
  readonly changes: readonly { id: string; sequence: number }[];
}

function change(
  id: string,
  kind: string,
  proposed: string,
  claims: readonly unknown[] = [],
) {
  return {
    id,
    sequence: 1,
    status: 'pending',
    createdAt: '2026-12-19T08:00:00Z',
    updatedAt: '2026-12-19T08:00:00Z',
    items: [{
      key: `personal:${kind}`,
      kind,
      status: 'pending',
      target: { section: null, entry: null, field: null },
      current: DOCUMENT.personalDetails[kind] ?? null,
      proposed,
    }],
    projects: [],
    claims,
  };
}

async function openPanel(
  page: Page,
  locale: Locale,
  width: number,
  changeReview = true,
  short = false,
): Promise<{ writes: Write[]; reads: () => number }> {
  const writes: Write[] = [];
  let reads = 0;
  let revision = 1;
  let changes = [
    change('c1', 'headline', short ? 'Backend Engineer' : PROPOSED, [{
      field: 'headline', line: 'x'.repeat(200), reasons: ['achievement'],
      numbers: [], source: null,
    }]),
    change('c2', 'fullName', 'Ada King', [{
      field: 'headline', line: 'Ada King', reasons: ['fact'], numbers: [],
      source: { kind: 'owner_document', note: 'n'.repeat(80) },
    }]),
  ];
  if (short) changes = changes.map((item) => ({ ...item, claims: [] }));
  const resume = () => ({
    id: 'resume-1', title: 'Fixture', lng: 'en', live: true,
    downloadEnabled: false, seoGeoEnabled: false, signInToView: false,
    reviewEnabled: true, slug: 'sample', publicTitle: null,
    faviconEmoji: null, schemaVersion: CURRENT_VERSION,
    createdAt: '2026-01-01T00:00:00Z', updatedAt: '2026-01-01T00:00:00Z',
    revision: String(revision), document: DOCUMENT,
  });
  const headers = () => ({
    ...NO_STORE,
    'ETag': `"r${revision}"`,
    'X-Resume-Schema-Version': String(CURRENT_VERSION),
  });

  await page.setViewportSize({ width, height: 900 });
  await page.context().addCookies([{
    name: 'aboutme-locale', value: locale, url: 'http://127.0.0.1:20092',
  }]);
  await denyExternalRequests(page);
  await mockSignedInSession(page, { changeReview });
  await page.route('**/api/v1/events', (route) => route.fulfill({
    status: 200, contentType: 'text/event-stream', body: '',
  }));
  await page.route('**/api/v1/projects', (route) => route.fulfill({
    status: 200, headers: NO_STORE, json: { data: [] },
  }));
  await page.route('**/api/v1/resumes/resume-1', (route) => route.fulfill({
    status: 200, headers: headers(), json: { data: resume() },
  }));
  await page.route(/\/api\/v1\/resumes\/resume-1\/proposals(\/.*)?$/u,
    async (route) => {
      const request = route.request();
      if (request.method() === 'GET') {
        reads += 1;
        await route.fulfill({
          status: 200,
          headers: NO_STORE,
          json: { data: {
            revision: String(revision),
            proposals: changes.length === 0
              ? []
              : [{
                  id: 'p1',
                  assistant: { name: ASSISTANT, connected: true },
                  createdAt: '2026-12-19T08:00:00Z',
                  expiresAt: '2099-01-02T08:00:00Z',
                  changes,
                }],
          } },
        });
        return;
      }
      const body = request.postDataJSON() as Pick<Write, 'changes'>;
      const operation = request.url().split('/').at(-1)!;
      writes.push({
        operation,
        ifMatch: request.headers()['if-match'] ?? null,
        key: request.headers()['idempotency-key'] ?? null,
        changes: body.changes,
      });
      const decided = new Set(body.changes.map((item) => item.id));
      changes = changes.filter((item) => !decided.has(item.id));
      if (operation === 'reject') {
        await route.fulfill({ status: 204, headers: NO_STORE });
        return;
      }
      revision += 1;
      await route.fulfill({
        status: 200, headers: headers(), json: { data: resume() },
      });
    });

  const response = await page.goto('/app/resumes/resume-1?panel=proposals');
  expect(response?.status()).toBe(200);
  await page.addStyleTag({
    content: '*, *::before, *::after { transition: none !important; '
      + 'animation: none !important; }',
  });
  await expect(page.getByTestId('save-status')).toBeVisible();
  return { writes, reads: () => reads };
}

const card = (page: Page, id: string) =>
  page.locator('article', {
    has: page.locator(`[data-change-title="${id}"]`),
  });

async function expectCardFit(page: Page): Promise<void> {
  const overflow = await page.evaluate(() => {
    const panel = document.querySelector('#proposals-title')!
      .closest('[class~="@container"]')!;
    const edge = panel.getBoundingClientRect();
    return [...panel.querySelectorAll(
      'article, article button, [data-proposal-claims] p')]
      .filter((element) => {
        const box = element.getBoundingClientRect();
        return box.width > 0
          && (box.left < edge.left - 1 || box.right > edge.right + 1);
      }).length
      + Number(document.documentElement.scrollWidth > innerWidth);
  });
  expect(overflow, 'Proposal card fit.').toBe(0);
}

async function expectRailFit(page: Page): Promise<void> {
  const rail = await page.locator('[data-region="app-rail"]')
    .evaluate((element) => {
      const box = element.getBoundingClientRect();
      const tools = [...element.querySelectorAll('button')]
        .map((button) => button.getBoundingClientRect());
      return {
        tools: tools.length,
        inside: tools.every((tool) => tool.width >= 39 && tool.height >= 43
          && tool.left >= box.left - 1 && tool.right <= box.right + 1),
        scrolls: element.scrollWidth > element.clientWidth + 1,
      };
    });
  expect(rail, 'Eight rail tools fit.')
    .toEqual({ tools: 8, inside: true, scrolls: false });
}

async function expectColumns(page: Page): Promise<void> {
  const layout = await card(page, 'c1').evaluate((element) => {
    const container = element.closest('[class~="@container"]')!;
    const rem = Number.parseFloat(
      getComputedStyle(document.documentElement).fontSize);
    const style = getComputedStyle(container);
    const content = container.clientWidth
      - Number.parseFloat(style.paddingLeft)
      - Number.parseFloat(style.paddingRight);
    const current = element.querySelector('[data-side="current"]')!
      .getBoundingClientRect();
    const proposed = element.querySelector('[data-side="proposed"]')!
      .getBoundingClientRect();
    return {
      wide: content >= 36 * rem,
      beside: Math.abs(current.top - proposed.top) <= 1
        && proposed.left >= current.right,
      below: proposed.top >= current.bottom,
    };
  });
  expect(layout.wide ? layout.beside : layout.below,
    'Current and Proposed layout.').toBe(true);
}

for (const locale of ['vi', 'en'] as const) {
  for (const width of [320, 390, 680, 1440]) {
    test(`the proposed changes panel at ${width}px in ${locale}`, async ({
      page,
    }) => {
      test.setTimeout(60_000);
      const { writes } = await openPanel(page, locale, width);
      const tool = page.locator('[data-action="open-proposals"]');
      await expect(tool).toHaveAttribute('aria-pressed', 'true');
      await expectRailFit(page);
      await expect(page.locator('#proposals-title'))
        .toHaveText(COPY[locale].tool);
      await expect(page.locator('[data-proposals-badge]')).toHaveText('2');
      await expect(card(page, 'c1')).toContainText(PROPOSED);
      await expectCardFit(page);
      await expectColumns(page);

      await card(page, 'c1').locator('[data-action="proposal-accept"]')
        .click();
      const banner = page.locator('[data-proposals-banner]');
      await expect(banner).toContainText(COPY[locale].accepted);
      await expect(page.locator('[data-change-title="c2"]')).toBeFocused();
      await expect(page.locator('[data-proposals-badge]')).toHaveText('1');

      await card(page, 'c2').locator('[data-action="proposal-reject"]')
        .click();
      await expect(banner).toContainText(COPY[locale].rejected);
      await expect(banner).toBeFocused();
      await expect(page.locator('[data-proposals-empty]')).toBeVisible();
      await expect(page.locator('[data-proposals-badge]')).toHaveCount(0);

      expect(writes.map(({ operation, ifMatch, changes }) => ({
        operation, ifMatch, changes,
      }))).toEqual([
        { operation: 'accept', ifMatch: '"r1"',
          changes: [{ id: 'c1', sequence: 1 }] },
        { operation: 'reject', ifMatch: null,
          changes: [{ id: 'c2', sequence: 1 }] },
      ]);
      expect(writes[0]!.key).not.toBe(writes[1]!.key);
    });
  }
}

for (const locale of ['vi', 'en'] as const) {
  test(`the first change is whole on a phone in ${locale}`, async ({
    page,
  }) => {
    await openPanel(page, locale, 390, true, true);
    await page.setViewportSize({ width: 390, height: 844 });
    const accept = await card(page, 'c1')
      .locator('[data-action="proposal-accept"]').boundingBox();
    const tabs = await page.locator('[data-action="show-editor"]')
      .boundingBox();
    expect(accept!.y + accept!.height).toBeLessThan(tabs!.y);
  });
}

test('Accept all asks first and returns focus on Escape', async ({ page }) => {
  const { writes } = await openPanel(page, 'en', 390);
  const acceptAll = page.locator('[data-action="proposal-accept-all"]');
  await acceptAll.click();
  const dialog = page.getByRole('alertdialog');
  await expect(dialog).toBeVisible();
  await page.keyboard.press('Escape');
  await expect(dialog).toHaveCount(0);
  await expect(acceptAll).toBeFocused();
  expect(writes).toHaveLength(0);

  await acceptAll.click();
  await page.locator('[data-action="proposal-dialog-confirm"]').click();
  await expect(dialog).toHaveCount(0);
  await expect(page.locator('[data-proposals-banner]')).toBeFocused();
  expect(writes[0]!.changes.map((item) => item.id)).toEqual(['c1', 'c2']);
});

for (const locale of ['vi', 'en'] as const) {
  test(`Accept all keeps its title and answers in view at 320x568 in ${
    locale}`, async ({ page }) => {
    await openPanel(page, locale, 320);
    await page.setViewportSize({ width: 320, height: 568 });
    await page.locator('[data-action="proposal-accept-all"]').click();
    const dialog = page.getByRole('alertdialog');
    await expect(dialog).toContainText(ASSISTANT);
    await expectDialogWhole(dialog);
    await expectNoSidewaysScroll(page, 'Accept all');
    await page.setViewportSize({ width: 320, height: 450 });
    const body = dialog.locator('[data-slot="dialog-body"]');
    await expect(body).toHaveAttribute('tabindex', '0');
    await body.focus();
    await page.keyboard.press('End');
    await expect.poll(() => body.evaluate((element) => element.scrollTop))
      .toBeGreaterThan(0);
  });
}

test('the panel is absent while the review flag is off', async ({ page }) => {
  const { reads } = await openPanel(page, 'en', 390, false);
  await expect(page.locator('[data-action="open-history"]')).toBeVisible();
  await expect(page.locator('[data-action="open-proposals"]')).toHaveCount(0);
  await expect(page.locator('#proposals-title')).toHaveCount(0);
  expect(reads()).toBe(0);
});

mutationTest('the proposal cards reject an overflow at 320px', async ({
  page,
}) => {
  test.setTimeout(60_000);
  await openPanel(page, 'en', 320);
  await proveMutation(() => expectCardFit(page),
    () => applyStyleMutation(card(page, 'c1'), { width: '700px' }),
    'Proposal card fit.');
});

mutationTest('the proposal cards reject overlapping sides', async ({
  page,
}) => {
  test.setTimeout(60_000);
  await openPanel(page, 'en', 390);
  await proveMutation(() => expectColumns(page),
    () => applyStyleMutation(
      card(page, 'c1').locator('[data-side="proposed"]'),
      { 'margin-top': '-60px' }),
    'Current and Proposed layout.');
});
