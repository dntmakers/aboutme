<script setup lang="ts">
import { computed, onMounted, ref, useId, watch } from 'vue';

import {
  reloadForAccount,
  useAccountNames,
  useAccountRefusals,
} from '../../composables/useAuth';
import { shellCopy } from '../../i18n/shell';
import { cn } from '../../lib/utils';
import { Button, buttonVariants } from '../ui/button';

const { locale } = useLocale();
const copy = computed(() => shellCopy[locale.value]);
const names = useAccountNames();
const textId = `held-work-${useId()}`;
const text = ref<HTMLElement | null>(null);
const signIn = ref<HTMLElement | null>(null);

function writing(): boolean {
  return document.activeElement?.matches(
    'input, textarea, select, [contenteditable="true"]',
  ) ?? false;
}

function show(): void {
  text.value?.scrollIntoView({ block: 'center' });
}

function offer(): void {
  signIn.value?.focus({ preventScroll: true });
  show();
}

onMounted(offer);
watch(useAccountRefusals(), () => {
  if (!writing()) offer();
  else if (text.value?.closest('[role$="dialog"]')) show();
});
</script>

<template>
  <p
    :id="textId"
    ref="text"
    class="[overflow-wrap:anywhere]"
  >
    {{ copy.accountChangedHeld(names.own, names.other) }}
  </p>
  <div class="mt-3 flex flex-wrap gap-2">
    <a
      ref="signIn"
      :aria-describedby="textId"
      :class="cn(
        buttonVariants(),
        'h-auto min-h-10 whitespace-normal pointer-coarse:min-h-11',
      )"
      data-testid="account-changed-sign-in"
      href="/login"
      rel="noopener noreferrer"
      target="_blank"
    >{{ copy.openSignIn }}</a>
    <Button
      class="h-auto min-h-10 whitespace-normal pointer-coarse:min-h-11"
      data-testid="account-changed-reload"
      type="button"
      variant="destructive"
      @click="reloadForAccount"
    >
      {{ copy.reload }}
    </Button>
  </div>
</template>
