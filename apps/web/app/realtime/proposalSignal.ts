import { readonly, ref, type InjectionKey, type Ref } from 'vue';

export interface ProposalSignal {
  readonly frames: Readonly<Ref<number>>;
  notify(): void;
}

export const ProposalSignalKey: InjectionKey<ProposalSignal>
  = Symbol('proposal-signal');

export function createProposalSignal(): ProposalSignal {
  const frames = ref(0);
  return {
    frames: readonly(frames),
    notify: () => {
      frames.value += 1;
    },
  };
}
