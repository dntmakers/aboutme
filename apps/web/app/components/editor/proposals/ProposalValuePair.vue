<script setup lang="ts">
import { computed, onBeforeUnmount, onMounted, onUpdated, ref } from 'vue';

import { Button } from '@/components/ui/button';
import { wordMarks } from '../../../editor/proposalMarks';
import { editorProposalsCopy } from '../../../i18n/editor-proposals';

const COLLAPSED_PX = 240;

const props = withDefaults(
  defineProps<{
    readonly lang: string;
    readonly plain?: {
      readonly current: string | null;
      readonly proposed: string | null;
    };
    readonly proposedOnly?: boolean;
    readonly summary?: string;
    readonly skipped?: boolean;
    readonly collapsible?: boolean;
  }>(),
  {
    plain: undefined,
    proposedOnly: false,
    summary: undefined,
    skipped: false,
    collapsible: true,
  },
);

const { locale } = useLocale();
const copy = computed(() => editorProposalsCopy[locale.value]);
const marks = computed(() =>
  props.plain === undefined || props.proposedOnly
    ? undefined
    : wordMarks(props.plain.current ?? '', props.plain.proposed ?? ''));
const tooLong = computed(
  () => props.skipped || marks.value?.skipped === true,
);
const summaryText = computed(() => {
  if (props.summary !== undefined) return props.summary;
  const value = marks.value;
  if (value === undefined || value.skipped) return undefined;
  return copy.value.markSummary(value.added, value.removed);
});

const currentBody = ref<HTMLElement | null>(null);
const proposedBody = ref<HTMLElement | null>(null);
const overflows = ref(false);
const markBelow = ref(false);
const expanded = ref(false);
let observer: ResizeObserver | undefined;

function measure(): void {
  if (!props.collapsible) return;
  const bodies = [currentBody.value, proposedBody.value]
    .filter((body): body is HTMLElement => body !== null);
  overflows.value = bodies.some((body) => body.scrollHeight > COLLAPSED_PX);
  markBelow.value = bodies.some((body) => {
    const top = body.getBoundingClientRect().top;
    return [...body.querySelectorAll('ins, del, [data-mark]')].some(
      (mark) => mark.getBoundingClientRect().bottom - top > COLLAPSED_PX,
    );
  });
}

onMounted(() => {
  measure();
  if (typeof ResizeObserver === 'undefined') return;
  observer = new ResizeObserver(measure);
  for (const body of [currentBody.value, proposedBody.value]) {
    if (body !== null) observer.observe(body);
  }
});
onUpdated(measure);
onBeforeUnmount(() => observer?.disconnect());

const clipped = computed(() => overflows.value && !expanded.value);
const clipClass = 'max-h-[240px] overflow-hidden border-b border-b-border';
const blockClass
  = 'rounded-[10px] border px-3 py-2.5 text-sm leading-normal '
    + '[overflow-wrap:anywhere] forced-colors:border';
</script>

<template>
  <div class="grid min-w-0 gap-2">
    <div
      class="grid min-w-0 gap-2"
      :class="proposedOnly ? '' : '@min-[36rem]:grid-cols-2 @min-[36rem]:gap-3'"
    >
      <div
        v-if="!proposedOnly"
        class="grid min-w-0 content-start gap-1"
        data-side="current"
      >
        <p class="text-xs font-semibold text-muted-foreground">
          {{ copy.current }}
        </p>
        <div :class="[blockClass, 'border-transparent bg-surface-mist']">
          <div
            ref="currentBody"
            :class="clipped ? clipClass : ''"
            :lang="lang"
          >
            <template v-if="plain !== undefined">
              <span
                v-if="!plain.current"
                class="text-muted-foreground"
              >{{ copy.empty }}</span>
              <p
                v-else
                class="whitespace-pre-wrap"
              >
                <template v-if="marks && !marks.skipped">
                  <component
                    :is="segment.marked ? 'del' : 'span'"
                    v-for="(segment, index) in marks.current"
                    :key="index"
                    :class="segment.marked
                      ? 'text-muted-foreground line-through decoration-1' : ''"
                  >
                    {{ segment.text }}
                  </component>
                </template><template
                  v-else
                >
                  {{ plain.current }}
                </template>
              </p>
            </template>
            <slot
              v-else
              name="current"
            />
          </div>
        </div>
      </div>
      <div
        class="grid min-w-0 content-start gap-1"
        data-side="proposed"
      >
        <p class="text-xs font-semibold text-muted-foreground">
          {{ copy.proposed }}
        </p>
        <div :class="[blockClass, 'border-input bg-background']">
          <div
            ref="proposedBody"
            :class="clipped ? clipClass : ''"
            :lang="lang"
          >
            <template v-if="plain !== undefined">
              <span
                v-if="!plain.proposed"
                class="text-muted-foreground"
              >{{ copy.empty }}</span>
              <p
                v-else
                class="whitespace-pre-wrap"
              >
                <template v-if="marks && !marks.skipped">
                  <component
                    :is="segment.marked ? 'ins' : 'span'"
                    v-for="(segment, index) in marks.proposed"
                    :key="index"
                    :class="segment.marked
                      ? 'rounded-[2px] bg-accent underline '
                        + 'decoration-foreground '
                        + 'decoration-2 underline-offset-[3px]' : ''"
                  >
                    {{ segment.text }}
                  </component>
                </template><template
                  v-else
                >
                  {{ plain.proposed }}
                </template>
              </p>
            </template>
            <slot
              v-else
              name="proposed"
            />
          </div>
        </div>
      </div>
    </div>
    <Button
      v-if="overflows"
      :aria-expanded="expanded"
      class="h-auto min-h-9 justify-self-start px-0 text-left
        whitespace-normal"
      data-action="proposal-show-more"
      size="sm"
      type="button"
      variant="link"
      @click="expanded = !expanded"
    >
      {{
        expanded ? copy.showLess
        : markBelow ? `${copy.showMore} · ${copy.marksBelow}` : copy.showMore
      }}
    </Button>
    <p
      v-if="tooLong && !proposedOnly"
      class="text-xs text-muted-foreground"
      data-marks-skipped
    >
      {{ copy.marksSkipped }}
    </p>
    <p
      v-if="summaryText !== undefined && !proposedOnly"
      class="sr-only"
      data-mark-summary
    >
      {{ summaryText }}
    </p>
  </div>
</template>
