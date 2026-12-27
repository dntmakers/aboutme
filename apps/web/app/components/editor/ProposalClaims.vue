<script setup lang="ts">
import { computed, nextTick, ref } from 'vue';

import { Button } from '@/components/ui/button';
import type { ProposalClaim } from '../../editor/proposals/types';
import { proposalClaimsCopy } from '../../i18n/proposal-claims';

const SHOWN = 5;
const LINE_LIMIT = 200;
const NOTE_LIMIT = 80;

const props = withDefaults(defineProps<{
  readonly claims: readonly ProposalClaim[];
  readonly headingId: string;
  readonly headingTag?: 'h4' | 'h5';
  readonly stale?: boolean;
}>(), { headingTag: 'h5' });
const { locale } = useLocale();
const copy = computed(() => proposalClaimsCopy[locale.value]);
const all = ref(false);
const list = ref<HTMLElement | null>(null);
const unsourced = computed(
  () => props.claims.some((claim) => claim.source === null),
);
const ordered = computed(() => [
  ...props.claims.filter((claim) => claim.source === null),
  ...props.claims.filter((claim) => claim.source !== null),
]);

function clip(text: string, limit: number): string {
  const points = [...text];
  return points.length > limit
    ? `${points.slice(0, limit - 1).join('')}…`
    : text;
}

const shown = computed(() => ordered.value
  .slice(0, all.value ? undefined : SHOWN)
  .map(({ line, numbers, source }) => ({
    line: clip(line, LINE_LIMIT),
    numbers: clip(numbers.join(', '), LINE_LIMIT),
    source: source && {
      ...copy.value.source[source.kind],
      note: clip(source.note ?? '', NOTE_LIMIT),
    },
  })));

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
    <component
      :is="headingTag"
      :id="headingId"
      class="text-sm leading-normal font-semibold text-foreground"
    >
      {{ copy.heading }}
    </component>
    <p
      v-if="unsourced && !stale"
      class="-mt-2 text-sm leading-normal text-muted-foreground"
      data-claims-check
    >
      {{ copy.check }}
    </p>
    <ul
      ref="list"
      class="m-0 grid list-none gap-3 p-0"
    >
      <li
        v-for="(claim, index) in shown"
        :key="index"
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
            class="inline-flex items-center rounded-full border border-input
              px-2 py-0.5"
            data-unsourced-chip
          >
            {{ copy.unsourced }}
          </span>
          <span
            v-if="claim.numbers !== ''"
            class="min-w-0 tabular-nums [overflow-wrap:anywhere]"
            data-claim-numbers
          >{{ claim.numbers }}</span>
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
          {{ claim.source.before
          }}<bdi v-if="claim.source.note !== ''">{{ claim.source.note }}</bdi>{{
            claim.source.after }}
        </p>
      </li>
    </ul>
    <Button
      v-if="!all && ordered.length > SHOWN"
      class="h-auto min-h-9 justify-self-start px-0 text-left
        whitespace-normal"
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
