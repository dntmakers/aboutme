import { computed, ref, type Ref } from 'vue';

export type ReviewsBlockReason = 'public' | 'open-view';

export interface ReviewsSwitch {
  readonly value: boolean;
  readonly reason: ReviewsBlockReason | null;
}

export interface ReviewsSwitchInput {
  readonly stored: boolean | null;
  readonly wasLive: boolean;
  readonly live: boolean;
  readonly signInToView: boolean;
  readonly choice: boolean | null;
}

export function reviewsSwitch(input: ReviewsSwitchInput): ReviewsSwitch {
  const value = input.choice ?? input.stored ?? !input.wasLive;
  if (!input.live) return { value, reason: 'public' };
  if (input.signInToView) return { value: false, reason: 'open-view' };
  return { value, reason: null };
}

export function usePublishReviews(inputs: {
  readonly live: Ref<boolean>;
  readonly signInToView: Ref<boolean>;
}) {
  const stored = ref<boolean | null>(null);
  const wasLive = ref(false);
  const choice = ref<boolean | null>(null);
  const state = computed(() => reviewsSwitch({
    stored: stored.value,
    wasLive: wasLive.value,
    live: inputs.live.value,
    signInToView: inputs.signInToView.value,
    choice: choice.value,
  }));

  function sync(metadata: {
    readonly live: boolean;
    readonly reviewsEnabled?: boolean | null;
  }): void {
    stored.value = metadata.reviewsEnabled ?? null;
    wasLive.value = metadata.live;
    choice.value = null;
  }

  function set(value: boolean): void {
    choice.value = value;
  }

  function fields(): { readonly reviewsEnabled?: boolean } {
    return state.value.reason === null
      ? { reviewsEnabled: state.value.value }
      : {};
  }

  return { stored, state, sync, set, fields };
}
