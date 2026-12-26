<script setup lang="ts">
import { computed } from 'vue';

import { buttonVariants } from '@/components/ui/button';
import { useKnowledgeSeo } from '@/composables/useKnowledgeSeo';
import { knowledgeCopy, updatedLine } from '@/i18n/knowledge';
import type { Locale } from '@/i18n/locale';
import { cn } from '@/lib/utils';
import {
  knowledgeIndexPath,
  knowledgePath,
  manifest,
  publishedArticles,
} from '../../knowledge/paths';
import KnowledgeCard from './KnowledgeCard.vue';

const props = defineProps<{ readonly locale: Locale }>();

const copy = computed(() => knowledgeCopy[props.locale]);
const groups = computed(() => manifest.groups
  .map((group) => ({
    group,
    cards: publishedArticles.flatMap((article) => (article.group !== group
      ? []
      : [{
          slug: article.slug,
          to: knowledgePath(article.slug, props.locale),
          title: article.title[props.locale],
          summary: article.summary[props.locale],
          date: {
            value: article.updated,
            label: updatedLine(props.locale, article.updated),
          },
        }])),
  }))
  .filter(({ group, cards }) => cards.length > 0 || group === 'grow'));
const buttonClass = 'h-auto min-h-10 text-center whitespace-normal '
  + 'pointer-coarse:min-h-11';

useKnowledgeSeo(() => ({
  locale: props.locale,
  title: copy.value.pageTitle,
  description: copy.value.index.lead,
  alternates: {
    vi: knowledgeIndexPath('vi'),
    en: knowledgeIndexPath('en'),
  },
}));
</script>

<template>
  <main
    class="mx-auto flex w-full max-w-[60rem] flex-col gap-8 px-4 pt-8 pb-16
      min-[42rem]:gap-10 min-[42rem]:px-6 min-[42rem]:pt-12 min-[42rem]:pb-24"
    data-testid="knowledge-index"
  >
    <header
      class="rounded-[var(--radius-panel)] bg-surface-blush px-6 py-8
        md:p-12"
    >
      <h1
        class="text-2xl font-extrabold tracking-[-0.02em] md:text-3xl"
        data-page-title
      >
        {{ copy.index.heading }}
      </h1>
      <p class="mt-4 max-w-[40rem] text-md text-muted-foreground">
        {{ copy.index.lead }}
      </p>
    </header>

    <section
      v-for="{ group, cards } in groups"
      :key="group"
      :aria-labelledby="`knowledge-group-${group}-heading`"
      :data-testid="`knowledge-group-${group}`"
    >
      <h2
        :id="`knowledge-group-${group}-heading`"
        class="text-xl font-extrabold tracking-[-0.01em]"
      >
        {{ copy.groups[group] }}
      </h2>
      <ul
        class="mt-4 grid gap-4 min-[42rem]:grid-cols-2 min-[42rem]:gap-5"
      >
        <li
          v-for="card in cards"
          :key="card.slug"
        >
          <KnowledgeCard
            :date="card.date"
            :summary="card.summary"
            :test-id="`knowledge-card-${card.slug}`"
            :title="card.title"
            :to="card.to"
          />
        </li>
        <li v-if="group === 'grow'">
          <KnowledgeCard
            :summary="copy.mcpCard.summary"
            test-id="knowledge-card-mcp"
            :title="copy.mcpCard.title"
            to="/guide/mcp"
          />
        </li>
      </ul>
    </section>

    <section
      aria-labelledby="knowledge-closing-heading"
      class="rounded-[var(--radius-card)] bg-surface-mist p-6
        min-[42rem]:p-8"
      data-testid="knowledge-closing"
    >
      <h2
        id="knowledge-closing-heading"
        class="text-lg font-bold"
      >
        {{ copy.closing.heading }}
      </h2>
      <div class="mt-4 flex flex-col gap-3 sm:flex-row sm:flex-wrap">
        <NuxtLink
          :class="cn(buttonVariants({ variant: 'default' }), buttonClass)"
          to="/app/resumes"
        >{{ copy.closing.create }}</NuxtLink>
        <NuxtLink
          :class="cn(buttonVariants({ variant: 'outline' }), buttonClass)"
          to="/templates"
        >{{ copy.closing.templates }}</NuxtLink>
      </div>
    </section>
  </main>
</template>
