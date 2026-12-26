<script setup lang="ts">
import { LoaderCircle, Lock, RotateCw } from '@lucide/vue';
import { nextTick } from 'vue';

import PageHeader from '@/components/app/PageHeader.vue';
import { columnGutters } from '@/components/app/shellGutters';
import StatusBanner from '@/components/app/StatusBanner.vue';
import SkillEvidenceFilters
  from '@/components/skills/SkillEvidenceFilters.vue';
import SkillEvidenceList from '@/components/skills/SkillEvidenceList.vue';
import {
  parseSkillQuery,
  sameSkillQuery,
  skillRouteQuery,
} from '@/components/skills/skillEvidenceState';
import { Button } from '@/components/ui/button';
import { Skeleton } from '@/components/ui/skeleton';
import { useSkillEvidence } from '@/composables/useSkillEvidence';
import { workspaceTitles } from '@/i18n/meta';
import { skillsCopy } from '@/i18n/skills';

const locale = useRouteLocale();
const copy = computed(() => skillsCopy[locale.value]);
useHead({ title: computed(() => workspaceTitles[locale.value].skills) });

const route = useRoute();
const router = useRouter();
const addressed = shallowRef(parseSkillQuery(route.query));
let written: ReturnType<typeof skillRouteQuery> | null = null;
const evidence = useSkillEvidence({
  choice: addressed,
  returnPath: () => route.fullPath,
});
const {
  view, data, reloading, failure, blocked, resumeId, filter, counts, skills,
  announcement, announceKey,
} = evidence;
const root = ref<HTMLElement | null>(null);

watch(locale, () => evidence.clearAnnouncement());
watch(() => route.query, (query) => {
  if (written === null) addressed.value = parseSkillQuery(query);
}, { flush: 'sync' });
watch([view, resumeId, filter, () => route.query], () => {
  if (view.value !== 'ready' || route.path !== '/app/skills') return;
  const query = skillRouteQuery({
    resumeId: resumeId.value, filter: filter.value,
  });
  if (sameSkillQuery(written ?? route.query, query)) return;
  void write(query);
});

async function write(
  query: ReturnType<typeof skillRouteQuery>,
): Promise<void> {
  written = query;
  try {
    await router.replace({ path: '/app/skills', query });
    await nextTick();
  } finally {
    if (written === query) {
      written = null;
      if (route.path === '/app/skills'
        && !sameSkillQuery(route.query, query)) {
        addressed.value = parseSkillQuery(route.query);
      }
    }
  }
}

const hasSkills = computed(() => data.value !== null
  && data.value.resumes.length > 0 && data.value.skills.length > 0);
const showTags = computed(() =>
  resumeId.value === null && (data.value?.resumes.length ?? 0) >= 2);
const announced = computed(() => {
  const current = announcement.value;
  if (current === null) return '';
  return current.kind === 'reloaded'
    ? copy.value.reloaded
    : copy.value.showing(current.count);
});

const reloadHeld = computed(() =>
  view.value === 'loading' || reloading.value || blocked.value);

async function reload(): Promise<void> {
  if (!reloadHeld.value) await evidence.reload();
}

async function tryAgain(): Promise<void> {
  if (blocked.value) return;
  const target = await evidence.reload()
    ? 'h1'
    : '[data-action="skills-retry"]';
  await nextTick();
  root.value?.querySelector<HTMLElement>(target)?.focus();
}
</script>

<template>
  <main
    ref="root"
    :class="columnGutters"
    class="w-full pt-8 pb-16 md:pt-12 md:pb-24"
    data-testid="skills-page"
  >
    <PageHeader
      :description="copy.lead"
      description-class="max-w-[40rem] text-md"
      focusable-title
      :title="copy.title"
    >
      <template #actions>
        <Button
          class="max-[40rem]:size-9 max-[40rem]:px-0! pointer-coarse:h-11
            pointer-coarse:max-[40rem]:size-11 aria-disabled:opacity-50"
          :aria-disabled="reloadHeld || undefined"
          data-action="skills-reload"
          size="sm"
          type="button"
          variant="outline"
          @click="reload"
        >
          <LoaderCircle
            v-if="reloading"
            aria-hidden="true"
            class="animate-spin motion-reduce:animate-none"
            data-testid="skills-spinner"
          />
          <RotateCw
            v-else
            aria-hidden="true"
          />
          <span class="max-[40rem]:sr-only">{{ copy.reload }}</span>
        </Button>
      </template>
    </PageHeader>
    <p
      class="mt-4 flex gap-2 rounded-md bg-surface-mist px-4 py-3 text-sm"
      data-testid="skills-private"
    >
      <Lock
        aria-hidden="true"
        class="mt-0.5 size-4 shrink-0 text-muted-foreground"
      />
      <span class="min-w-0">{{ copy.privateNote }}</span>
    </p>
    <p
      aria-live="polite"
      class="sr-only"
      data-testid="skills-status"
      role="status"
    >
      <span :key="announceKey">{{ announced }}</span>
    </p>

    <div class="mt-6 grid grid-cols-[minmax(0,1fr)] gap-4 md:mt-8">
      <StatusBanner
        v-if="failure !== null"
        kind="error"
        testid="skills-failed"
      >
        {{ failure === 'rate-limited' ? copy.rateLimited : copy.loadFailed }}
        <Button
          :aria-disabled="blocked || undefined"
          class="mt-2 aria-disabled:opacity-50 pointer-coarse:h-11"
          data-action="skills-retry"
          size="sm"
          type="button"
          variant="outline"
          @click="tryAgain"
        >
          {{ copy.tryAgain }}
        </Button>
      </StatusBanner>

      <div
        v-if="view === 'loading'"
        class="divide-y divide-hairline overflow-hidden
          rounded-[var(--radius-card)] border border-border bg-card"
        data-testid="skills-loading"
        role="status"
      >
        <span class="sr-only">{{ copy.loading }}</span>
        <Skeleton
          v-for="row in 5"
          :key="row"
          class="h-16 rounded-none"
        />
      </div>

      <template v-else-if="data !== null">
        <div
          v-if="data.resumes.length === 0"
          class="rounded-md border border-border p-6"
          data-testid="skills-no-resumes"
        >
          <h2 class="font-semibold">
            {{ copy.emptyResumesTitle }}
          </h2>
          <p class="mt-1 text-muted-foreground">
            {{ copy.emptyResumesBody }}
          </p>
          <Button
            as-child
            class="mt-4 pointer-coarse:h-11"
          >
            <NuxtLink to="/app/resumes">
              {{ copy.createResume }}
            </NuxtLink>
          </Button>
        </div>
        <div
          v-else-if="!hasSkills"
          class="rounded-md border border-border p-6"
          data-testid="skills-no-skills"
        >
          <h2 class="font-semibold">
            {{ copy.emptySkillsTitle }}
          </h2>
          <p class="mt-1 text-muted-foreground">
            {{ copy.emptySkillsBody }}
          </p>
          <Button
            as-child
            class="mt-4 pointer-coarse:h-11"
            variant="outline"
          >
            <NuxtLink to="/app/resumes">
              {{ copy.openResumes }}
            </NuxtLink>
          </Button>
        </div>
        <template v-else>
          <StatusBanner
            v-if="data.projectCount === 0"
            kind="info"
            testid="skills-empty-library"
          >
            {{ copy.emptyLibrary }}
            <NuxtLink
              class="relative inline-block font-semibold text-link underline
                underline-offset-4 pointer-coarse:after:absolute
                pointer-coarse:after:inset-x-0 pointer-coarse:after:-inset-y-3"
              to="/app/projects"
            >
              {{ copy.openProjects }}
            </NuxtLink>
          </StatusBanner>
          <SkillEvidenceFilters
            :copy="copy"
            :counts="counts"
            :evidence-available="data.evidenceAvailable"
            :filter="filter"
            :resume-id="resumeId"
            :resumes="data.resumes"
            @filter="evidence.setFilter"
            @resume="evidence.setResume"
          />
          <SkillEvidenceList
            :busy="reloading"
            :copy="copy"
            :data="data"
            :resume-id="resumeId"
            :show-tags="showTags"
            :skills="skills"
          />
          <div
            class="mt-2 max-w-[44rem] space-y-3 text-sm text-muted-foreground"
            data-testid="skills-notes"
          >
            <p
              v-if="data.truncated"
              data-testid="skills-truncated"
            >
              {{ copy.truncated }}
            </p>
            <p>{{ copy.matchNote }}</p>
            <p v-if="data.evidenceAvailable">
              {{ copy.githubNote }}
            </p>
            <p>
              {{ copy.assistantNote }}
              <NuxtLink
                class="text-link underline underline-offset-4"
                to="/guide/mcp#guide-can-cannot-heading"
              >
                {{ copy.assistantLink }}
              </NuxtLink>
            </p>
          </div>
        </template>
      </template>
    </div>
  </main>
</template>
