<script setup lang="ts">
defineProps<{ readonly text: string }>();
</script>

<template>
  <p
    class="overflow-hidden whitespace-pre-wrap text-[15px] leading-normal
      [overflow-wrap:anywhere]"
    data-review-text
  >
    {{ text }}
  </p>
</template>
