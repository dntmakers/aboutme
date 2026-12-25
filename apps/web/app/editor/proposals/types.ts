import type {
  Customization,
  DateRange,
  PersonalDetail,
  PhotoCrop,
  Section,
  YearMonth,
} from '@aboutme/schema';

import type { Project } from '../../components/projects/projectDocument';
import type { CustomizationSetPath } from '../commands';
import type { PageFormat } from '../pageSettings';

export type ProjectContent = Pick<
  Project,
  | 'text'
  | 'dates'
  | 'repositoryUrl'
  | 'demoUrl'
  | 'technologies'
  | 'defaultLanguage'
>;
export type SectionType = Section['sectionType'];
export type ProposalEntry = Section['entries'][number];
export type ColumnId = 'main' | 'sidebar';

export type PartPlace
  = | {
    readonly area: 'entry';
    readonly sectionKey: string;
    readonly sectionName: string;
    readonly entryId: string;
    readonly entryTitle: string;
    readonly entryExists: boolean;
  }
  | {
    readonly area: 'section';
    readonly sectionKey: string;
    readonly sectionName: string;
  }
  | {
    readonly area:
      'structure' | 'metadata' | 'personal' | 'design' | 'photo';
  };

export type FieldRef
  = | { readonly area: 'metadata'; readonly field: 'title' | 'lng' }
    | { readonly area: 'personal'; readonly field: 'fullName' | 'headline' }
    | {
      readonly area: 'entry';
      readonly sectionType: SectionType;
      readonly field: string;
    }
    | { readonly area: 'section'; readonly field: 'displayName' | 'iconKey' }
    | {
      readonly area: 'customization';
      readonly path: CustomizationSetPath;
    };

export type ProposalValue
  = | { readonly type: 'text'; readonly text: string }
    | { readonly type: 'date'; readonly date: DateRange | YearMonth }
    | { readonly type: 'level'; readonly level: number }
    | { readonly type: 'language'; readonly lng: string }
    | { readonly type: 'hidden'; readonly hidden: boolean }
    | { readonly type: 'icon'; readonly iconKey: string }
    | {
      readonly type: 'setting';
      readonly value: string | number | boolean;
    };

export interface EntrySnapshot {
  readonly sectionType: SectionType;
  readonly entry: ProposalEntry;
  readonly projectName?: string;
}

export interface Position {
  readonly n: number;
  readonly total: number;
}

export interface NamedItem {
  readonly id: string;
  readonly name: string;
}

export interface Columns {
  readonly main: readonly NamedItem[];
  readonly sidebar: readonly NamedItem[];
}

export interface SectionSnapshot {
  readonly sectionType: SectionType;
  readonly name: string;
  readonly entries: readonly EntrySnapshot[];
}

export interface ProjectPageContent {
  readonly name: string;
  readonly role?: string;
  readonly dates?: DateRange;
  readonly technologies: readonly string[];
  readonly summary?: string;
  readonly outcome?: string;
  readonly description?: string;
  readonly repositoryUrl?: string;
  readonly demoUrl?: string;
}

export interface ProjectPin {
  readonly projectId: string;
  readonly name: string;
  readonly savedAt: string;
  readonly content: ProjectPageContent;
  readonly sharedPublic: boolean;
}

export interface SectionRef {
  readonly key: string;
  readonly sectionType: SectionType;
  readonly displayName: string;
}

export interface EntryRef {
  readonly id: string;
  readonly label: string;
}

export interface ProposalTarget {
  readonly section: SectionRef | null;
  readonly entry: EntryRef | null;
  readonly field: string | null;
}

export interface ProposalStructure {
  readonly main: readonly SectionRef[];
  readonly sidebar: readonly SectionRef[];
}

type Compared<K extends string, T> = {
  readonly kind: K;
  readonly current: T;
  readonly proposed: T;
};

export type ProposalItem = {
  readonly key: string;
  readonly status: 'pending' | 'applied' | 'stale';
  readonly target: ProposalTarget;
} & (
  | Compared<
    | 'title' | 'language' | 'fullName' | 'headline' | 'sectionName'
    | 'sectionIcon',
    string | null
  >
  | Compared<'details', readonly PersonalDetail[] | null>
  | Compared<'photo', boolean>
  | Compared<'photoCrop', PhotoCrop | null>
  | Compared<'structure', ProposalStructure>
  | Compared<'entryOrder', readonly EntryRef[] | null>
  | Compared<'section', Section | null>
  | Compared<'entry', ProposalEntry | null>
  | Compared<'entryField' | 'customization', unknown>
);

export interface ProposalProject extends ProjectContent {
  readonly id: string;
  readonly entryId: string;
  readonly slug: string;
  readonly revision: string;
  readonly updatedAt: string;
  readonly status: 'current' | 'changed' | 'missing';
}

export type FieldPart
  = | {
    readonly kind: 'plain';
    readonly field: FieldRef;
    readonly current: string | null;
    readonly proposed: string | null;
  }
  | {
    readonly kind: 'short';
    readonly field: FieldRef;
    readonly current: ProposalValue | null;
    readonly proposed: ProposalValue | null;
  }
  | {
    readonly kind: 'richText';
    readonly field: FieldRef;
    readonly current: string | null;
    readonly proposed: string | null;
  };

export type ProposalPartBody
  = | FieldPart
    | {
      readonly kind: 'contacts';
      readonly current: readonly PersonalDetail[];
      readonly proposed: readonly PersonalDetail[];
    }
    | {
      readonly kind: 'entryInsert';
      readonly entry: EntrySnapshot;
      readonly position?: Position;
    }
    | { readonly kind: 'entryDelete'; readonly entry: EntrySnapshot }
    | {
      readonly kind: 'entryOrder';
      readonly current: readonly NamedItem[];
      readonly proposed: readonly NamedItem[];
    }
    | {
      readonly kind: 'sectionInsert';
      readonly section: SectionSnapshot;
      readonly column?: ColumnId;
      readonly position?: Position;
    }
    | { readonly kind: 'sectionDelete'; readonly section: SectionSnapshot }
    | {
      readonly kind: 'placement';
      readonly current: Columns;
      readonly proposed: Columns;
    }
    | {
      readonly kind: 'photoCrop';
      readonly current: PhotoCrop | null;
      readonly proposed: PhotoCrop | null;
    }
    | {
      readonly kind: 'photoDelete';
      readonly currentCrop: PhotoCrop | null;
    }
    | {
      readonly kind: 'projectLink';
      readonly pin: ProjectPin;
      readonly entry?: EntrySnapshot;
      readonly fields: readonly FieldPart[];
      readonly position?: Position;
    }
    | {
      readonly kind: 'projectRefresh';
      readonly pin: ProjectPin;
      readonly fields: readonly FieldPart[];
    };

export type ProposalPart = ProposalPartBody & {
  readonly id: string;
  readonly place: PartPlace;
};

export type ClaimReason = 'achievement' | 'number' | 'fact';
export type ClaimSourceKind
  = | 'owner_statement'
    | 'owner_document'
    | 'resume'
    | 'library_project';

export interface ProposalClaim {
  readonly field: string;
  readonly line: string;
  readonly reasons: readonly ClaimReason[];
  readonly numbers: readonly string[];
  readonly source: {
    readonly kind: ClaimSourceKind;
    readonly note?: string;
  } | null;
}

export interface ProposalAssistant {
  readonly name: string;
  readonly connected: boolean;
}

export interface ProposalChange {
  readonly id: string;
  readonly sequence: number;
  readonly status: 'pending' | 'stale';
  readonly createdAt: string;
  readonly updatedAt: string;
  readonly items: readonly ProposalItem[];
  readonly projects: readonly ProposalProject[];
  readonly claims?: readonly ProposalClaim[];
}

export interface Proposal {
  readonly id: string;
  readonly assistant: ProposalAssistant;
  readonly createdAt: string;
  readonly expiresAt: string;
  readonly changes: readonly ProposalChange[];
}

export type PhotoSource
  = | { readonly kind: 'loading' }
    | { readonly kind: 'unavailable' }
    | {
      readonly kind: 'ready';
      readonly url: string;
      readonly crop: PhotoCrop | null;
    };

export interface ProposalContext {
  readonly lng: string;
  readonly dateFormat: Customization['dateFormat'];
  readonly pageFormat: PageFormat;
  readonly publicLink: string | null;
  readonly photo: PhotoSource;
  readonly sharedProjectIds: ReadonlySet<string>;
}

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
    | { readonly kind: 'revisionChanged' };

export interface GroupState {
  readonly alert?: GroupAlert;
}

export type ProposalList
  = | { readonly kind: 'loading' }
    | { readonly kind: 'failed' }
    | { readonly kind: 'ready'; readonly proposals: readonly Proposal[] };

export type ReviewState = 'on' | 'off' | 'unpublished';

export type ResultBanner = { readonly id: number } & (
  | { readonly kind: 'accepted'; readonly count: number }
  | { readonly kind: 'rejected'; readonly count: number }
  | { readonly kind: 'dismissed' }
  | { readonly kind: 'gone' }
);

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

export interface ProjectProposalContent extends ProjectContent {
  readonly slug: string;
}

export interface ProjectProposal {
  readonly id: string;
  readonly assistant: ProposalAssistant;
  readonly createdAt: string;
  readonly updatedAt: string;
  readonly expiresAt: string;
  readonly sequence: number;
  readonly kind: 'update' | 'delete';
  readonly status: 'pending' | 'stale';
  readonly proposed: ProjectProposalContent | null;
  readonly claims?: readonly ProposalClaim[];
}

export type ProjectProposalList
  = | { readonly kind: 'none' }
    | { readonly kind: 'loading' }
    | { readonly kind: 'failed' }
    | {
      readonly kind: 'ready';
      readonly current: ProjectProposalContent;
      readonly proposals: readonly ProjectProposal[];
    };

export type ProjectResultBanner = { readonly id: number } & (
  | { readonly kind: 'accepted'; readonly publicCount: number }
  | { readonly kind: 'gone' }
);
