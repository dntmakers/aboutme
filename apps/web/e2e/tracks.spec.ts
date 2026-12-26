import { expect, test, type Page } from '@playwright/test';

import { denyExternalRequests, mockSignedInSession } from './support';

interface Entry {
  id: string;
  revision: string;
  date: string;
  kind: string;
  title: string;
  body: string;
  technologies: string[];
  links: { url: string; label?: string }[];
  projectId: string | null;
  createdBy: string;
  updatedBy: string;
  createdAt: string;
  updatedAt: string;
}

const HEADERS = { 'Cache-Control': 'no-store, no-transform' };
const PROJECT = '0190f000-0000-7000-8000-0000000000aa';
const CREATED_PROJECT = '0190f000-0000-7000-8000-0000000000bb';
const STAMP = '2026-12-01T00:00:00Z';

const COPY = {
  vi: {
    heading: 'Nhật ký', newEntry: 'Thêm mục', title: 'Tiêu đề',
    save: 'Lưu', saved: 'Đã lưu mục.', edit: 'Sửa', remove: 'Xóa',
    deleteEntry: 'Xóa mục', deleted: 'Đã xóa mục.',
    search: 'Tìm trong nhật ký', noMatch: 'Không có mục nào khớp bộ lọc.',
    clear: 'Xóa bộ lọc', start: 'Tạo dự án từ mục này',
    create: 'Tạo dự án', addToProject: 'Thêm vào dự án',
    add: 'Thêm vào dự án',
    linked: 'Đã gắn mục với dự án “Shop site”.',
    options: (title: string) => `Tùy chọn cho “${title}”`,
  },
  en: {
    heading: 'Tracks', newEntry: 'New entry', title: 'Title',
    save: 'Save', saved: 'Entry saved.', edit: 'Edit', remove: 'Delete',
    deleteEntry: 'Delete entry', deleted: 'Entry deleted.',
    search: 'Search your tracks', noMatch: 'No entries match these filters.',
    clear: 'Clear filters', start: 'Start a project from this entry',
    create: 'Create project', addToProject: 'Add to a project',
    add: 'Add to project',
    linked: 'Entry linked to “Shop site”.',
    options: (title: string) => `Options for “${title}”`,
  },
} as const;

function seed(index: number, title: string): Entry {
  return {
    id: `0190f000-0000-7000-8000-00000000000${index}`,
    revision: '1',
    date: `2026-12-0${index}`,
    kind: 'learning',
    title,
    body: 'First paragraph.\n\nSecond paragraph.',
    technologies: ['Go'],
    links: [{ url: 'https://example.invalid/repo', label: 'Repository' }],
    projectId: null,
    createdBy: 'owner',
    updatedBy: index === 2 ? 'agent' : 'owner',
    createdAt: STAMP,
    updatedAt: STAMP,
  };
}

async function fakeTracks(page: Page): Promise<void> {
  const entries = new Map(
    [seed(1, 'Indexing'), seed(2, 'Release')].map((item) => [item.id, item]),
  );
  const project = {
    id: PROJECT, slug: 'shop-site', revision: '1', createdAt: STAMP,
    updatedAt: STAMP, defaultLanguage: 'en',
    text: { en: { name: 'Shop site' } }, linkedResumeIds: [],
  };
  const projects = [project];
  let next = 3;
  await page.route(/\/api\/v1\/tracks(?:\/[^/?]+)?(?:\?.*)?$/u,
    async (route) => {
      const request = route.request();
      const url = new URL(request.url());
      const id = url.pathname.split('/')[4];
      const method = request.method();
      const answer = (status: number, data: unknown) => route.fulfill({
        status, headers: HEADERS, json: { data },
      });
      if (method === 'GET' && id === undefined) {
        const q = url.searchParams.get('q')?.toLowerCase();
        const shown = [...entries.values()]
          .filter((item) => q === undefined
            || item.title.toLowerCase().includes(q))
          .sort((left, right) => right.date.localeCompare(left.date));
        await answer(200, {
          entries: shown, nextCursor: null, total: entries.size,
          technologies: ['Go'],
        });
        return;
      }
      if (method === 'POST') {
        const created: Entry = {
          ...seed(3, ''), ...(request.postDataJSON() as Partial<Entry>),
          id: `0190f000-0000-7000-8000-0000000000c${next++}`,
        };
        entries.set(created.id, created);
        await answer(201, created);
        return;
      }
      const current = entries.get(id ?? '')!;
      if (method === 'DELETE') {
        entries.delete(current.id);
        await answer(200, { id: current.id, deleted: true });
        return;
      }
      if (method === 'PUT') {
        const saved: Entry = {
          ...current, ...(request.postDataJSON() as Partial<Entry>),
          revision: String(Number(current.revision) + 1),
        };
        entries.set(saved.id, saved);
        await answer(200, saved);
        return;
      }
      await answer(200, current);
    });
  await page.route(/\/api\/v1\/projects(?:\/[^/?]+)?$/u, async (route) => {
    const request = route.request();
    if (request.method() === 'POST') {
      const created = {
        ...project, ...(request.postDataJSON() as object),
        id: CREATED_PROJECT, slug: 'new-project',
      };
      projects.push(created);
      await route.fulfill({
        status: 201, headers: HEADERS, json: { data: created },
      });
      return;
    }
    const id = new URL(request.url()).pathname.split('/')[4];
    await route.fulfill({
      headers: HEADERS,
      json: {
        data: id === undefined
          ? { projects }
          : projects.find((item) => item.id === id),
      },
    });
  });
  await page.route('**/api/v1/resumes', async (route) => {
    await route.fulfill({ headers: HEADERS, json: { data: [] } });
  });
}

async function noOverflow(page: Page): Promise<void> {
  expect(await page.evaluate(() =>
    document.documentElement.scrollWidth <= window.innerWidth)).toBe(true);
}

for (const width of [390, 1440]) {
  for (const locale of ['vi', 'en'] as const) {
    const copy = COPY[locale];

    test(`tracks journey at ${width}px in ${locale}`, async ({ page }) => {
      const attempted = await denyExternalRequests(page);
      await mockSignedInSession(page);
      await fakeTracks(page);
      await page.context().addCookies([{
        name: 'aboutme-locale', value: locale,
        url: test.info().project.use.baseURL!,
      }]);
      await page.setViewportSize({ width, height: 900 });
      await page.goto('/app/tracks');
      await expect(page.getByRole('heading', { level: 1 }))
        .toHaveText(copy.heading);
      await noOverflow(page);

      await page.getByRole('button', { name: copy.newEntry }).click();
      const dialog = page.getByRole('dialog');
      await expect(dialog.getByRole('button', { name: copy.save }))
        .toBeInViewport({ ratio: 1 });
      await dialog.getByLabel(copy.title, { exact: true }).fill('Caching');
      await dialog.getByRole('button', { name: copy.save }).click();
      await expect(page.getByTestId('track-status')).toHaveText(copy.saved);

      await page.getByRole('button', { name: 'Caching', exact: true }).click();
      await dialog.getByLabel(copy.title, { exact: true }).fill('Cache keys');
      await noOverflow(page);
      await dialog.getByRole('button', { name: copy.save }).click();
      await expect(
        page.getByRole('button', { name: 'Cache keys', exact: true }),
      ).toBeVisible();

      const search = page.getByRole('searchbox', { name: copy.search });
      await search.fill('nothing');
      await expect(page.getByTestId('tracks-no-match'))
        .toContainText(copy.noMatch);
      await expect(page).toHaveURL(/\?q=nothing$/u);
      await page.getByRole('button', { name: copy.clear }).first().click();
      await expect(page).toHaveURL(/\/app\/tracks$/u);

      await page.getByRole('button', { name: copy.options('Cache keys') })
        .click();
      await page.getByRole('menuitem', { name: copy.remove }).click();
      await page.getByRole('alertdialog')
        .getByRole('button', { name: copy.deleteEntry }).click();
      await expect(page.getByTestId('track-status')).toHaveText(copy.deleted);

      await page.getByRole('button', { name: copy.options('Indexing') })
        .click();
      await page.getByRole('menuitem', { name: copy.addToProject }).click();
      await dialog.locator('select').first().selectOption(PROJECT);
      await dialog.getByRole('button', { name: copy.add }).click();
      await expect(page.getByTestId('track-status')).toHaveText(copy.linked);

      await page.getByRole('button', { name: copy.options('Release') }).click();
      await page.getByRole('menuitem', { name: copy.start }).click();
      await noOverflow(page);
      await dialog.getByRole('button', { name: copy.create }).click();
      await expect(page).toHaveURL(`/app/projects/${CREATED_PROJECT}`);
      expect(attempted).toEqual([]);
    });
  }
}
