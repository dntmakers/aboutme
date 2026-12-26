<script setup lang="ts">
import type { components } from '@/api/generated/openapi';
import EmptyState from '@/components/app/EmptyState.vue';
import LoadingState from '@/components/app/LoadingState.vue';
import PageHeader from '@/components/app/PageHeader.vue';
import { shellGutters } from '@/components/app/shellGutters';
import StatusBanner from '@/components/app/StatusBanner.vue';
import ViewsResumeCard from '@/components/views/ViewsResumeCard.vue';
import { workspaceTitles } from '@/i18n/meta';
import { viewsIndexCopy } from '@/i18n/views';

type ViewSummaryEnvelope = components['schemas']['ViewSummaryResponse'];

const { locale } = useLocale();
const copy = computed(() => viewsIndexCopy[locale.value]);

useHead({ title: computed(() => workspaceTitles[locale.value].views) });

const { data, error, status } = await useFetch<ViewSummaryEnvelope>(
  '/api/v1/views',
  { credentials: 'include', server: false },
);

// Nuxt useFetch with server:false is 'idle' in SSR, 'pending' at hydration.
const loading = computed(() => (
  status.value === 'idle' || status.value === 'pending'
));

const resumes = computed(() => data.value?.data.resumes ?? []);
</script>

<template>
  <main
    :class="shellGutters"
    class="w-full space-y-8 py-10 sm:py-12"
    data-testid="views-page"
  >
    <div class="space-y-2">
      <PageHeader :title="copy.title" />
      <p
        class="max-w-prose text-muted-foreground"
        data-testid="views-lead"
      >
        {{ copy.lead }}
      </p>
    </div>
    <LoadingState
      v-if="loading"
      :label="copy.loading"
      testid="views-loading"
    />
    <StatusBanner
      v-else-if="error"
      kind="error"
      testid="views-unavailable"
    >
      {{ copy.unavailable }}
    </StatusBanner>
    <EmptyState
      v-else-if="resumes.length === 0"
      :title="copy.emptyTitle"
      :description="copy.emptyDescription"
      data-testid="views-empty"
    />
    <ul
      v-else
      class="grid gap-6 md:grid-cols-3 md:gap-8"
      data-testid="views-resume-list"
    >
      <ViewsResumeCard
        v-for="resume in resumes"
        :key="resume.id"
        :resume="resume"
        :copy="copy"
      />
    </ul>
  </main>
</template>
