import { createApiClient, type ApiClientOptions } from '../api/client';
import {
  isSkillEvidence,
  type SkillEvidence,
} from '../components/skills/skillEvidence';

export type SkillEvidenceResult
  = | { readonly kind: 'ok'; readonly value: SkillEvidence }
    | { readonly kind: 'failed'; readonly failure: 'session-lost' }
    | { readonly kind: 'failed'; readonly failure: 'unavailable' }
    | {
      readonly kind: 'failed';
      readonly failure: 'rate-limited';
      readonly retryAfterSeconds: number | null;
    };

export interface SkillEvidenceApi {
  read(): Promise<SkillEvidenceResult>;
}

const UNAVAILABLE = { kind: 'failed', failure: 'unavailable' } as const;

function retryAfterSeconds(response: Response): number | null {
  const value = response.headers.get('Retry-After');
  if (value === null || !/^[0-9]+$/u.test(value)) return null;
  const seconds = Number(value);
  return Number.isSafeInteger(seconds) ? seconds : null;
}

export function createSkillEvidenceApi(
  options: ApiClientOptions = {},
): SkillEvidenceApi {
  const client = createApiClient(options);
  return {
    async read() {
      try {
        const { data, response } = await client.GET('/skill-evidence', {
          cache: 'no-store',
        });
        if (response.status === 401) {
          return { kind: 'failed', failure: 'session-lost' };
        }
        if (response.status === 429) {
          return {
            kind: 'failed',
            failure: 'rate-limited',
            retryAfterSeconds: retryAfterSeconds(response),
          };
        }
        const value: unknown = response.ok ? data?.data : undefined;
        return isSkillEvidence(value) ? { kind: 'ok', value } : UNAVAILABLE;
      } catch {
        return UNAVAILABLE;
      }
    },
  };
}
