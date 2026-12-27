import {
  expect,
  type Browser,
  type BrowserContext,
  type Page,
} from '@playwright/test';
import { constants } from 'node:fs';
import { lstat, open, rename, writeFile } from 'node:fs/promises';

export const MODE = process.env.ABOUTME_BROWSER_MODE ?? '';
export const ORIGIN = 'https://aboutme.vn';
const ACCOUNT_PATH = '/uat-input/account.env';
const REQUEST_PATH = '/uat-input/request.json';
const PHASE_PATH = '/uat-control/phase.json';
const REPLY_PATH = '/uat-reply/result.json';

const CHANNEL_LIMIT_BYTES = 1024;
const CHANNEL_POLL_MS = 1_000;
export const WAIT_RESPONSE_MS = 30_000;
export const WAIT_NAVIGATION_MS = 60_000;

export const PHASES = [
  'prepared',
  'maintenance',
  'serving',
  'retired',
  'finish',
] as const;
export type Phase = (typeof PHASES)[number];

export interface Challenge {
  readonly requestId: string;
  readonly digest: string;
  readonly phase: Phase;
  readonly nonce: string;
}

export interface ProofRequest {
  readonly requestId: string;
  readonly action: string;
  readonly digest: string;
  readonly slug: string;
  readonly replacementWitness: boolean;
}

export function stage(name: string): void {
  console.log(`${MODE}-stage:${name}`);
}

async function readBounded(path: string): Promise<string | null> {
  const info = await lstat(path).catch(() => null);
  if (info === null) return null;
  if (!info.isFile() || info.size > CHANNEL_LIMIT_BYTES) {
    throw new Error('channel file is not a bounded regular file');
  }
  const handle = await open(path, constants.O_RDONLY | constants.O_NOFOLLOW);
  try {
    return await handle.readFile('utf8');
  } finally {
    await handle.close();
  }
}

function closedObject(
  raw: string,
  keys: readonly string[],
): Record<string, unknown> {
  const value = JSON.parse(raw) as Record<string, unknown>;
  if (
    value === null ||
    typeof value !== 'object' ||
    Object.keys(value).sort().join() !== [...keys].sort().join()
  ) {
    throw new Error('channel object has unknown or missing fields');
  }
  return value;
}

export async function readRequest(): Promise<ProofRequest> {
  const raw = await readBounded(REQUEST_PATH);
  if (raw === null) throw new Error('proof request is missing');
  const value = closedObject(raw, [
    'requestId',
    'action',
    'digest',
    'slugs',
    'replacementWitness',
    ...(MODE === 'hostops-prod-view-pass' ? ['witnessSlug'] : []),
  ]);
  const slugs = value.slugs;
  const slug =
    Array.isArray(slugs) && slugs.length === 1 ? String(slugs[0]) : '';
  const action =
    MODE === 'hostops-prod-totp' ? 'totp-rotate' : 'view-pass-rotate';
  if (
    !/^[A-Za-z0-9_-]{43}$/u.test(String(value.requestId)) ||
    !/^sha256:[0-9a-f]{64}$/u.test(String(value.digest)) ||
    !/^[a-z0-9]+(?:-[a-z0-9]+)*$/u.test(slug) ||
    value.action !== action ||
    typeof value.replacementWitness !== 'boolean' ||
    (MODE === 'hostops-prod-view-pass' && value.witnessSlug !== slug)
  ) {
    throw new Error('proof request is malformed');
  }
  return {
    requestId: String(value.requestId),
    action,
    digest: String(value.digest),
    slug,
    replacementWitness: value.replacementWitness,
  };
}

export async function nextChallenge(
  request: ProofRequest,
  seen: Set<string>,
  deadline: number,
): Promise<Challenge | null> {
  while (Date.now() < deadline) {
    const raw = await readBounded(PHASE_PATH);
    if (raw !== null) {
      const value = closedObject(raw, [
        'requestId',
        'digest',
        'phase',
        'nonce',
      ]);
      const nonce = String(value.nonce);
      if (
        value.requestId !== request.requestId ||
        value.digest !== request.digest ||
        !PHASES.includes(value.phase as Phase) ||
        !/^[A-Za-z0-9_-]{43}$/u.test(nonce)
      ) {
        throw new Error('challenge does not match the request');
      }
      if (!seen.has(nonce)) {
        seen.add(nonce);
        return value as unknown as Challenge;
      }
    }
    await new Promise((resolve) => setTimeout(resolve, CHANNEL_POLL_MS));
  }
  return null;
}

export async function reply(
  challenge: Challenge,
  result: 'pass' | 'fail',
): Promise<void> {
  const temporary = `${REPLY_PATH}.tmp`;
  await writeFile(temporary, `${JSON.stringify({ ...challenge, result })}\n`, {
    mode: 0o600,
  });
  await rename(temporary, REPLY_PATH);
}

export async function accountFields(
  names: readonly string[],
): Promise<string[]> {
  const handle = await open(
    ACCOUNT_PATH,
    constants.O_RDONLY | constants.O_NOFOLLOW,
  );
  let raw: string;
  try {
    raw = await handle.readFile('utf8');
  } finally {
    await handle.close();
  }
  const fields = new Map<string, string>();
  for (const line of raw.split('\n')) {
    const at = line.indexOf('=');
    if (at > 0 && !line.startsWith('#'))
      fields.set(line.slice(0, at), line.slice(at + 1));
  }
  return names.map((name) => {
    const value = fields.get(name);
    if (value === undefined || value === '')
      throw new Error('account file is missing a field');
    return value;
  });
}

export async function newContext(browser: Browser): Promise<BrowserContext> {
  return browser.newContext({
    baseURL: ORIGIN,
    locale: 'en-US',
    serviceWorkers: 'block',
  });
}

export async function hydrated(page: Page): Promise<void> {
  await expect
    .poll(
      () =>
        page.evaluate(() =>
          Boolean(
            (
              document.getElementById('__nuxt') as
                (HTMLElement & { __vue_app__?: unknown }) | null
            )?.__vue_app__,
          ),
        ),
      { timeout: WAIT_RESPONSE_MS },
    )
    .toBe(true);
}

export async function visit(page: Page, path: string): Promise<void> {
  await page.goto(path, { timeout: WAIT_NAVIGATION_MS });
  await hydrated(page);
}

export interface Probe {
  readonly status: number;
  readonly body: string;
  readonly date: string;
}

export async function probe(
  page: Page,
  path: string,
  method = 'GET',
): Promise<Probe> {
  return page.evaluate(
    async ([target, verb]) => {
      const controller = new AbortController();
      const response = await fetch(target as string, {
        body: verb === 'POST' ? '{}' : undefined,
        cache: 'no-store',
        credentials: 'include',
        headers: verb === 'POST' ? { 'Content-Type': 'application/json' } : {},
        method: verb,
        redirect: 'manual',
        signal: controller.signal,
      });
      const binary = /\/(photo|pdf|og\.png)$|\/live\//u.test(target as string);
      const body = binary ? '' : await response.text();
      controller.abort();
      return {
        body,
        date: response.headers.get('date') ?? '',
        status: response.status,
      };
    },
    [path, method],
  );
}

export async function expectStatus(
  page: Page,
  path: string,
  status: number,
): Promise<void> {
  if ((await probe(page, path)).status !== status)
    throw new Error('unexpected public status');
}
