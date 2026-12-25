import type { Proposal, ProposalItem } from './proposals/types';
import type { ResumeProposal, ResumeProposalItem } from './proposalsApi';

function displayItem(item: ResumeProposalItem): ProposalItem {
  return item as unknown as ProposalItem;
}

export function displayProposal(proposal: ResumeProposal): Proposal {
  return {
    ...proposal,
    changes: proposal.changes.map((change) => ({
      ...change,
      items: change.items.map(displayItem),
    })),
  };
}
