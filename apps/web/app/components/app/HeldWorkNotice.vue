<script setup lang="ts">
import { reloadForAccount, useAccountChanged } from '../../composables/useAuth';
import { shellCopy } from '../../i18n/shell';
import { Button } from '../ui/button';

const changed = useAccountChanged();
const { locale } = useLocale();
</script>

<template>
  <div
    v-if="changed"
    class="grid justify-items-start gap-2 text-sm"
    data-testid="held-work-notice"
    role="alert"
  >
    <p>{{ shellCopy[locale].accountChangedHeld }}</p>
    <Button
      data-testid="account-changed-reload"
      type="button"
      variant="outline"
      @click="reloadForAccount"
    >
      {{ shellCopy[locale].reload }}
    </Button>
  </div>
</template>
