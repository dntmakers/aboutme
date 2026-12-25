import { CURRENT_VERSION } from '@aboutme/schema/released';
import { describe, expect, it, vi } from 'vitest';

import {
  createProposalsApi,
  freezeProposalWrite,
} from '../../../app/editor/proposalsApi';
import { parseRevision } from '../../../app/editor/revision';
import { acceptedFixture } from '../fixture';
import { apiChange, apiProposal } from './support';

function json(
  status: number,
  body: unknown,
  headers: Record<string, string> = {},
): Response {
  return new Response(body === null ? null : JSON.stringify(body), {
    status,
    headers: { 'Content-Type': 'application/json', ...headers },
  });
}

function write(operation: 'accept' | 'reject') {
  return freezeProposalWrite(
    {
      operation,
      resumeId: 'resume-1',
      proposalId: 'p1',
      changes: [{ id: 'a', sequence: 3 }],
      revision: operation === 'accept' ? parseRevision('4') : undefined,
      ownerId: 'owner-1',
    },
    { uuid: () => 'key-1' },
  );
}

async function answer(
  response: Response,
  operation: 'accept' | 'reject' = 'accept',
) {
  const fetcher = vi.fn().mockResolvedValue(response);
  return createProposalsApi(fetcher).write(write(operation), 'csrf-1');
}

function refusal(status: number, code: string, details?: unknown) {
  return json(status, { error: { code, message: 'no', details } });
}

describe('proposals API', () => {
  it('sends accept with If-Match and the key, reject without', async () => {
    const fetcher = vi.fn().mockResolvedValue(json(204, null));
    const api = createProposalsApi(fetcher);
    await api.write(write('accept'), 'csrf-1');
    await api.write(write('reject'), 'csrf-1');
    const [accept, reject] = fetcher.mock.calls.map((c) => c[0] as Request);
    expect(accept!.url).toContain(
      '/api/v1/resumes/resume-1/proposals/p1/accept');
    expect(accept!.headers.get('If-Match')).toBe('"r4"');
    expect(accept!.headers.get('Idempotency-Key')).toBe('key-1');
    expect(accept!.headers.get('X-CSRF-Token')).toBe('csrf-1');
    expect(await accept!.json()).toEqual({
      changes: [{ id: 'a', sequence: 3 }],
    });
    expect(reject!.headers.get('If-Match')).toBeNull();
  });

  it('returns the saved resume on accept', async () => {
    const { document, metadata } = acceptedFixture();
    const result = await answer(json(
      200,
      {
        data: {
          ...metadata, id: 'resume-1', revision: '5', document,
        },
      },
      { 'ETag': '"r5"', 'X-Resume-Schema-Version': String(CURRENT_VERSION) },
    ));
    expect(result.kind).toBe('accepted');
  });

  it.each([
    [401, 'session_required', 'session-lost'],
    [403, 'csrf_rejected', 'csrf-rejected'],
    [404, 'resume_not_found', 'gone'],
    [409, 'proposal_changed', 'changed'],
    [409, 'proposal_stale', 'stale'],
    [409, 'project_already_linked', 'project-linked'],
    [409, 'idempotency_key_reuse', 'failed'],
    [429, 'rate_limited', 'rate-limited'],
    [503, 'public_state_busy', 'public-state-busy'],
    [500, 'internal_error', 'failed'],
  ])('maps %i %s to %s', async (status, code, kind) => {
    expect((await answer(refusal(status, code))).kind).toBe(kind);
  });

  it('keeps the winner of a 412', async () => {
    const result = await answer(refusal(412, 'revision_mismatch', {
      revision: '9',
      document: acceptedFixture().document,
    }));
    expect(result).toMatchObject({
      kind: 'revision', winner: { revision: '9' },
    });
  });

  it('keeps issue paths of document_invalid', async () => {
    const result = await answer(refusal(422, 'document_invalid', {
      issues: [{ path: 'content.work', code: 'too_long', message: 'x' }],
    }));
    expect(result).toEqual({
      kind: 'invalid',
      issues: [{ path: 'content.work', code: 'too_long' }],
    });
  });

  it('reports no answer as network', async () => {
    const api = createProposalsApi(vi.fn().mockRejectedValue(new Error('x')));
    expect((await api.write(write('reject'), 'c')).kind).toBe('network');
    expect((await api.list('resume-1')).kind).toBe('network');
  });

  it.each([
    ['claims', { claims: undefined }],
    ['a readable claim', { claims: [{ line: 'x', source: {} }] }],
    ['a project it can show', { projects: [{ id: 'p', text: null }] }],
    ['a target', { items: [{ key: 'k', kind: 'title', status: 'pending' }] }],
  ])('refuses a change without %s', async (_name, over) => {
    const api = createProposalsApi(vi.fn().mockResolvedValue(json(200, {
      data: {
        revision: '2',
        proposals: [
          apiProposal('p1', [{ ...apiChange('a'), ...over } as never]),
        ],
      },
    })));
    expect((await api.list('resume-1')).kind).toBe('failed');
  });

  it('parses the list and refuses a malformed one', async () => {
    const good = createProposalsApi(vi.fn().mockResolvedValue(
      json(200, { data: { revision: '2', proposals: [] } })));
    expect(await good.list('resume-1')).toEqual({
      kind: 'ok', value: { revision: '2', proposals: [] },
    });
    const bad = createProposalsApi(vi.fn().mockResolvedValue(
      json(200, { data: { revision: '2', proposals: [{}] } })));
    expect((await bad.list('resume-1')).kind).toBe('failed');
    const off = createProposalsApi(vi.fn().mockResolvedValue(
      refusal(404, 'resume_not_found')));
    expect((await off.list('resume-1')).kind).toBe('not-found');
  });
});
