<script setup lang="ts">
import type { PhotoCrop } from '@aboutme/schema';
import { computed } from 'vue';

import { Skeleton } from '@/components/ui/skeleton';
import { cropImageStyle } from '../../../editor/photoCrop';
import type { PhotoSource } from '../../../editor/proposals/types';
import { editorProposalsCopy } from '../../../i18n/editor-proposals';
import { editorShellCopy } from '../../../i18n/editor-shell';
import ProposalValuePair from './ProposalValuePair.vue';

const props = defineProps<{
  readonly photo: PhotoSource;
  readonly currentCrop: PhotoCrop | null;
  readonly proposedCrop?: PhotoCrop | null;
  readonly remove?: boolean;
  readonly proposedOnly?: boolean;
  readonly lang: string;
}>();
const { locale } = useLocale();
const copy = computed(() => editorProposalsCopy[locale.value]);
const alt = computed(() => editorShellCopy[locale.value].photo);
const sides = computed(() => [
  { side: 'current' as const, crop: props.currentCrop, empty: false },
  {
    side: 'proposed' as const,
    crop: props.proposedCrop ?? null,
    empty: props.remove === true,
  },
]);
const frameClass
  = 'relative size-24 overflow-hidden rounded-[10px] border border-border '
    + 'max-[42rem]:size-20';
</script>

<template>
  <div class="grid gap-2">
    <ProposalValuePair
      :collapsible="false"
      :lang="lang"
      :proposed-only="proposedOnly"
    >
      <template
        v-for="item in sides"
        :key="item.side"
        #[item.side]
      >
        <div
          v-if="item.empty"
          :class="[frameClass, 'flex items-center justify-center border-dashed '
            + 'border-control text-center text-xs text-muted-foreground']"
          data-photo="none"
        >
          {{ copy.noPhoto }}
        </div>
        <Skeleton
          v-else-if="photo.kind === 'loading'"
          :class="frameClass"
          data-photo="loading"
        />
        <div
          v-else-if="photo.kind === 'unavailable'"
          :class="[frameClass, 'border-dashed border-control']"
          data-photo="unavailable"
        />
        <div v-else>
          <div
            :class="frameClass"
            data-photo="image"
          >
            <img
              :alt="alt"
              :class="item.crop === null
                ? 'size-full object-cover' : 'absolute max-w-none'"
              :src="photo.url"
              :style="
                item.crop === null ? undefined : cropImageStyle(item.crop)
              "
            >
          </div>
          <p
            v-if="item.crop === null && !remove"
            class="mt-1 text-xs text-muted-foreground"
          >
            {{ copy.noCrop }}
          </p>
        </div>
      </template>
    </ProposalValuePair>
    <p
      v-if="photo.kind === 'unavailable'"
      class="text-xs text-muted-foreground"
      data-photo-unavailable
    >
      {{ remove || proposedOnly
        ? copy.photoLoadFailed : copy.photoUnavailable }}
    </p>
    <p
      v-if="remove"
      class="text-sm"
    >
      {{ copy.photoDeleteNote }}
    </p>
  </div>
</template>
