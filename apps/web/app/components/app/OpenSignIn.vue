<script setup lang="ts">
import { computed } from 'vue';

import { shellCopy } from '../../i18n/shell';
import { cn } from '../../lib/utils';
import { buttonVariants } from '../ui/button';

defineProps<{ readonly pill?: boolean }>();

const { locale } = useLocale();
const label = computed(() => shellCopy[locale.value].openSignIn);
</script>

<template>
  <a
    :class="pill
      ? cn(
        buttonVariants(),
        'h-auto min-h-10 whitespace-normal pointer-coarse:min-h-11',
      )
      : `mt-1 flex w-fit items-center font-semibold underline
        underline-offset-4 pointer-coarse:min-h-11`"
    data-action="session-sign-in"
    href="/login"
    rel="noopener noreferrer"
    target="_blank"
  >{{ label }}</a>
</template>
