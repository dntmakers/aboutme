<script setup lang="ts">
import type { PersonalDetail } from '@aboutme/schema';
import { computed } from 'vue';

import type {
  Columns,
  EntrySnapshot,
  NamedItem,
  ProposalContext,
  ProposalPart,
} from '../../../editor/proposals/types';
import { editorControlsCopy } from '../../../i18n/editor-controls';
import { editorFieldsCopy } from '../../../i18n/editor-fields';
import { editorProposalsCopy } from '../../../i18n/editor-proposals';
import { editorSectionsCopy } from '../../../i18n/editor-sections';
import {
  formatValue,
  movedIds,
  partHeading,
  type ShortText,
} from './proposalFormat';
import ProposalObject from './ProposalObject.vue';
import ProposalOrder, { type OrderList } from './ProposalOrder.vue';
import ProposalPhoto from './ProposalPhoto.vue';
import ProposalProject from './ProposalProject.vue';
import ProposalRichPair from './ProposalRichPair.vue';
import ProposalShortRow from './ProposalShortRow.vue';
import ProposalValuePair from './ProposalValuePair.vue';

const props = defineProps<{
  readonly part: ProposalPart;
  readonly context: ProposalContext;
  readonly proposedOnly?: boolean;
  readonly openEntry?: boolean;
  readonly nested?: boolean;
}>();
const { locale } = useLocale();
const copy = computed(() => editorProposalsCopy[locale.value]);
const controls = computed(() => editorControlsCopy[locale.value].controls);
const heading = computed(() => partHeading(props.part, locale.value));
const sectionTypes = computed(
  () => editorSectionsCopy[locale.value].sectionTypes,
);

const short = computed(() => {
  const part = props.part;
  if (part.kind !== 'short') return undefined;
  const format = (value: typeof part.current): ShortText | null =>
    value === null
      ? null
      : formatValue(value, part.field, props.context, locale.value);
  return {
    current: format(part.current),
    proposed: format(part.proposed),
    absent: part.field.area === 'customization'
      ? copy.value.default
      : copy.value.empty,
  };
});

interface ContactRow {
  readonly id: string;
  readonly type: string;
  readonly detail: PersonalDetail;
  readonly display: string | null;
  readonly change: 'added' | 'changed' | 'removed' | null;
}

function displayLabel(detail: PersonalDetail): string {
  const personal = editorFieldsCopy[locale.value].personal;
  const label = {
    short: personal.shortAddress,
    full: personal.fullAddress,
    label: personal.labelDisplay,
  }[detail.display ?? 'short'];
  return `${personal.showAs}: ${label}`;
}

function contactRows(
  rows: readonly PersonalDetail[],
  other: readonly PersonalDetail[],
  side: 'current' | 'proposed',
): readonly ContactRow[] {
  const personal = editorFieldsCopy[locale.value].personal;
  return rows.map((detail) => {
    const match = other.find((item) => item.id === detail.id);
    const differs = match !== undefined
      && JSON.stringify(match) !== JSON.stringify(detail);
    let change: ContactRow['change'] = null;
    if (match === undefined) {
      change = side === 'proposed' ? 'added' : 'removed';
    } else if (differs && side === 'proposed') change = 'changed';
    return {
      id: detail.id,
      type: personal[detail.type],
      detail,
      display: differs && match.display !== detail.display
        ? displayLabel(detail)
        : null,
      change,
    };
  });
}

const contacts = computed(() => {
  const part = props.part;
  if (part.kind !== 'contacts') return undefined;
  const current = contactRows(part.current, part.proposed, 'current');
  const proposed = contactRows(part.proposed, part.current, 'proposed');
  const count = (change: ContactRow['change']) =>
    [...current, ...proposed].filter((row) => row.change === change).length;
  return {
    current,
    proposed,
    summary: copy.value.itemSummary(
      count('added'), count('changed'), count('removed')),
  };
});

function orderList(
  items: readonly NamedItem[],
  before: readonly NamedItem[] | null,
): OrderList {
  if (before === null) return { items };
  const ids = before.map((item) => item.id);
  const moved = movedIds(ids, items.map((item) => item.id));
  return {
    items: items.map((item) => {
      const at = ids.indexOf(item.id);
      return {
        ...item,
        marked: at < 0 || moved.has(item.id),
        note: moved.has(item.id)
          ? copy.value.movedFrom(at + 1)
          : undefined,
      };
    }),
  };
}

const order = computed(() => {
  const part = props.part;
  if (part.kind !== 'entryOrder') return undefined;
  return {
    current: [orderList(part.current, null)],
    proposed: [orderList(part.proposed, part.current)],
  };
});

function columnLists(
  columns: Columns,
  before: Columns | null,
): readonly OrderList[] {
  return (['main', 'sidebar'] as const).map((column) => {
    const items = columns[column];
    const label = controls.value[column];
    if (before === null) return { label, items };
    const here = before[column].map((item) => item.id);
    const moved = movedIds(here, items.map((item) => item.id));
    const otherColumn = column === 'main' ? 'sidebar' : 'main';
    return {
      label,
      items: items.map((item) => {
        const same = here.indexOf(item.id);
        const elsewhere = before[otherColumn]
          .findIndex((old) => old.id === item.id);
        let note: string | undefined;
        if (elsewhere >= 0) {
          note = copy.value.movedFromColumn(
            controls.value[otherColumn], elsewhere + 1);
        } else if (moved.has(item.id)) {
          note = copy.value.movedFrom(same + 1);
        }
        return { ...item, marked: note !== undefined || same < 0, note };
      }),
    };
  });
}

const placement = computed(() => {
  const part = props.part;
  if (part.kind !== 'placement') return undefined;
  return {
    current: columnLists(part.current, null),
    proposed: columnLists(part.proposed, part.current),
  };
});

function entryKey(snapshot: EntrySnapshot): string {
  return snapshot.entry.id;
}
</script>

<template>
  <div
    class="grid min-w-0 gap-2"
    :data-part-kind="part.kind"
  >
    <component
      :is="nested ? 'h6' : 'h5'"
      class="text-sm font-semibold [overflow-wrap:anywhere]"
      data-part-heading
    >
      {{ heading }}
    </component>

    <ProposalValuePair
      v-if="part.kind === 'plain'"
      :lang="context.lng"
      :plain="{ current: part.current, proposed: part.proposed }"
      :proposed-only="proposedOnly"
    />
    <ProposalShortRow
      v-else-if="part.kind === 'short' && short"
      :absent="short.absent"
      :current="short.current"
      :proposed="short.proposed"
      :proposed-only="proposedOnly"
    />
    <ProposalRichPair
      v-else-if="part.kind === 'richText'"
      :current="part.current"
      :lang="context.lng"
      :proposed="part.proposed"
      :proposed-only="proposedOnly"
    />
    <ProposalValuePair
      v-else-if="contacts"
      :lang="context.lng"
      :proposed-only="proposedOnly"
      :summary="contacts.summary"
    >
      <template
        v-for="side in (['current', 'proposed'] as const)"
        :key="side"
        #[side]
      >
        <ul
          class="grid gap-1"
          :class="contacts[side].some((row) => row.change !== null)
            ? 'pl-3' : ''"
        >
          <li
            v-for="row in contacts[side]"
            :key="row.id"
            :class="row.change !== null && !proposedOnly
              && side === 'proposed'
              ? '-ml-3 border-l-[3px] border-foreground pl-[9px]' : ''"
            :data-mark="
              row.change === null || proposedOnly ? undefined
              : side === 'current' ? 'removed' : 'changed'
            "
          >
            <component
              :is="row.change === null || proposedOnly ? 'span'
                : side === 'current' ? 'del' : 'ins'"
              :class="row.change === 'removed'
                ? 'text-muted-foreground line-through decoration-1'
                : 'no-underline'"
            >
              <span class="font-semibold">{{ row.type }}</span>:
              <bdi>{{ row.detail.value }}</bdi>
              <template v-if="row.detail.label">
                · <bdi>{{ row.detail.label }}</bdi>
              </template>
              <span v-if="row.display !== null"> · {{ row.display }}</span>
              <span v-if="row.detail.isHidden"> · {{ copy.hidden }}</span>
            </component>
          </li>
          <li
            v-if="contacts[side].length === 0"
            class="text-muted-foreground"
          >
            {{ copy.empty }}
          </li>
        </ul>
      </template>
    </ProposalValuePair>
    <template v-else-if="part.kind === 'entryInsert'">
      <ProposalObject
        :context="context"
        :open="openEntry"
        :snapshot="part.entry"
      />
      <p
        v-if="part.position"
        class="text-xs text-muted-foreground"
      >
        {{ copy.position(part.position.n, part.position.total) }}
      </p>
    </template>
    <template v-else-if="part.kind === 'entryDelete'">
      <ProposalObject
        v-if="!proposedOnly"
        :context="context"
        :snapshot="part.entry"
      />
      <p class="text-sm">
        {{ copy.deleteEntryNote }}
      </p>
    </template>
    <ProposalValuePair
      v-else-if="order"
      :lang="context.lng"
      :proposed-only="proposedOnly"
    >
      <template #current>
        <ProposalOrder :lists="order.current" />
      </template>
      <template #proposed>
        <ProposalOrder :lists="order.proposed" />
      </template>
    </ProposalValuePair>
    <template
      v-else-if="part.kind === 'sectionInsert'
        || part.kind === 'sectionDelete'"
    >
      <p
        v-if="part.kind === 'sectionInsert' || !proposedOnly"
        class="text-sm text-muted-foreground"
      >
        {{ sectionTypes[part.section.sectionType] }}
        <template
          v-if="part.kind === 'sectionInsert' && part.column && part.position"
        >
          · {{ controls[part.column] }}
          · {{ copy.position(part.position.n, part.position.total) }}
        </template>
      </p>
      <template v-if="part.kind === 'sectionInsert' || !proposedOnly">
        <p class="text-xs font-semibold text-muted-foreground">
          {{ copy.sectionEntries(part.section.entries.length) }}
        </p>
        <ProposalObject
          v-for="snapshot in part.section.entries"
          :key="entryKey(snapshot)"
          :context="context"
          :snapshot="snapshot"
        />
      </template>
      <p
        v-if="part.kind === 'sectionDelete'"
        class="text-sm"
      >
        {{ copy.deleteSectionNote(part.section.entries.length) }}
      </p>
    </template>
    <ProposalValuePair
      v-else-if="placement"
      :lang="context.lng"
      :proposed-only="proposedOnly"
    >
      <template #current>
        <ProposalOrder :lists="placement.current" />
      </template>
      <template #proposed>
        <ProposalOrder :lists="placement.proposed" />
      </template>
    </ProposalValuePair>
    <ProposalPhoto
      v-else-if="part.kind === 'photoCrop'"
      :current-crop="part.current"
      :lang="context.lng"
      :photo="context.photo"
      :proposed-crop="part.proposed"
      :proposed-only="proposedOnly"
    />
    <ProposalPhoto
      v-else-if="part.kind === 'photoDelete'"
      :current-crop="part.currentCrop"
      :lang="context.lng"
      :photo="context.photo"
      :proposed-only="proposedOnly"
      remove
    />
    <template v-else-if="part.kind === 'projectLink'">
      <ProposalObject
        v-if="part.entry"
        :context="context"
        :open="openEntry"
        :snapshot="part.entry"
      />
      <ProposalPart
        v-for="(field, index) in (part.entry ? [] : part.fields)"
        :key="index"
        :context="context"
        nested
        :part="{ ...field, id: `${part.id}-${index}`, place: part.place }"
        :proposed-only="proposedOnly"
      />
      <p
        v-if="part.position"
        class="text-xs text-muted-foreground"
      >
        {{ copy.position(part.position.n, part.position.total) }}
      </p>
      <ProposalProject
        :context="context"
        :pin="part.pin"
        :proposed-only="proposedOnly"
      />
    </template>
    <template v-else-if="part.kind === 'projectRefresh'">
      <ProposalPart
        v-for="(field, index) in part.fields"
        :key="index"
        :context="context"
        nested
        :part="{ ...field, id: `${part.id}-${index}`, place: part.place }"
        :proposed-only="proposedOnly"
      />
      <p
        v-if="!proposedOnly"
        class="text-sm"
      >
        {{ copy.projectRefreshNote }}
      </p>
      <ProposalProject
        :context="context"
        :pin="part.pin"
        :proposed-only="proposedOnly"
      />
    </template>
  </div>
</template>
