<script setup lang="ts">
import type { Resume } from '@aboutme/schema';
import { computed, onBeforeUnmount, onMounted, ref } from 'vue';

import type { PublicResume } from '../../composables/sharedReviewApi';
import { sharedReviewCopy } from '../../i18n/shared-review';
import EditorPreview from '../editor/EditorPreview.vue';

const props = defineProps<{ readonly resume: PublicResume }>();
const { locale } = useLocale();
const copy = computed(() => sharedReviewCopy[locale.value]);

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
    >
      <template #unavailable>
        {{ copy.resumeUnavailable }}
        <a
          class="inline-flex items-center text-link underline
            underline-offset-4 pointer-coarse:min-h-11"
          data-testid="review-unavailable-link"
          :href="`/${encodeURIComponent(resume.slug)}`"
          rel="noopener noreferrer"
          target="_blank"
        >{{ copy.viewPublic }}</a>
      </template>
    </EditorPreview>
  </div>
</template>
