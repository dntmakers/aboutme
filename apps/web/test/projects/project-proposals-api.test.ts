import { describe, expect, it, vi } from 'vitest';

import {
  createProjectProposalsApi,
  type ProjectProposalWrite,
} from '../../app/composables/projectProposalsApi';

function json(status: number, body: unknown): Response {
  return new Response(body === null ? null : JSON.stringify(body), {
    status,
    headers: { 'Content-Type': 'application/json' },
  });
}

const accept: ProjectProposalWrite = {
  operation: 'accept',
  projectId: 'proj-1',
  proposalId: 'p1',
  sequence: 2,
  revision: '7',
  idempotencyKey: 'key-1',
};

describe('project proposals API', () => {
  it('sends the sequence, revision and key', async () => {
    const fetcher = vi.fn().mockResolvedValue(
      json(200, { data: { project: null, changedResumes: [] } }));
    const result = await createProjectProposalsApi(fetcher)
      .write(accept, 'csrf-1');
    const request = fetcher.mock.calls[0]![0] as Request;
    expect(request.url).toContain(
      '/api/v1/projects/proj-1/proposals/p1/accept');
    expect(request.headers.get('If-Match')).toBe('"r7"');
    expect(request.headers.get('Idempotency-Key')).toBe('key-1');
    expect(await request.json()).toEqual({ sequence: 2 });
    expect(result).toEqual({
      kind: 'accepted', project: null, changedResumes: [],
    });
  });

  it.each([
    [401, 'session_required', 'session-lost'],
    [403, 'csrf_rejected', 'csrf-rejected'],
    [403, 'reauth_required', 'reauth-required'],
    [404, 'project_not_found', 'gone'],
    [409, 'proposal_changed', 'changed'],
    [409, 'proposal_stale', 'stale'],
    [409, 'project_slug_taken', 'slug-taken'],
    [409, 'project_slug_held', 'slug-held'],
    [412, 'revision_mismatch', 'revision'],
    [422, 'document_invalid', 'invalid'],
    [429, 'rate_limited', 'rate-limited'],
    [503, 'public_state_busy', 'public-state-busy'],
    [500, 'internal_error', 'failed'],
  ])('maps %i %s to %s', async (status, code, kind) => {
    const api = createProjectProposalsApi(vi.fn().mockResolvedValue(
      json(status, { error: { code, message: 'no' } })));
    expect((await api.write(accept, 'csrf-1')).kind).toBe(kind);
  });

  it('reports no answer as network', async () => {
    const api = createProjectProposalsApi(
      vi.fn().mockRejectedValue(new Error('x')));
    expect((await api.write(accept, 'c')).kind).toBe('network');
    expect((await api.list('proj-1')).kind).toBe('network');
  });

  const content = {
    slug: 'shop', defaultLanguage: 'en', text: { en: { name: 'Shop' } },
  };
  const waiting = {
    id: 'p1',
    assistant: { name: 'Assistant', connected: true },
    createdAt: '2026-12-25T09:00:00Z',
    updatedAt: '2026-12-25T09:00:00Z',
    expiresAt: '2027-01-08T09:00:00Z',
    sequence: 1,
    kind: 'update',
    status: 'pending',
    proposed: content,
    claims: [],
  };
  const list = async (proposal: unknown) => createProjectProposalsApi(
    vi.fn().mockResolvedValue(json(200, { data: {
      revision: '7', current: content, publishedResumeIds: [],
      proposals: [proposal],
    } }))).list('proj-1');

  it.each([
    ['an update', waiting],
    ['a deletion', { ...waiting, kind: 'delete', proposed: null }],
    ['an unreadable stale update',
      { ...waiting, status: 'stale', proposed: null }],
  ])('lists %s', async (_name, proposal) => {
    expect(await list(proposal)).toMatchObject({
      kind: 'ok', value: { proposals: [proposal] },
    });
  });

  it.each([
    ['a pending update without content', { ...waiting, proposed: null }],
    ['a deletion with content', { ...waiting, kind: 'delete' }],
    ['no claims', { ...waiting, claims: undefined }],
    ['a claim of another shape', { ...waiting, claims: [{ line: 1 }] }],
  ])('refuses %s', async (_name, proposal) => {
    expect((await list(proposal)).kind).toBe('failed');
  });

  it('refuses a malformed list', async () => {
    const api = createProjectProposalsApi(vi.fn().mockResolvedValue(
      json(200, { data: { proposals: [] } })));
    expect((await api.list('proj-1')).kind).toBe('failed');
  });
});
