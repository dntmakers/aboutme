<script setup lang="ts">
import { computed } from 'vue';

import GuideRichText from '@/components/guide/GuideRichText.vue';
import { useKnowledgeSeo } from '@/composables/useKnowledgeSeo';
import { knowledgeCopy, updatedLine } from '@/i18n/knowledge';
import type { Locale } from '@/i18n/locale';
import { pageTitle } from '@/i18n/meta';
import {
  knowledgeIndexPath,
  knowledgePath,
  publishedArticles,
} from '../../knowledge/paths';
import type {
  KnowledgeArticle,
  KnowledgeManifestArticle,
} from '../../knowledge/types';
import KnowledgeActions from './KnowledgeActions.vue';
import KnowledgeBlock from './KnowledgeBlock.vue';
import KnowledgeMore from './KnowledgeMore.vue';
import KnowledgeSources from './KnowledgeSources.vue';
import KnowledgeToc from './KnowledgeToc.vue';

const props = defineProps<{
  readonly entry: KnowledgeManifestArticle;
  readonly article: KnowledgeArticle;
  readonly locale: Locale;
}>();

const copy = computed(() => knowledgeCopy[props.locale]);
const indexPath = computed(() => knowledgeIndexPath(props.locale));
const title = computed(() => props.entry.title[props.locale]);
const more = computed(() => publishedArticles
  .filter((other) => other.group === props.entry.group
    && other.slug !== props.entry.slug)
  .slice(0, 5)
  .map((other) => ({
    to: knowledgePath(other.slug, props.locale),
    title: other.title[props.locale],
  })));

useKnowledgeSeo(() => ({
  locale: props.locale,
  title: pageTitle(title.value),
  description: props.entry.summary[props.locale],
  alternates: {
    vi: knowledgePath(props.entry.slug, 'vi'),
    en: knowledgePath(props.entry.slug, 'en'),
  },
  article: {
    headline: title.value,
    published: props.entry.published || props.entry.updated,
    updated: props.entry.updated,
  },
}));
</script>

<template>
  <main
    class="mx-auto w-full max-w-[44rem] px-4 py-12 md:px-6 md:py-16"
    data-testid="knowledge-article"
  >
    <nav :aria-label="copy.breadcrumbName">
      <ol class="flex flex-wrap items-center gap-2 text-sm">
        <li>
          <NuxtLink
            class="inline-flex items-center font-semibold underline-offset-4
              hover:underline focus-visible:underline pointer-coarse:min-h-11"
            :to="indexPath"
          >{{ copy.indexLink }}</NuxtLink>
        </li>
        <li
          aria-hidden="true"
          class="text-muted-foreground"
        >
          /
        </li>
        <li class="font-medium text-muted-foreground">
          {{ copy.groups[entry.group] }}
        </li>
      </ol>
    </nav>
    <h1
      class="mt-3 text-2xl font-extrabold tracking-[-0.02em] wrap-anywhere"
      data-page-title
    >
      {{ title }}
    </h1>
    <p class="mt-2 text-sm text-muted-foreground">
      <time :datetime="entry.updated">{{
        updatedLine(locale, entry.updated)
      }}</time>
    </p>
    <p class="mt-4 text-md text-muted-foreground wrap-anywhere">
      <GuideRichText :line="article.lead" />
    </p>
    <KnowledgeToc
      v-if="article.sections.length >= 3"
      class="mt-6"
      :label="copy.contents"
      :sections="article.sections"
    />
    <section
      v-for="section in article.sections"
      :id="section.id"
      :key="section.id"
      :aria-labelledby="`${section.id}-heading`"
      class="mt-10 grid scroll-mt-4 grid-cols-[minmax(0,1fr)] gap-3 border-t
        border-border pt-6"
    >
      <h2
        :id="`${section.id}-heading`"
        class="text-xl font-extrabold tracking-[-0.01em]"
      >
        {{ section.heading }}
      </h2>
      <KnowledgeBlock
        v-for="(block, index) in section.blocks"
        :key="index"
        :block="block"
        :locale="locale"
      />
    </section>
    <KnowledgeActions
      :actions="article.actions"
      class="mt-12"
      :heading="copy.actions"
    />
    <KnowledgeSources
      v-if="article.sources.length > 0"
      class="mt-10"
      :heading="copy.sources"
      :sources="article.sources"
    />
    <KnowledgeMore
      :all-label="copy.more.all"
      :all-to="indexPath"
      class="mt-10"
      :heading="copy.more.heading"
      :links="more"
    />
  </main>
</template>
