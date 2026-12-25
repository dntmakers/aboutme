import type { ComputedRef, InjectionKey } from 'vue';

export interface WaitingPlaces {
  readonly entries: ReadonlyMap<string, string>;
  readonly personal: string | null;
}

export interface WaitingNotices {
  readonly places: ComputedRef<WaitingPlaces>;
  show(changeId: string): void;
}

export const WaitingNoticesKey: InjectionKey<WaitingNotices>
  = Symbol('waiting-notices');
