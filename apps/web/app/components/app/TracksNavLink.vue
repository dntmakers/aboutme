<script setup lang="ts">
import { useCapabilities } from '../../composables/useCapabilities';

const { tracks } = useCapabilities();
</script>

<template>
  <NuxtLink
    v-if="tracks"
    to="/app/tracks"
  >
    <slot />
  </NuxtLink>
</template>
