<script setup lang="ts">
import { useId } from 'vue';

defineProps<{
  readonly caption: string;
  readonly head: readonly string[];
  readonly rows: readonly (readonly string[])[];
}>();

const captionId = useId();
</script>

<template>
  <div
    :aria-labelledby="captionId"
    class="overflow-x-auto focus-visible:outline-2 focus-visible:outline-ring"
    role="region"
    tabindex="0"
  >
    <table
      class="w-full border-collapse text-left"
      :class="head.length >= 3 && 'min-w-[32rem]'"
    >
      <caption
        :id="captionId"
        class="pb-2 text-left text-sm font-semibold"
      >
        {{ caption }}
      </caption>
      <thead>
        <tr>
          <th
            v-for="(cell, column) in head"
            :key="column"
            class="border-b border-border px-3 py-2.5 text-left align-top
              text-sm font-semibold"
            scope="col"
          >
            {{ cell }}
          </th>
        </tr>
      </thead>
      <tbody>
        <tr
          v-for="(row, index) in rows"
          :key="index"
        >
          <td
            v-for="(cell, column) in row"
            :key="column"
            class="px-3 py-2.5 align-top text-base"
            :class="index > 0 && 'border-t border-hairline'"
          >
            {{ cell }}
          </td>
        </tr>
      </tbody>
    </table>
  </div>
</template>
