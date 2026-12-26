<script setup lang="ts">
defineProps<{
  readonly caption: string;
  readonly head: readonly string[];
  readonly rows: readonly (readonly string[])[];
}>();
</script>

<template>
  <table
    class="w-full border-collapse text-left max-[42rem]:block"
    data-testid="knowledge-table"
  >
    <caption class="pb-2 text-left text-sm font-semibold max-[42rem]:block">
      {{ caption }}
    </caption>
    <thead class="max-[42rem]:hidden">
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
    <tbody class="max-[42rem]:block">
      <tr
        v-for="(row, index) in rows"
        :key="index"
        class="max-[42rem]:grid max-[42rem]:gap-1.5 max-[42rem]:py-3"
        :class="index === 0
          ? 'max-[42rem]:border-t max-[42rem]:border-border'
          : 'border-t border-hairline'"
      >
        <td
          v-for="(cell, column) in row"
          :key="column"
          class="px-3 py-2.5 align-top text-base wrap-anywhere
            max-[42rem]:grid max-[42rem]:grid-cols-[6.5rem_minmax(0,1fr)]
            max-[42rem]:gap-x-3 max-[42rem]:p-0"
        >
          <span
            class="text-sm leading-[1.6] text-muted-foreground
              min-[42rem]:hidden"
            data-column-name
          >{{ head[column] }}</span>
          <span
            :class="column === 0 && 'max-[42rem]:font-semibold'"
            data-cell
          >{{ cell }}</span>
        </td>
      </tr>
    </tbody>
  </table>
</template>
