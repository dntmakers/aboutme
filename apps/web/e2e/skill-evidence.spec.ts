import { expect, test, type Page } from '@playwright/test';

import { denyExternalRequests, mockSignedInSession } from './support';

const RESUMES = [
  { id: 'r1', title: 'Backend 2026', lng: 'en' },
  {
    id: 'r2',
    title: 'A very long resume title that never fits one narrow tag at all',
    lng: 'en',
  },
];
const PROJECTS = [1, 2, 3, 4].map((n) => ({
  id: `p${n}`,
  name: n === 1
    ? 'a-very-long-project-name-that-keeps-going-without-any-spaces-at-all'
    : `Project ${n}`,
  confirmedEvidence: n === 1 ? 2 : 0,
  resumeIds: ['r1'],
}));

const listing = (resumeId: string, name: string) =>
  ({ resumeId, entryId: `${resumeId}-${name}`, name });

const VIEW = {
  aliasVersion: 1,
  evidenceAvailable: true,
  truncated: false,
  projectCount: 4,
  resumes: RESUMES,
  projects: PROJECTS,
  skills: [
    {
      key: 'postgresql',
      name: 'PostgreSQL',
      evidence: 'github',
      listings: [
        listing('r1', 'PostgreSQL'),
        listing('r2', 'PostgreSQL'),
      ],
      matches: PROJECTS.map(({ id }) =>
        ({ projectId: id, technology: 'Postgres 16' })),
    },
    {
      key: 'x'.repeat(60),
      name: 'x'.repeat(60),
      evidence: 'none',
      listings: [listing('r2', 'x'.repeat(60))],
      matches: [],
    },
  ],
};

async function open(page: Page, width: number): Promise<void> {
  await page.setViewportSize({ width, height: 900 });
  await denyExternalRequests(page);
  await page.context().addCookies([{
    name: 'aboutme-locale', value: 'en', url: 'http://127.0.0.1:20092',
  }]);
  await mockSignedInSession(page);
  await page.route('**/api/v1/skill-evidence', async (route) => {
    await route.fulfill({
      headers: { 'Cache-Control': 'no-store, no-transform' },
      json: { data: VIEW },
    });
  });
  await page.goto('/app/skills');
  await expect(page.getByTestId('skills-list')).toBeVisible();
}

const fits = (page: Page) => page.evaluate(() =>
  document.documentElement.scrollWidth
  <= document.documentElement.clientWidth);

for (const width of [390, 1440]) {
  test(`the skills page works by keyboard at ${width} px`, async ({
    page,
  }) => {
    await open(page, width);
    const all = page.getByRole('radio', { name: /^All,/u });
    await all.focus();
    await page.keyboard.press('ArrowRight');
    await expect(page.getByRole('radio', { name: /^GitHub evidence,/u }))
      .toBeFocused();
    await expect(page.getByTestId('skills-status'))
      .toHaveText('Showing 1 skill');
    await page.keyboard.press('End');
    await expect(page.getByRole('radio', { name: /^No evidence yet,/u }))
      .toHaveAttribute('aria-checked', 'true');
    await page.keyboard.press('Home');
    await expect(all).toHaveAttribute('aria-checked', 'true');

    await page.keyboard.press('Tab');
    await expect(page.locator('[data-skill-project] a').first())
      .toBeFocused();
    const more = page.getByRole('button', { name: 'Show 1 more project' });
    await more.focus();
    await page.keyboard.press('Enter');
    await expect(page.locator('[data-skill-project]')).toHaveCount(4);
    await expect(page.getByRole('button', { name: 'Show fewer' }))
      .toHaveAttribute('aria-expanded', 'true');
    await expect.poll(() => fits(page)).toBe(true);
  });
}

test('Back returns to the filtered list', async ({ page }) => {
  await open(page, 390);
  await page.getByRole('radio', { name: /^No evidence yet,/u }).click();
  await expect(page).toHaveURL(/\/app\/skills\?evidence=none$/u);
  await page.locator('[data-action="skills-open-projects"]').click();
  await expect(page).toHaveURL(/\/app\/projects$/u);
  await page.goBack();
  await expect(page.getByRole('radio', { name: /^No evidence yet,/u }))
    .toHaveAttribute('aria-checked', 'true');
});

test('the menu names the places and marks this one at 390 px', async ({
  page,
}) => {
  await open(page, 390);
  await page.getByRole('button', { name: 'Menu and account' }).click();
  await expect(page.getByRole('menuitem')).toHaveText([
    'Resumes', 'Projects', 'Tracks', 'Skills', 'Views', 'Feedback you sent',
    'Library', 'Community', 'Guides', 'Settings', /theme$/u, 'Log out',
  ]);
  await expect(page.getByRole('menuitem', { name: 'Skills' }))
    .toHaveAttribute('aria-current', 'page');
});

test('nothing overflows sideways at 320 px', async ({ page }) => {
  await open(page, 320);
  await expect(page.getByRole('button', { name: 'Reload' })).toBeVisible();
  await expect.poll(() => fits(page)).toBe(true);
});
