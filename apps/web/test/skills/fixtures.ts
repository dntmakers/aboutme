import { ref } from 'vue';
import { vi } from 'vitest';

import type {
  SkillEvidence,
  SkillEvidenceSkill,
} from '../../app/components/skills/skillEvidence';
import type {
  SkillEvidenceApi,
  SkillEvidenceResult,
} from '../../app/composables/skillEvidenceApi';
import type { AuthState } from '../../app/composables/useAuth';

export function skill(
  overrides: Partial<SkillEvidenceSkill> = {},
): SkillEvidenceSkill {
  return {
    key: 'postgresql',
    name: 'PostgreSQL',
    evidence: 'github',
    listings: [{ resumeId: 'r1', entryId: 'e1', name: 'PostgreSQL' }],
    matches: [{ projectId: 'p1', technology: 'Postgres 16' }],
    ...overrides,
  };
}

export function evidence(
  overrides: Partial<SkillEvidence> = {},
): SkillEvidence {
  return {
    aliasVersion: 1,
    evidenceAvailable: true,
    truncated: false,
    projectCount: 2,
    resumes: [
      { id: 'r1', title: 'Backend 2026', lng: 'en' },
      { id: 'r2', title: 'Data 2026', lng: 'vi' },
    ],
    projects: [{
      id: 'p1', name: 'Payments API', confirmedEvidence: 2, resumeIds: ['r1'],
    }],
    skills: [
      skill(),
      skill({
        key: 'kafka',
        name: 'Kafka',
        evidence: 'none',
        listings: [{ resumeId: 'r2', entryId: 'e2', name: 'Kafka' }],
        matches: [],
      }),
    ],
    ...overrides,
  };
}

export function ok(value: SkillEvidence = evidence()): SkillEvidenceResult {
  return { kind: 'ok', value };
}

export const unavailable: SkillEvidenceResult = {
  kind: 'failed', failure: 'unavailable',
};

export function rateLimited(
  retryAfterSeconds: number | null,
): SkillEvidenceResult {
  return { kind: 'failed', failure: 'rate-limited', retryAfterSeconds };
}

export function fakeApi() {
  return { read: vi.fn<SkillEvidenceApi['read']>() };
}

export function fakeAuth(initial: AuthState = 'authenticated') {
  const state = ref<AuthState>(initial);
  const refresh = vi.fn(async () => {});
  const recheckAccount = vi.fn((): Promise<boolean> | null => null);
  return {
    state,
    refresh,
    recheckAccount,
    auth: { authState: state, refresh, recheckAccount },
  };
}
