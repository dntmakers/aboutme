import { CURRENT_VERSION } from '@aboutme/schema/released';

import type { components } from '../api/generated/openapi';
import type { ServerValidationIssue, ValidatedStaleWinner } from './attempt';
import { areClaims, isRecord } from './proposalGuards';
import {
  dataOf,
  parseAcceptedResponse,
  parseError,
  parseStale,
  retryAfterMs,
  safeIssues,
} from './resumeApiParsing';
import { compareRevision, parentETag, parseRevision } from './revision';
import type { AcceptedResume, EditorRuntime, Revision } from './types';

type Schemas = components['schemas'];
export type ResumeProposalList = Schemas['ResumeProposalList'];
export type ResumeProposal = Schemas['ResumeProposal'];
export type ResumeProposalChange = Schemas['ResumeProposalChange'];
export type ResumeProposalItem = Schemas['ResumeProposalItem'];
export type ProposalSelection
  = Schemas['ResumeProposalDecision']['changes'][number];

export type ProposalReadResult<T>
  = | { readonly kind: 'ok'; readonly value: T }
    | { readonly kind: 'not-found' }
    | { readonly kind: 'session-lost' }
    | {
      readonly kind: 'rate-limited';
      readonly retryAfterMs: number | null;
    }
    | { readonly kind: 'network' }
    | { readonly kind: 'failed' };

export interface ProposalWrite {
  readonly operation: 'accept' | 'reject';
  readonly resumeId: string;
  readonly proposalId: string;
  readonly changes: readonly ProposalSelection[];
  readonly revision?: Revision;
  readonly ownerId: string;
  readonly idempotencyKey: string;
}

export type ProposalWriteResult
  = | { readonly kind: 'accepted'; readonly resume: AcceptedResume }
    | { readonly kind: 'done' }
    | { readonly kind: 'changed' }
    | { readonly kind: 'stale' }
    | { readonly kind: 'project-linked' }
    | {
      readonly kind: 'revision';
      readonly winner: ValidatedStaleWinner;
    }
    | {
      readonly kind: 'invalid';
      readonly issues: readonly ServerValidationIssue[];
    }
    | { readonly kind: 'gone' }
    | {
      readonly kind: 'rate-limited' | 'public-state-busy';
      readonly retryAfterMs: number | null;
    }
    | { readonly kind: 'session-lost' }
    | { readonly kind: 'csrf-rejected' }
    | { readonly kind: 'network' }
    | { readonly kind: 'failed' };

export interface ProposalsApi {
  list(resumeId: string): Promise<ProposalReadResult<ResumeProposalList>>;
  write(
    write: ProposalWrite,
    csrfToken: string,
  ): Promise<ProposalWriteResult>;
}

export function freezeProposalWrite(
  input: Omit<ProposalWrite, 'idempotencyKey'>,
  runtime: Pick<EditorRuntime, 'uuid'>,
): ProposalWrite {
  return Object.freeze({
    ...input,
    changes: Object.freeze(input.changes.map(({ id, sequence }) =>
      Object.freeze({ id, sequence }))),
    idempotencyKey: runtime.uuid(),
  });
}

function isChange(value: unknown): value is ResumeProposalChange {
  return isRecord(value)
    && typeof value.id === 'string'
    && Number.isSafeInteger(value.sequence)
    && (value.status === 'pending' || value.status === 'stale')
    && Array.isArray(value.items)
    && value.items.every((item) => isRecord(item)
      && typeof item.key === 'string'
      && typeof item.kind === 'string'
      && isRecord(item.target))
    && Array.isArray(value.projects)
    && value.projects.every((project) => isRecord(project)
      && isRecord(project.text))
    && areClaims(value.claims);
}

function isProposal(value: unknown): value is ResumeProposal {
  return isRecord(value)
    && typeof value.id === 'string'
    && isRecord(value.assistant)
    && typeof value.assistant.name === 'string'
    && typeof value.assistant.connected === 'boolean'
    && Array.isArray(value.changes)
    && value.changes.every(isChange);
}

function parseList(value: unknown): ResumeProposalList {
  if (
    !isRecord(value)
    || !Array.isArray(value.proposals)
    || !value.proposals.every(isProposal)
  ) {
    throw new Error('invalid proposal list');
  }
  return {
    revision: parseRevision(value.revision),
    proposals: value.proposals,
  };
}

function base(resumeId: string): string {
  return `/api/v1/resumes/${encodeURIComponent(resumeId)}/proposals`;
}

function writeRequest(write: ProposalWrite, csrfToken: string): Request {
  const headers: Record<string, string> = {
    'Content-Type': 'application/json',
    'Idempotency-Key': write.idempotencyKey,
    'X-CSRF-Token': csrfToken,
  };
  if (write.operation === 'accept') {
    headers['If-Match'] = parentETag(write.revision as Revision);
    headers['X-Resume-Schema-Version'] = String(CURRENT_VERSION);
  }
  return new Request(
    `${base(write.resumeId)}/${encodeURIComponent(write.proposalId)}`
    + `/${write.operation}`,
    {
      method: 'POST',
      cache: 'no-store',
      credentials: 'include',
      headers,
      body: JSON.stringify({ changes: write.changes }),
    },
  );
}

async function mapFailure(response: Response): Promise<ProposalWriteResult> {
  if (response.status === 412) {
    try {
      const stale = await parseStale(response);
      return stale.kind === 'stale'
        ? { kind: 'revision', winner: stale.winner }
        : { kind: 'failed' };
    } catch {
      return { kind: 'failed' };
    }
  }
  const error = await parseError(response).catch(() => null);
  const code = error?.code ?? '';
  switch (response.status) {
    case 401:
      return { kind: 'session-lost' };
    case 403:
      return code === 'csrf_rejected'
        ? { kind: 'csrf-rejected' }
        : { kind: 'failed' };
    case 404:
      return { kind: 'gone' };
    case 409:
      if (code === 'proposal_changed') return { kind: 'changed' };
      if (code === 'proposal_stale') return { kind: 'stale' };
      return code === 'project_already_linked'
        ? { kind: 'project-linked' }
        : { kind: 'failed' };
    case 422:
      if (code !== 'document_invalid') return { kind: 'failed' };
      try {
        return { kind: 'invalid', issues: safeIssues(error?.issues ?? []) };
      } catch {
        return { kind: 'invalid', issues: [] };
      }
    case 429:
      return { kind: 'rate-limited', retryAfterMs: retryAfterMs(response) };
    case 503:
      return {
        kind: 'public-state-busy',
        retryAfterMs: retryAfterMs(response),
      };
    default:
      return { kind: 'failed' };
  }
}

export function createProposalsApi(
  fetcher: typeof fetch = fetch,
): ProposalsApi {
  return {
    async list(resumeId) {
      let response: Response;
      try {
        response = await fetcher(new Request(base(resumeId), {
          method: 'GET',
          cache: 'no-store',
          credentials: 'include',
          headers: { Accept: 'application/json' },
        }));
      } catch {
        return { kind: 'network' };
      }
      if (response.status === 401) return { kind: 'session-lost' };
      if (response.status === 404) return { kind: 'not-found' };
      if (response.status === 429) {
        return { kind: 'rate-limited', retryAfterMs: retryAfterMs(response) };
      }
      if (response.status !== 200) return { kind: 'failed' };
      try {
        return {
          kind: 'ok',
          value: parseList(dataOf(await response.json())),
        };
      } catch {
        return { kind: 'failed' };
      }
    },
    async write(write, csrfToken) {
      let response: Response;
      try {
        response = await fetcher(writeRequest(write, csrfToken));
      } catch {
        return { kind: 'network' };
      }
      if (write.operation === 'reject') {
        return response.status === 204
          ? { kind: 'done' }
          : mapFailure(response);
      }
      if (response.status !== 200) return mapFailure(response);
      try {
        const resume = await parseAcceptedResponse(response);
        if (
          resume.metadata.id !== write.resumeId
          || compareRevision(resume.revision, write.revision as Revision) <= 0
        ) {
          throw new Error('accept response mismatch');
        }
        return { kind: 'accepted', resume };
      } catch {
        return { kind: 'failed' };
      }
    },
  };
}
