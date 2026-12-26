import type {
  Customization,
  DateRange,
  PersonalDetail,
  PhotoCrop,
  Section,
  YearMonth,
} from '@aboutme/schema';

import type { components } from '../../api/generated/openapi';
import type { CustomizationSetPath } from '../commands';
import type { PageFormat } from '../pageSettings';

type Schemas = components['schemas'];
export type SectionRef = Schemas['ProposalSectionRef'];
export type EntryRef = Schemas['ProposalEntryRef'];
export type ProposalTarget = Schemas['ProposalTarget'];
export type ProposalStructure = Schemas['ProposalStructure'];
export type ProposalProject = Schemas['ProposalProject'];
export type ProposalClaim = Schemas['ProposalClaim'];
export type ProposalSource = Schemas['ProposalSource'];
export type ProjectProposalContent = Schemas['ReplaceProjectRequest'] & {
  readonly slug: string;
};
export type ProjectProposal = Omit<Schemas['ProjectProposal'], 'proposed'> & {
  readonly proposed: ProjectProposalContent | null;
};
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
    | { readonly type: 'linked'; readonly linked: boolean }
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

export type ProposalItemKind = Schemas['ResumeProposalItem']['kind'];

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
  | { readonly kind: 'unreadable'; readonly was: ProposalItemKind }
);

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

export type ProposalChange
  = Omit<Schemas['ResumeProposalChange'], 'items'> & {
    readonly items: readonly ProposalItem[];
    readonly unreadable?: boolean;
  };

export type Proposal = Omit<Schemas['ResumeProposal'], 'changes'> & {
  readonly changes: readonly ProposalChange[];
};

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
  readonly checkingProjectIds: ReadonlySet<string>;
  readonly places: ReadonlyMap<string, ReadonlySet<string>>;
}
