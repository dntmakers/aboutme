import { expect, type Page, type Request, type Route } from '@playwright/test';
import {
  mutateRemoteHeadline,
  mutateRemoteMetadata,
  uniqueTitle,
  type AcceptedResume,
  type BrowserPersistenceProbe,
} from './editor-fixtures';
import {
  type EditorProofState,
  type Diagnostics,
  type URLBaseline,
  expectURLUnchanged,
  expectNoPersistenceWrites,
  expectSavedOrDiagnose,
  isTemplateChildRequest,
  safeSaveState,
} from './editor-proof-state';

export async function proveConflictAndTemplate(
  state: EditorProofState,
  page: Page,
  accepted: AcceptedResume,
  diagnostics: Diagnostics,
  probes: BrowserPersistenceProbe,
  baseline: URLBaseline,
): Promise<void> {
  state.editorDiagnosticStage = 'conflict-safe-rebase';
  await page
    .getByRole('navigation', { name: 'Resume outline' })
    .getByRole('button', { name: 'Personal details', exact: true })
    .press('Enter');
  const personalPath
    = `/api/v1/resumes/${accepted.metadata.id}/personal-details`;
  diagnostics.expectHTTPFailure(
    'PATCH',
    personalPath,
    412,
  );
  const safeRebasePause = diagnostics.pauseNextMutation('PATCH', personalPath);
  const staleSafeRebase = page.waitForResponse((response) =>
    response.status() === 412
    && new URL(response.url()).pathname === personalPath,
  );
  const headline = page.getByLabel('Headline');
  await headline.fill('Safe stale rebase');
  await headline.press('Tab');
  state.editorDiagnosticStage = 'conflict-safe-local-submitted';
  await safeRebasePause.waitUntilPaused();
  state.editorDiagnosticStage = 'conflict-safe-local-paused';
  try {
    await mutateRemoteMetadata(page, accepted.metadata.id, uniqueTitle());
  } finally {
    safeRebasePause.release();
  }
  state.editorDiagnosticStage = 'conflict-safe-remote-complete';
  expect((await staleSafeRebase).status()).toBe(412);
  state.editorDiagnosticStage = 'conflict-safe-stale-complete';
  await expect(page.locator('[data-state="saved"]')).toBeVisible();

  state.editorDiagnosticStage = 'conflict-same-value';
  const resumePath = `/api/v1/resumes/${accepted.metadata.id}`;
  const saveStatus = page.getByTestId('save-status');
  let personalWrites = 0;
  let holdReads = false;
  const heldReads: Request[] = [];
  let releaseReads = (): void => {};
  const readsReleased = new Promise<void>((resolve) => {
    releaseReads = resolve;
  });
  const sameValueRoutes = (url: URL): boolean =>
    url.pathname === personalPath || url.pathname === resumePath;
  const orderSameValue = async (route: Route): Promise<void> => {
    const request = route.request();
    const pathname = new URL(request.url()).pathname;
    if (pathname === personalPath && request.method() === 'PATCH') {
      personalWrites += 1;
      if (personalWrites === 2) holdReads = true;
    } else if (holdReads && request.method() === 'GET') {
      heldReads.push(request);
      await readsReleased;
    }
    await route.fallback();
  };
  await page.route(sameValueRoutes, orderSameValue);
  try {
    diagnostics.expectHTTPFailure(
      'PATCH',
      personalPath,
      412,
    );
    const sameValuePause = diagnostics.pauseNextMutation('PATCH', personalPath);
    const staleSameValue = page.waitForResponse((response) =>
      response.status() === 412
      && new URL(response.url()).pathname === personalPath,
    );
    await headline.fill('Same value elsewhere');
    await headline.press('Tab');
    await sameValuePause.waitUntilPaused();
    state.editorDiagnosticStage = 'conflict-same-value-remote-save';
    try {
      await mutateRemoteHeadline(
        page,
        accepted.metadata.id,
        'Same value elsewhere',
      );
    } finally {
      sameValuePause.release();
    }
    state.editorDiagnosticStage = 'conflict-same-value-stale';
    expect((await staleSameValue).status()).toBe(412);
    state.editorDiagnosticStage = 'conflict-same-value-barrier';
    try {
      await expect(saveStatus).toHaveAttribute('data-state', 'dirty');
    } catch (error) {
      const shown = safeSaveState(await saveStatus.getAttribute('data-state'));
      state.editorDiagnosticStage = `conflict-same-value-barrier-writes-${
        personalWrites}-held-${heldReads.length}-shown-${shown}`;
      throw error;
    }
  } finally {
    holdReads = false;
    releaseReads();
  }
  state.editorDiagnosticStage = 'conflict-same-value-released';
  await Promise.all(heldReads.map((request) => request.response()));
  await page.unroute(sameValueRoutes, orderSameValue);
  const laterSave = page.waitForResponse((response) =>
    response.request().method() === 'PATCH'
    && new URL(response.url()).pathname === personalPath,
  );
  await headline.fill('Typed after the same value');
  await headline.press('Tab');
  state.editorDiagnosticStage = 'conflict-same-value-later-save';
  expect((await laterSave).status()).toBe(200);
  state.editorDiagnosticStage = 'conflict-same-value-saved';
  await expect(page.locator('[data-state="saved"]')).toBeVisible();

  state.editorDiagnosticStage = 'conflict-accept-latest';
  diagnostics.expectHTTPFailure(
    'PATCH',
    personalPath,
    412,
  );
  const acceptLatestPause = diagnostics.pauseNextMutation('PATCH', personalPath);
  const staleAcceptLatest = page.waitForResponse((response) =>
    response.status() === 412
    && new URL(response.url()).pathname === personalPath,
  );
  await headline.fill('Local conflict value');
  await headline.press('Tab');
  await acceptLatestPause.waitUntilPaused();
  try {
    await mutateRemoteHeadline(
      page,
      accepted.metadata.id,
      'Remote conflict winner',
    );
  } finally {
    acceptLatestPause.release();
  }
  expect((await staleAcceptLatest).status()).toBe(412);
  const conflict = page.getByRole('status').filter({ hasText: 'Review changes' });
  await expect(conflict).toBeVisible();
  await conflict.getByRole('button', { name: 'Accept latest' }).press('Enter');
  await expect(conflict).toBeHidden();

  state.editorDiagnosticStage = 'conflict-apply-mine';
  diagnostics.expectHTTPFailure(
    'PATCH',
    personalPath,
    412,
  );
  const applyMinePause = diagnostics.pauseNextMutation('PATCH', personalPath);
  const staleApplyMine = page.waitForResponse((response) =>
    response.status() === 412
    && new URL(response.url()).pathname === personalPath,
  );
  await headline.fill('Apply mine value');
  await headline.press('Tab');
  await applyMinePause.waitUntilPaused();
  try {
    await mutateRemoteHeadline(
      page,
      accepted.metadata.id,
      'Second remote winner',
    );
  } finally {
    applyMinePause.release();
  }
  expect((await staleApplyMine).status()).toBe(412);
  await expect(page.getByRole('button', { name: 'Apply my value' })).toBeVisible();
  await page.getByRole('button', { name: 'Apply my value' }).press('Enter');
  await expect(page.locator('[data-state="saved"]')).toBeVisible();

  await proveRebaseLimit(state, page, accepted.metadata.id, diagnostics);
  await expectURLUnchanged(page, baseline);
  await expectNoPersistenceWrites(probes);

  state.editorDiagnosticStage = 'template-apply-undo';
  await page.getByRole('button', { name: 'Templates' }).press('Enter');
  await applyTemplate(page, 'academic-dense');
  await expect(
    page.getByRole('status').filter({ hasText: 'Template saved' }),
  ).toBeVisible();
  await page.getByRole('button', { name: 'Undo template changes' }).press('Enter');
  await expect(
    page.getByRole('status').filter({ hasText: 'Template saved' }),
  ).toBeVisible();
  await expect(page.locator('[data-state="saved"]')).toBeVisible();
  await expectURLUnchanged(page, baseline);
  await expectNoPersistenceWrites(probes);

  state.editorDiagnosticStage = 'template-partial';
  diagnostics.armTemplateFailure();
  const firstTemplateChild = page.waitForResponse((response) =>
    isTemplateChildRequest(response.request()),
  );
  await applyTemplate(page, 'modern-sidebar');
  state.editorDiagnosticStage = 'template-partial-first-child';
  expect((await firstTemplateChild).status()).toBe(200);
  state.editorDiagnosticStage = 'template-partial-dialog';
  const partial = page.getByRole('alertdialog', { name: 'Template only partly applied' });
  await expect(partial).toBeVisible();
  await expect(partial.getByRole('button', { name: 'English', exact: true }))
    .toBeVisible();
  await expect(partial.getByRole('button', { name: 'Tiếng Việt', exact: true }))
    .toBeVisible();
  const partialActions = partial.locator(
    '[data-action="keep-partial"], [data-action="restore-pre-apply"], [data-action="retry-remaining"]',
  );
  await expect(partialActions).toHaveText([
    'Keep as is',
    'Undo template',
    'Apply the rest',
  ]);
  await partial.getByRole('button', { name: 'Keep as is' }).press('Enter');
  state.editorDiagnosticStage = 'template-keep-partial-saved';
  await expectSavedOrDiagnose(state, page, 'template-keep-partial');
  diagnostics.assertTemplateFailureSecondChild();
  await expectURLUnchanged(page, baseline);
  await expectNoPersistenceWrites(probes);
}

async function proveRebaseLimit(
  state: EditorProofState,
  page: Page,
  resumeID: string,
  diagnostics: Diagnostics,
): Promise<void> {
  state.editorDiagnosticStage = 'conflict-rebase-start';
  const personalPath = `/api/v1/resumes/${resumeID}/personal-details`;
  const headline = page.getByLabel('Headline');
  const writes: Request[] = [];
  const recordWrite = (request: Request): void => {
    if (request.method() === 'PATCH'
      && new URL(request.url()).pathname === personalPath) {
      writes.push(request);
    }
  };
  page.on('request', recordWrite);
  let pause = diagnostics.pauseNextMutation('PATCH', personalPath);
  try {
    await headline.fill('Held after every rebase');
    await headline.press('Tab');
    for (let attempt = 1; attempt <= 4; attempt += 1) {
      diagnostics.expectHTTPFailure('PATCH', personalPath, 412);
      const stale = page.waitForResponse((response) =>
        response.status() === 412
        && new URL(response.url()).pathname === personalPath,
      );
      await pause.waitUntilPaused();
      try {
        await mutateRemoteMetadata(page, resumeID, uniqueTitle());
      } finally {
        pause.release();
      }
      if (attempt < 4) {
        pause = diagnostics.pauseNextMutation('PATCH', personalPath);
      }
      expect((await stale).status()).toBe(412);
    }

    state.editorDiagnosticStage = 'conflict-rebase-held';
    const held = page.locator('[data-held-write="stale"]');
    await expect(held).toContainText('Your change keeps meeting newer edits');
    await expect(page.getByTestId('save-status'))
      .toHaveAttribute('data-state', 'error');
    expect(writes).toHaveLength(4);
    expect(new Set(writes.map(
      (request) => request.headers()['idempotency-key'],
    )).size).toBe(4);

    state.editorDiagnosticStage = 'conflict-rebase-retrying';
    await held.getByRole('button', { name: 'Try again' }).press('Enter');
    await expect(held).toBeHidden();
    await expect(page.locator('[data-state="saved"]')).toBeVisible();
    expect(writes).toHaveLength(5);
    await expect(headline).toHaveValue('Held after every rebase');
  } finally {
    pause.release();
    page.off('request', recordWrite);
  }
}

export async function applyTemplate(page: Page, id: string): Promise<void> {
  const template = page.locator(`[data-template="${id}"]`);
  await expect(template).toBeVisible();
  await template.getByRole('button', { name: 'Apply' }).press('Enter');
}
