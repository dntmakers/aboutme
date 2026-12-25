<script setup lang="ts">
import KnowledgeArticle from '@/components/knowledge/KnowledgeArticle.vue';
import { useKnowledgeArticlePage } from '@/knowledge/pageAddress';

const { entry, article } = await useKnowledgeArticlePage('en');
</script>

<template>
  <KnowledgeArticle
    :article="article"
    :entry="entry"
    locale="en"
  />
</template>
