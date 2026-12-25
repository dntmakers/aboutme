<script setup lang="ts">
import { CircleHelp } from '@lucide/vue';
import { computed, nextTick, ref } from 'vue';

import { Button } from '@/components/ui/button';
import type { ProposalClaim } from '../../editor/proposals/types';
import { proposalClaimsCopy } from '../../i18n/proposal-claims';

const SHOWN = 5;

const props = defineProps<{
  readonly claims?: readonly ProposalClaim[];
  readonly headingId: string;
}>();
const { locale } = useLocale();
const copy = computed(() => proposalClaimsCopy[locale.value]);
const all = ref(false);
const list = ref<HTMLElement | null>(null);
const ordered = computed(() => {
  const claims = props.claims ?? [];
  return [
    ...claims.filter((claim) => claim.source === null),
    ...claims.filter((claim) => claim.source !== null),
  ];
});
const shown = computed(
  () => (all.value ? ordered.value : ordered.value.slice(0, SHOWN)),
);

async function showAll(): Promise<void> {
  all.value = true;
  await nextTick();
  list.value?.querySelectorAll('li')[SHOWN]?.focus();
}
</script>

<template>
  <div
    v-if="ordered.length > 0"
    class="mt-1 grid min-w-0 gap-3 border-t border-hairline pt-3"
    data-proposal-claims
  >
    <h4
      :id="headingId"
      class="text-sm leading-normal font-semibold text-foreground"
    >
      {{ copy.heading }}
    </h4>
    <ul
      ref="list"
      class="m-0 grid list-none gap-3 p-0"
    >
      <li
        v-for="(claim, index) in shown"
        :key="`${claim.field}-${index}`"
        class="grid min-w-0 gap-1"
        :data-unsourced="claim.source === null ? '' : undefined"
        tabindex="-1"
      >
        <p
          v-if="claim.source === null"
          class="flex flex-wrap items-center gap-2 text-xs leading-normal
            font-semibold text-foreground"
        >
          <span
            class="inline-flex items-center gap-1 rounded-full border
              border-input px-2 py-0.5"
            data-unsourced-chip
          >
            <CircleHelp
              :size="14"
              aria-hidden="true"
            />
            {{ copy.unsourced }}
          </span>
          <span
            v-if="claim.numbers.length > 0"
            class="tabular-nums"
            data-claim-numbers
          >{{ claim.numbers.join(', ') }}</span>
        </p>
        <p
          class="text-sm leading-normal font-medium [overflow-wrap:anywhere]"
          data-claim-line
        >
          <bdi>{{ claim.line }}</bdi>
        </p>
        <p
          v-if="claim.source !== null"
          class="text-sm leading-normal [overflow-wrap:anywhere]
            text-muted-foreground"
          data-claim-source
        >
          {{ copy.source[claim.source.kind](claim.source.note ?? '') }}
        </p>
      </li>
    </ul>
    <Button
      v-if="!all && ordered.length > SHOWN"
      class="justify-self-start"
      data-action="proposal-claims-more"
      size="sm"
      type="button"
      variant="link"
      @click="showAll"
    >
      {{ copy.more(ordered.length - SHOWN) }}
    </Button>
  </div>
</template>
