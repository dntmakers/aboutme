import { describe, expect, it, vi } from 'vitest';

import {
  createSkillEvidenceApi,
} from '../../app/composables/skillEvidenceApi';
import { evidence } from './fixtures';

const BASE = 'http://localhost/api/v1';

function respond(
  status: number,
  body?: unknown,
  headers: Record<string, string> = {},
): Response {
  return new Response(body === undefined ? null : JSON.stringify(body), {
    status,
    headers: { 'Content-Type': 'application/json', ...headers },
  });
}

function recorder(response: Response) {
  const requests: Request[] = [];
  const fetch = vi.fn(async (request: Request) => {
    requests.push(request.clone());
    return response;
  });
  return { requests, api: createSkillEvidenceApi({ baseUrl: BASE, fetch }) };
}

function problem(status: number, code: string, retry?: string): Response {
  return respond(
    status,
    { error: { code, message: 'fixed' } },
    retry === undefined ? {} : { 'Retry-After': retry },
  );
}

describe('skill evidence API', () => {
  it('reads the whole view with no query and no cache', async () => {
    const data = evidence();
    const { requests, api } = recorder(respond(200, { data }));

    expect(await api.read()).toEqual({ kind: 'ok', value: data });

    const [request] = requests;
    expect(request?.method).toBe('GET');
    const url = new URL(request!.url);
    expect(url.pathname).toBe('/api/v1/skill-evidence');
    expect(url.search).toBe('');
  });

  it('maps 401 to a lost session', async () => {
    const { api } = recorder(problem(401, 'session_required'));
    expect(await api.read())
      .toEqual({ kind: 'failed', failure: 'session-lost' });
  });

  it.each([
    ['30', 30],
    [undefined, null],
    ['soon', null],
  ])('maps 429 with Retry-After %s', async (header, seconds) => {
    const { api } = recorder(problem(429, 'rate_limited', header));
    expect(await api.read()).toEqual({
      kind: 'failed', failure: 'rate-limited', retryAfterSeconds: seconds,
    });
  });

  it.each([
    problem(500, 'internal_error'),
    respond(200, { data: { skills: [] } }),
    respond(200, {
      data: { ...evidence(), skills: [{ key: 'x', evidence: 'best' }] },
    }),
  ])('answers unavailable for a failure or an unknown shape', async (value) => {
    const { api } = recorder(value);
    expect(await api.read())
      .toEqual({ kind: 'failed', failure: 'unavailable' });
  });

  it('answers unavailable when the request cannot be sent', async () => {
    const api = createSkillEvidenceApi({
      baseUrl: BASE,
      fetch: async () => {
        throw new TypeError('offline');
      },
    });
    expect(await api.read())
      .toEqual({ kind: 'failed', failure: 'unavailable' });
  });
});
