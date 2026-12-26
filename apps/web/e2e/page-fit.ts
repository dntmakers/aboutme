import { expect, type Locator, type Page } from '@playwright/test';

export const LONG_NAME = `${'Unbroken'.repeat(8)} hồ sơ ứng tuyển vị trí `
  + 'Kỹ sư Nền tảng và Độ tin cậy Hệ thống cấp cao khu vực Đông Nam Á';

export async function expectNoSidewaysScroll(
  page: Page, message: string,
): Promise<void> {
  await expect.poll(() => page.evaluate(() => {
    const root = document.documentElement;
    const boxes = [...document.querySelectorAll(
      '[role="dialog"], [role="alertdialog"], [data-slot="dialog-body"], '
      + '[data-region="inspector"], [data-region="topbar"]')];
    return [root, ...boxes]
      .filter((box) => box.scrollWidth > box.clientWidth + 1)
      .map((box) => `${box.tagName} ${box.scrollWidth}>${box.clientWidth}`);
  }), `Sideways scroll: ${message}`).toEqual([]);
}

export async function dialogFaults(dialog: Locator): Promise<string[]> {
  return dialog.evaluate((root) => {
    const faults: string[] = [];
    const slot = (name: string) =>
      root.querySelector(`[data-slot$="dialog-${name}"]`)!;
    const shown = (element: Element, name: string): void => {
      const box = element.getBoundingClientRect();
      const inside = box.top >= -0.5 && box.bottom <= innerHeight + 0.5
        && box.left >= -0.5 && box.right <= innerWidth + 0.5;
      const top = document.elementFromPoint(
        (box.left + box.right) / 2, (box.top + box.bottom) / 2);
      if (!inside || !(element.contains(top) || top?.contains(element))) {
        faults.push(name);
      }
    };
    shown(slot('header'), 'title');
    const close = root.querySelector('[data-slot="dialog-close"]');
    if (close !== null) shown(close, 'close');
    const actions = slot('footer').querySelectorAll('button, a');
    if (actions.length === 0) faults.push('no actions');
    for (const action of actions) shown(action, action.textContent!.trim());
    const body = slot('body').getBoundingClientRect();
    if (body.height > 0
      && (body.top < slot('header').getBoundingClientRect().bottom - 0.5
        || body.bottom > slot('footer').getBoundingClientRect().top + 0.5)) {
      faults.push('body');
    }
    return faults;
  });
}

export async function expectDialogWhole(dialog: Locator): Promise<void> {
  await expect(dialog).toBeVisible();
  await dialog.evaluate((element) => Promise.all(
    element.getAnimations().map((animation) => animation.finished)));
  const body = dialog.locator('[data-slot="dialog-body"]');
  for (const end of ['top', 'bottom']) {
    await body.evaluate((element, side) => {
      element.scrollTop = side === 'top' ? 0 : element.scrollHeight;
    }, end);
    await expect.poll(() => dialogFaults(dialog),
      `Dialog parts in view at the ${end}.`).toEqual([]);
  }
}
