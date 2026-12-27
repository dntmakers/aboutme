<script setup lang="ts">
import LegalDocument from '@/components/legal/LegalDocument.vue';
import { useReviewCapability } from '@/composables/useReviewCapability';
import { legalView } from '@/i18n/legal-review';
import { pageTitle } from '@/i18n/meta';

const { locale } = useLocale();
const reviewing = await useReviewCapability();
const copy = computed(() => legalView(locale.value, reviewing.value));

useSiteSeo(() => ({
  path: '/terms',
  title: pageTitle(copy.value.terms.title),
  description: copy.value.terms.description,
  locale: locale.value,
}));
</script>

<template>
  <LegalDocument
    :document="copy.terms"
    testid="terms-page"
    :updated="copy.termsUpdated"
  />
</template>
