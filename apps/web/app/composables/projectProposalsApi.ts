import type { components } from '../api/generated/openapi';
import { areClaims, isRecord } from '../editor/proposalGuards';
import {
  dataOf,
  parseError,
  retryAfterMs,
  safeIssues,
} from '../editor/resumeApiParsing';
import type { ServerValidationIssue } from '../editor/attempt';
import type {
  ProjectProposal,
  ProjectProposalContent,
} from '../editor/proposals/types';
import {
  isProject,
  type Project,
} from '../components/projects/projectDocument';

type Schemas = components['schemas'];
type ProposalListData = Schemas['ProjectProposalListResponse']['data'];
export type ProjectProposalItem = ProjectProposal;
export type ProjectProposalData
  = Omit<ProposalListData, 'current' | 'proposals'> & {
    readonly current: ProjectProposalContent;
    readonly proposals: readonly ProjectProposal[];
  };
export type ProjectChangedResumes = Schemas['ProjectChangedResumes'];

export type ProjectProposalReadResult
  = | { readonly kind: 'ok'; readonly value: ProjectProposalData }
    | { readonly kind: 'not-found' }
    | { readonly kind: 'session-lost' }
    | {
      readonly kind: 'rate-limited';
      readonly retryAfterMs: number | null;
    }
    | { readonly kind: 'network' }
    | { readonly kind: 'failed' };

export interface ProjectProposalWrite {
  readonly operation: 'accept' | 'reject';
  readonly projectId: string;
  readonly proposalId: string;
  readonly sequence: number;
  readonly revision?: string;
  readonly idempotencyKey: string;
}

export type ProjectProposalWriteResult
  = | {
    readonly kind: 'accepted';
    readonly project: Project | null;
    readonly changedResumes: ProjectChangedResumes;
  }
  | { readonly kind: 'done' }
  | { readonly kind: 'changed' }
  | { readonly kind: 'stale' }
  | { readonly kind: 'revision' }
  | { readonly kind: 'slug-taken' }
  | { readonly kind: 'slug-held' }
  | { readonly kind: 'reauth-required' }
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

export interface ProjectProposalsApi {
  list(projectId: string): Promise<ProjectProposalReadResult>;
  write(
    write: ProjectProposalWrite,
    csrfToken: string,
  ): Promise<ProjectProposalWriteResult>;
}

function isContent(value: unknown): value is ProjectProposalContent {
  return isRecord(value)
    && typeof value.slug === 'string'
    && typeof value.defaultLanguage === 'string'
    && isRecord(value.text);
}

function isProposal(value: unknown): value is ProjectProposal {
  if (
    !isRecord(value)
    || typeof value.id !== 'string'
    || !Number.isSafeInteger(value.sequence)
    || !isRecord(value.assistant)
    || typeof value.assistant.name !== 'string'
    || typeof value.assistant.connected !== 'boolean'
    || (value.status !== 'pending' && value.status !== 'stale')
    || !areClaims(value.claims)
  ) return false;
  if (value.kind === 'delete') return value.proposed === null;
  return value.kind === 'update'
    && (isContent(value.proposed)
      || (value.status === 'stale' && value.proposed === null));
}

function isChangedResumes(value: unknown): value is ProjectChangedResumes {
  return Array.isArray(value) && value.every((resume) => isRecord(resume)
    && typeof resume.id === 'string'
    && typeof resume.revision === 'string');
}

function parseData(value: unknown): ProjectProposalData {
  if (
    !isRecord(value)
    || typeof value.revision !== 'string'
    || !isContent(value.current)
    || !Array.isArray(value.publishedResumeIds)
    || !value.publishedResumeIds.every((id) => typeof id === 'string')
    || !Array.isArray(value.proposals)
    || !value.proposals.every(isProposal)
  ) {
    throw new Error('invalid project proposals');
  }
  return {
    revision: value.revision,
    current: value.current,
    publishedResumeIds: value.publishedResumeIds,
    proposals: value.proposals,
  };
}

function base(projectId: string): string {
  return `/api/v1/projects/${encodeURIComponent(projectId)}/proposals`;
}

async function mapFailure(
  response: Response,
): Promise<ProjectProposalWriteResult> {
  const error = await parseError(response).catch(() => null);
  const code = error?.code ?? '';
  switch (response.status) {
    case 401:
      return { kind: 'session-lost' };
    case 403:
      if (code === 'csrf_rejected') return { kind: 'csrf-rejected' };
      return code === 'reauth_required'
        ? { kind: 'reauth-required' }
        : { kind: 'failed' };
    case 404:
      return { kind: 'gone' };
    case 409:
      if (code === 'proposal_changed') return { kind: 'changed' };
      if (code === 'proposal_stale') return { kind: 'stale' };
      if (code === 'project_slug_taken') return { kind: 'slug-taken' };
      return code === 'project_slug_held'
        ? { kind: 'slug-held' }
        : { kind: 'failed' };
    case 412:
      return code === 'revision_mismatch'
        ? { kind: 'revision' }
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

export function createProjectProposalsApi(
  fetcher: typeof fetch = fetch,
): ProjectProposalsApi {
  return {
    async list(projectId) {
      let response: Response;
      try {
        response = await fetcher(new Request(base(projectId), {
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
          value: parseData(dataOf(await response.json())),
        };
      } catch {
        return { kind: 'failed' };
      }
    },
    async write(write, csrfToken) {
      const headers: Record<string, string> = {
        'Content-Type': 'application/json',
        'Idempotency-Key': write.idempotencyKey,
        'X-CSRF-Token': csrfToken,
      };
      if (write.operation === 'accept') {
        headers['If-Match'] = `"r${write.revision}"`;
      }
      let response: Response;
      try {
        response = await fetcher(new Request(
          `${base(write.projectId)}/`
          + `${encodeURIComponent(write.proposalId)}/${write.operation}`,
          {
            method: 'POST',
            cache: 'no-store',
            credentials: 'include',
            headers,
            body: JSON.stringify({ sequence: write.sequence }),
          },
        ));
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
        const data = dataOf(await response.json());
        if (
          !isRecord(data)
          || !(data.project === null || isProject(data.project))
          || !isChangedResumes(data.changedResumes)
        ) {
          return { kind: 'failed' };
        }
        return {
          kind: 'accepted',
          project: data.project,
          changedResumes: data.changedResumes,
        };
      } catch {
        return { kind: 'failed' };
      }
    },
  };
}
