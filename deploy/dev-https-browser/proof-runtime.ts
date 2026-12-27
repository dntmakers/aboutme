import { chromium, test as containerTest, type Browser } from '@playwright/test';
import { cp } from 'node:fs/promises';
import { basename } from 'node:path';
import { TEMP_DIR } from './proof-paths';

function nativeTest(profile: string): typeof containerTest {
  return containerTest.extend<object, { browser: Browser }>({
    browser: [async ({}, use, workerInfo) => {
      // One Chromium process owns a user data directory at a time (Chromium user data directory docs).
      const copy = `${TEMP_DIR}/profile-${workerInfo.workerIndex}`;
      await cp(profile, copy, {
        filter: (source) => !basename(source).startsWith('Singleton'),
        recursive: true,
      });
      const context = await chromium.launchPersistentContext(copy, {
        channel: 'chromium', chromiumSandbox: true, headless: true,
      });
      const browser = context.browser();
      if (browser === null) throw new Error('persistent context has no browser');
      await use(browser);
      await context.close();
    }, { scope: 'worker' }],
  });
}

export const NATIVE = process.env.ABOUTME_PROOF_NATIVE === '1';

export const test = NATIVE
  ? nativeTest(process.env.ABOUTME_PROOF_PROFILE_DIR ?? '')
  : containerTest;
