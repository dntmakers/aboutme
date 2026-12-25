<script setup lang="ts">
import { useAccountNoticeCover } from '../../composables/useAccountNotice';
import { useAccountChanged } from '../../composables/useAuth';
import HeldWorkChoice from './HeldWorkChoice.vue';

const changed = useAccountChanged();
useAccountNoticeCover(() => changed.value);
</script>

<template>
  <div
    v-if="changed"
    class="min-w-0 text-left text-sm"
    data-testid="held-work-notice"
    role="alert"
  >
    <HeldWorkChoice />
  </div>
</template>
