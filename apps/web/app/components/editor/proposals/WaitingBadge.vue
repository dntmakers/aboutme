<script setup lang="ts">
const LIMIT = 9;

defineProps<{ readonly count: number }>();
</script>

<template>
  <span
    aria-hidden="true"
    class="inline-flex h-[18px] min-w-[18px] items-center justify-center
      rounded-full border border-coin-edge bg-coin px-1 text-[11px] font-bold
      text-coin-ink"
  >{{ count > LIMIT ? `${LIMIT}+` : count }}</span>
</template>
