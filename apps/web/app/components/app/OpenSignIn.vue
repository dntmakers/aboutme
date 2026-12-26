<script setup lang="ts">
import { computed } from 'vue';

import { shellCopy } from '../../i18n/shell';

const { locale } = useLocale();
const label = computed(() => shellCopy[locale.value].openSignIn);
</script>

<template>
  <a
    class="mt-1 flex w-fit items-center font-semibold underline
      underline-offset-4 pointer-coarse:min-h-11"
    data-action="session-sign-in"
    href="/login"
    rel="noopener noreferrer"
    target="_blank"
  >{{ label }}</a>
</template>
