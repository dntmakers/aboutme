<script setup lang="ts">
import { knowledgeCopy, type KnowledgeProductLink } from '@/i18n/knowledge';
import { knowledgePath } from '../../knowledge/paths';

defineProps<{ readonly slug: KnowledgeProductLink }>();

const { locale } = useLocale();
</script>

<template>
  <NuxtLink
    class="flex w-fit items-center text-sm font-semibold text-link
      underline-offset-4 hover:underline focus-visible:underline
      pointer-coarse:min-h-11"
    :data-testid="`knowledge-link-${slug}`"
    :to="knowledgePath(slug, locale)"
  >
    {{ knowledgeCopy[locale].productLinks[slug] }}
  </NuxtLink>
</template>
