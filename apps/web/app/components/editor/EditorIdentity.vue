<script setup lang="ts">
import StateMark from '../app/StateMark.vue';
import type { StampState } from '../../composables/useStamp';
import type { SaveState } from '../../editor/types';
import SaveStatus from './SaveStatus.vue';

defineProps<{
  readonly title: string;
  readonly link: string | null;
  readonly stamp: StampState;
  readonly saveState: SaveState;
}>();
</script>

<template>
  <div
    class="min-w-0 flex-1 max-[42rem]:px-1"
    data-editor-identity
  >
    <h1
      class="-mt-[0.3em] min-w-0 truncate pt-[0.3em] text-sm leading-5
        font-semibold"
      data-resume-title
      :title="title"
    >
      {{ title }}
    </h1>
    <div
      class="flex min-w-0 items-center gap-3 [&_[data-state-mark]]:text-xs"
    >
      <SaveStatus
        class="flex shrink-0"
        data-testid="save-status"
        :state="saveState"
      />
      <StateMark
        v-if="link !== null"
        :data-stamp="stamp === 'idle' ? undefined : stamp"
        data-testid="public-mark"
        :link="link"
        new-tab
        state="public"
      />
      <StateMark
        v-else
        class="shrink-0"
        data-testid="draft-mark"
        state="draft"
      />
    </div>
  </div>
</template>
