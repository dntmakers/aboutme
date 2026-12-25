import type { ResumeProposal } from './proposalsApi';
import type { Revision } from './types';

export type ProposalListState
  = | { readonly kind: 'loading' }
    | { readonly kind: 'failed' }
    | {
      readonly kind: 'ready';
      readonly revision: Revision;
      readonly proposals: readonly ResumeProposal[];
    };

export type ProposalActionKind = 'accept' | 'reject' | 'dismiss';

export type CardAlert
  = | 'changed'
    | 'staleNow'
    | 'revisionChanged'
    | 'invalid'
    | 'network'
    | 'busy'
    | 'failed';

export interface CardState {
  readonly updated?: boolean;
  readonly alert?: CardAlert;
  readonly busy?: ProposalActionKind;
  readonly retry?: ProposalActionKind;
}

export type GroupAlert
  = | { readonly kind: 'changedAll' }
    | { readonly kind: 'staleAll'; readonly count: number }
    | { readonly kind: 'invalidAll' }
    | { readonly kind: 'revisionChanged' }
    | { readonly kind: 'failed' };

export interface GroupState {
  readonly alert?: GroupAlert;
}

export type ResultContent
  = | { readonly kind: 'accepted'; readonly count: number }
    | { readonly kind: 'rejected'; readonly count: number }
    | { readonly kind: 'dismissed' }
    | { readonly kind: 'gone' };

export type ResultBanner = { readonly id: number } & ResultContent;

export type Announcement
  = | {
    readonly kind: 'arrived';
    readonly count: number;
    readonly name: string;
  }
  | { readonly kind: 'withdrawn' };

export interface AllDialog {
  readonly kind: 'accept' | 'reject';
  readonly proposalId: string;
  readonly phase: 'confirm' | 'busy' | 'network' | 'later';
}

export type FocusRequest
  = | { readonly kind: 'card'; readonly changeId: string }
    | { readonly kind: 'group'; readonly proposalId: string }
    | { readonly kind: 'banner' }
    | { readonly kind: 'empty' };

export type ReviewState = 'on' | 'off' | 'unpublished';
