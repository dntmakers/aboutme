<script setup lang="ts">
import KnowledgeIndex from '@/components/knowledge/KnowledgeIndex.vue';
import { useLowercaseGuideAddress } from '@/knowledge/pageAddress';

useLowercaseGuideAddress();
</script>

<template>
  <KnowledgeIndex locale="en" />
</template>
