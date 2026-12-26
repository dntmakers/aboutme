import { expect, type Page, test } from '@playwright/test';

import {
  denyExternalRequests,
  expectCspClean,
  mockSignedOutSession,
  trackCsp,
} from './support';

const ORIGIN = 'http://127.0.0.1:20092';
// Chrome logs "Failed to load resource" for the signed-out 401.
const ANONYMOUS_ME_401 = 'a status of 401';

const PAGES = [
  {
    name: 'index',
    path: { vi: '/guide', en: '/guide/en' },
    testId: 'knowledge-index',
  },
  {
    name: 'article',
    path: {
      vi: '/guide/resume-language',
      en: '/guide/en/resume-language',
    },
    testId: 'knowledge-article',
  },
] as const;

async function overflow(page: Page): Promise<number> {
  return page.evaluate(() =>
    document.documentElement.scrollWidth
    - document.documentElement.clientWidth);
}

for (const locale of ['vi', 'en'] as const) {
  const other = locale === 'vi' ? 'en' : 'vi';
  for (const theme of ['light', 'dark'] as const) {
    for (const width of [390, 1440]) {
      for (const view of PAGES) {
        const title = `${view.name} ${locale} ${theme} at ${width}px`;
        test(title, async ({ page }) => {
          await page.setViewportSize({ width, height: 900 });
          await page.context().addCookies([
            { name: 'aboutme-locale', value: other, url: ORIGIN },
            { name: 'aboutme-theme', value: theme, url: ORIGIN },
          ]);
          const csp = await trackCsp(page);
          await denyExternalRequests(page);
          await mockSignedOutSession(page);

          const response = await page.goto(view.path[locale]);
          expect(response?.status()).toBe(200);
          await expect(page.locator('html')).toHaveAttribute('lang', locale);
          const main = page.getByTestId(view.testId);
          await expect(main.locator('h1')).toHaveCount(1);
          expect(await overflow(page)).toBeLessThanOrEqual(0);
          await page.setViewportSize({ width: 320, height: 900 });
          await expect.poll(() => overflow(page)).toBeLessThanOrEqual(0);
          await page.setViewportSize({ width, height: 900 });

          const toggle = page.getByTestId(`landing-locale-${other}`);
          await expect(toggle).toHaveAttribute('hreflang', other);
          await toggle.click();
          await expect(page).toHaveURL(`${ORIGIN}${view.path[other]}`);
          await expect(page.locator('html')).toHaveAttribute('lang', other);
          const cookies = await page.context().cookies(ORIGIN);
          expect(cookies.find(({ name }) => name === 'aboutme-locale')?.value)
            .toBe(other);
          await expectCspClean(csp, [ANONYMOUS_ME_401]);
        });
      }
    }
  }
}

test('a visit writes no cookie', async ({ page }) => {
  await denyExternalRequests(page);
  await mockSignedOutSession(page);
  await page.goto('/guide/en');
  await expect(page.getByTestId('knowledge-index')).toBeVisible();
  expect(await page.context().cookies(ORIGIN)).toEqual([]);
});

for (const width of [320, 390, 672, 1440]) {
  test(`every table column shows at ${width}px`, async ({ page }) => {
    await page.setViewportSize({ width, height: 900 });
    await denyExternalRequests(page);
    await mockSignedOutSession(page);
    for (const slug of ['first-resume', 'resume-sections', 'entry-details']) {
      await page.goto(`/guide/${slug}`);
      const tables = page.getByTestId('knowledge-table');
      expect(await tables.count()).toBeGreaterThan(0);
      expect(await tables.evaluateAll((all) => all.every((table) =>
        [...table.querySelectorAll('[data-cell]')].every((cell) => {
          const { left, right, width: wide } = cell.getBoundingClientRect();
          return wide > 0 && left >= 0
            && right <= document.documentElement.clientWidth;
        })))).toBe(true);
      expect(await tables.evaluateAll((all) => all.flatMap((table) =>
        [...table.querySelectorAll('[data-cell]')].flatMap((cell) => {
          const text = cell.firstChild!;
          return [...text.textContent!.matchAll(/[\p{L}\p{N}]+/gu)]
            .filter((word) => {
              const range = document.createRange();
              range.setStart(text, word.index);
              range.setEnd(text, word.index + word[0].length);
              return range.getClientRects().length > 1;
            })
            .map((word) => word[0]);
        }))), `Broken words in ${slug}.`).toEqual([]);
      await expect(tables.first().locator('[data-column-name]').first())
        .toBeVisible({ visible: width < 672 });
      expect(await overflow(page)).toBeLessThanOrEqual(0);
    }
  });
}

for (const width of [320, 390]) {
  test(`a signed-out phone reaches the guides at ${width}px`, async ({
    page,
  }) => {
    await page.setViewportSize({ width, height: 800 });
    await denyExternalRequests(page);
    await mockSignedOutSession(page);
    await page.goto('/templates');
    expect(await overflow(page)).toBeLessThanOrEqual(0);
    await page.getByRole('button', { name: 'Menu', exact: true }).click();
    await page.getByRole('menuitem', { name: 'Cẩm nang' }).click();
    await expect(page).toHaveURL(`${ORIGIN}/guide`);
  });
}

test('following a link from an English guide stays in English', async ({
  page,
}) => {
  await denyExternalRequests(page);
  await mockSignedOutSession(page);
  await page.goto('/guide/en');
  await page.getByTestId('knowledge-card-mcp').click();
  await expect(page).toHaveURL(`${ORIGIN}/guide/mcp`);
  await expect(page.locator('html')).toHaveAttribute('lang', 'en');
  const cookies = await page.context().cookies(ORIGIN);
  expect(cookies.find(({ name }) => name === 'aboutme-locale')?.value)
    .toBe('en');
});

test('an unknown article is not found', async ({ page }) => {
  await denyExternalRequests(page);
  await mockSignedOutSession(page);
  const response = await page.goto('/guide/unknown-article');
  expect(response?.status()).toBe(404);
});
