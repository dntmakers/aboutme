import type {
  ProjectProposal,
  ProjectProposalContent,
  Proposal,
} from './proposals/types';
import type { Revision } from './types';

export type ProposalListState
  = | { readonly kind: 'loading' }
    | { readonly kind: 'failed' }
    | {
      readonly kind: 'ready';
      readonly revision: Revision;
      readonly proposals: readonly Proposal[];
    };

export type ProposalActionKind = 'accept' | 'reject' | 'dismiss';

export type CardAlert
  = | 'changed'
    | 'staleNow'
    | 'revisionChanged'
    | 'invalid'
    | 'projectLinked'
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
    | { readonly kind: 'projectLinkedAll' }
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

export interface ResultPlace {
  readonly proposalId: string;
  readonly before: string | null;
}

export type ResultBanner = {
  readonly id: number;
  readonly at?: ResultPlace;
} & ResultContent;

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

export type ProjectProposalListState
  = | { readonly kind: 'none' }
    | { readonly kind: 'loading' }
    | { readonly kind: 'failed' }
    | {
      readonly kind: 'ready';
      readonly revision: string;
      readonly current: ProjectProposalContent;
      readonly publishedResumeIds: readonly string[];
      readonly proposals: readonly ProjectProposal[];
    };

export type ProjectCardAlert
  = | Exclude<CardAlert, 'revisionChanged' | 'projectLinked'>
    | 'slugTaken'
    | 'slugHeld';

export interface ProjectCardState {
  readonly updated?: boolean;
  readonly alert?: ProjectCardAlert;
  readonly busy?: ProposalActionKind;
  readonly retry?: ProposalActionKind;
}

export type ProjectResultBanner = { readonly id: number } & (
  | { readonly kind: 'accepted'; readonly publicCount: number }
  | { readonly kind: 'gone' }
);

export type ProjectFocusRequest
  = | { readonly kind: 'card'; readonly proposalId: string }
    | { readonly kind: 'accept'; readonly proposalId: string }
    | { readonly kind: 'banner' }
    | { readonly kind: 'heading' };

export interface ProjectConfirmation {
  readonly kind: 'delete' | 'address';
  readonly proposalId: string;
  readonly slug: string;
}
