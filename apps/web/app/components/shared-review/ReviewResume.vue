<script setup lang="ts">
import type { Resume } from '@aboutme/schema';
import { computed, onBeforeUnmount, onMounted, ref } from 'vue';

import type { PublicResume } from '../../composables/sharedReviewApi';
import EditorPreview from '../editor/EditorPreview.vue';

const props = defineProps<{ readonly resume: PublicResume }>();

const root = ref<HTMLElement | null>(null);
const document = computed((): Resume => {
  const source = props.resume.document;
  const { photo, details, ...personal } = source.personalDetails;
  return {
    ...source,
    personalDetails: {
      ...personal,
      ...(photo === undefined
        ? {}
        : { photo: { ...photo, key: 'public-render-photo' } }),
      ...(details === undefined
        ? {}
        : {
            details: details.map((detail) => ({
              ...detail,
              isHidden: false,
            })),
          }),
    },
  } as unknown as Resume;
});
const photoUrl = computed(
  () => props.resume.document.personalDetails.photo?.url,
);

function openInNewTab(): void {
  for (const link of root.value?.querySelectorAll('a[href]') ?? []) {
    if (link.getAttribute('target') === '_blank') continue;
    link.setAttribute('target', '_blank');
    link.setAttribute('rel', 'noopener noreferrer');
  }
}

let observer: MutationObserver | undefined;
onMounted(() => {
  openInNewTab();
  if (root.value === null) return;
  observer = new MutationObserver(openInNewTab);
  observer.observe(root.value, { childList: true, subtree: true });
});
onBeforeUnmount(() => observer?.disconnect());
</script>

<template>
  <div
    ref="root"
    class="h-full min-h-0 overflow-hidden rounded-[var(--radius-card)]
      bg-editor-canvas"
    data-testid="review-resume"
  >
    <EditorPreview
      :document="document"
      :lng="resume.lng"
      :photo-url="photoUrl"
    />
  </div>
</template>
