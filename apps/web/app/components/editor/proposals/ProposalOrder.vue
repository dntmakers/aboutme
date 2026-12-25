<script setup lang="ts">
import { computed } from 'vue';

import { editorProposalsCopy } from '../../../i18n/editor-proposals';
import { namedEntry } from './proposalFormat';

export interface OrderList {
  readonly label?: string;
  readonly items: readonly {
    readonly id: string;
    readonly name: string;
    readonly marked?: boolean;
    readonly note?: string;
  }[];
}

const props = defineProps<{ readonly lists: readonly OrderList[] }>();
const { locale } = useLocale();
const copy = computed(() => editorProposalsCopy[locale.value]);
</script>

<template>
  <div class="grid gap-2">
    <div
      v-for="(list, index) in props.lists"
      :key="index"
    >
      <p
        v-if="list.label"
        class="text-xs font-semibold text-muted-foreground"
      >
        {{ list.label }}
      </p>
      <p
        v-if="list.items.length === 0"
        class="text-muted-foreground"
      >
        {{ copy.empty }}
      </p>
      <ol class="list-decimal pl-6">
        <li
          v-for="item in list.items"
          :key="item.id"
          class="[overflow-wrap:anywhere]"
          :data-mark="item.marked ? 'changed' : undefined"
        >
          <component
            :is="item.marked && !item.note ? 'ins' : 'span'"
            class="no-underline"
            :class="item.marked
              ? 'ml-1 block border-l-[3px] border-foreground pl-[9px]'
              : ''"
          >
            <bdi>{{ namedEntry(item.name, locale) }}</bdi>
            <span
              v-if="item.note"
              class="text-muted-foreground"
            > · {{ item.note }}</span>
          </component>
        </li>
      </ol>
    </div>
  </div>
</template>
