<script setup lang="ts">
import LegalDocument from '@/components/legal/LegalDocument.vue';
import { useReviewCapability } from '@/composables/useReviewCapability';
import { legalView } from '@/i18n/legal-review';
import { pageTitle } from '@/i18n/meta';

const { locale } = useLocale();
const reviewing = await useReviewCapability();
const copy = computed(() => legalView(locale.value, reviewing.value));

useSiteSeo(() => ({
  path: '/privacy',
  title: pageTitle(copy.value.privacy.title),
  description: copy.value.privacy.description,
  locale: locale.value,
}));
</script>

<template>
  <LegalDocument
    :document="copy.privacy"
    testid="privacy-page"
    :updated="copy.privacyUpdated"
  />
</template>
