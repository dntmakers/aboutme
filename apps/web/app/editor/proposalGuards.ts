import type { ProposalClaim, ProposalSource } from './proposals/types';

const SOURCE_KINDS: ReadonlySet<unknown> = new Set<ProposalSource['kind']>([
  'owner_statement', 'owner_document', 'resume', 'library_project',
]);

export function isRecord(value: unknown): value is Record<string, unknown> {
  return typeof value === 'object' && value !== null && !Array.isArray(value);
}

function areStrings(value: unknown): value is string[] {
  return Array.isArray(value)
    && value.every((item) => typeof item === 'string');
}

function isSource(value: unknown): value is ProposalSource {
  return isRecord(value)
    && SOURCE_KINDS.has(value.kind)
    && (value.note === undefined || typeof value.note === 'string');
}

export function areClaims(value: unknown): value is ProposalClaim[] {
  return Array.isArray(value) && value.every((claim) => isRecord(claim)
    && typeof claim.field === 'string'
    && typeof claim.line === 'string'
    && areStrings(claim.reasons)
    && areStrings(claim.numbers)
    && (claim.source === null || isSource(claim.source)));
}
