<script setup lang="ts">
import { computed, nextTick, ref, watch } from 'vue';

import StatusBanner from '@/components/app/StatusBanner.vue';
import ProjectLeaveDialog
  from '@/components/projects/ProjectLeaveDialog.vue';
import ReviewForm from '@/components/shared-review/ReviewForm.vue';
import ReviewResume from '@/components/shared-review/ReviewResume.vue';
import { Button, buttonVariants } from '@/components/ui/button';
import { Skeleton } from '@/components/ui/skeleton';
import { useSharedReview } from '@/composables/useSharedReview';
import { useLeaveGuard } from '@/composables/useUnsavedNavigationGuard';
import { editorShellCopy } from '@/i18n/editor-shell';
import { pageTitle } from '@/i18n/meta';
import { projectsCopy } from '@/i18n/projects';
import { sharedReviewCopy } from '@/i18n/shared-review';
import { partOptions } from '@/shared-review/anchors';
import { signedOutRedirect } from '@/utils/returnPath';

type Region = 'resume' | 'feedback';

const route = useRoute();
const slug = String(route.params.slug);
const locale = useRouteLocale();
const copy = computed(() => sharedReviewCopy[locale.value]);
const auth = useAuth();
const controller = useSharedReview({
  slug,
  auth,
  onSignedOut: () => void navigateTo(
    signedOutRedirect(`/app/review/${encodeURIComponent(slug)}`),
  ),
});
const { view, resume, dirty } = controller;

const name = computed(
  () => resume.value?.document.personalDetails.fullName || slug,
);
useHead({ title: computed(() => pageTitle(copy.value.publicLink)) });

const options = computed(() => resume.value === null
  ? []
  : partOptions(resume.value.document, locale.value));

const region = ref<Region>('feedback');
const scrollPlaces: Record<Region, number> = { resume: 0, feedback: 0 };
const tabs = computed(() => [
  { region: 'resume', label: copy.value.tabResume },
  { region: 'feedback', label: copy.value.publicLink },
] as const);

async function select(next: Region): Promise<void> {
  if (next === region.value) return;
  scrollPlaces[region.value] = window.scrollY;
  region.value = next;
  await nextTick();
  window.scrollTo(0, scrollPlaces[next]);
}

async function onTabKey(event: KeyboardEvent): Promise<void> {
  if (event.key !== 'ArrowLeft' && event.key !== 'ArrowRight') return;
  event.preventDefault();
  const next = region.value === 'resume' ? 'feedback' : 'resume';
  await select(next);
  document.querySelector<HTMLElement>(`[data-review-tab="${next}"]`)?.focus();
}

const leaveChoice = ref<((leave: boolean) => void) | null>(null);
function confirmLeave(): Promise<boolean> {
  leaveChoice.value?.(false);
  return new Promise((resolve) => {
    leaveChoice.value = (leave) => {
      leaveChoice.value = null;
      resolve(leave);
    };
  });
}
useLeaveGuard(() => dirty.value, confirmLeave);

let started = false;
onMounted(() => {
  watch(auth.authState, (state) => {
    if (started) return;
    if (state === 'authenticated') {
      started = true;
      void controller.load();
    } else if (state === 'error') view.value = 'failed';
  }, { immediate: true });
});

function retry(): void {
  if (auth.authState.value === 'authenticated') void controller.load();
  else {
    view.value = 'loading';
    void auth.refresh();
  }
}
</script>

<template>
  <main
    class="w-full space-y-6 px-[max(1rem,calc((100vw-75rem)/2))] py-6 sm:py-8
      md:px-[max(1.5rem,calc((100vw-75rem)/2))]
      lg:px-[max(2rem,calc((100vw-75rem)/2))] max-[72rem]:pb-24"
    data-testid="review-page"
  >
    <div
      v-if="view === 'loading'"
      class="grid gap-6 min-[72rem]:gap-8
        min-[72rem]:grid-cols-[minmax(46rem,1fr)_minmax(0,26rem)]"
      data-testid="review-loading"
      role="status"
    >
      <span class="sr-only">{{ copy.loading }}</span>
      <Skeleton class="aspect-[210/297] w-full max-w-[40rem]" />
      <div class="grid content-start gap-3">
        <Skeleton
          v-for="n in 3"
          :key="n"
          class="h-10 w-full"
          data-review-skeleton
        />
      </div>
    </div>
    <div
      v-else-if="view === 'unavailable'"
      class="rounded-[var(--radius-card)] border border-border bg-card p-8"
      data-testid="review-unavailable"
    >
      <h1 class="text-xl font-bold">
        {{ copy.unavailableTitle }}
      </h1>
      <p class="mt-2 text-muted-foreground">
        {{ copy.unavailableBody }}
      </p>
      <NuxtLink
        class="mt-4 inline-block text-link underline underline-offset-4"
        to="/app/reviews"
      >{{ copy.written }}</NuxtLink>
    </div>
    <div
      v-else-if="view === 'own'"
      class="rounded-[var(--radius-card)] border border-border bg-card p-8"
      data-testid="review-own"
    >
      <h1 class="text-xl font-bold">
        {{ copy.ownTitle }}
      </h1>
      <p class="mt-2 text-muted-foreground">
        {{ copy.ownBody }}
      </p>
      <NuxtLink
        :class="[buttonVariants(), 'mt-4 pointer-coarse:min-h-11']"
        to="/app/resumes"
      >{{ copy.ownOpen }}</NuxtLink>
    </div>
    <StatusBanner
      v-else-if="view === 'failed' || resume === null"
      kind="error"
      testid="review-failed"
    >
      {{ copy.loadFailed }}
      <Button
        class="mt-2"
        data-action="review-retry"
        size="sm"
        type="button"
        variant="outline"
        @click="retry"
      >
        {{ editorShellCopy[locale].tryAgain }}
      </Button>
    </StatusBanner>
    <template v-else>
      <header class="grid gap-1">
        <h1 class="break-words text-[32px] leading-[1.3] font-extrabold">
          {{ copy.title(name) }}
        </h1>
        <p class="text-muted-foreground">
          {{ copy.lead }}
        </p>
        <a
          class="inline-flex items-center justify-self-start py-2 text-link
            underline underline-offset-4 pointer-coarse:min-h-11"
          data-testid="review-public-link"
          :href="`/${encodeURIComponent(slug)}`"
          rel="noopener noreferrer"
          target="_blank"
        >{{ copy.viewPublic }}</a>
      </header>
      <div
        class="grid items-start gap-8
          min-[72rem]:grid-cols-[minmax(46rem,1fr)_minmax(0,26rem)]"
      >
        <div
          id="review-region-resume"
          aria-labelledby="review-tab-resume"
          class="h-[calc(100dvh-14rem)] min-w-0"
          :class="region === 'resume' ? '' : 'max-[72rem]:hidden'"
          data-region="review-resume"
          role="tabpanel"
        >
          <ReviewResume :resume="resume" />
        </div>
        <div
          id="review-region-feedback"
          aria-labelledby="review-tab-feedback"
          class="min-w-0 min-[72rem]:sticky min-[72rem]:top-6
            min-[72rem]:max-h-[calc(100dvh-3rem)]
            min-[72rem]:overflow-auto"
          :class="region === 'feedback' ? '' : 'max-[72rem]:hidden'"
          data-region="review-feedback"
          role="tabpanel"
        >
          <ReviewForm
            :controller="controller"
            :locale="locale"
            :options="options"
          />
        </div>
      </div>
      <div
        :aria-label="copy.tabsLabel"
        class="fixed inset-x-0 bottom-0 z-40 grid grid-cols-2 gap-1 border-t
          border-border bg-background p-2
          pb-[calc(0.5rem+env(safe-area-inset-bottom))] min-[72rem]:hidden"
        role="tablist"
        @keydown="onTabKey"
      >
        <Button
          v-for="tab in tabs"
          :id="`review-tab-${tab.region}`"
          :key="tab.region"
          :aria-controls="`review-region-${tab.region}`"
          :aria-selected="region === tab.region"
          class="rounded-full font-semibold text-muted-foreground
            aria-selected:bg-foreground aria-selected:font-bold
            aria-selected:text-background pointer-coarse:min-h-11"
          :data-review-tab="tab.region"
          role="tab"
          :tabindex="region === tab.region ? 0 : -1"
          type="button"
          variant="ghost"
          @click="select(tab.region)"
        >
          {{ tab.label }}
        </Button>
      </div>
    </template>
    <ProjectLeaveDialog
      :copy="projectsCopy[locale]"
      :open="leaveChoice !== null"
      @leave="leaveChoice?.(true)"
      @stay="leaveChoice?.(false)"
    />
  </main>
</template>
