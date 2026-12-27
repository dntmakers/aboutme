import { registerEndpoint } from '@nuxt/test-utils/runtime';
import { setResponseStatus, type H3Event } from 'h3';

export const browser = {
  account: 'ada' as string | null,
  generation: 1,
  meFails: false,
  reads: 0,
  meGate: null as Promise<void> | null,
  beforeWrite: null as (() => void) | null,
  sent: [] as string[],
  accepted: [] as string[],
};

export function resetBrowser(): void {
  browser.account = 'ada';
  browser.generation = 1;
  browser.meFails = false;
  browser.reads = 0;
  browser.meGate = null;
  browser.beforeWrite = null;
  browser.sent = [];
  browser.accepted = [];
  sessionStorage.clear();
  loadNewPage();
}

export function loadNewPage(): void {
  clearNuxtData();
  clearNuxtState(['aboutme-account-pin', 'aboutme-account-seen']);
}

function currentToken(): string {
  return `csrf-${browser.account}-${browser.generation}`;
}

export function serveMe(): void {
  registerEndpoint('/api/v1/me', { method: 'GET', handler: async (event) => {
    browser.reads += 1;
    if (browser.meGate !== null) await browser.meGate;
    if (browser.meFails) {
      setResponseStatus(event, 503);
      return { error: { code: 'unavailable', message: 'x' } };
    }
    if (browser.account === null) {
      setResponseStatus(event, 401);
      return { error: { code: 'session_required', message: 'x' } };
    }
    return {
      data: {
        user: {
          id: browser.account,
          email: `${browser.account}@example.com`,
          name: browser.account,
          avatarKey: null,
          hasPassword: true,
        },
        csrfToken: currentToken(),
        identities: [],
      },
    };
  } });
}

export function serveWrite(
  path: string,
  method: 'POST' | 'PUT' | 'DELETE' = 'POST',
): void {
  registerEndpoint(path, {
    method,
    handler: (event: H3Event) => {
      const before = browser.beforeWrite;
      browser.beforeWrite = null;
      before?.();
      const token = Object.entries(event.node.req.headers).find(
        ([name]) => name.toLowerCase() === 'x-csrf-token',
      )?.[1] as string | undefined;
      browser.sent.push(token ?? '');
      if (browser.account === null || token !== currentToken()) {
        setResponseStatus(event, 403);
        return { error: { code: 'csrf_rejected', message: 'x' } };
      }
      browser.accepted.push(`${path} as ${browser.account}`);
      setResponseStatus(event, 204);
      return null;
    },
  });
}
