import { expect, test, type Page } from '@playwright/test';

import { denyExternalRequests, mockSignedInSession } from './support';

const SLUG = 'sample-person';

const PUBLISHED = {
  slug: SLUG,
  revision: '1',
  lng: 'en',
  downloadEnabled: true,
  feedbackOpen: true,
  document: {
    schemaVersion: 4,
    personalDetails: { fullName: 'Sample Person' },
    content: {},
    customization: { layout: { sections: { main: [], sidebar: [] } } },
  },
};

async function mockReviewApi(page: Page): Promise<void> {
  await page.route(`**/api/v1/public/resumes/${SLUG}`, async (route) => {
    await route.fulfill({ json: { data: PUBLISHED } });
  });
  await page.route(`**/api/v1/review-targets/${SLUG}`, async (route) => {
    await route.fulfill({ json: { data: { review: null } } });
  });
  await page.route('**/api/v1/reviews', async (route) => {
    await route.fulfill({ json: { data: [] } });
  });
}

for (const width of [320, 1280]) {
  test(`writes feedback at ${width} px`, async ({ context, page }) => {
    await context.addCookies([{
      name: 'aboutme-locale', value: 'en', url: 'http://127.0.0.1',
    }]);
    const external = await denyExternalRequests(page);
    await mockSignedInSession(page);
    await mockReviewApi(page);
    await page.setViewportSize({ width, height: 800 });
    await page.goto(`/app/review/${SLUG}`);
    await expect(page.getByTestId('review-form')).toBeVisible();
    await page.locator('[data-action="review-send"]').click();
    await expect(page.locator('[data-banner="fixErrors"]')).toBeVisible();
    expect(await page.evaluate(() =>
      document.documentElement.scrollWidth <= window.innerWidth)).toBe(true);
    expect(external).toEqual([]);
  });
}

test('lists no written feedback yet', async ({ context, page }) => {
  await context.addCookies([{
    name: 'aboutme-locale', value: 'vi', url: 'http://127.0.0.1',
  }]);
  await mockSignedInSession(page);
  await mockReviewApi(page);
  await page.goto('/app/reviews');
  await expect(page.getByTestId('reviews-empty')).toBeVisible();
});
